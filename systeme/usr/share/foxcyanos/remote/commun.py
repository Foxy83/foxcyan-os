"""MyRemote : ce que partagent le service et la fenêtre. Le code PIN n'est gardé que sous forme de clé dérivée, sur ce PC."""
import contextlib, fcntl, hashlib, json, os, secrets, socket, urllib.error, urllib.request

SITE = os.environ.get("FOXREMOTE_SITE", "https://remote.foxcyan.fr")
DOS = os.path.join(os.environ.get("XDG_CONFIG_HOME") or os.path.expanduser("~/.config"), "foxcyan")
REGL, JETON = os.path.join(DOS, "remote.json"), os.path.join(DOS, "appareil.json")
ETAT = os.path.join(os.environ.get("XDG_RUNTIME_DIR") or "/tmp", "foxcyanos-remote.json")
TOURS = 600000

class Refus(Exception):
    def __init__(self, m, c=""): super().__init__(m); self.c = c

def lit(f):
    try:
        with open(f) as x: j = json.load(x)
        return j if isinstance(j, dict) else {}
    except (OSError, ValueError): return {}
def ecrit(f, d):
    os.makedirs(os.path.dirname(f), 0o700, exist_ok=True); t = f + ".%d.tmp" % os.getpid(); n = os.open(t, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(n, "w") as x: json.dump(d, x, ensure_ascii=False)
    os.replace(t, f)
@contextlib.contextmanager
def regle():
    """Lit, laisse modifier, puis enregistre les réglages, un seul programme à la fois."""
    os.makedirs(DOS, 0o700, exist_ok=True)
    with open(REGL + ".verrou", "w") as v:
        fcntl.flock(v, fcntl.LOCK_EX); d = lit(REGL); a = json.dumps(d, sort_keys=True); yield d
        if json.dumps(d, sort_keys=True) != a: ecrit(REGL, d)

def nom():
    try:
        with open("/etc/machine-info") as f:
            for l in f:
                if l.startswith("PRETTY_HOSTNAME="):
                    n = l.split("=", 1)[1].strip().strip('"')
                    if n: return n
    except OSError: pass
    n = socket.gethostname().split(".")[0]; return n if n and n not in ("localhost", "fedora", "bazzite") else "PC FoxcyanOS"
def version():
    try:
        with open("/usr/share/foxcyanos/edition") as f:
            for l in f:
                if l.startswith("VERSION="): return l.split("=", 1)[1].strip().strip('"')
    except OSError: pass
    return ""
def machine():
    try:
        with open("/etc/machine-id") as f: m = f.read().strip()
    except OSError: m = socket.gethostname()
    return hashlib.sha256(("fx-remote|%d|" % os.getuid() + m).encode()).hexdigest()

def appel(a, corps=None, cle=""):
    r = urllib.request.Request(SITE + "/hote.php?a=" + a, json.dumps(corps or {}).encode(), {"Content-Type": "application/json", "X-Foxcyan-Remote": "1", "User-Agent": "MyRemote FoxcyanOS"})
    if cle: r.add_header("X-Foxcyan-Cle", cle)
    try:
        with urllib.request.urlopen(r, timeout=15) as x: j = json.loads(x.read(200000))
    except urllib.error.HTTPError as e:
        try: j = json.loads(e.read(20000))
        except ValueError: j = {}
        raise Refus(j.get("message") or "MyRemote ne répond pas.", j.get("error") or "panne") from None
    except (OSError, ValueError): raise Refus("Pas de connexion à MyRemote.", "reseau") from None
    if not j.get("ok"): raise Refus(j.get("message") or "Refusé.", j.get("error") or "")
    return j

def derive(pin):
    s = secrets.token_bytes(16); return {"sel": s.hex(), "n": TOURS, "cle": hashlib.pbkdf2_hmac("sha256", pin.encode(), s, TOURS).hex()}
def inscrit(d):
    """Relie ce PC au Foxcyan ID choisi pendant l'installation. L'accès reste fermé."""
    j = lit(JETON).get("jeton")
    if not isinstance(j, str) or hashlib.sha256(j.encode()).hexdigest() == d.get("refuse"): return False
    try: r = appel("inscrit", {"jeton": j, "machine": machine(), "nom": nom(), "version": version()})
    except Refus as e:
        if e.c == "delie": d["refuse"] = hashlib.sha256(j.encode()).hexdigest()
        return False
    d.update(cle=r["cle"], actif=False); d.pop("code", None); return True
