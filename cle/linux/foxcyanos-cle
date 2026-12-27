#!/usr/bin/python3
# -*- coding: utf-8 -*-
"""FoxcyanOS, créateur de clé USB pour Linux.

Télécharge l'image, vérifie son empreinte SHA-256, l'écrit sur la clé puis relit la clé.
Le programme n'est jamais lancé en administrateur : c'est le service des disques (UDisks2) qui ouvre la clé,
et ton système qui demande ton mot de passe.
"""
import hashlib, json, math, os, random, re, shutil, sys, threading, time, urllib.error, urllib.request

VERSION = '1.0.0'
SITE = os.environ.get('FOXCYANOS_SITE', 'https://os.foxcyan.fr').rstrip('/')
MO, GO = 1 << 20, 1 << 30
MINI = 8 * GO


class Souci(Exception):
    """Message prêt à être montré."""


class Arret(Exception):
    """Annulé par la personne."""


def taille(o):
    return ('%.1f Go' % (o / GO) if o >= GO else '%d Mo' % (o // MO)).replace('.', ',')


# ---------------------------------------------------------------- disques (UDisks2)
def disques():
    from gi.repository import Gio
    return Disques(Gio)


class Disques:
    B, D, F, P = ('org.freedesktop.UDisks2.' + x for x in ('Block', 'Drive', 'Filesystem', 'PartitionTable'))
    INTERDITS = ('/', '/boot', '/boot/efi', '/efi', '/home', '/usr', '/var', '/nix', '/sysroot', '/etc')

    def __init__(self, Gio):
        self.Gio = Gio
        from gi.repository import GLib
        self.GLib = GLib
        self.bus = Gio.bus_get_sync(Gio.BusType.SYSTEM, None)

    def appel(self, chemin, interface, methode, args=None, delai=60000):
        return self.bus.call_with_unix_fd_list_sync('org.freedesktop.UDisks2', chemin, interface, methode, args, None, self.Gio.DBusCallFlags.NONE, delai, None, None)

    def objets(self):
        return self.appel('/org/freedesktop/UDisks2', 'org.freedesktop.DBus.ObjectManager', 'GetManagedObjects')[0].unpack()[0]

    @staticmethod
    def texte(b):
        return bytes(b).rstrip(b'\0').decode('utf-8', 'replace')

    def liste(self):
        """Les clés USB et cartes mémoire seulement, jamais un disque où tourne le système."""
        o = self.objets()
        cles = []
        for chemin, i in o.items():
            b = i.get(self.B)
            if not b or 'org.freedesktop.UDisks2.Partition' in i or b.get('ReadOnly') or not b.get('Size'):
                continue
            d = o.get(b.get('Drive', '/'), {}).get(self.D)
            essai = os.environ.get('FOXCYANOS_ESSAI', '').startswith('/dev/loop') and self.texte(b['Device']) == os.environ['FOXCYANOS_ESSAI']
            if not essai:
                if not d or d.get('Optical') or not (d.get('ConnectionBus') == 'usb' or (d.get('ConnectionBus') == 'sdio' and d.get('MediaRemovable'))):
                    continue
                if not (d.get('Removable') or d.get('MediaRemovable')) or b.get('HintSystem') and not d.get('MediaRemovable'):
                    continue
            parties = self.parties(o, chemin)
            montes = [self.texte(m) for p in parties for m in o[p].get(self.F, {}).get('MountPoints', [])]
            if any(m in self.INTERDITS or m.startswith(('/run/initramfs', '/run/archiso', '/run/live', '/lib/live')) for m in montes):
                continue
            if any('org.freedesktop.UDisks2.Swapspace' in o[p] and o[p]['org.freedesktop.UDisks2.Swapspace'].get('Active') for p in parties):
                continue
            nom = ' '.join(x for x in ((d or {}).get('Vendor', ''), (d or {}).get('Model', '')) if x).strip() or 'Clé USB'
            etiquettes = [o[p][self.B].get('IdLabel') for p in parties if o[p].get(self.B, {}).get('IdLabel')]
            cles.append({'chemin': chemin, 'nom': nom, 'disque': self.texte(b['Device']), 'taille': b['Size'], 'serie': (d or {}).get('Serial', ''), 'etiquettes': etiquettes})
        return sorted(cles, key=lambda c: c['disque'])

    def parties(self, o, chemin):
        """Le disque, ses partitions et les volumes chiffrés ouverts dessus."""
        l = [chemin]
        for p, i in o.items():
            if i.get('org.freedesktop.UDisks2.Partition', {}).get('Table') == chemin:
                l.append(p)
        for p, i in o.items():
            if i.get(self.B, {}).get('CryptoBackingDevice') in l and p not in l:
                l.append(p)
        return l

    def libere(self, chemin):
        o = self.objets()
        parties = self.parties(o, chemin)
        for p in reversed(parties):
            if o[p].get(self.F, {}).get('MountPoints'):
                try:
                    self.appel(p, self.F, 'Unmount', self.GLib.Variant('(a{sv})', ({},)))
                except self.GLib.Error as e:
                    if 'NotMounted' not in str(e):
                        raise Souci('La clé est utilisée par un autre programme. Ferme les fichiers et les fenêtres ouverts dessus, puis réessaie.') from e
        for p in parties:
            if 'org.freedesktop.UDisks2.Encrypted' in o[p]:
                try:
                    self.appel(p, 'org.freedesktop.UDisks2.Encrypted', 'Lock', self.GLib.Variant('(a{sv})', ({},)))
                except self.GLib.Error:
                    pass

    def ouvre(self, chemin):
        """Ouvre la clé en lecture et écriture. Le système demande le mot de passe ici, et nulle part ailleurs."""
        v = self.GLib.Variant
        try:
            r, fds = self.appel(chemin, self.B, 'OpenDevice', v('(sa{sv})', ('rw', {'flags': v('i', os.O_EXCL | os.O_CLOEXEC)})), 600000)
        except self.GLib.Error as e:
            t = str(e)
            if 'NotAuthorized' in t or 'dismissed' in t.lower():
                raise Souci('Sans ton mot de passe, la clé ne peut pas être écrite. Rien n’a été modifié.') from e
            if 'busy' in t.lower():
                raise Souci('La clé est encore utilisée. Débranche-la, rebranche-la, puis réessaie.') from e
            raise Souci('La clé ne s’ouvre pas : ' + re.sub(r'^.*?:\s*(GDBus\.Error:\S+\s*)?', '', t)) from e
        return fds.get(r.unpack()[0])

    def relis(self, chemin):
        try:
            self.appel(chemin, self.B, 'Rescan', self.GLib.Variant('(a{sv})', ({},)))
        except self.GLib.Error:
            pass


# ---------------------------------------------------------------- travail
class Travail:
    """Télécharge, vérifie, écrit, relit. dit(phase, titre, détail, 0..1) est appelé au fil de l'eau."""

    def __init__(self, dit):
        self.dit, self.stop, self.t, self.dernier = dit, False, 0, 0

    def pause(self):
        if self.stop:
            raise Arret()

    def avance(self, phase, titre, fait, total, suite=''):
        n = time.monotonic()
        if fait == 0 or not hasattr(self, 'marques') or self.marques[0][2] != phase:
            self.marques = [(n, fait, phase)]
        if n - self.dernier < .15 and fait < total:
            return
        self.dernier = n
        self.marques.append((n, fait, phase))
        while len(self.marques) > 2 and n - self.marques[0][0] > 8:
            self.marques.pop(0)
        dt, do = n - self.marques[0][0], fait - self.marques[0][1]
        v = do / dt if dt > .5 else 0
        d = '%s sur %s' % (taille(fait), taille(total))
        if v > 0 and fait < total:
            r = (total - fait) / v
            d += ', %s/s, ' % taille(v) + ('encore %d min' % math.ceil(r / 60) if r > 90 else 'encore %d s' % max(1, r))
        self.dit(phase, titre, d + suite, fait / max(1, total))

    @staticmethod
    def infos():
        try:
            with urllib.request.urlopen(urllib.request.Request(SITE + '/telecharger/info.json', headers={'User-Agent': 'FoxcyanOS-Cle-Linux/' + VERSION}), timeout=15) as r:
                i = json.loads(r.read(65536))
            if not re.fullmatch(r'FoxcyanOS-[\d.]+\.iso', i['nom']) or not re.fullmatch(r'[a-f0-9]{64}', i.get('sha256') or '') or not str(i['url']).startswith(SITE + '/') or not 500 * MO < int(i['taille']) < 64 * GO:
                raise ValueError('réponse incomplète')
            return i
        except Exception as e:
            raise Souci('os.foxcyan.fr ne répond pas. Vérifie ta connexion, ou choisis une image .iso déjà téléchargée.') from e

    @staticmethod
    def range(besoin, deja):
        """Un dossier avec assez de place : le cache, sinon le dossier personnel, sinon /var/tmp."""
        for d in (os.environ.get('XDG_CACHE_HOME') or os.path.expanduser('~/.cache'), os.path.expanduser('~'), '/var/tmp'):
            d = os.path.join(d, 'foxcyanos-cle' if d != os.path.expanduser('~') else '.foxcyanos-cle')
            try:
                os.makedirs(d, 0o700, exist_ok=True)
                if os.stat(d).st_uid != os.getuid():
                    continue
                f = os.path.join(d, deja)
                if shutil.disk_usage(d).free > besoin - (os.path.getsize(f) if os.path.exists(f) else 0) + 300 * MO:
                    return d
            except OSError:
                continue
        raise Souci('Il faut %s libres sur ton disque pour télécharger l’image. Fais un peu de place, puis réessaie.' % taille(besoin + 300 * MO))

    def telecharge(self, i):
        d = self.range(i['taille'], i['nom'] + '.part')
        bon, part = os.path.join(d, i['nom']), os.path.join(d, i['nom'] + '.part')
        for f in os.listdir(d):  # images d'anciennes versions
            if re.fullmatch(r'FoxcyanOS-[\d.]+\.iso(\.part)?', f) and not f.startswith(i['nom']):
                os.unlink(os.path.join(d, f))
        if os.path.exists(bon) and os.path.getsize(bon) == i['taille']:
            return bon
        rates = 0
        while True:
            fait = os.path.getsize(part) if os.path.exists(part) else 0
            if fait > i['taille']:
                os.unlink(part)
                fait = 0
            if fait == i['taille']:
                break
            try:
                q = urllib.request.Request(i['url'], headers={'User-Agent': 'FoxcyanOS-Cle-Linux/' + VERSION, **({'Range': 'bytes=%d-' % fait} if fait else {})})
                with urllib.request.urlopen(q, timeout=30) as r:
                    if fait and r.status != 206:
                        fait = 0
                    with open(part, 'ab' if fait else 'wb') as s:
                        while fait < i['taille']:
                            self.pause()
                            b = r.read(MO)
                            if not b:
                                break
                            s.write(b)
                            fait += len(b)
                            rates = 0
                            self.avance(1, 'Téléchargement de FoxcyanOS ' + i['version'], fait, i['taille'])
            except (OSError, urllib.error.URLError) as e:
                if getattr(e, 'errno', None) == 28:
                    raise Souci('Ton disque est plein. Fais de la place, puis réessaie : le téléchargement reprendra où il en était.') from e
                rates += 1
                if rates > 6:
                    raise Souci('La connexion est coupée. Réessaie : le téléchargement reprendra où il en était.') from e
                self.dit(1, 'La connexion a coupé, je reprends…', '%s sur %s' % (taille(fait), taille(i['taille'])), fait / i['taille'])
                for _ in range(rates * 10):
                    self.pause()
                    time.sleep(.2)
        os.replace(part, bon)
        return bon

    def empreinte(self, f, attendu=None):
        h, fait, total = hashlib.sha256(), 0, os.path.getsize(f)
        with open(f, 'rb') as s:
            while True:
                self.pause()
                b = s.read(4 * MO)
                if not b:
                    break
                h.update(b)
                fait += len(b)
                self.avance(2, 'Vérification de l’image', fait, total)
        if attendu and h.hexdigest() != attendu:
            os.unlink(f)
            raise Souci('L’image téléchargée est abîmée. Je l’ai effacée : relance pour la reprendre.')
        return h.hexdigest()

    def ecrit(self, u, cle, f, attendu):
        total = os.path.getsize(f)
        if cle['taille'] < total:
            raise Souci('Cette clé est trop petite : il faut au moins %s.' % taille(total))
        encore = [c for c in u.liste() if c['chemin'] == cle['chemin'] and c['taille'] == cle['taille'] and c['serie'] == cle['serie']]
        if not encore:
            raise Souci('Cette clé n’est plus branchée. Rien n’a été modifié.')
        self.dit(3, 'Préparation de la clé', 'Ton système va peut-être demander ton mot de passe.', 0)
        u.libere(cle['chemin'])
        fd = u.ouvre(cle['chemin'])
        fini = False
        try:
            if os.lseek(fd, 0, os.SEEK_END) != cle['taille']:
                raise Souci('Cette clé a changé. Rien n’a été modifié.')
            os.lseek(fd, 0, os.SEEK_SET)
            fait = 0
            with open(f, 'rb') as s:
                while True:
                    self.pause()
                    b = s.read(4 * MO)
                    if not b:
                        break
                    v = memoryview(b)
                    while v:
                        v = v[os.write(fd, v):]
                    os.fdatasync(fd)  # sans ça, la barre finirait alors que la clé écrit encore
                    os.posix_fadvise(fd, fait, len(b), os.POSIX_FADV_DONTNEED)
                    fait += len(b)
                    self.avance(3, 'Écriture sur la clé', fait, total, '. Ne la débranche pas.')
            # l'ancienne table de secours, en fin de clé, ne correspond plus à rien
            if cle['taille'] - total > 2 * MO:
                os.lseek(fd, cle['taille'] - MO, os.SEEK_SET)
                os.write(fd, bytes(MO))
            os.fsync(fd)
            os.posix_fadvise(fd, 0, 0, os.POSIX_FADV_DONTNEED)
            os.lseek(fd, 0, os.SEEK_SET)
            h, fait = hashlib.sha256(), 0
            while fait < total:
                self.pause()
                b = os.read(fd, min(4 * MO, total - fait))
                if not b:
                    break
                h.update(b)
                fait += len(b)
                os.posix_fadvise(fd, 0, fait, os.POSIX_FADV_DONTNEED)
                self.avance(4, 'Relecture de la clé', fait, total)
            if h.hexdigest() != attendu:
                raise Souci('La clé ne garde pas ce qu’on y écrit : elle est sûrement usée ou fausse. Essaie avec une autre.')
            fini = True
        except OSError as e:
            raise Souci('La clé ne répond plus : elle a été débranchée, ou elle est abîmée. Rebranche-la et recommence.') from e
        finally:
            os.close(fd)
            if fini:
                u.relis(cle['chemin'])

    def tout(self, u, cle, iso, garde):
        if iso:
            with open(iso, 'rb') as s:
                s.seek(32769)
                if s.read(5) != b'CD001':
                    raise Souci('Ce fichier n’est pas une image .iso complète.')
            f, h = iso, self.empreinte(iso)
        else:
            i = self.infos()
            if cle['taille'] < i['taille']:
                raise Souci('Cette clé est trop petite : il faut au moins %s.' % taille(i['taille']))
            f = self.telecharge(i)
            h = self.empreinte(f, i['sha256'])
        self.ecrit(u, cle, f, h)
        if not iso and not garde:
            os.unlink(f)


# ---------------------------------------------------------------- le renard et le berger, comme dans MySurf
F0 = ['..............c...c..', '..............cc.cc..', '.ddd..........ccccc..', 'wdccd.........cckccc.', 'wwdcccd......cccccccc', '.wdcccccccccccccccwwk', '..dcccccccccccccccw..', '....ccccccccccccww...', '....cccccccccccww....', '....cccccccccccw.....']
R0 = ['...cc.cc....cc.cc....', '..cc...cc..cc...cc...', '..d.....d..d.....d...']
RENARD = [F0 + R0, F0 + ['....cccc....cccc.....', '....cc.cc...cc.cc....', '.....d..d....d..d....']]
SAUT = F0 + ['..ccc......cccc......', '.dd...........dd.....', '.....................']
TOMBE = F0[:3] + ['wdccd.........cwkwcc.'] + F0[4:] + R0
C0 = ['ww..............', 'www.b..........w', 'bwwbbb........bw', 'bkbbbbb......bb.', 'wwwbbbbbbbbbbbb.', 'kwwwbbbbbbbbbbb.', '..wwwbbbbbbbbb..', '...wwwbbbbbbbw..']
CHIEN = [C0 + ['...ww.bb..bb.ww.', '..ww...bb.b...w.', '..w.....b.w...w.'], C0 + ['....wwbb..bbww..', '....w.bb..bb.w..', '....w..b...b.w..']]
BERGER = ['.www.......', 'ww.w..bbbb.', 'w..w.bbbbbb', '...w.gssssg', '...w..sksk.', '...w..ssss.', '...w..wwww.', '...w.bgggb.', '...wbbgggbb', '...wsbggbbb', '...ws.gggbb', '...w..gggbb', '...w.ggggbb', '...w.ggggb.', '...w.bbbbb.'] + ['...w.ggggg.'] * 4 + ['...w.gg.gg.'] * 3 + ['...w.bb.bb.'] * 2 + ['...wbbbbbb.']
COUL = {'c': (0, .9, 1), 'd': (0, .54, .64), 'w': (.92, .99, 1), 'k': (.01, .08, .1), 'g': (.5, .71, .76), 'b': (.24, .45, .51), 's': (.75, .91, .95)}
CHIFFRES = [31599, 11415, 29671, 29647, 23497, 31183, 31215, 29257, 31727, 31695]


class Jeu:
    H, SOL = 112, 96

    def __init__(self):
        self.record, self.etat, self.L, self.neuf_record = 0, 'pret', 320, False
        self.neuf()
        self.obs = [['c', 120, 0], ['b', 210, 0]]

    def neuf(self):
        self.x = self.y = self.v = self.dist = self.t = self.tenu = self.choc = self.reste = 0
        self.vit, self.pro, self.obs, self.touche, self.bas = 100, 130, [], False, False

    def appuie(self):
        if self.etat != 'jeu':
            if self.choc <= 0:
                self.neuf()
                self.etat, self.v = 'jeu', -196
        elif self.y >= 0:
            self.v, self.tenu, self.touche = -196, .24, True

    def pousse(self):
        n, a = self.dist / 10, random.random()
        k = 'b' if n > 120 and a < .36 else 'cc' if n > 260 and a > .72 else 'c'
        x, p = self.x + self.L + 20, 0 if k == 'b' else 14 + random.random() * 16
        self.obs.append([k[0], x, p])
        if k == 'cc':
            self.obs.append(['c', x + 19, p])
        self.pro = self.x + self.vit * (1 + random.random() * .9) + (40 if k == 'b' else 12)

    def pas(self, d):
        self.t += d
        if self.etat != 'jeu':
            self.choc = max(0, self.choc - d)
            return
        self.vit = min(250, 100 + self.dist * .018)
        self.x += self.vit * d
        self.dist += self.vit * d
        if self.x > self.pro:
            self.pousse()
        if self.touche and self.tenu > 0 and self.v < 0:
            self.tenu -= d
            self.v += 300 * d
        else:
            self.v += (2100 if self.bas else 860) * d
        self.y += self.v * d
        if self.y >= 0:
            self.y, self.v, self.bas = 0, 0, False
        for o in self.obs:
            o[1] -= o[2] * d
        self.obs = [o for o in self.obs if o[1] > self.x - 30]
        for k, x, _ in self.obs:
            s, bx = BERGER if k == 'b' else CHIEN[0], round(x - self.x) - 22
            by, n = self.SOL - len(s) - round(self.SOL - 13 + self.y), 0
            if bx < 21 and bx + len(s[0]) > 0:
                for yy in range(max(0, by), min(10, by + len(s))):
                    for xx in range(max(2, bx), min(21, bx + len(s[0]))):
                        n += RENARD[0][yy][xx] != '.' and s[yy - by][xx - bx] != '.'
                if n > 3:
                    self.etat, self.choc, self.touche = 'ko', .45, False
                    self.neuf_record = int(self.dist / 10) > self.record
                    self.record = max(self.record, int(self.dist / 10))
                    return

    def temps(self, d):
        self.reste += min(.05, d)
        while self.reste > 1 / 120:
            self.pas(1 / 120)
            self.reste -= 1 / 120

    def dessine(self, c, larg, haut):
        self.L = max(200, min(560, round(self.H * larg / max(1, haut))))
        c.scale(larg / self.L, haut / self.H)
        c.set_antialias(1)

        def r(col, x, y, w, h, a=1):
            c.set_source_rgba(*col, a)
            c.rectangle(int(x), int(y), w, h)
            c.fill()

        def lutin(l, x, y):
            for k, col in COUL.items():
                c.set_source_rgb(*col)
                for j, s in enumerate(l):
                    i = 0
                    while i < len(s):
                        if s[i] == k:
                            n = i
                            while n < len(s) and s[n] == k:
                                n += 1
                            c.rectangle(int(x) + i, int(y) + j, n - i, 1)
                            i = n
                        else:
                            i += 1
                c.fill()

        score = int(self.dist / 10)
        nuit = score // 500 % 2
        r((.004, .02, .03) if nuit else (.012, .08, .106), 0, 0, self.L, self.H)
        for i in range(40):
            r(COUL['w'], ((i * 83) % 640 - self.x * .03) % 640, (i * 37) % 52 + 4, 1, 1, .35 if i % 4 else .8)
        for i in range(-9, 10):
            w = round(math.sqrt(81 - i * i))
            r(COUL['s'] if nuit else COUL['c'], int(self.L * .78) - w, 27 + i, w * 2, 1)
        for y, a, f, v, col in ((70, 8, .021, .08, (.02, .21, .26)), (82, 5, .034, .22, (.016, .15, .184))):
            c.set_source_rgb(*col)
            for x in range(0, self.L, 2):
                u = (x + self.x * v) * f
                c.rectangle(x, y + round(math.sin(u) * a + math.sin(u * 2.3 + 1) * a * .45), 2, self.H)
            c.fill()
        r((.008, .05, .067), 0, self.SOL, self.L, 40)
        r(COUL['c'], 0, self.SOL, self.L, 1)
        for i in range(40):
            x = (i * 47 - self.x) % 1880
            if x < self.L:
                r((.05, .33, .39), x, self.SOL + 3 + i * 7 % 11, 2 + i % 4, 1)
        for k, x, _ in self.obs:
            s = BERGER if k == 'b' else CHIEN[int(self.t * 9) % 2]
            lutin(s, round(x - self.x), self.SOL - len(s))
        lutin(TOMBE if self.etat == 'ko' else SAUT if self.y < 0 else RENARD[int(self.t * 11) % 2 if self.etat == 'jeu' else 0], 22, round(self.SOL - 13 + self.y))
        for n, x, col in ((score, self.L - 30, COUL['w']), (self.record, self.L - 62, (.37, .59, .64))):
            if n or x == self.L - 30:
                for i, z in enumerate('%05d' % n):
                    for b in range(15):
                        if CHIFFRES[int(z)] >> (14 - b) & 1:
                            r(col, x + i * 5 + b % 3, 5 + b // 3, 1, 1)


# ---------------------------------------------------------------- fenêtre
STYLE = """
window.foxcyan{background:#030b10;color:#ecfaff;border:1px solid rgba(0,229,255,.38);border-radius:12px;font-size:14px}
window.foxcyan .titlebar,window.foxcyan windowhandle{background:#030b10;border-radius:12px 12px 0 0;box-shadow:none}
window.foxcyan.solid-csd{padding:0;box-shadow:none;background:#030b10}
.haut{min-height:50px;padding:0 13px 0 26px;border-bottom:1px solid rgba(0,229,255,.14);background:none}
.marque{font-weight:700;color:#fff}
.rond{color:#00e5ff;font-size:17px}
.mini{min-width:32px;min-height:26px;padding:0;border-radius:11px;border:1px solid rgba(0,229,255,.36);background:#0e2632;color:#e4f8fc;box-shadow:none;text-shadow:none}
.mini:hover{background:#1a3e4e}
.mini.grave{border-color:rgba(255,92,114,.45);background:#26121a;color:#ffa0ae}
.h1{font-size:25px;font-weight:800;color:#00e5ff;letter-spacing:-.3px}
.doux{color:#94b8c4;font-size:13px}
.pas{min-height:20px;border-radius:99px;border:1px solid rgba(0,229,255,.17);background:#0b1e28;color:#94b8c4;font-size:13px;transition:background .25s}
.pas.ici{border-color:#00e5ff;background:rgba(0,229,255,.19);color:#00e5ff;font-weight:700}
.pas.fait{border-color:rgba(0,229,255,.6);color:#8ff2ff;font-weight:700}
.carte{background:rgba(8,26,35,.82);border:1px solid rgba(0,229,255,.24);border-radius:14px;padding:12px 13px}
.gris{color:#94b8c4;font-weight:700;font-size:13px}
.etat{font-weight:700;font-size:15px}
.cent{color:#00e5ff;font-weight:700;font-size:15px}
.b{min-height:32px;padding:0 18px;border-radius:11px;border:1px solid rgba(0,229,255,.34);background:#0e2632;color:#e4f8fc;box-shadow:none;text-shadow:none;font-weight:400;transition:background .18s,border-color .18s}
.b:hover{background:#1a3e4e;border-color:#00e5ff}
.b:disabled{border-color:#1e3e4c;background:#0e222c;color:#587a86;opacity:1}
.b.p{background:linear-gradient(100deg,#00e5ff,#00c8f0);border-color:transparent;color:#02161b;font-weight:700;font-size:15px;min-height:38px}
.b.p:hover{background:#5ff2ff}
.b.p:disabled{background:#0e222c;color:#587a86}
.b.grave{border-color:rgba(255,92,114,.45);background:#26121a;color:#ffa0ae}
.b.grave:disabled{border-color:#1e3e4c;background:#0e222c;color:#587a86}
dropdown>button{min-height:32px;padding:0 12px;border-radius:10px;border:1px solid rgba(0,229,255,.38);background:#0a1c26;color:#ecfaff;box-shadow:none;text-shadow:none}
dropdown>button:hover{border-color:#00e5ff;background:#102834}
dropdown arrow{color:#00e5ff}
popover>contents{background:#081a24;color:#ecfaff;border:1px solid rgba(0,229,255,.47);border-radius:12px}
popover listview{background:none;color:#ecfaff}
popover listview row:hover,popover listview row:selected{background:rgba(0,155,180,.6);color:#fff}
switch{border-radius:99px;border:1px solid rgba(0,229,255,.34);background:#143642;box-shadow:none;min-width:40px}
switch:checked{background:#00e5ff;border-color:#00e5ff}
switch>slider{background:#e4f6fa;border:none;box-shadow:none;border-radius:99px;min-width:17px;min-height:17px;margin:2px}
switch:checked>slider{background:#02161b}
.averti{color:#ffcc80}
.compris{color:#00e5ff}
progressbar trough{min-height:12px;border-radius:12px;background:#0c242e;border:1px solid rgba(0,229,255,.26)}
progressbar progress{min-height:12px;border-radius:12px;background:linear-gradient(90deg,#00acc1,#5ff2ff);border:none}
.jeu{border-radius:14px;border:1px solid rgba(0,229,255,.5)}
.jt{font-size:20px;font-weight:700;color:#eefcff}
.jt.record{color:#00e5ff}
.js{font-size:12px;color:#cfe7ed}
.dia{padding:20px 24px}
.pastille{min-width:30px;min-height:30px;border-radius:99px;border:1.5px solid currentColor;font-weight:800;font-size:16px}
.dia .titre{font-size:17px;font-weight:700;color:#f2fcff}
.pastille.averti{background:rgba(255,204,128,.14)}
.pastille.mal{color:#ff5c72;background:rgba(255,92,114,.14)}
.pastille.bien{color:#00e5ff;background:rgba(0,229,255,.14)}
"""


def fenetre():
    try:
        import gi
        gi.require_version('Gtk', '4.0')
        gi.require_version('Gdk', '4.0')
        gi.require_foreign('cairo')
        from gi.repository import Gdk, Gio, GLib, Gtk
    except (ImportError, ValueError) as e:
        sys.exit('(%s)\n' % e + "Il manque GTK 4 pour Python. Installe-le avec :\n  Debian, Ubuntu, Mint : sudo apt install python3-gi python3-gi-cairo gir1.2-gtk-4.0 udisks2\n  Fedora : sudo dnf install python3-gobject gtk4 udisks2\n  openSUSE : sudo zypper install python3-gobject-cairo typelib-1_0-Gtk-4_0 udisks2\n  Arch, Manjaro : sudo pacman -S python-gobject python-cairo gtk4 udisks2")

    def bouton(t, f, *c, **k):
        b = Gtk.Button(label=t, css_classes=[*(c or ['b'])], **k)
        b.connect('clicked', lambda *_: f())
        return b

    def texte(t='', *c, **k):
        return Gtk.Label(label=t, css_classes=list(c), **{'xalign': 0, 'wrap': True, **k})

    def boite(v, e, *enfants, **k):
        b = Gtk.Box(orientation=Gtk.Orientation.VERTICAL if v else Gtk.Orientation.HORIZONTAL, spacing=e, **k)
        for x in enfants:
            b.append(x)
        return b

    def marge(x, h, l, b=None):
        x.set_margin_top(h)
        x.set_margin_bottom(h if b is None else b)
        x.set_margin_start(l)
        x.set_margin_end(l)
        return x

    class App(Gtk.Application):
        def __init__(self):
            super().__init__(application_id='fr.foxcyan.cle')
            self.w = self.u = self.travail = self.iso = self.infos = self.avant = self.veille = None
            self.cles, self.phase, self.anime = [], 0, False

        def do_activate(self):
            if self.w:
                return self.w.present()
            Gtk.Settings.get_default().set_property('gtk-application-prefer-dark-theme', True)
            p = Gtk.CssProvider()
            p.load_from_string(STYLE) if hasattr(p, 'load_from_string') else p.load_from_data(STYLE.encode())
            Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), p, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION + 1)
            w = self.w = Gtk.ApplicationWindow(application=self, title='FoxcyanOS · Créateur de clé USB', default_width=620, resizable=False, css_classes=['foxcyan'])
            w.set_icon_name('fr.foxcyan.cle')
            w.connect('close-request', self.ferme)
            haut = boite(False, 8, texte('●', 'rond'), texte('FoxcyanOS · Créateur de clé USB', 'marque', hexpand=True), bouton('—', w.minimize, 'mini', valign=Gtk.Align.CENTER, tooltip_text='Réduire'), bouton('✕', w.close, 'mini', 'grave', valign=Gtk.Align.CENTER, tooltip_text='Fermer'), css_classes=['haut'])
            w.set_titlebar(Gtk.WindowHandle(child=haut))

            self.pas = [Gtk.Label(label=t, css_classes=['pas'], hexpand=True) for t in ('1. Téléchargement', '2. SHA-256', '3. Clé USB')]
            self.source = texte('Connexion à os.foxcyan.fr…\n', hexpand=True)
            self.b_iso = bouton('Choisir un .iso local', self.choisit_iso, valign=Gtk.Align.CENTER)
            self.noms = Gtk.StringList()
            self.menu = Gtk.DropDown(model=self.noms, hexpand=True)
            self.menu.connect('notify::selected', lambda *_: self.pret())
            self.b_act = bouton('Actualiser', lambda: self.voit_cles(True))
            self.sur = Gtk.Switch(valign=Gtk.Align.CENTER)
            self.t_sur = texte('Je comprends que toutes les données de cette clé USB seront effacées.', 'averti')
            self.sur.connect('notify::active', lambda *_: self.t_sur.set_css_classes(['compris' if self.sur.get_active() else 'averti']))
            self.titre, self.cent = texte('Prêt à créer ta clé FoxcyanOS.', 'etat', hexpand=True, ellipsize=3, wrap=False), texte('0 %', 'cent')
            self.detail, self.barre = texte('Branche une clé USB de 16 Go minimum pour commencer.', 'doux', ellipsize=3, wrap=False), Gtk.ProgressBar()

            self.jeu = Jeu()
            self.aire = Gtk.DrawingArea(content_height=174, focusable=True)
            self.aire.set_draw_func(lambda a, c, l, h: self.jeu.dessine(c, l, h))
            self.jt, self.js = Gtk.Label(css_classes=['jt']), Gtk.Label(css_classes=['js'])
            couche = Gtk.Overlay(child=self.aire, css_classes=['jeu'], overflow=Gtk.Overflow.HIDDEN)
            couche.add_overlay(boite(True, 4, self.jt, self.js, valign=Gtk.Align.START, margin_top=12, can_target=False))
            g = Gtk.GestureClick()
            g.connect('pressed', lambda *_: (self.aire.grab_focus(), self.saute()))
            g.connect('released', lambda *_: setattr(self.jeu, 'touche', False))
            self.aire.add_controller(g)

            self.go, self.stop = bouton('Créer la clé USB FoxcyanOS', self.demande, 'b', 'p', hexpand=True), bouton('Annuler', self.annule, 'b', 'grave', sensitive=False)
            self.stop.set_size_request(140, -1)
            corps = marge(boite(True, 11,
                boite(True, 1, texte('Installer FoxcyanOS sur une clé USB', 'h1'), texte('Téléchargement automatique, vérification SHA-256 et écriture bootable en un clic.', 'doux')),
                boite(False, 12, *self.pas, homogeneous=True),
                boite(False, 12, self.source, self.b_iso, css_classes=['carte']),
                boite(True, 9, texte('Clé USB de destination (16 Go minimum recommandés)', 'gris'), boite(False, 10, self.menu, self.b_act), boite(False, 10, self.sur, self.t_sur), css_classes=['carte']),
                boite(True, 4, boite(False, 10, self.titre, self.cent), self.detail),
                self.barre, couche, boite(False, 12, self.go, self.stop)), 12, 28, 18)

            self.poussieres, self.heure = [[random.random(), random.random(), random.uniform(-.0005, .0005), random.uniform(-.0004, .0004), random.uniform(.7, 1.8), random.uniform(.18, .55)] for _ in range(26)], 0
            fond = self.fond = Gtk.DrawingArea()
            fond.set_draw_func(self.decor)
            tout = Gtk.Overlay(child=fond)
            tout.add_overlay(corps)
            tout.set_measure_overlay(corps, True)
            w.set_child(tout)
            k = Gtk.EventControllerKey(propagation_phase=Gtk.PropagationPhase.CAPTURE)
            k.connect('key-pressed', self.touche)
            k.connect('key-released', lambda *_: setattr(self.jeu, 'touche', False))
            w.add_controller(k)

            try:
                self.u = disques()
                self.u.objets()
            except Exception:
                self.u = None
                self.detail.set_label('Le service des disques ne répond pas : installe le paquet « udisks2 », puis relance.')
            self.dit_jeu()
            self.voit_cles(True)
            GLib.timeout_add(1500, self.voit_cles)
            GLib.timeout_add(66, self.respire)
            self.cherche()
            w.present()
            self.go.grab_focus()

        # -- décor : halo qui respire et poussières cyan
        def respire(self):
            if self.w.is_active() and not self.w.is_suspended() if hasattr(self.w, 'is_suspended') else self.w.is_active():
                self.heure += .1
                for q in self.poussieres:
                    q[0], q[1] = (q[0] + q[2]) % 1, (q[1] + q[3]) % 1
                self.fond.queue_draw()
            return True

        def decor(self, a, c, l, h):
            import cairo
            g = cairo.RadialGradient(l / 2, 0, 0, l / 2, 0, 270)
            g.add_color_stop_rgba(0, 0, .9, 1, .15 + .05 * math.sin(self.heure))
            g.add_color_stop_rgba(1, 0, .9, 1, 0)
            c.set_source(g)
            c.rectangle(0, 0, l, 280)
            c.fill()
            for x, y, _, _, r, o in self.poussieres:
                c.set_source_rgba(0, .9, 1, o)
                c.arc(x * l, y * h, r, 0, 7)
                c.fill()

        # -- choix
        def cherche(self):
            def f():
                try:
                    r = (Travail.infos(), '')
                except Souci as e:
                    r = (None, str(e))
                GLib.idle_add(self.montre_source, *r)
            threading.Thread(target=f, daemon=True).start()

        def montre_source(self, i, mal=''):
            self.infos = i
            if self.iso:
                self.source.set_label('Image locale : %s  •  %s\nPrête à être écrite sur la clé USB.' % (os.path.basename(self.iso), taille(os.path.getsize(self.iso))))
            elif i:
                self.source.set_label('FoxcyanOS %s  •  %s\nSource : os.foxcyan.fr (téléchargement automatique)' % (i['version'], taille(i['taille'])))
            else:
                self.source.set_label('Serveur indisponible.\nTu peux choisir un fichier .iso local.')
                GLib.timeout_add_seconds(20, lambda: (None if self.infos or self.travail else self.cherche(), False)[1])
            self.pret()

        def choisit_iso(self):
            if self.iso:
                self.iso = None
                self.b_iso.set_label('Choisir un .iso local')
                self.montre_source(self.infos)
                return
            d = self.dlg = Gtk.FileChooserNative(title='Choisir l’image FoxcyanOS (.iso)', transient_for=self.w, action=Gtk.FileChooserAction.OPEN)
            f = Gtk.FileFilter(name='Image ISO (*.iso)')
            f.add_pattern('*.iso')
            d.add_filter(f)

            def ok(d, r):
                if r == Gtk.ResponseType.ACCEPT and d.get_file() and d.get_file().get_path():
                    self.iso = d.get_file().get_path()
                    self.b_iso.set_label('Télécharger plutôt')
                    self.montre_source(self.infos)
            d.connect('response', ok)
            d.show()

        def voit_cles(self, force=False):
            if self.travail:
                return True
            try:
                l = self.u.liste() if self.u else []
            except Exception:
                l = []
            if l == self.cles and not force:
                return True
            avant = self.choisie()
            self.cles = l
            self.noms.splice(0, self.noms.get_n_items(), [' '.join(x for x in (c['nom'], '(%s)' % ', '.join([c['disque'].replace('/dev/', '')] + c['etiquettes'][:3]), '—', taille(c['taille'])) if x) for c in l] or ['Aucune clé USB détectée — branche ta clé (détection auto)'])
            self.menu.set_selected(l.index(avant) if avant in l else 0)
            if avant and avant not in l:
                self.sur.set_active(False)  # une autre clé : il faut le redire
            self.pret()
            return True

        def choisie(self):
            i = self.menu.get_selected()
            return self.cles[i] if i < len(self.cles) else None

        def pret(self):
            libre = not self.travail
            for x in (self.go, self.b_act, self.b_iso, self.sur):
                x.set_sensitive(libre)
            self.menu.set_sensitive(libre and bool(self.cles))
            self.stop.set_sensitive(not libre and not self.travail.stop)

        def dialogue(self, genre, titre, corps, ok='Compris', f=None, non=None):
            d = Gtk.Window(transient_for=self.w, modal=True, title=titre, resizable=False, default_width=480, css_classes=['foxcyan'])
            b = [bouton(ok, lambda: (d.close(), f and f()), 'b', 'p' if genre != 'averti' or not f else 'grave')]
            if non:
                b.insert(0, bouton(non, d.close))
            d.set_child(boite(True, 14, boite(False, 12, Gtk.Label(label={'averti': '!', 'mal': '✕', 'bien': '✓'}[genre], css_classes=['pastille', genre], valign=Gtk.Align.START), texte(titre, 'titre', hexpand=True)), texte(corps, max_width_chars=58), boite(False, 10, *b, halign=Gtk.Align.END), css_classes=['dia']))
            d.set_titlebar(Gtk.Box(visible=False))
            k = Gtk.EventControllerKey()
            k.connect('key-pressed', lambda _, v, *a: v == Gdk.KEY_Escape and (d.close() or True))
            d.add_controller(k)
            d.present()
            b[0].grab_focus()

        def demande(self):
            c = self.choisie()
            if not c:
                return self.dialogue('averti', 'Aucune clé USB détectée', 'Branche une clé USB de 16 Go minimum : elle sera détectée automatiquement.')
            if not self.iso and not self.infos:
                return self.dialogue('averti', 'Image manquante', 'os.foxcyan.fr ne répond pas. Vérifie ta connexion, ou choisis un fichier .iso local.')
            t = os.path.getsize(self.iso) if self.iso else self.infos['taille']
            if c['taille'] < t:
                return self.dialogue('averti', 'Clé USB trop petite', 'Cette clé (%s) est trop petite pour l’image FoxcyanOS (%s). Utilise une clé d’au moins 16 Go.' % (taille(c['taille']), taille(t)))
            if not self.sur.get_active():
                return self.dialogue('averti', 'Confirmation requise', 'Active le bouton de confirmation avant de lancer la création de ta clé USB.')
            self.dialogue('averti', 'Confirmer l’effacement', 'Tout ce qu’il y a sur « %s » (%s, %s) sera effacé pour de bon%s.' % (c['nom'], taille(c['taille']), c['disque'], ' : ' + ', '.join(c['etiquettes']) if c['etiquettes'] else ''), 'Oui, effacer', lambda: self.lance(c), 'Annuler')

        # -- travail
        def lance(self, cle):
            t = self.travail = Travail(lambda *a: GLib.idle_add(self.avance, *a))
            self.pret()
            self.avance(2 if self.iso else 1, 'C’est parti…', '', 0)
            self.aire.grab_focus()
            self.veille = self.inhibit(self.w, Gtk.ApplicationInhibitFlags.SUSPEND | Gtk.ApplicationInhibitFlags.LOGOUT, 'Création de la clé USB')
            iso = self.iso

            def court():
                try:
                    t.tout(self.u, cle, iso, False)
                    r = None
                except Arret:
                    r = 'arret'
                except Souci as e:
                    r = str(e)
                except Exception as e:
                    print(repr(e), file=sys.stderr)
                    r = 'Un problème inattendu : %s' % e
                GLib.idle_add(self.fini, r)
            threading.Thread(target=court, daemon=True).start()

        def etape(self, n):
            for i, p in enumerate(self.pas, 1):
                p.set_css_classes(['pas', *(['ici'] if i == n else ['fait'] if i < n else [])])
                p.set_label(('✓ ' if i < n else '') + p.get_label().replace('✓ ', ''))

        def avance(self, phase, titre, detail, f):
            self.phase = phase
            self.etape(min(3, phase))
            self.titre.set_label(titre)
            self.detail.set_label(detail)
            de, a = {1: (0, .4), 2: (.4, .5) if not self.iso else (0, .1), 3: (.5 if not self.iso else .1, .85), 4: (.85, 1)}[phase]
            v = de + (a - de) * min(1, max(0, f))
            self.barre.set_fraction(v)
            self.cent.set_label('%d %%' % (v * 100))

        def annule(self):
            if self.phase >= 3:
                self.dialogue('averti', 'Arrêter maintenant ?', 'La clé est déjà en partie écrite : elle ne démarrera pas tant que tu n’auras pas recommencé.', 'Arrêter', self.coupe, 'Continuer')
            else:
                self.coupe()

        def coupe(self):
            if self.travail:
                self.travail.stop = True
                self.stop.set_sensitive(False)
                self.titre.set_label('Annulation en cours…')

        def fini(self, mal):
            self.travail = None
            if self.veille:
                self.uninhibit(self.veille)
            entamee = self.phase >= 3
            self.voit_cles(True)
            self.pret()
            if mal is None:
                self.etape(4)
                self.barre.set_fraction(1)
                self.cent.set_label('100 %')
                self.titre.set_label('Terminé ! Ta clé USB FoxcyanOS est prête.')
                self.detail.set_label('Redémarre et choisis la clé (F12, F11, F8 ou Échap selon la marque).')
                self.dialogue('bien', 'Clé USB FoxcyanOS prête !', 'Elle a été relue, tout y est. L’image téléchargée a été supprimée de ton PC.\n\nLaisse la clé branchée, redémarre et ouvre le menu de démarrage (F12, F11, F8 ou Échap selon la marque), puis choisis la clé USB.' if not self.iso else 'Elle a été relue, tout y est.\n\nLaisse la clé branchée, redémarre et ouvre le menu de démarrage (F12, F11, F8 ou Échap selon la marque), puis choisis la clé USB.')
            else:
                self.etape(0)
                self.barre.set_fraction(0)
                self.cent.set_label('0 %')
                self.titre.set_label('Opération annulée.' if mal == 'arret' else 'Ça n’a pas marché.')
                self.detail.set_label('La clé est incomplète : refais-la avant de t’en servir.' if entamee and mal == 'arret' else 'Ce qui est déjà téléchargé est gardé pour le prochain essai.' if not self.iso else '')
                if mal != 'arret':
                    self.dialogue('mal', 'La clé n’est pas prête', mal, 'Fermer')
            self.sur.set_active(False)
            if not self.w.is_active():
                self.send_notification('fin', Gio.Notification.new('Ta clé FoxcyanOS est prête' if mal is None else 'La clé FoxcyanOS n’est pas prête'))

        def ferme(self, *_):
            if not self.travail:
                return False
            self.dialogue('averti', 'Opération en cours', 'La clé n’est pas finie. Es-tu sûr de vouloir quitter maintenant ?', 'Oui, quitter', lambda: (setattr(self.travail, 'stop', True) if self.travail else None, self.quit()), 'Rester')
            return True

        # -- jeu
        def dit_jeu(self):
            j = self.jeu
            v = j.etat != 'jeu' and j.choc <= 0
            self.jt.set_visible(v)
            self.js.set_visible(v)
            self.jt.set_css_classes(['jt', *(['record'] if j.etat == 'ko' and j.neuf_record else [])])
            self.jt.set_label('Saute !' if j.etat == 'pret' else 'Nouveau record !' if j.neuf_record else 'Attrapé !')
            self.js.set_label('Espace ou clic. Un appui court passe un chien, un appui long passe le berger.' if j.etat == 'pret' else '%d points · Record : %d — Espace ou clic pour rejouer' % (j.dist / 10, j.record))

        def saute(self):
            self.jeu.appuie()
            self.dit_jeu()
            if not self.anime and self.jeu.etat == 'jeu':
                self.anime, self.avant = True, None
                self.aire.add_tick_callback(self.image)

        def touche(self, _, v, *a):
            if v not in (Gdk.KEY_space, Gdk.KEY_Up, Gdk.KEY_Down) or not self.aire.has_focus():
                return False
            if v == Gdk.KEY_Down:
                self.jeu.bas = self.jeu.y < 0
            elif not self.jeu.touche:
                self.saute()
                self.jeu.touche = True
            return True

        def image(self, a, h):
            n = h.get_frame_time() / 1e6
            self.jeu.temps(n - (self.avant or n))
            self.avant = n
            a.queue_draw()
            self.anime = self.jeu.etat == 'jeu' or self.jeu.choc > 0
            if not self.anime:
                self.dit_jeu()
            return self.anime

    GLib.set_prgname('fr.foxcyan.cle')
    GLib.set_application_name('FoxcyanOS · Créateur de clé USB')
    return App()


def console(a):
    """foxcyanos-cle --liste, ou foxcyanos-cle --ecrire /dev/sdX [image.iso]"""
    u = disques()
    l = u.liste()
    if a[0] == '--liste':
        print('\n'.join('%s\t%s\t%s' % (c['disque'], taille(c['taille']), c['nom']) for c in l) or 'Aucune clé USB.')
        return 0
    c = next((c for c in l if len(a) > 1 and c['disque'] == a[1]), None)
    if not c:
        print('Cette clé n’est pas dans la liste : foxcyanos-cle --liste', file=sys.stderr)
        return 1
    if '--oui' not in a and input('Tout ce qu’il y a sur %s (%s) sera effacé. Écris « effacer » pour continuer : ' % (c['nom'], c['disque'])).strip() != 'effacer':
        return 1
    av = ['']

    def dit(p, t, d, f):
        if t != av[0]:
            print(('\n' if av[0] else '') + t)
            av[0] = t
        print('\r  %3d %%  %-60s' % (f * 100, d), end='', flush=True)
    try:
        Travail(dit).tout(u, c, next((x for x in a[2:] if not x.startswith('--')), None), '--garder' in a)
    except Souci as e:
        print('\n' + str(e), file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        print('\nArrêté.')
        return 1
    print('\nTa clé est prête.')
    return 0


if __name__ == '__main__':
    if os.geteuid() == 0 and not os.environ.get('FOXCYANOS_ESSAI'):
        sys.exit('Lance ce programme avec ton compte habituel, sans sudo.')
    if len(sys.argv) > 1 and sys.argv[1] in ('--liste', '--ecrire'):
        import gi
        sys.exit(console(sys.argv[1:]))
    if '--version' in sys.argv:
        print(VERSION)
        sys.exit(0)
    sys.exit(fenetre().run([sys.argv[0]]))
