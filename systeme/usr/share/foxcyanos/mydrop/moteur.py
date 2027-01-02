"""Le moteur de MyDrop : quels choix proposer, d'où vient le fichier, et comment le transformer."""
import base64, html, json, mimetypes, os, re, shutil, subprocess, tempfile, threading, urllib.error, urllib.parse, urllib.request

MOTEUR = os.environ.get("MYDROP_MOTEUR", "/usr/lib/foxcyanos/mydrop/filee-cli")
REGLAGES = os.path.expanduser(os.environ.get("MYDROP_REGLAGES", "~/.config/foxcyan/mydrop.json"))
CACHE = os.path.join(os.environ.get("XDG_CACHE_HOME") or os.path.expanduser("~/.cache"), "mydrop")
LIMITE = 4 << 30  # 4 Go par téléchargement

GENRES = {
    "image": "png jpg jpeg jpe jfif webp gif bmp tiff tif avif heic heif ico jxl psd tga qoi dds xcf cr2 cr3 nef arw dng",
    "dessin": "svg svgz ai",
    "video": "mp4 m4v mkv webm mov avi wmv flv mpg mpeg ts m2ts 3gp ogv",
    "son": "mp3 m4a aac wav flac ogg oga opus wma aiff aif weba ac3",
    "pdf": "pdf",
    "texte": "docx doc odt rtf txt md markdown html htm epub mobi azw3 fb2",
    "tableau": "xlsx xls ods csv tsv xlsm xlsb",
    "diapos": "pptx ppt odp pps ppsx",
    "donnees": "json yaml yml toml xml jsonl",
    "archive": "zip 7z rar tar gz tgz bz2 xz cab iso",
    "sous-titres": "srt vtt ass ssa sub sbv lrc",
    "police": "ttf otf woff woff2 eot",
    "modele": "glb gltf stl obj 3mf ply fbx",
}
GENRE = {e: g for g, l in GENRES.items() for e in l.split()}
MEME = {"jpeg": "jpg", "jpe": "jpg", "jfif": "jpg", "tif": "tiff", "markdown": "md", "htm": "html", "yml": "yaml", "oga": "ogg", "heif": "heic", "aif": "aiff", "tgz": "tar.gz"}

# Une face pour les formats courants, l'autre pour le reste. « a:x » est un outil, « x » un format.
FACES = {
    "image": ("png jpg webp gif pdf a:vectorise", "a:allege a:moitie a:propre a:tourne avif ico a:zip"),
    "dessin": ("png jpg webp pdf ico", "avif gif a:zip"),
    "video": ("mp4 webm gif mp3 mkv mov", "a:allege mp4@720 a:propre a:images wav a:zip"),
    "son": ("mp3 m4a ogg opus wav flac", "a:allege a:propre a:zip"),
    "pdf": ("docx png jpg txt pptx", "a:fusionne a:allege a:separe xlsx epub a:zip"),
    "texte": ("pdf docx txt html md epub", "odt png a:fusionne a:zip"),
    "tableau": ("xlsx csv pdf ods json", "html docx a:zip"),
    "diapos": ("pdf pptx png docx", "odp txt a:zip"),
    "donnees": ("json yaml xml toml csv", "a:zip"),
    "archive": ("a:extrait zip 7z tar.gz", "tar"),
    "sous-titres": ("srt vtt ass txt", "a:zip"),
    "police": ("ttf otf woff2 woff", "eot a:zip"),
    "modele": ("glb stl obj 3mf", "gltf ply png a:zip"),
    "autre": ("a:zip a:7z", ""),
}
OUTILS = {  # nom, sous-titre, réglage du moteur
    "renomme": ("Renommer", "", None), "garde": ("Télécharger", "tel quel", None), "vectorise": ("Vectoriser", "SVG", "trace-svg"),
    "allege": ("Alléger", "moins lourd", None), "moitie": ("Moitié", "50 %", "half-size"), "propre": ("Sans traces", "lieu, appareil", "remove-metadata"),
    "tourne": ("Tourner", "90°", "rotate-right"), "zip": ("Compresser", "ZIP", None), "7z": ("Compresser", "7Z", None), "fusionne": ("Fusionner", "un seul PDF", "merge-pdf"),
    "separe": ("Séparer", "page par page", "pdf-split"), "extrait": ("Extraire", "tout le dossier", "extract"), "images": ("Images", "une par une", "extract-frames-jpg"),
}
ALLEGE = {"image": "compress-image", "video": "compress-video", "son": "compress-audio", "pdf": "compress-pdf"}
FORMATS = {"mp4@720": ("MP4", "720p", "mp4-720"), "mp3": ("MP3", "", "to-mp3"), "tar.gz": ("TAR.GZ", "", "to-tgz"), "zip": ("ZIP", "", "to-zip"), "7z": ("7Z", "", "to-7z"), "tar": ("TAR", "", "to-tar")}

class Souci(Exception): pass

def ext(nom):
    n = nom.lower()
    if re.search(r"\.tar\.(gz|bz2|xz|zst)$", n): return n.rsplit(".", 2)[1] + "." + n.rsplit(".", 1)[1]
    e = os.path.splitext(n)[1][1:]
    return e if re.fullmatch(r"[a-z0-9]{1,5}", e) else ""
def genre(e): return GENRE.get(e.split(".")[-1], "autre")
def lettres(s): return re.sub(r"[\x00-\x1f/\\:*?\"<>|]+", " ", s or "").strip().strip(".")[:150].strip()

def choix(exts, web=False, dossiers=0):
    """Les parts des deux faces pour ces extensions : [[{cle, nom, sous}], [...]]"""
    exts = [MEME.get(e, e) for e in exts]; g = {genre(e) for e in exts}
    if dossiers or not exts: g = {"autre"}
    if len(g) > 1: g = {"image"} if g == {"image", "dessin"} else {"texte"} if g <= {"texte", "pdf", "image", "dessin", "tableau", "diapos"} else {"autre"}
    g = g.pop(); uniques = set(exts); n = len(exts) + dossiers
    def part(x):
        if x.startswith("a:"):
            k = x[2:]
            if k == "fusionne" and n < 2: return None
            if k == "allege" and g not in ALLEGE: return None
            a, b, _ = OUTILS[k]; return {"cle": x, "nom": a, "sous": b}
        if uniques == {x}: return None
        a, b, _ = FORMATS.get(x, (x.upper(), "", "")); return {"cle": x, "nom": a, "sous": b}
    faces = [[p for x in f.split() if (p := part(x))] for f in FACES[g]]
    premier = "a:garde" if web else "a:renomme"; a, b, _ = OUTILS[premier[2:]]
    faces[0].insert(0, {"cle": premier, "nom": a, "sous": b})
    if web: a, b, _ = OUTILS["renomme"]; faces[1].insert(0, {"cle": "a:renomme", "nom": a, "sous": "et garder"})
    return [f for f in faces if f]

# ---------------------------------------------------------------- d'où vient ce qu'on glisse
def lit_glisse(urls, textes):
    """Ce que la souris transporte : fichiers du PC, adresses, ou image brute. textes : {format: texte}"""
    fichiers, adresses, nom = [], [], ""
    for u in urls:
        u = str(u)
        if u.startswith("file:"):
            p = urllib.request.url2pathname(urllib.parse.urlsplit(u).path)
            if os.path.exists(p): fichiers.append(p)
        elif re.match(r"https?:|data:image/", u): adresses.append(u)
    if fichiers: return {"fichiers": fichiers, "adresses": [], "nom": ""}
    h = textes.get("text/html", "")
    im = re.search(r"<img\b[^>]*>", h, re.I)
    src = re.search(r"\bsrc\s*=\s*(\"([^\"]+)\"|'([^']+)')", im[0], re.I) if im else None
    promis = textes.get("application/x-moz-file-promise-url", "").strip()
    image = html.unescape(src[2] or src[3]) if src else ""
    for c in (promis, image):  # l'image elle-même passe avant la page où elle mène
        if re.match(r"https?:|data:image/", c): adresses = [c]; break
    moz = textes.get("text/x-moz-url", "").split("\n")
    if not adresses and re.match(r"https?:", moz[0]): adresses = [moz[0].strip()]
    if not adresses:
        t = textes.get("text/plain", "").strip()
        if re.fullmatch(r"https?://\S+", t): adresses = [t]
    nom = textes.get("application/x-moz-file-promise-dest-filename", "").strip() or (re.search(r"\balt\s*=\s*\"([^\"]{1,80})\"", im[0], re.I) or ["", ""])[1] if im or textes else ""
    return {"fichiers": [], "adresses": adresses, "nom": lettres(html.unescape(nom)), "image": bool(image or promis) or any("image/" in k for k in textes)}
def ext_adresse(u):
    if u.startswith("data:"): return MEME.get((mimetypes.guess_extension(u[5:].split(";")[0].split(",")[0]) or ".png")[1:], "png")
    p = urllib.parse.urlsplit(u); e = ext(urllib.parse.unquote(p.path))
    if e in GENRE: return e
    for k, v in urllib.parse.parse_qsl(p.query):
        if k in ("format", "fm", "ext", "output") and v.lower() in GENRE: return v.lower()
        if k in ("file", "filename", "f", "name") and ext(v) in GENRE: return ext(v)
    return ""

def telecharge(u, brut, nom, dossier, avance):
    """Rapporte une adresse dans un dossier. brut : l'image déjà donnée par la source, si le site refuse."""
    if u.startswith("data:"):
        t, _, d = u[5:].partition(","); o = base64.b64decode(d) if ";base64" in t else urllib.parse.unquote_to_bytes(d)
        return ecrit(dossier, (nom or "image"), ext_adresse(u), o)
    faute = None
    try:
        q = urllib.request.Request(u, headers={"User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0", "Accept": "image/avif,image/webp,*/*;q=0.8", "Accept-Language": "fr,en;q=0.6"})
        with urllib.request.urlopen(q, timeout=25) as r:
            if urllib.parse.urlsplit(r.url).scheme not in ("http", "https"): raise Souci("Cette adresse n’est pas un fichier.")
            genre_, total = r.headers.get_content_type(), int(r.headers.get("Content-Length") or 0)
            if total > LIMITE: raise Souci("Ce fichier dépasse 4 Go.")
            if genre_ == "text/html" and brut: raise Souci("page")
            n = r.headers.get_filename() or urllib.parse.unquote(os.path.basename(urllib.parse.urlsplit(r.url).path))
            n = lettres(n); e = ext(n)
            vrai = {"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp", "image/gif": "gif", "image/avif": "avif", "image/svg+xml": "svg", "video/mp4": "mp4", "video/webm": "webm", "audio/mpeg": "mp3", "application/pdf": "pdf", "text/html": "html"}.get(genre_)
            if vrai and MEME.get(e, e) != vrai: n, e = (os.path.splitext(n)[0] if e in GENRE else n), vrai
            elif not e: e = (mimetypes.guess_extension(genre_) or "")[1:]
            else: n = n[:-len(e) - 1]
            c = libre(os.path.join(dossier, (n or nom or "fichier") + ("." + e if e else ""))); fait = 0
            with open(c, "wb") as f:
                while (b := r.read(1 << 18)):
                    fait += len(b)
                    if fait > LIMITE: raise Souci("Ce fichier dépasse 4 Go.")
                    f.write(b); avance(fait / total if total else -1)
            return c
    except urllib.error.HTTPError as x: faute = "Le site refuse ce téléchargement (%d)." % x.code
    except Souci as x: faute = str(x)
    except (OSError, ValueError): faute = "Le téléchargement a échoué. Vérifie ta connexion."
    if brut: return ecrit(dossier, nom or "image", "png", brut)
    raise Souci(faute)
def ecrit(dossier, nom, e, octets):
    nom = os.path.splitext(nom)[0] if ext(nom) in GENRE else nom; c = libre(os.path.join(dossier, lettres(nom) + "." + e))
    with open(c, "wb") as f: f.write(octets)
    return c

# ---------------------------------------------------------------- fichiers
def libre(c):
    """Un nom qui n'existe pas encore : photo.png, photo (2).png…"""
    if not os.path.lexists(c): return c
    d, n = os.path.split(c); e = ext(n); b = n[:-len(e) - 1] if e else n; i = 2
    while os.path.lexists(x := os.path.join(d, "%s (%d)%s" % (b, i, "." + e if e else ""))): i += 1
    return x
def telechargements():
    try: d = subprocess.run(["xdg-user-dir", "DOWNLOAD"], capture_output=True, text=True, timeout=5).stdout.strip()
    except OSError: d = ""
    if not d or d == os.path.expanduser("~"): d = os.path.expanduser("~/Téléchargements")
    os.makedirs(d, exist_ok=True); return d
def reglages():
    r = {"geste": True, "ou": "origine"}
    try: r.update({k: v for k, v in json.load(open(REGLAGES)).items() if k in r})
    except (OSError, ValueError, AttributeError): pass
    return r
def regle(**k):
    r = reglages(); r.update(k); os.makedirs(os.path.dirname(REGLAGES), exist_ok=True)
    with open(REGLAGES + ".n", "w") as f: json.dump(r, f)
    os.replace(REGLAGES + ".n", REGLAGES); return r
def destination(c):
    d = os.path.dirname(c)
    return d if reglages()["ou"] == "origine" and os.access(d, os.W_OK) and not d.startswith(("/run/", "/tmp/", CACHE)) else telechargements()
def renomme(c, nom):
    nom = lettres(nom)
    if not nom: raise Souci("Il faut un nom.")
    d, v = os.path.split(c); e = ext(v) if os.path.isfile(c) else ""
    if e and not nom.lower().endswith("." + e): nom += "." + e
    n = os.path.join(d, nom)
    if n == c: return c
    if os.path.lexists(n) and not (os.path.exists(c) and os.path.samefile(c, n)): raise Souci("« %s » existe déjà ici." % nom)
    os.rename(c, n); return n

# ---------------------------------------------------------------- transformation
CIBLES = {"tar.gz": "to-tgz"}
def commande(cle, fichiers):
    if cle.startswith("a:"):
        k = cle[2:]; r = OUTILS[k][2]
        if k == "allege": r = ALLEGE.get(genre(ext(fichiers[0])), "compress-image")
        if k in ("zip", "7z"): r = None
        return r
    return FORMATS[cle][2] if cle in FORMATS else None
def archive(fichiers, dossier, format_):
    """Une seule archive avec tout dedans, dossiers compris."""
    b = os.path.basename(fichiers[0].rstrip("/")); e = ext(b) if os.path.isfile(fichiers[0]) else ""
    nom = (b[:-len(e) - 1] if e else b) if len(fichiers) == 1 else os.path.basename(os.path.dirname(fichiers[0])) or "Archive"
    c = libre(os.path.join(dossier, nom + "." + format_))
    z = os.path.join(os.path.dirname(MOTEUR), "engines/7zip/7zzs"); z = z if os.access(z, os.X_OK) else shutil.which("7zz") or shutil.which("7z") or shutil.which("7za")
    if not z:
        if format_ != "zip": raise Souci("Ce format d’archive n’est pas disponible.")
        import zipfile
        with zipfile.ZipFile(c, "w", zipfile.ZIP_DEFLATED) as a:
            for f in fichiers:
                f = f.rstrip("/"); h = os.path.dirname(f)
                for r in ([f] if os.path.isfile(f) else [os.path.join(q, n) for q, _, l in os.walk(f) for n in l]): a.write(r, os.path.relpath(r, h))
        return [c]
    r = subprocess.run([z, "a", "-bd", "-y", "-t" + format_, c, "--"] + fichiers, capture_output=True, text=True)
    if r.returncode > 1: raise Souci("L’archive n’a pas pu être créée.")
    return [c]
def transforme(cle, fichiers, dossier, avance=lambda v: None, lance=lambda p: None):
    """Convertit et rend les fichiers obtenus."""
    if cle in ("a:zip", "a:7z"): return archive(fichiers, dossier, cle[2:])
    p = commande(cle, fichiers); os.makedirs(CACHE, exist_ok=True)
    env = dict(os.environ, FILEE_DATA_DIR=os.path.join(CACHE, "moteur"), DOTNET_CLI_TELEMETRY_OPTOUT="1", DOTNET_gcServer="0")
    a = [MOTEUR, "convert", *fichiers, *(["--preset", p] if p else ["--to", cle]), "-o", dossier, "--json"]
    try: x = subprocess.Popen(a, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env, cwd="/")
    except OSError: raise Souci("Le convertisseur est introuvable.")
    lance(x)
    def suit():
        for l in x.stderr:
            try: v = json.loads(l)
            except ValueError: continue
            for k in ("fraction", "progress"):
                if isinstance(v.get(k), (int, float)): avance(v[k]); break
    t = threading.Thread(target=suit, daemon=True); t.start(); s = x.stdout.read(); x.wait(); t.join(1)
    if x.returncode < 0: raise Souci("Annulé.")
    try: j = json.loads(s)
    except ValueError: raise Souci("Le convertisseur n’a rien rendu.")
    o = list(dict.fromkeys(o for f in j.get("files", []) for o in f.get("outputs", [])))
    if not o:
        f = next((f for f in j.get("files", []) if f.get("state") == "failed"), {})
        raise Souci({"error.no_route": "Ce fichier ne peut pas devenir un %s." % cle.split("@")[0].upper().removeprefix("A:"), "error.password": "Ce fichier est protégé par un mot de passe.", "error.pdf_no_tables": "Pas de tableau dans ce PDF.", "error.document_no_tables": "Pas de tableau dans ce document.", "error.no_audio": "Il n’y a pas de son dans cette vidéo.", "error.empty_file": "Ce fichier est vide.", "error.not_enough_space": "Il n’y a plus assez de place sur le disque.", "error.unsupported_source": "Ce type de fichier n’est pas pris en charge."}.get(f.get("errorKey") or j.get("errorKey"), "La conversion a échoué. Le fichier est peut-être abîmé."))
    return [joli(c) for c in o]
def joli(c):
    """photo_compressed.jpg devient « photo (allégé).jpg »"""
    d, n = os.path.split(c); m = re.sub(r"_(compressed|50|right|frames|no-metadata|clean|merged)(?=(?: \(\d+\))?(?:\.\w+)?$)", lambda x: {"compressed": " (allégé)", "50": " (moitié)", "right": " (tourné)", "frames": " (images)", "merged": " (fusionné)"}.get(x[1], " (sans traces)"), n)
    if m == n: return c
    b = libre(os.path.join(d, m)); os.rename(c, b); return b
def menage():
    """Les téléchargements de passage de plus d'un jour s'en vont."""
    import time
    for d in (os.listdir(CACHE) if os.path.isdir(CACHE) else []):
        c = os.path.join(CACHE, d)
        if d.startswith("p-") and time.time() - os.path.getmtime(c) > 86400: shutil.rmtree(c, ignore_errors=True)
def passage():
    os.makedirs(CACHE, exist_ok=True); return tempfile.mkdtemp(prefix="p-", dir=CACHE)
def taille(n):
    if n < 1000: return "%d o" % n
    for u in ("Ko", "Mo", "Go"):
        n /= 1024
        if n < 1000 or u == "Go": return ("%.1f" % n if n < 10 else "%.0f" % n).replace(".", ",") + " " + u
