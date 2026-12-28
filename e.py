import subprocess,time,os,json,urllib.request,base64,ctypes
P=[]
def photo(n):
    subprocess.run(['powershell','-NoProfile','-Command',f"Add-Type -A System.Windows.Forms,System.Drawing;$b=[Windows.Forms.Screen]::PrimaryScreen.Bounds;$i=New-Object Drawing.Bitmap $b.Width,$b.Height;[Drawing.Graphics]::FromImage($i).CopyFromScreen(0,0,0,0,$i.Size);$i.Save('{n}.jpg',[Drawing.Imaging.ImageFormat]::Jpeg)"]); P.append(n)
p=subprocess.Popen(['Arcade.exe']); time.sleep(25); print('vivant',p.poll()); photo('w1')
d=os.path.join(os.environ['LOCALAPPDATA'],'Foxcyan','Arcade'); h,j=open(d+'\\ouvert').read().split()
def a(n,x={}):
    q=urllib.request.Request(f'http://{h}/api/{n}',json.dumps(x).encode(),{'X-Boutique':j})
    try: return json.loads(urllib.request.urlopen(q,timeout=90).read())
    except urllib.error.HTTPError as e: return 'REFUS '+e.read().decode()
print('version',a('etat')['version'],a('lieux')); print('jeux',len(a('catalogue')['jeux']),'applis',len(a('applis')['applis']))
for i in ('mylink','mybuild'):
    print(i,a('installe',{'id':i}))
    for _ in range(90):
        time.sleep(1); e=a('etat')
        if not e['file'] or e['file'][0]['etat']=='erreur': break
    print(e['file'],json.dumps(e['installes'].get(i),ensure_ascii=False))
print('menu',a('menu'),a('etat')['menu']); u=ctypes.windll.user32; print('ecran',u.GetSystemMetrics(0),u.GetSystemMetrics(1))
print('lance',a('lance',{'id':'mylink'})); time.sleep(12); photo('w2')
os.system('dir /s /b "%APPDATA%\\Microsoft\\Windows\\Start Menu\\Programs\\Foxcyan" "%LOCALAPPDATA%\\Foxcyan\\Applications" & taskkill /f /im MyLink.exe'); time.sleep(2)
print('retire',a('retire',{'id':'mylink'})); p.kill(); time.sleep(2)
subprocess.Popen(['cmd','/c','start','','arcade:mybuild']); time.sleep(15); photo('w3')
for n in P: print('=PHOTO=',n+'.jpg'); print(base64.b64encode(open(n+'.jpg','rb').read()).decode())
print('=FIN=')
