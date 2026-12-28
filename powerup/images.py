"""Images de PowerEngine, tirées du logo (dessin.py). Usage : images.py <dossier de dessin.py>"""
import sys,io,cairosvg,numpy as np
from PIL import Image
from pathlib import Path
import dessin as d
D=Path(__file__).parent/'images'; g=d.G['engine']; W=lambda n,s:(D/f'{n}.svg').write_text(s)
def png(n,o,w): cairosvg.svg2png(url=str(D/f'{n}.svg'),write_to=str(D/f'{o}.png'),output_width=w)
# en largeur : le renard à gauche, le nom à droite
def large(w,h,mx=0):
    s=g['signe']; y=np.where(s.any(1))[0]; x=np.where(s.any(0))[0]; s=s[y[0]:y[-1]+1,x[0]:x[-1]+1]; m=g['mot']; y=np.where(m.any(1))[0]; x=np.where(m.any(0))[0]; m=m[y[0]:y[-1]+1,x[0]:x[-1]+1]
    m=np.array(Image.fromarray(m).resize((int(m.shape[1]*1.5),int(m.shape[0]*1.5)))); t=np.zeros((max(s.shape[0],m.shape[0]),s.shape[1]+90+m.shape[1]),bool)
    t[:s.shape[0],:s.shape[1]]=s; a=(t.shape[0]-m.shape[0])//2+90; t[a:a+m.shape[0],-m.shape[1]:]=m[:t.shape[0]-a]; return d.svg(t,w,h,mx)
W('Logo',large(216,69,2)); W('logo-web',large(1024,256)); W('TitleBarLogo',large(92,24))
for n,c in(('Godot','#00e5ff'),('GodotMonochrome','#e0e0e0')): W(n,d.svg(g['objet'],16,16,.5,c)) # à 16 points, seul le cube reste lisible
f=d.svg(g['objet'],26,26,0).split('>',1)[1].rsplit('</svg>',1)[0]
W('GodotFile','<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><path d="M13 9a4 4 0 0 1 4-4h21l13 13v37a4 4 0 0 1-4 4H17a4 4 0 0 1-4-4z" fill="#0c1f27" stroke="#00a9bf" stroke-width="2"/><path d="M38 5v9a4 4 0 0 0 4 4h9" fill="none" stroke="#00a9bf" stroke-width="2"/><g transform="translate(19 25)">'+f+'</g></svg>')
W('DefaultProjectIcon',d.svg(g['signe'],128,128,15,'#00e5ff',d.tuile(128))); W('icone',d.svg(g['signe'],1024,1024,130,'#00e5ff',d.tuile(1024))); W('petite',d.svg(g['objet'],1024,1024,210,'#00e5ff',d.tuile(1024)))
W('splash',d.svg(g['plein'],800,600,90))
png('splash','splash',800); png('icone','app_icon',128); l=[]
for n in(16,24,32,48,64,128,256):
    b=io.BytesIO(cairosvg.svg2png(url=str(D/('petite.svg' if n<40 else 'icone.svg')),output_width=n)); l.append(Image.open(b).convert('RGBA'))
l[-1].save(D/'powerengine.ico',sizes=[i.size for i in l],append_images=l[:-1])
