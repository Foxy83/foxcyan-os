import subprocess,os,json,time,urllib.request as U,hashlib,tempfile
B=tempfile.mkdtemp()
def a(p,x,d=None):
    r=U.Request(f'http://127.0.0.1:{p}/api/{x}',data=None if d is None else json.dumps(d).encode(),headers={'X-MyTorrent':'1'})
    try: return json.loads(U.urlopen(r,timeout=40).read())
    except U.HTTPError as e: return json.loads(e.read())
def lance(n,p,tp):
    for d in('c','dl'): os.makedirs(f'{B}/{n}/{d}',exist_ok=True)
    f=f'{B}/{n}/c/reglages.json'
    if not os.path.exists(f): json.dump({'dossier':os.path.join(B,n,'dl'),'port':tp,'actifs':5,'partage':'toujours'},open(f,'w'))
    q=subprocess.Popen([os.path.abspath('essai.exe')],env={**os.environ,'MYTORRENT_DOSSIER':f'{B}/{n}/c','MYTORRENT_PORT':str(p)}); time.sleep(3); return q
S=lance('s',48001,48101); D=lance('d',48002,48102)
src=os.path.join(B,'s','dl','Été à la mer'); os.makedirs(src+'/sous dossier'); open(src+'/a.bin','wb').write(os.urandom(40_000_000)); open(src+'/sous dossier/b.txt','w').write('x'*9000)
h=a(48001,'creer',{'Chemin':src,'Suivis':[]}); print(h); h=h['hash']; time.sleep(4); print(a(48001,'etat')['torrents'][0]['etat'])
print(a(48002,'ajouter',{'lien':a(48001,'detail?h='+h)['magnet']+'&x.pe=127.0.0.1:48101'})); time.sleep(4); print(a(48002,'commencer',{'h':h}))
for i in range(25):
    time.sleep(1); e=a(48002,'etat')['torrents'][0]
    if i%4==0: print(e['etat'],e['fait'],int(e['vBas']),e.get('dit'))
    if e['etat']=='partage': break
print('libre',a(48002,'etat')['libre']); x=os.path.join(B,'d','dl','Été à la mer','a.bin'); m=lambda f:hashlib.md5(open(f,'rb').read()).hexdigest(); print('IDENTIQUE',m(x)==m(src+'/a.bin'))
print('liens',a(48002,'reglages',{'liens':True,'demarrage':True}))
for k in (r'HKCU\Software\Classes\magnet\shell\open\command',r'HKCU\Software\Classes\.torrent',r'HKCU\Software\Microsoft\Windows\CurrentVersion\Run'): print(subprocess.run(['reg','query',k],capture_output=True,text=True,errors='replace').stdout.strip())
print('retour',a(48002,'reglages',{'liens':False,'demarrage':False}))
for k in (r'HKCU\Software\Classes\magnet',r'HKCU\Software\Classes\Foxcyan.MyTorrent'): print(k,'reste' if subprocess.run(['reg','query',k],capture_output=True).returncode==0 else 'parti')
print('enleve',a(48002,'enlever',{'h':h,'fichiers':True}),os.listdir(os.path.join(B,'d','dl')))
for q,p in((S,48001),(D,48002)): print(a(p,'quitter',{})); print('code',q.wait(15))
q=subprocess.Popen([os.path.abspath('MyTorrent.exe'),'--discret']); time.sleep(6); print('VRAI',q.poll(),a(47610,'bonjour')); r=subprocess.run([os.path.abspath('MyTorrent.exe'),'--discret'],timeout=20); print('second',r.returncode); print(a(47610,'etat')['reglages']); print(a(47610,'quitter',{})); print('code',q.wait(15))
