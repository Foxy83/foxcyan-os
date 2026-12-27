#!/usr/bin/python3
"""Essai de MyRemote dans la machine de test : joue le site et l'appareil distant, sur le PC lui-même. Écrit ce qu'il reçoit."""
import hashlib, hmac, json, re, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import gi
for x in ("Gst", "GstWebRTC", "GstSdp"): gi.require_version(x, "1.0")
from gi.repository import GLib, Gst, GstSdp, GstWebRTC
PIN = sys.argv[1]; E = {"offre": None, "reponse": None, "demande": False, "images": 0, "taille": ""}
def dit(*a): print("ESSAI-REMOTE", *a, flush=True)
class Site(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):
        a = self.path.split("a=")[-1]; b = json.loads(self.rfile.read(int(self.headers["Content-Length"])) or b"{}"); r = {"ok": True}
        if a == "veille": r.update(relie=True, compte="Essai", pub="x", ice=[], appels=[{"appel": "a1", "depuis": "la machine de test", "etat": "attente", "reponse": None}] if b.get("actif") else []); E["demande"] = E["demande"] or bool(b.get("actif"))
        elif a == "offre": E["offre"] = b["sdp"]; GLib.idle_add(repond)
        elif a == "reponse": r["sdp"] = E["reponse"]
        elif a == "fin": dit("fin", b.get("motif"))
        d = json.dumps(r).encode(); self.send_response(200); self.send_header("Content-Length", str(len(d))); self.end_headers(); self.wfile.write(d)
fp = lambda s: re.search(r"a=fingerprint:sha-256 (\S+)", s, re.I)[1].upper()
Gst.init(None); p = Gst.Pipeline(); w = Gst.ElementFactory.make("webrtcbin", "w"); w.set_property("bundle-policy", 3); p.add(w)
def flux(_w, pad):
    if pad.direction != Gst.PadDirection.SRC: return
    v = "VP8" in pad.get_current_caps().to_string(); b = Gst.parse_bin_from_description("rtpvp8depay ! vp8dec ! videoconvert ! video/x-raw,format=GRAY8 ! appsink name=s emit-signals=true sync=false" if v else "rtpopusdepay ! opusdec ! fakesink sync=false", True)
    if v:
        def im(s):
            t = s.emit("pull-sample"); c = t.get_caps().get_structure(0); d = t.get_buffer().extract_dup(0, 200000); E["images"] += 1; n = "%dx%d" % (c.get_value("width"), c.get_value("height")); g = len(set(d[::97]))
            if n != E["taille"] or E["images"] % 60 == 0: dit("image", n, "gris différents", g, "reçues", E["images"]); E["taille"] = n
            return Gst.FlowReturn.OK
        b.get_by_name("s").connect("new-sample", im)
    p.add(b); b.sync_state_with_parent(); pad.link(b.get_static_pad("sink"))
def canal(_w, c):
    E["c"] = c; c.connect("on-message-string", lambda _c, t: GLib.idle_add(lambda: (recu(json.loads(t)), False)[1]))
def dis(**d): E["c"].emit("send-string", json.dumps(d))
def recu(d):
    if d["t"] == "defi":
        k = hashlib.pbkdf2_hmac("sha256", PIN.encode(), bytes.fromhex(d["sel"]), d["n"]); m = lambda q: hmac.new(k, (q + d["alea"] + "|" + fp(E["offre"]) + "|" + fp(E["reponse"])).encode(), hashlib.sha256).hexdigest(); E["m"] = m; dis(t="pin", preuve=m("client|"))
    elif d["t"] == "ok": dit("code accepté, le PC a prouvé son identité :", d["preuve"] == E["m"]("hote|")); GLib.timeout_add(6000, gestes)
    else: dit("reçu", json.dumps(d, ensure_ascii=False)[:300])
def gestes():
    G = [dict(t="m", x=.5, y=.35), dict(t="b", b=0, e=1), dict(t="b", b=0, e=0), dict(t="k", c="MetaLeft", e=1), dict(t="k", c="MetaLeft", e=0), 3, dict(t="txt", v="été"), 1, "PHOTO 20-remote-menu", 6, dict(t="k", c="Escape", e=1), dict(t="k", c="Escape", e=0), dict(t="colle", v="copié à distance"), 1, dict(t="copie"), 2, "PHOTO 21-remote-bulle", 5]
    def suite():
        for x in G:
            if isinstance(x, int): time.sleep(x)
            elif isinstance(x, str): dit("photo"); open(sys.argv[2], "w").write("ESSAI-" + x + "\n")
            else: GLib.idle_add(lambda x=x: (dis(**x), False)[1]); time.sleep(.15)
        dit("images reçues en tout", E["images"], E["taille"]); GLib.idle_add(B.quit)
    threading.Thread(target=suite, daemon=True).start(); return False
def repond():
    _, m = GstSdp.SDPMessage.new_from_text(E["offre"])
    def cree(q, _):
        q.wait(); r = q.get_reply(); w.emit("set-local-description", r.get_value("answer"), Gst.Promise.new())
    def pose(q, _): w.emit("create-answer", None, Gst.Promise.new_with_change_func(cree, None))
    w.emit("set-remote-description", GstWebRTC.WebRTCSessionDescription.new(GstWebRTC.WebRTCSDPType.OFFER, m), Gst.Promise.new_with_change_func(pose, None)); return False
def glace(*_):
    if w.get_property("ice-gathering-state") == GstWebRTC.WebRTCICEGatheringState.COMPLETE: E["reponse"] = w.get_property("local-description").sdp.as_text()
w.connect("pad-added", flux); w.connect("on-data-channel", canal); w.connect("notify::ice-gathering-state", lambda *_: GLib.idle_add(glace)); p.set_state(Gst.State.PLAYING)
threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 8377), Site).serve_forever, daemon=True).start()
B = GLib.MainLoop(); GLib.timeout_add_seconds(75, lambda: (dit("temps écoulé, images", E["images"]), B.quit())[0]); B.run()
