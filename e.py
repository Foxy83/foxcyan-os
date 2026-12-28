import sys; sys.stdout.reconfigure(encoding="utf-8")
import subprocess,time,os,json,urllib.request,base64,hashlib,shutil,threading,http.server
def photo(n):
    subprocess.run(['powershell','-NoProfile','-Command',f"Add-Type -A System.Windows.Forms,System.Drawing;$b=[Windows.Forms.Screen]::PrimaryScreen.Bounds;$i=New-Object Drawing.Bitmap $b.Width,$b.Height;[Drawing.Graphics]::FromImage($i).CopyFromScreen(0,0,0,0,$i.Size);$i.Save('{n}.jpg',[Drawing.Imaging.ImageFormat]::Jpeg)"]); P.append(n)
P=[]; B='http://127.0.0.1:9000'; os.makedirs('w',exist_ok=True); H=lambda f:hashlib.sha256(open(f,'rb').read()).hexdigest()
shutil.copy('Neuf.exe','w/Arcade.exe'); shutil.copy('MyBuild.exe','w/MyBuild.exe')
L='%LOCALAPPDATA%\\Programs\\'
F=lambda f,pr='':dict(url=f'{B}/{f}',sha=H('w/'+f),taille=os.path.getsize('w/'+f),format='programme',exe=f,present=pr)
json.dump({'applis':[dict(id='arcade',nom='Arcade',version='1.3.0',genre='natif',windows=F('Arcade.exe')),dict(id='mybuild',nom='MyBuild',version='2.1.0',genre='natif',cat='creer',windows=F('MyBuild.exe',L+'MyBuild\\MyBuild.exe')),dict(id='mysurf',nom='MySurf',version='1.5.4',genre='natif',cat='outils',windows=dict(url=B+'/x.exe',sha='a'*64,taille=1,format='installeur',exe='mysurf.exe',present=L+'MySurf\\mysurf.exe'))]},open('w/catalogue.php','w'))
class S(http.server.SimpleHTTPRequestHandler):
    def __init__(s,*a): super().__init__(*a,directory='w')
    def log_message(s,*a): pass
threading.Thread(target=http.server.ThreadingHTTPServer(('127.0.0.1',9000),S).serve_forever,daemon=True).start()
la=os.environ['LOCALAPPDATA']; os.makedirs(la+'\\Programs\\MyBuild'); shutil.copy('C:\\Windows\\System32\\notepad.exe',la+'\\Programs\\MyBuild\\MyBuild.exe')
os.makedirs(la+'\\Programs\\MySurf\\mysurf\\content'); shutil.copy('C:\\Windows\\System32\\notepad.exe',la+'\\Programs\\MySurf\\mysurf.exe'); open(la+'\\Programs\\MySurf\\mysurf\\content\\maj.sys.mjs','w').write('x = { version: "1.5.2", y: 1 }')
os.makedirs('C:\\Tele'); shutil.copy('Vieux.exe','C:\\Tele\\Arcade.exe')
e=dict(os.environ,BOUTIQUE_APPS=B,BOUTIQUE_POWERUP=B); p=subprocess.Popen(['C:\\Tele\\Arcade.exe'],env=e); time.sleep(3); photo('m1'); time.sleep(27); print('ancien processus',p.poll()); print(os.listdir('C:\\Tele'), H('C:\\Tele\\Arcade.exe')==H('Neuf.exe'))
d=os.path.join(la,'Foxcyan','Arcade'); h,j=open(d+'\\ouvert').read().split()
def a(n,x={}):
    q=urllib.request.Request(f'http://{h}/api/{n}',json.dumps(x).encode(),{'X-Boutique':j})
    try: return json.loads(urllib.request.urlopen(q,timeout=90).read())
    except urllib.error.HTTPError as e: return 'REFUS '+e.read().decode()
s=a('etat'); print('version',s['version'],s['soi']); print('presentes',s['presentes'],'perimees',s['perimees'],[ (t['id'],t['etat'],t['erreur']) for t in s['file']])
print('mybuild neuf',H(la+'\\Programs\\MyBuild\\MyBuild.exe')==H('MyBuild.exe'),os.listdir(la+'\\Programs\\MyBuild')); photo('m2')
print(subprocess.run(['tasklist','/FI','IMAGENAME eq Arcade.exe'],capture_output=True,text=True).stdout)
# le dossier « MyBuild » à côté d'un « MyBuild.exe »
D=os.path.expanduser('~\\Downloads'); os.makedirs(D+'\\MyBuild',exist_ok=True); shutil.copy('C:\\Windows\\System32\\notepad.exe',D+'\\MyBuild.exe')
subprocess.run(['explorer.exe',D+'\\MyBuild']); time.sleep(4); print('notepad lancé',b'MyBuild.exe' in subprocess.run(['tasklist'],capture_output=True).stdout); photo('m3')
for n in P: print('=PHOTO=',n+'.jpg'); print(base64.b64encode(open(n+'.jpg','rb').read()).decode())
print('=FIN=')
