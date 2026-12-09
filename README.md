# TizenTube VIDAA

🇬🇧 English (this page) · 🇷🇺 [Русская версия](README.ru.md)

Our fork of the TizenTube approach for the **Toshiba 43V35RP (VIDAA, Cobalt 25 / Evergreen)**:
ad-free YouTube through a tiny local proxy running on the TV itself.

The ad-blocking script is the open-source [TizenTube](https://github.com/reisxd/TizenTube)
(npm `@foxreis/tizentube`). Everything else (the proxy, VIDAA integration, patches) is ours.

## How it works

```
Cobalt (YouTube) ──http──▶ 127.0.0.1:8099  ytproxy ──https──▶ youtube.com / googlevideo / gstatic
                              │
                              ├─ HTML  /tv  → inject userScript.js (TizenTube) + small helper scripts
                              ├─ CSS        → rewrite icon fonts and url(//…) to our origin / https
                              └─ /cors-bypass/<https-url> → CORS-enabled passthrough (needed by the userscript)
```

- No HTTPS interception (no MITM): no custom certificates, no `--proxy`. Root CAs are embedded in the binary.
- Cobalt opens `http://localhost:8099/tv` (set in `/opt/youtube/status.ini`).
- The proxy is started by `start_youtube.sh` (and optionally at boot via `PFMCheck`).

## Layout

| Path | What |
|---|---|
| `proxy/` | Go source of the proxy (`main.go`) + embedded `userScript.js` |
| `tv/start_youtube.sh` | YouTube launch script on the TV (starts the proxy) |
| `tv/status.ini` | YouTube start URL → `http://localhost:8099/tv` |
| `tv/pfm-autostart.snippet` | boot-time autostart line (optional) |
| `scripts/` | build, deploy, restart, userscript update, system-UI screenshots |
| `docs/NOTES.md` | findings: pitfalls, root causes, debugging notes (in Russian) |

## Quick start

Requires Go and SSH access to the TV (default `root@192.168.1.20:2222`; override with `TV_HOST`, `TV_SSH_PORT`).

```bash
./scripts/install-tv.sh          # once: put start_youtube.sh and status.ini on the TV (with backup)
./scripts/deploy.sh              # build, upload the proxy, restart YouTube
./scripts/update-userscript.sh   # refresh the TizenTube script, then deploy again
```

## Things to remember

- The TV keeps a **stale YouTube process in the background** and resumes it instead of starting fresh.
  After any change it must be killed (`scripts/restart-youtube.sh` does this).
- `start_youtube.sh` and `status.ini` on the TV are **bind-mounted**: write *into* the file
  (`cat > file`), never `sed -i`/`mv`, or the TV keeps seeing the old inode.
- The launch script runs as user `321`; the proxy logs to `/tmp`, not `/var/log`.
- After startup the log should contain `userscript patched: 1`; otherwise the body-observer patch
  is outdated (see `docs/NOTES.md`).
