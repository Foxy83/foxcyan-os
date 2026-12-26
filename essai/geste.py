import json, socket, sys, time
s = socket.socket(socket.AF_UNIX); s.connect("qmp.sock"); f = s.makefile("rw")
def q(c, **a):
    f.write(json.dumps({"execute": c, "arguments": a}) + "\n"); f.flush()
    while True:
        r = json.loads(f.readline())
        if "return" in r or "error" in r: return r
f.readline(); q("qmp_capabilities")
def touche(*k): q("send-key", keys=[{"type": "qcode", "data": x} for x in k], **{"hold-time": 60}); time.sleep(.12)
g, v = sys.argv[1].split(",", 1)
if g in "cmd":
    x, y = map(int, v.split(","))
    q("input-send-event", events=[{"type": "abs", "data": {"axis": "x", "value": x * 32767 // 1600}}, {"type": "abs", "data": {"axis": "y", "value": y * 32767 // 900}}]); time.sleep(.3)
    if g == "m": sys.exit()
    for d in (True, False): q("input-send-event", events=[{"type": "btn", "data": {"down": d, "button": "right" if g == "d" else "left"}}]); time.sleep(.1)
elif g == "k": touche(*v.split("+"))
else:
    for x in v: touche({"-": "minus", " ": "spc"}.get(x, x))
