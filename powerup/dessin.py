"""Logos PowerEngine et MyApps : le renard des logos Foxcyan, un nouvel objet au milieu, le nom dessous."""
import numpy as np, subprocess, re, cairosvg, io
from PIL import Image,ImageDraw,ImageFont,ImageFilter
from scipy import ndimage as nd
i=Image.open('/mnt/user-data/uploads/Foxcyan/MyCode logo MAIN.png').convert('RGBA'); a=np.array(i); H,W=a.shape[:2]
l,n=nd.label((a[...,3]>128)&(a[...,1]>150)); fox=np.isin(l,[1,2,3,6])
C='#00ffff'
def objet(s): return np.array(Image.open(io.BytesIO(cairosvg.svg2png(f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">{s}</svg>'.encode()))))[...,3]>128
cx,cy,r=628,705,196; h=r*.866; P=lambda k:(cx+[0,h,h,0,-h,-h][k],cy+[-r,-r/2,r/2,r,r/2,-r/2][k]); pt=lambda *k:' '.join('%.1f,%.1f'%q for q in k); c=(cx,cy)
def rentre(f,k=.80):
    gx=sum(p[0] for p in f)/len(f); gy=sum(p[1] for p in f)/len(f); return [(gx+(x-gx)*k,gy+(y-gy)*k) for x,y in f]
F=[[P(0),P(1),c,P(5)],[P(5),c,P(3),P(4)],[P(1),P(2),P(3),c]]
cube=''.join(f'<polygon points="{pt(*rentre(f))}" fill="#fff" stroke="#fff" stroke-width="16" stroke-linejoin="round"/>' for f in F)
# face de droite évidée : on voit la structure du cube
def trou(m,s): return m&~objet(s)
E=trou(objet(cube),f'<polygon points="{pt(*rentre(F[2],.46))}" fill="#fff" stroke="#fff" stroke-width="12" stroke-linejoin="round"/>')
q=lambda x,y,t='':f'<rect x="{x}" y="{y}" width="146" height="146" rx="34" fill="#fff"/>'
A=objet(q(470,545)+q(640,545)+q(470,715)+'<path d="M713 715v88M669 768l44 44 44-44M654 850h118" fill="none" stroke="#fff" stroke-width="30" stroke-linecap="round" stroke-linejoin="round"/>')
# manette : deux poignées, une croix, deux boutons
M=trou(objet('<path d="M548 600h160c70 0 104 40 120 118 14 66 14 128-34 140-46 12-72-34-104-66H566c-32 32-58 78-104 66-48-12-48-74-34-140 16-78 50-118 120-118z" fill="#fff" stroke="#fff" stroke-width="14" stroke-linejoin="round"/>'),'<path d="M545 652v76M507 690h76" stroke="#fff" stroke-width="27" stroke-linecap="round"/><circle cx="690" cy="708" r="19" fill="#fff"/><circle cx="732" cy="670" r="19" fill="#fff"/>')
# cartons empilés, et mallette
K=trou(objet('<rect x="452" y="704" width="170" height="150" rx="20" fill="#fff"/><rect x="640" y="704" width="170" height="150" rx="20" fill="#fff"/><rect x="546" y="536" width="170" height="150" rx="20" fill="#fff"/>'),''.join(f'<rect x="{x}" y="{y}" width="40" height="58" rx="5" fill="#fff"/>' for x,y in((517,694),(705,694),(611,526))))
B=trou(objet('<path d="M560 604v-26a34 34 0 0 1 34-34h72a34 34 0 0 1 34 34v26" fill="none" stroke="#fff" stroke-width="32"/><rect x="452" y="600" width="356" height="244" rx="40" fill="#fff"/>'),'<path d="M440 716q190 62 380 0" fill="none" stroke="#fff" stroke-width="17"/><rect x="606" y="704" width="48" height="66" rx="13" fill="#fff"/>')
def nom(t,w):
    f=ImageFont.truetype('/tmp/lo/outfit800.ttf',600); S=Image.new('L',(5000,920),0); d=ImageDraw.Draw(S); x=80
    for ch in t: d.text((x,20),ch,font=f,fill=255); x+=f.getlength(ch)-(2 if 'Stock' in t or 'Work' in t else 14)
    b=S.getbbox(); S=S.crop((b[0]-30,b[1]-30,b[2]+30,b[3]+30)); k=w/(b[2]-b[0]); S=S.resize((int(S.width*k),int(S.height*k)),Image.LANCZOS)
    return np.array(S.filter(ImageFilter.GaussianBlur(4)))>128 # coins arrondis, comme les autres
def trace(m):
    Image.fromarray(np.where(m,0,255).astype('uint8')).convert('1').save('/tmp/lo/t.pbm'); s=subprocess.run(['potrace','-s','-t','20','-O','0.4','-o','-','/tmp/lo/t.pbm'],capture_output=True,text=True).stdout
    return ' '.join(re.findall(r' d="([^"]+)"',s)).replace('\n',' ')
def svg(m,w,h,mx=0,c='#00e5ff',fond=''):
    y=np.where(m.any(1))[0]; x=np.where(m.any(0))[0]; x0,x1,y0,y1=x[0],x[-1]+1,y[0],y[-1]+1; k=min((w-2*mx)/(x1-x0),(h-2*mx)/(y1-y0)); tx=(w-(x1-x0)*k)/2-x0*k; ty=(h-(y1-y0)*k)/2-y0*k
    return f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}">{fond}<g transform="translate({tx:.3f} {ty:.3f}) scale({k:.6f})"><path transform="translate(0 {m.shape[0]}) scale(.1 -.1)" fill="{c}" d="{trace(m)}"/></g></svg>'
def tuile(s): return f'<defs><linearGradient id="f" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#103039"/><stop offset="1" stop-color="#050d12"/></linearGradient></defs><rect x="{s*.03}" y="{s*.03}" width="{s*.94}" height="{s*.94}" rx="{s*.24}" fill="url(#f)" stroke="#00e5ff" stroke-opacity=".7" stroke-width="{s*.022}"/>'
G={}
for t,o,id in(('PowerEngine',E,'engine'),('MyApps',A,'apps'),('Arcade',M,'arcade'),('Stash',K,'stock'),('MyWork',B,'work')):
    s=fox|o; N=nom(t,1330 if id=='engine' else 1080); L=max(W,N.shape[1])+40; full=np.zeros((1090+N.shape[0]+20,L),bool); ox=(L-W)//2+20; full[:1070,ox-0:ox+W][:,:]=s[:1070,:full[:,ox:ox+W].shape[1]]; nx=(L-N.shape[1])//2
    hh=min(N.shape[0],full.shape[0]-1062); full[1062:1062+hh,nx:nx+N.shape[1]]|=N[:hh]; mot=np.pad(N,8)
    G[id]=dict(plein=full,signe=s,mot=mot,objet=o)
    open(f'/tmp/lo/{id}.svg','w').write(svg(full,1200,1200,20,'#00ffff')); open(f'/tmp/lo/{id}-signe.svg','w').write(svg(s,18,18,1)); open(f'/tmp/lo/{id}-tuile.svg','w').write(svg(s,1024,1024,150,'#00e5ff',tuile(1024)))
if __name__=='__main__':
    im=Image.new('RGB',(1900,640),(4,20,26)); x=0
    for f,z in(('engine',600),('apps',600),('engine-tuile',300),('apps-tuile',300),('engine-tuile',48),('apps-tuile',48)):
        p=Image.open(io.BytesIO(cairosvg.svg2png(url=f'/tmp/lo/{f}.svg',output_width=z))); im.paste(p,(x+10,20) if z>300 else (1250,20 if f[0]=='e' else 330) if z==300 else (1600,20 if f[0]=='e' else 330),p); x+=z if z==600 else 0
    im.save('/tmp/gd/lo.png')
