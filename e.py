import sys; sys.stdout.reconfigure(encoding="utf-8")
import subprocess,time,os,json,urllib.request,base64,ctypes
P=[]
def photo(n):
    subprocess.run(['powershell','-NoProfile','-Command',f"Add-Type -A System.Windows.Forms,System.Drawing;$b=[Windows.Forms.Screen]::PrimaryScreen.Bounds;$i=New-Object Drawing.Bitmap $b.Width,$b.Height;[Drawing.Graphics]::FromImage($i).CopyFromScreen(0,0,0,0,$i.Size);$i.Save('{n}.jpg',[Drawing.Imaging.ImageFormat]::Jpeg)"]); P.append(n)
p=subprocess.Popen(['Arcade.exe']); time.sleep(25); print('vivant',p.poll()); 
d=os.path.join(os.environ['LOCALAPPDATA'],'Foxcyan','Arcade'); h,j=open(d+'\\ouvert').read().split()
def a(n,x={}):
    q=urllib.request.Request(f'http://{h}/api/{n}',json.dumps(x).encode(),{'X-Boutique':j})
    try: return json.loads(urllib.request.urlopen(q,timeout=90).read())
    except urllib.error.HTTPError as e: return 'REFUS '+e.read().decode()
import threading,shutil
u=ctypes.windll.user32
def touches(t): subprocess.run(['powershell','-NoProfile','-Command',"Add-Type -A System.Windows.Forms;[Windows.Forms.SendKeys]::SendWait('%s')"%t])
print('version',a('etat')['version'],a('etat')['presentes'],a('etat')['reglages']); a('catalogue'); a('applis')
os.makedirs('C:\\MesJeux\\Mon Jeu'); shutil.copy('C:\\Windows\\System32\\notepad.exe','C:\\MesJeux\\Mon Jeu\\jeu.exe')
R=[]; t=threading.Thread(target=lambda:R.append(a('relie',{'id':'','op':'jeu'}))); t.start(); time.sleep(5); photo('w1')
touches('C:\\MesJeux\\Mon Jeu'); time.sleep(2); photo('w2'); touches('{ENTER}'); time.sleep(3); touches('{ENTER}'); t.join(25); print('relie',R); photo('w3')
if R:
    i=[k for k in a('etat')['installes'] if k.startswith('p-')]; print(json.dumps(a('etat')['installes'],ensure_ascii=False))
    if i: print('lance',a('lance',{'id':i[0]})); time.sleep(5); print('partie',a('etat')['parties']); print('arrete',a('arrete',{'id':i[0]})); time.sleep(2); print('retire',a('retire',{'id':i[0]}),os.listdir('C:\\MesJeux\\Mon Jeu'))
# souris : onglet Applis, puis bouton retour
def clic(x,y,b=None):
    u.SetCursorPos(x,y); time.sleep(.3)
    if b: u.mouse_event(0x80,0,0,b,0); u.mouse_event(0x100,0,0,b,0)
    else: u.mouse_event(2,0,0,0,0); u.mouse_event(4,0,0,0,0)
    time.sleep(2.5)
clic(250,87); photo('w4'); clic(500,420,1); photo('w5'); clic(500,420,2); photo('w6')
for n in P: print('=PHOTO=',n+'.jpg'); print(base64.b64encode(open(n+'.jpg','rb').read()).decode())
print('=FIN=')
