import subprocess,time,re,os
os.makedirs('vues',exist_ok=True); n=0
def adb(*a,**k): return subprocess.run(['timeout','60','adb',*a],capture_output=True,**k)
def sh(c): return adb('shell',c).stdout.decode(errors='replace')
def photo(nom):
    global n; n+=1; open('p.png','wb').write(adb('exec-out','screencap','-p').stdout); subprocess.run(['magick' if __import__('shutil').which('magick') else 'convert','p.png','-resize','540x','-quality','72',f'vues/{n:02d}-{nom}.jpg'])
def arbre(): sh('uiautomator dump /sdcard/u.xml'); return sh('cat /sdcard/u.xml')
def va(t,att=1.5,long=False):
    for i in range(3):
        for m in re.finditer(r'<node [^>]*>',arbre()):
            x=m[0]; a=re.search(r'text="([^"]*)"',x)[1]; d=re.search(r'content-desc="([^"]*)"',x)[1]
            if t in (a,d):
                b=[int(v) for v in re.findall(r'\d+',re.search(r'bounds="([^"]*)"',x)[1])]; X,Y=(b[0]+b[2])//2,(b[1]+b[3])//2; sh(f'input swipe {X} {Y} {X} {Y} 900' if long else f'input tap {X} {Y}'); time.sleep(att); return True
        time.sleep(1.5)
    print('PAS TROUVÉ :',t); return False
def ecris(t): sh('input text '+t.replace(' ','%s')); time.sleep(1)
def journal(m):
    l=adb('logcat','-d').stdout.decode(errors='replace').split('\n'); print('-----',m); print('\n'.join(x[:300] for x in l if re.search(r'FATAL|E AndroidRuntime|MySurf|JavaScript Error|Fatal signal',x))[-5000:]); adb('logcat','-c')
print(adb('install','-r','essai.apk').stdout.decode()); adb('logcat','-c')
sh('settings put global window_animation_scale 0; settings put global transition_animation_scale 0; settings put global animator_duration_scale 1; true; cmd locale set-app-locales fr.foxcyan.mysurf --locales fr-FR')
sh('am start -W -n fr.foxcyan.mysurf/.Navigateur'); time.sleep(12); photo('accueil'); journal('démarrage')
exec(open('essai/scene.py').read())
journal('fin')
