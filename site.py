"""Faux site pour les essais : les mêmes réponses que remote.foxcyan.fr, sans compte ni base de données."""
import json, os, sys, time, secrets
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
W = sys.argv[1]; P = {}; A = {}
PAGE = open(W + "/page.html", encoding="utf8").read()
class S(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def log_message(self, *a): pass
    def dit(self, d, c=200, t="application/json"):
        b = d if isinstance(d, bytes) else json.dumps(d).encode(); self.send_response(c); self.send_header("Content-Type", t); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
    def do_GET(self):
        p, _, q = self.path.partition("?"); q = dict(x.partition("=")[::2] for x in q.split("&") if x)
        if p == "/api.php":
            if q["a"] == "liste": return self.dit({"ok": True, "journal": [], "pcs": [{"pc": k, "nom": v["nom"], "sys": v["sys"], "version": v["version"], "etat": "pret" if v["actif"] and time.time() - v["vu"] < 25 else "ferme", "raison": "", "vu": 1, "masque": False} for k, v in P.items() if v["relie"]]})
            if q["a"] == "offre": x = A[q["appel"]]; return self.dit({"ok": True, "etat": x["etat"], "motif": x["motif"], "sdp": x["offre"]})
        if p in ("/", "/index.php"): return self.dit(PAGE.encode(), t="text/html; charset=utf-8")
        f = W + os.path.normpath(p)
        if os.path.isfile(f): return self.dit(open(f, "rb").read(), t={"js": "text/javascript", "css": "text/css", "svg": "image/svg+xml"}.get(f.rsplit(".", 1)[-1], "application/octet-stream"))
        self.dit({"ok": False}, 404)
    def do_POST(self):
        b = json.loads(self.rfile.read(int(self.headers.get("Content-Length") or 0)) or b"{}"); p, _, q = self.path.partition("?"); a = q.partition("=")[2]
        if p == "/hote.php":
            if a == "code": k = secrets.token_hex(32); c = "ABCD2345"; P[secrets.token_hex(8)] = {"cle": k, "code": c, "nom": b["nom"], "sys": b["sys"], "version": b["version"], "actif": False, "relie": False, "vu": time.time()}; return self.dit({"ok": True, "cle": k, "code": c, "fin": 900})
            n = next((k for k, v in P.items() if v["cle"] == self.headers.get("X-Foxcyan-Cle")), None)
            if not n: return self.dit({"ok": False, "error": "delie", "message": "Ce PC n’est plus relié."}, 401)
            v = P[n]
            if a == "veille": v.update(vu=time.time(), actif=bool(b.get("actif")) and v["relie"]); return self.dit({"ok": True, "relie": v["relie"], "compte": "Essai" if v["relie"] else None, "pub": n, "ice": [], "appels": [{"appel": k, "depuis": "un PC Windows", "etat": x["etat"], "reponse": x["reponse"]} for k, x in A.items() if x["pc"] == n and x["etat"] != "fini"] if v["actif"] else []})
            if a == "oublie": P.pop(n); return self.dit({"ok": True})
            x = A.get(b.get("appel"))
            if not x or x["etat"] == "fini": return self.dit({"ok": False, "error": "fini"}, 404)
            if a == "offre": x["offre"] = b["sdp"]
            elif a == "reponse": return self.dit({"ok": True, "sdp": x["reponse"]})
            elif a == "ouvert": x["etat"] = "ouvert"
            elif a == "fin": x.update(etat="fini", motif=b.get("motif", ""))
            return self.dit({"ok": True})
        if a == "lie":
            v = next((v for v in P.values() if v["code"] == b["code"].replace(" ", "") and not v["relie"]), None)
            if not v: return self.dit({"ok": False, "error": "code", "message": "Ce code n’est pas bon."}, 404)
            v["relie"] = True; return self.dit({"ok": True, "nom": v["nom"]})
        if a == "appel": k = secrets.token_hex(12); A[k] = {"pc": b["pc"], "etat": "attente", "motif": "", "offre": None, "reponse": None}; return self.dit({"ok": True, "appel": k, "ice": []})
        if a == "reponse": A[b["appel"]]["reponse"] = b["sdp"]
        if a == "fin" and b["appel"] in A: A[b["appel"]].update(etat="fini", motif="parti")
        self.dit({"ok": True})
ThreadingHTTPServer(("0.0.0.0", 8377), S).serve_forever()
