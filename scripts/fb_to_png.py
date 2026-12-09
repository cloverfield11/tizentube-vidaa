import sys,zlib,struct
n=sys.argv[1]; W,H,S=1280,720,5120
f0=open(n+'.fb0','rb').read(); f1=open(n+'.fb1','rb').read()
def best(d):
    b=None
    for k in range(3):
        seg=d[k*S*H:(k+1)*S*H]
        if len(seg)<S*H: continue
        nz=sum(1 for i in range(0,len(seg),499) if seg[i+3]!=0)
        if b is None or nz>b[0]: b=(nz,k,seg)
    return b
b0=best(f0)[2]; nz,k1,b1=best(f1); print("fb1 page",k1,"opaque samples",nz)
raw=bytearray()
for y in range(H):
    r0=b0[y*S:y*S+W*4]; r1=b1[y*S:y*S+W*4]
    out=bytearray(W*3)
    # bgra; overlay where alpha>0 (treat premultiplied-ish: just use fb1 colour when alpha>0)
    for ch in range(3):
        a=r0[2-ch::4]; b=r1[2-ch::4]; al=r1[3::4]
        out[ch::3]=bytes((bb if aa else aa0) for aa0,bb,aa in zip(a,b,al))
    raw+=b'\0'+out
def c(t,b): x=struct.pack('>I',len(b))+t+b; return x+struct.pack('>I',zlib.crc32(t+b)&0xffffffff)
open(n+'.png','wb').write(b'\x89PNG\r\n\x1a\n'+c(b'IHDR',struct.pack('>IIBBBBB',W,H,8,2,0,0,0))+c(b'IDAT',zlib.compress(bytes(raw),6))+c(b'IEND',b''))
print("saved",n)
