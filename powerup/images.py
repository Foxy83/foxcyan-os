"""Images de PowerUp Studio, tirées du vrai logo PowerUp (PowerUp logo MAIN.png)."""
import numpy as np, subprocess, re, os
from PIL import Image
from scipy import ndimage as nd
D='/tmp/gd/pu/images'; os.makedirs(D,exist_ok=True); H=724
a=np.array(Image.open('/tmp/sx/powerup/assets/img/powerup-logo.png').getchannel('A')); m=a>128
l,n=nd.label(m); B=nd.find_objects(l); T=nd.sum(m,l,range(1,n+1)); mot=np.zeros_like(m); by=mot.copy(); fox=mot.copy()
for k,(b,t) in enumerate(zip(B,T),1):
    if t<200: continue
    y,x=b; (fox if x.start>1700 and (y.start<430 or x.start>1789) else by if y.start>470 else mot)[l==k]=True
def trace(x):
    Image.fromarray(np.where(x,0,255).astype('uint8')).convert('1').save('/tmp/gd/pu/t.pbm'); s=subprocess.run(['potrace','-s','-t','20','-a','1','-O','0.4','-o','-','/tmp/gd/pu/t.pbm'],capture_output=True,text=True).stdout
    return ' '.join(re.findall(r' d="([^"]+)"',s)).replace('\n',' ')
P={k:trace(v) for k,v in(('mot',mot),('by',by),('fox',fox))}
def bo(x): y=np.where(x.any(1))[0]; z=np.where(x.any(0))[0]; return z[0],y[0],z[-1]+1,y[-1]+1
print({k:bo(v) for k,v in(('mot',mot),('by',by),('fox',fox))})
def g(ks,x,y,k,c='#00e5ff'): # k : échelle depuis les points du logo
    return f'<g transform="translate({x:.3f} {y:.3f}) scale({k:.6f})"><g transform="translate(0 {H}) scale(.1 -.1)" fill="{c}">'+''.join(f'<path d="{P[q]}"/>' for q in ks)+'</g></g>'
sv=lambda w,h,b: f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}">{b}</svg>'
W=lambda n,s: open(f'{D}/{n}.svg','w').write(s)
def cadre(ks,ens,w,h,c='#00e5ff',mx=0): # pose le dessin au centre d'une boîte
    x0,y0,x1,y1=bo(ens); k=min((w-2*mx)/(x1-x0),(h-2*mx)/(y1-y0)); return g(ks,(w-(x1-x0)*k)/2-x0*k,(h-(y1-y0)*k)/2-y0*k,k,c)
tuile=lambda s: f'<defs><linearGradient id="f" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#103039"/><stop offset="1" stop-color="#050d12"/></linearGradient></defs><rect x="{s*.03}" y="{s*.03}" width="{s*.94}" height="{s*.94}" rx="{s*.24}" fill="url(#f)" stroke="#00e5ff" stroke-opacity=".7" stroke-width="{s*.022}"/>'
tout=mot|by|fox; tout_=('mot','by','fox'); nu=mot|fox
W('Logo',sv(216,69,cadre(tout_,tout,216,69,mx=3))); W('logo-web',sv(1024,256,cadre(tout_,tout,1024,256)))
W('TitleBarLogo',sv(92,24,cadre(('mot','fox'),nu,92,24)))
for n,c in(('Godot','#00e5ff'),('GodotMonochrome','#e0e0e0')): W(n,sv(16,16,cadre(('fox',),fox,16,16,c)))
W('GodotFile',sv(64,64,'<path d="M13 9a4 4 0 0 1 4-4h21l13 13v37a4 4 0 0 1-4 4H17a4 4 0 0 1-4-4z" fill="#0c1f27" stroke="#00a9bf" stroke-width="2"/><path d="M38 5v9a4 4 0 0 0 4 4h9" fill="none" stroke="#00a9bf" stroke-width="2"/><g transform="translate(20 25)">'+cadre(('fox',),fox,24,26)+'</g>'))
for n,s in(('DefaultProjectIcon',128),('icone',1024)): W(n,sv(s,s,tuile(s)+cadre(('fox',),fox,s,s,mx=s*.17)))
W('splash',sv(800,600,cadre(tout_,tout,800,600,mx=90)))
