"""Pilote l'émulateur comme une personne, puis s'y connecte depuis un navigateur."""
import json, re, subprocess, sys, time
from playwright.sync_api import sync_playwright
ADB = sys.argv[1]; V = sys.argv[2]; P = "fr.foxcyan.remote"; PIN = "482915"; n = 0
def adb(*a, t=60): return subprocess.run([ADB, *a], capture_output=True, timeout=t).stdout
def sh(c, t=60): return adb("shell", c, t=t).decode(errors="replace")
def photo(nom):
    global n; n += 1; open(f"{V}/a{n:02d}-{nom}.png", "wb").write(adb("exec-out", "screencap", "-p"))
def arbre(): sh("uiautomator dump /sdcard/u.xml >/dev/null 2>&1"); return adb("exec-out", "cat", "/sdcard/u.xml").decode(errors="replace")
def cherche(t, essais=12):
    for _ in range(essais):
        for x in re.findall(r"<node [^>]*>", arbre()):
            if re.search(r'(text|content-desc)="(?:' + t + r')"', x):
                a = list(map(int, re.search(r'bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', x).groups())); return (a[0] + a[2]) // 2, (a[1] + a[3]) // 2
        time.sleep(1.5)
    return None
def touche(t, essais=12):
    p = cherche(t, essais); print("touche", t, p, flush=True)
    if p: sh(f"input tap {p[0]} {p[1]}"); time.sleep(1.2)
    return p
sh(f"monkey -p {P} -c android.intent.category.LAUNCHER 1"); time.sleep(8); photo("site")
touche("Ce téléphone"); time.sleep(2); photo("tel"); touche("Relier ce téléphone"); time.sleep(3); photo("code"); touche("Relier avec mon compte"); time.sleep(4); photo("lier"); touche("Relier"); time.sleep(8); photo("relie")
touche("Autoriser l’accès à distance"); time.sleep(2); sh("input text 123456"); sh("input keyevent 61"); sh("input text 123456"); sh("input keyevent 66"); time.sleep(2); photo("pin-facile")
sh("input keyevent 111"); time.sleep(1)
if not cherche("Choisis un code PIN", 2): touche("Autoriser l’accès à distance")
else: touche("Annuler"); touche("Autoriser l’accès à distance")
time.sleep(2)
def champs():
    x = arbre(); return [(re.search(r'text="([^"]*)"', k)[1], 'focused="true"' in k, re.search(r'bounds="([^"]*)"', k)[1]) for k in re.findall(r"<node [^>]*>", x) if "EditText" in k]
def bouton(i):
    c = champs()
    if len(c) > i: q = list(map(int, re.findall(r"\d+", c[i][2]))); sh(f"input tap {(q[0]+q[2])//2} {(q[1]+q[3])//2}"); time.sleep(1.5)
if "-d" in sys.argv:
    print("fenetre", sh("dumpsys window | grep -E 'mCurrentFocus|mFocusedApp'"), champs()); print("A", repr(sh(f"input text {PIN}")), champs()); bouton(0); print("B", repr(sh(f"input text {PIN}")), champs()); print("C", repr(sh("input keyevent 11")), champs()); print("D", sh("dumpsys input_method | grep -E 'mServedView|mCurMethodId|mInputShown|mCurFocusedWindow|mServedInputConnection|inputType'"), flush=True); photo("diag"); sh("input keyevent 4"); time.sleep(1.5); print("E", repr(sh("input text 7")), champs()); print("F", sh("dumpsys input | grep -iE -A3 'focusedwindow|FocusedApp'")[:900], flush=True); photo("diag2"); print(sh("logcat -d -t 300 | grep -iE 'chromium|inputdisp|ImeAdapter|InputMethod|ANR'")[-2500:]); sys.exit()
sh(f"input text {PIN}"); sh("input keyevent 61"); sh(f"input text {PIN}"); sh("input keyevent 66"); time.sleep(8); photo("avis"); touche("Allow|Autoriser", 4); time.sleep(2); photo("accord")
if cherche("A single app|Une seule appli|Share one app", 2): touche("A single app|Une seule appli|Share one app"); touche("Entire screen|Écran entier|Share entire screen")
touche("Start now|Start|Share screen|Next|Commencer|Partager l.écran|Démarrer", 5); time.sleep(5); photo("actif")
print("service:", "Partage" in sh(f"dumpsys activity services {P}"), flush=True)
sh(f"settings put secure enabled_accessibility_services {P}/{P}.Doigt"); sh("settings put secure accessibility_enabled 1"); time.sleep(3); photo("doigt")
S = "http://127.0.0.1:8377/"
with sync_playwright() as p:
    b = p.chromium.launch(channel="chrome", args=["--disable-features=WebRtcHideLocalIpsWithMdns"]); g = b.new_page(viewport={"width": 1280, "height": 860}); g.on("pageerror", lambda e: print("ERR", e)); g.add_init_script("const o=RTCPeerConnection;window.RTCPeerConnection=function(...a){return window.PC=new o(...a)}")
    g.goto(S); g.wait_for_selector(".pc", timeout=20000); g.screenshot(path=V + "/b1-liste.png"); g.wait_for_selector(".pc.pret", timeout=30000); g.click(".pc.pret .bt.p"); g.wait_for_selector("dialog[open] input[type=password]", timeout=40000)
    g.fill("dialog input", "111999"); g.click("dialog .bt.p"); g.wait_for_timeout(1800); print("faux :", g.inner_text("dialog .mal")); g.fill("dialog input", PIN); g.click("dialog .bt.p"); g.wait_for_selector("#etat.fin", state="attached", timeout=30000); g.wait_for_timeout(2500)
    T = "[document.querySelector('video').videoWidth,document.querySelector('video').videoHeight]"; print("image", g.evaluate(T), flush=True); g.click("#poignee"); g.wait_for_timeout(1200); g.screenshot(path=V + "/b2-ecran.png"); g.click("#poignee"); photo("connecte")
    def lieu(x, y): return g.evaluate("([x,y])=>{let v=document.querySelector('video'),r=v.getBoundingClientRect(),k=Math.min(r.width/v.videoWidth,r.height/v.videoHeight);return [r.left+(r.width-v.videoWidth*k)/2+x*v.videoWidth*k,r.top+(r.height-v.videoHeight*k)/2+y*v.videoHeight*k]}", [x, y])
    L, H = map(int, re.findall(r"(\d+)x(\d+)", sh("wm size"))[-1])
    def clic(t):
        q = cherche(t, 5); print("à distance", t, q, flush=True)
        if q: g.mouse.click(*lieu(q[0] / L, q[1] / H)); g.wait_for_timeout(2200)
        return q
    g.click("#bas button[title=Accueil]"); g.wait_for_timeout(2000); print("accueil :", P not in sh("dumpsys activity activities | grep -m1 topResumedActivity")); g.screenshot(path=V + "/b3-accueil.png")
    a = lieu(.5, .8); z = lieu(.5, .25); g.mouse.move(*a); g.mouse.down(); g.mouse.move(*z, steps=14); g.mouse.up(); g.wait_for_timeout(2500); g.screenshot(path=V + "/b4-glisse.png"); photo("glisse")
    sh("am start -a android.settings.SETTINGS"); time.sleep(3); clic("Search settings|Search Settings|Search"); g.wait_for_timeout(2500); g.keyboard.type("bluet", delay=60); g.wait_for_timeout(1500); print("écrit :", bool(re.search(r'text="bluet"', arbre()))); g.keyboard.press("Backspace"); g.wait_for_timeout(1000); print("effacé :", bool(re.search(r'text="blue"', arbre()))); g.evaluate("0"); photo("ecrit"); g.screenshot(path=V + "/b5-ecrit.png")
    g.mouse.click(*lieu(.5, .5), button="right"); g.wait_for_timeout(1500); g.click("#bas button[title=Accueil]"); sh("am start -a android.settings.SETTINGS"); time.sleep(2.5); av = arbre(); g.mouse.move(*lieu(.5, .6)); [(g.mouse.wheel(0, 200), g.wait_for_timeout(90)) for _ in range(5)]; g.wait_for_timeout(1500); print("molette :", av != arbre())
    sh("settings put system accelerometer_rotation 0; settings put system user_rotation 1"); g.wait_for_timeout(3500); print("couché", g.evaluate(T)); g.screenshot(path=V + "/b6-couche.png"); sh("settings put system user_rotation 0"); g.wait_for_timeout(3000); print("debout", g.evaluate(T))
    st = "async()=>{let r;(await PC.getStats()).forEach(x=>{if(x.type==='inbound-rtp')r=[x.framesDecoded,x.packetsLost]});return r}"; d = g.evaluate(st); g.wait_for_timeout(4000); e = g.evaluate(st); print("repos img/s", (e[0] - d[0]) / 4, "perdus", e[1])
    touche("Couper", 4); g.wait_for_timeout(2500); print("coupé :", g.inner_text("#etat b"), "|", g.inner_text("#etat small")); g.reload(); g.wait_for_selector(".pc.pret", timeout=20000); g.click(".pc.pret .bt.p"); g.wait_for_selector("dialog[open] input[type=password]", timeout=40000); g.fill("dialog input", PIN); g.click("dialog .bt.p"); g.wait_for_selector("#etat.fin", state="attached", timeout=30000); g.wait_for_timeout(1500); print("deuxième fois", g.evaluate(T)); g.click("#poignee"); g.click("#volet .fin"); g.wait_for_timeout(1500)
    sh(f"am start -n {P}/.MainActivity --ez tel true"); time.sleep(2); photo("apres"); touche("Autoriser l’accès à distance"); g.wait_for_timeout(7000); print("grisé :", g.locator(".pc.ferme").count()); b.close()
touche("Mes appareils"); time.sleep(3); photo("appareils")
