import time,subprocess,os,tempfile
from marionette_driver.marionette import Marionette
prof=tempfile.mkdtemp(); open(prof+'/user.js','w').write('user_pref("marionette.port",2829);')
p=subprocess.Popen([os.environ['LOCALAPPDATA']+r'\Programs\MySurf\mysurf.exe','--marionette','--remote-allow-system-access','--no-remote','--profile',prof])
for i in range(60):
    try: m=Marionette(host='127.0.0.1',port=2829); m.start_session(); break
    except Exception as e: time.sleep(1)
time.sleep(10); m.set_context('chrome')
def js(s):
    try: print('JS',m.execute_script(s),flush=True)
    except Exception as e: print('ERR',str(e)[:400],flush=True)
js('const t=Cc["@mozilla.org/windows-taskbar;1"].getService(Ci.nsIWinTaskbar); return [t.available, t.defaultGroupId, t.defaultPrivateGroupId]')
js('const {Applis}=ChromeUtils.importESModule("chrome://mysurf/content/applis/applis.sys.mjs"); return [Applis.chemin, Applis.fic(Applis.chemin).exists(), String(Applis.barre)]')
js('return Services.console.getMessageArray().map(x=>String(x.message)).filter(x=>/mysurf|barre|error/i.test(x)).slice(0,25)')
js('const {Applis}=ChromeUtils.importESModule("chrome://mysurf/content/applis/applis.sys.mjs"); const p=Cc["@mozilla.org/process/util;1"].createInstance(Ci.nsIProcess); p.init(Applis.fic(Applis.chemin)); p.startHidden=true; const a=["barre", Cc["@mozilla.org/windows-taskbar;1"].getService(Ci.nsIWinTaskbar).defaultGroupId]; p.runw(true,a,a.length); return p.exitValue')
