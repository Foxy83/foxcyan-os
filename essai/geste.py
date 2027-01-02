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
def va(x, y): q("input-send-event", events=[{"type": "abs", "data": {"axis": "x", "value": x * 32767 // 1600}}, {"type": "abs", "data": {"axis": "y", "value": y * 32767 // 900}}])
def bouton(b): q("input-send-event", events=[{"type": "btn", "data": {"down": b, "button": "left"}}])
def ctrl(b): q("input-send-event", events=[{"type": "key", "data": {"down": b, "key": {"type": "qcode", "data": "ctrl"}}}])
if g in "apbr":  # a : Ctrl et clic tenus ; p : clic tenu ; b : glisse, tout doucement, du premier au second point ; r : relâche tout
    if g in "ap":
        x, y = map(int, v.split(",")); va(x, y); time.sleep(.3)
        if g == "a": ctrl(True); time.sleep(.1)
        bouton(True); time.sleep(.2)
    elif g == "b":
        x0, y0, x, y = map(int, v.split(","))
        for k in range(1, 21): va(x0 + (x - x0) * k // 20, y0 + (y - y0) * k // 20); time.sleep(.03)
        time.sleep(.3)
    else: bouton(False); time.sleep(.1); ctrl(False)
    sys.exit()
if g in "cmd":
    x, y = map(int, v.split(","))
    q("input-send-event", events=[{"type": "abs", "data": {"axis": "x", "value": x * 32767 // 1600}}, {"type": "abs", "data": {"axis": "y", "value": y * 32767 // 900}}]); time.sleep(.3)
    if g == "m": sys.exit()
    for d in (True, False): q("input-send-event", events=[{"type": "btn", "data": {"down": d, "button": "right" if g == "d" else "left"}}]); time.sleep(.1)
elif g == "k": touche(*v.split("+"))
else:
    for x in v: touche({"-": "minus", " ": "spc"}.get(x, x))
