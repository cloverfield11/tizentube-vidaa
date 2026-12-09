// ytproxy: tiny local reverse proxy that serves YouTube TV (Cobalt) at
// http://localhost:8099 and injects the TizenTube userscript (ad blocking).
// No TLS interception: the app talks plain HTTP to localhost, the proxy talks
// HTTPS to YouTube.
package main

import (
	"bytes"
	_ "embed"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "golang.org/x/crypto/x509roots/fallback" // embedded CA roots (TV has no system store for Go)
)

var cspNonceRe = regexp.MustCompile(`script-src[^;]*'nonce-([A-Za-z0-9_+/=-]+)'`)

var nonceRe = regexp.MustCompile(`nonce="([A-Za-z0-9_+/=-]+)"`)

//go:embed userScript.js
var userScript []byte

// Fixed, read-only DOM report (no remote code execution): where is the debug
// watermark and how is the layout laid out.
const reportJS = `(function(){function q(m){try{var x=new XMLHttpRequest();x.open('GET','/_log?m='+encodeURIComponent(String(m).slice(0,900))+'&t='+Date.now());x.send()}catch(e){}}
function d(e){var r=e.getBoundingClientRect(),c=getComputedStyle(e);return e.tagName+'.'+(typeof e.className==='string'?e.className:'')+' key='+(e.getAttribute('idomkey')||'')+' rect='+[r.left,r.top,r.width,r.height].map(Math.round).join(',')+' pos='+c.position+' z='+c.zIndex+' disp='+c.display+' bg='+c.backgroundColor+' color='+c.color}
function rep(t){try{q(t+' href='+location.href.slice(0,200));var all=document.getElementsByTagName('*'),k=0,n=all.length;q(t+' elements='+n);
for(var i=0;i<n&&k<4;i++){var e=all[i];if(e.children.length===0&&e.textContent&&e.textContent.indexOf('NO DEBUG ACCESS')>=0){k++;var ch=[],p=e;for(var j=0;p&&j<4;j++,p=p.parentElement)ch.push(d(p));q(t+' WM#'+k+' '+ch.join(' <- '))}}
if(!k)q(t+' no leaf element with NO DEBUG ACCESS');
var g=document.querySelectorAll('ytlr-guide-renderer,[idomkey*=guide]');q(t+' guides='+g.length);for(var j=0;j<g.length&&j<3;j++)q(t+' GUIDE '+d(g[j]));
}catch(e){q(t+' REPORT ERR '+e)}}
[6000,12000,25000,45000].forEach(function(ms,i){setTimeout(function(){rep('REP'+(i+1))},ms)})})();`

// YouTube hides its debug watermark when the page URL has env_hideWatermark.
const hideWM = `(function(){function q(m){try{var x=new XMLHttpRequest();x.open('GET','/_log?m='+encodeURIComponent(String(m).slice(0,300)));x.send()}catch(e){}}
var done=0;function hide(){try{var l=document.getElementsByTagName('yt-debug-watermark');for(var i=0;i<l.length;i++){if(l[i].style.display!=='none'){l[i].style.display='none';if(!done++)q('HIDEWM hid '+l.length+' yt-debug-watermark')}}}catch(e){q('HIDEWM ERR '+e)}}
setInterval(hide,400);})();`

const diagJS = `(function(){function s(m){try{var x=new XMLHttpRequest();x.open('GET','/_log?m='+encodeURIComponent(String(m).slice(0,600))+'&t='+Date.now());x.send();}catch(e){}}
window.addEventListener('error',function(e){var t=e.target;s('ERR '+(e.message||'')+' @'+(e.filename||'')+':'+(e.lineno||'')+':'+(e.colno||'')+(t&&t.src?' src='+t.src:'')+(e.error&&e.error.stack?' STACK '+e.error.stack:''))},true);
window.addEventListener('unhandledrejection',function(e){s('REJ '+(e.reason&&e.reason.message||e.reason))});
var ce=console.error;console.error=function(){s('CE '+Array.prototype.join.call(arguments,' '));return ce.apply(console,arguments)};
s('diag start '+location.href);
document.addEventListener('DOMContentLoaded',function(){s('DOMContentLoaded')});
window.addEventListener('load',function(){s('load')});
setTimeout(function(){s('alive 3s')},3000);setTimeout(function(){s('alive 10s')},10000);setTimeout(function(){s('alive 25s')},25000);})();`

const (
	listenAddr = "127.0.0.1:8099"
	ytBase     = "https://www.youtube.com"
	scriptPath = "/tizentube/userScript.js"
	corsPrefix = "/cors-bypass/"
)

var transport = &http.Transport{
	Proxy:                 nil,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          32,
	MaxIdleConnsPerHost:   8,
	IdleConnTimeout:       60 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
}

var client = &http.Client{
	Transport:     transport,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

var hopByHop = map[string]bool{
	"Connection": true, "Proxy-Connection": true, "Keep-Alive": true, "Te": true,
	"Trailer": true, "Transfer-Encoding": true, "Upgrade": true,
}

// dropped from upstream responses: they would block the localhost origin
var dropResp = map[string]bool{
	"X-Frame-Options": true, "Strict-Transport-Security": true, "Alt-Svc": true,
	"Content-Length": true, "Content-Encoding": true,
}

func setCORS(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	if o := r.Header.Get("Origin"); o != "" {
		h.Set("Access-Control-Allow-Origin", o)
		h.Set("Access-Control-Allow-Credentials", "true")
		h.Add("Vary", "Origin")
	} else {
		h.Set("Access-Control-Allow-Origin", "*")
	}
	h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
	if rh := r.Header.Get("Access-Control-Request-Headers"); rh != "" {
		h.Set("Access-Control-Allow-Headers", rh)
	} else {
		h.Set("Access-Control-Allow-Headers", "*")
	}
	h.Set("Access-Control-Expose-Headers", "*")
	h.Set("Access-Control-Max-Age", "600")
}

func blockedHost(host string) bool {
	h := strings.ToLower(host)
	if h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
	}
	return false
}

func handler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	setCORS(w, r)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	uri := r.RequestURI // raw, keeps "https://" inside cors-bypass paths intact
	if i := strings.Index(uri, "?"); i >= 0 && uri[:i] == scriptPath {
		uri = uri[:i]
	}
	if uri == scriptPath {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(userScript)
		return
	}
	if strings.HasPrefix(uri, "/_log") {
		if u, err := url.Parse(uri); err == nil {
			log.Printf("PAGE %s", u.Query().Get("m"))
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if uri == "/_health" {
		io.WriteString(w, "ok")
		return
	}

	var target string
	isYT := true
	if strings.HasPrefix(uri, corsPrefix) {
		target = uri[len(corsPrefix):]
		isYT = false
		u, err := url.Parse(target)
		if err != nil || u.Scheme != "https" || u.Host == "" || blockedHost(u.Hostname()) {
			http.Error(w, "bad target", http.StatusBadRequest)
			return
		}
	} else {
		target = ytBase + uri
	}

	out, err := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	for k, vv := range r.Header {
		if hopByHop[k] || k == "Accept-Encoding" || k == "Host" {
			continue
		}
		for _, v := range vv {
			out.Header.Add(k, v)
		}
	}
	// make Origin/Referer look like the real site
	tu := out.URL
	if o := r.Header.Get("Origin"); o != "" {
		out.Header.Set("Origin", tu.Scheme+"://"+tu.Host)
		if isYT {
			out.Header.Set("Origin", ytBase)
		}
	}
	if ref := r.Header.Get("Referer"); ref != "" {
		if i := strings.Index(ref, "//"); i >= 0 {
			if j := strings.Index(ref[i+2:], "/"); j >= 0 && isYT {
				out.Header.Set("Referer", ytBase+ref[i+2+j:])
			}
		}
	}
	if r.ContentLength >= 0 {
		out.ContentLength = r.ContentLength
	}

	resp, err := client.Do(out)
	if err != nil {
		log.Printf("ERR %s %s: %v", r.Method, trunc(target), err)
		http.Error(w, "upstream error: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		if hopByHop[k] || dropResp[k] {
			continue
		}
		if strings.HasPrefix(k, "Access-Control-") {
			continue
		}
		switch k {
		case "Set-Cookie":
			for _, c := range vv {
				w.Header().Add("Set-Cookie", fixCookie(c))
			}
			continue
		case "Location":
			for _, v := range vv {
				w.Header().Add("Location", fixLocation(v))
			}
			continue
		}
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if isYT && strings.HasPrefix(ct, "text/html") && resp.StatusCode == 200 {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadGateway)
			return
		}
		body = injectScript(body, strings.Join(resp.Header.Values("Content-Security-Policy"), "; "))
		w.Header().Set("Content-Length", itoa(len(body)))
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
		log.Printf("%d %s %s (html, injected) %v", resp.StatusCode, r.Method, trunc(target), time.Since(start).Round(time.Millisecond))
		return
	}

	if isYT && strings.HasPrefix(ct, "text/css") && resp.StatusCode == 200 {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadGateway)
			return
		}
		// fonts need CORS, which gstatic does not send: serve them via our own origin
		for _, q := range []string{"", `"`, "'"} {
			body = bytes.ReplaceAll(body, []byte("url("+q+"//www.gstatic.com/ytlr/fonts/"), []byte("url("+q+"/cors-bypass/https://www.gstatic.com/ytlr/fonts/"))
		}
		// protocol-relative url(//host/...) would resolve to http:// on our http origin
		body = bytes.ReplaceAll(body, []byte("url(//"), []byte("url(https://"))
		body = bytes.ReplaceAll(body, []byte(`url("//`), []byte(`url("https://`))
		body = bytes.ReplaceAll(body, []byte("url('//"), []byte("url('https://"))
		w.Header().Set("Content-Length", itoa(len(body)))
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
		log.Printf("%d %s %s (css, https-fixed) %v", resp.StatusCode, r.Method, trunc(target), time.Since(start).Round(time.Millisecond))
		return
	}

	if resp.ContentLength >= 0 && !resp.Uncompressed {
		w.Header().Set("Content-Length", itoa(int(resp.ContentLength)))
	}
	w.WriteHeader(resp.StatusCode)
	n, _ := io.Copy(flushWriter{w}, resp.Body)
	log.Printf("%d %s %s %dB %v", resp.StatusCode, r.Method, trunc(target), n, time.Since(start).Round(time.Millisecond))
}

type flushWriter struct{ w http.ResponseWriter }

func (f flushWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if fl, ok := f.w.(http.Flusher); ok {
		fl.Flush()
	}
	return n, err
}

func injectScript(b []byte, csp string) []byte {
	nonceAttr := ""
	if m := cspNonceRe.FindStringSubmatch(csp); m != nil {
		nonceAttr = ` nonce="` + m[1] + `"`
	} else if m := nonceRe.FindSubmatch(b); m != nil {
		nonceAttr = ` nonce="` + string(m[1]) + `"`
	}
	inject := "<script" + nonceAttr + ">" + hideWM + "</script>"
	inject += "<script" + nonceAttr + ">" + diagJS + "</script>"
	inject += "<script" + nonceAttr + ">" + reportJS + "</script>"
	if _, err := os.Stat("/APPS/ytproxy.noscript"); err != nil {
		inject += "<script" + nonceAttr + ` src="` + scriptPath + `"></script>`
	}
	low := bytes.ToLower(b)
	if i := bytes.Index(low, []byte("<head")); i >= 0 {
		if j := bytes.IndexByte(low[i:], '>'); j >= 0 {
			p := i + j + 1
			return append(append(append([]byte{}, b[:p]...), inject...), b[p:]...)
		}
	}
	return append([]byte(inject), b...)
}

func fixCookie(c string) string {
	parts := strings.Split(c, ";")
	out := parts[:1]
	for _, p := range parts[1:] {
		t := strings.ToLower(strings.TrimSpace(p))
		if strings.HasPrefix(t, "domain=") || t == "secure" || strings.HasPrefix(t, "samesite=") || strings.HasPrefix(t, "partitioned") {
			continue
		}
		out = append(out, p)
	}
	return strings.Join(out, ";")
}

func fixLocation(l string) string {
	for _, pfx := range []string{"https://www.youtube.com", "http://www.youtube.com", "https://youtube.com"} {
		if strings.HasPrefix(l, pfx) {
			rest := l[len(pfx):]
			if rest == "" {
				rest = "/"
			}
			return rest
		}
	}
	return l
}

func trunc(s string) string {
	if len(s) > 110 {
		return s[:110] + "…"
	}
	return s
}

func itoa(n int) string { return strconv.Itoa(n) }

func init() {
	// The userscript runs from <head>, where document.body is still null.
	// Its very first statement observes document.body and throws, which aborts
	// the whole script (including the JSON.parse hooks that strip ads).
	old := []byte(".observe(document.body,{childList:!0,subtree:!0})")
	repl := []byte(".observe(document.documentElement,{childList:!0,subtree:!0})")
	n := bytes.Count(userScript, old)
	userScript = bytes.Replace(userScript, old, repl, 1)
	log.Printf("userscript patched: %d body-observer replaced", n)
}

func main() {
	addr := listenAddr
	if v := os.Getenv("YTPROXY_ADDR"); v != "" {
		addr = v
	}
	log.SetFlags(log.Ltime)
	srv := &http.Server{
		Addr:              addr,
		Handler:           http.HandlerFunc(handler),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("ytproxy listening on %s (script %d bytes)", addr, len(userScript))
	log.Fatal(srv.ListenAndServe())
}
