import base64,subprocess,os
from fontTools.ttLib import TTFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.varLib.instancer import instantiateVariableFont
from PIL import Image
D='/tmp/gd/pu/images'; os.makedirs(D,exist_ok=True)
import glob; F=sorted(subprocess.run(['fc-list','Roboto:style=Bold','file'],capture_output=True,text=True).stdout.split('\n'))
f=[x.strip(' :') for x in F if x.strip()][0]; print(f); T=TTFont(f)
if 'fvar' in T: T=instantiateVariableFont(T,{a.axisTag:(800 if a.axisTag=='wght' else a.defaultValue) for a in T['fvar'].axes})
G=T.getGlyphSet(); C=T.getBestCmap(); U=T['head'].unitsPerEm
def texte(t,x,y,h,col):
    k=h/U; o='';
    for c in t:
        n=C[ord(c)]; p=SVGPathPen(G); G[n].draw(p); o+=f'<path fill="{col}" transform="matrix({k:.5f} 0 0 {-k:.5f} {x:.3f} {y})" d="{p.getCommands()}"/>'; x+=G[n].width*k*.97
    return o,x
# manette PowerUp : contour, croix, deux boutons et une flèche vers le haut
def manette(s,x,y,c='#00e5ff',w=3.4): # dessinée sur 64
    return f'<g transform="translate({x} {y}) scale({s/64})" fill="none" stroke="{c}" stroke-width="{w}" stroke-linecap="round" stroke-linejoin="round"><path d="M14 22h36a8 8 0 0 1 8 9l-2 13a6 6 0 0 1-11 2l-4-6H23l-4 6a6 6 0 0 1-11-2L6 31a8 8 0 0 1 8-9z"/><path d="M20 27v8M16 31h8"/><path d="M44 36V26.500M39.500 30.500 44 26l4.500 4.500"/></g>'
def tuile(s,r=.25): return f'<defs><linearGradient id="f" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#103039"/><stop offset="1" stop-color="#050d12"/></linearGradient></defs><rect x="{s*.03}" y="{s*.03}" width="{s*.94}" height="{s*.94}" rx="{s*r}" fill="url(#f)" stroke="#00a9bf" stroke-width="{s*.025}"/>'
sv=lambda w,h,b: f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}">{b}</svg>'
W=lambda n,s: open(f'{D}/{n}.svg','w').write(s)
def marque(h,x0,gris='#ffffff'):
    a,x=texte('Power',x0,h*.70,h*.52,gris); b,x=texte('Up',x,h*.70,h*.52,'#00e5ff'); return a+b,x
t,x=marque(69,70); W('Logo',sv(round(x+4),69,manette(64,2,2)+t)); t,x=marque(24,26,'#e0f7fb'); W('TitleBarLogo',sv(round(x+2),24,manette(24,0,0,w=4.4)+t))
t,x=marque(256,262); W('logo-web',sv(round(x+10),256,manette(240,6,4)+t)); 
W('Godot',sv(16,16,manette(16,0,0,w=5.200))); W('GodotMonochrome',sv(16,16,manette(16,0,0,'#e0e0e0',5.2))); W('GodotFile',sv(64,64,'<path d="M13 9a4 4 0 0 1 4-4h21l13 13v37a4 4 0 0 1-4 4H17a4 4 0 0 1-4-4z" fill="#0c1f27" stroke="#00a9bf" stroke-width="2"/><path d="M38 5l13 13H41a3 3 0 0 1-3-3z" fill="#00a9bf"/>'+manette(32,16,23,w=4.6)))
W('DefaultProjectIcon',sv(128,128,tuile(128)+manette(92,18,20))); W('icone',sv(1024,1024,tuile(1024)+manette(740,142,160)))
t,x=marque(150,0); s=sv(800,600,f'<g transform="translate({400-x/2:.1f} 372)">{t}</g>'+manette(300,250,90)); W('splash',s)
