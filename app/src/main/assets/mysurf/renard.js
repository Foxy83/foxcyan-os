/* Le renard et le berger : jeu de MySurf. Un tap saute un chien, un appui long saute le berger. Le moteur sert aussi à la démonstration du site. */
(function (R) {
  'use strict';
  var PAL = { c: '#00e5ff', d: '#0089a3', w: '#eafcff', k: '#02141a', g: '#7fb4c1', b: '#3d7482', s: '#bfe9f1' };
  var F0 = ['..............c...c..', '..............cc.cc..', '.ddd..........ccccc..', 'wdccd.........cckccc.', 'wwdcccd......cccccccc', '.wdcccccccccccccccwwk', '..dcccccccccccccccw..', '....ccccccccccccww...', '....cccccccccccww....', '....cccccccccccw.....'];
  var RENARD = [F0.concat(['...cc.cc....cc.cc....', '..cc...cc..cc...cc...', '..d.....d..d.....d...']), F0.concat(['....cccc....cccc.....', '....cc.cc...cc.cc....', '.....d..d....d..d....'])], SAUT = F0.concat(['..ccc......cccc......', '.dd...........dd.....', '.....................']), KO = F0.slice(); KO[3] = 'wdccd.........cwkwcc.'; KO = KO.concat(RENARD[0].slice(10));
  var D0 = ['ww..............', 'www.b..........w', 'bwwbbb........bw', 'bkbbbbb......bb.', 'wwwbbbbbbbbbbbb.', 'kwwwbbbbbbbbbbb.', '..wwwbbbbbbbbb..', '...wwwbbbbbbbw..'];
  var CHIEN = [D0.concat(['...ww.bb..bb.ww.', '..ww...bb.b...w.', '..w.....b.w...w.']), D0.concat(['....wwbb..bbww..', '....w.bb..bb.w..', '....w..b...b.w..'])];
  var BERGER = ['.www.......', 'ww.w..bbbb.', 'w..w.bbbbbb', '...w.gssssg', '...w..sksk.', '...w..ssss.', '...w..wwww.', '...w.bgggb.', '...wbbgggbb', '...wsbggbbb', '...ws.gggbb', '...w..gggbb', '...w.ggggbb', '...w.ggggb.', '...w.bbbbb.', '...w.ggggg.', '...w.ggggg.', '...w.ggggg.', '...w.ggggg.', '...w.gg.gg.', '...w.gg.gg.', '...w.gg.gg.', '...w.bb.bb.', '...w.bb.bb.', '...wbbbbbb.'];
  var MOUTON = ['..wwwww..', '.wwwwwwwg', 'wwwwwwwgk', 'wwwwwwwgg', '.wwwwwww.', '..g..g...'];
  function lutin(l) { var c = document.createElement('canvas'), x; c.width = Math.max.apply(null, l.map(function (r) { return r.length; })); c.height = l.length; x = c.getContext('2d'); l.forEach(function (r, y) { for (var i = 0; i < r.length; i++) if (PAL[r[i]]) { x.fillStyle = PAL[r[i]]; x.fillRect(i, y, 1, 1); } }); c.l = l; return c; }
  var CH = { '0': '757', '1': '262', '2': '727', '3': '727', '4': '571', '5': '757' };
  R.Renard = function (cv, o) {
    o = o || {}; var g = cv.getContext('2d', { alpha: false }), H = 112, W = 320, SOL = 96, S = { r: RENARD.map(lutin), saut: lutin(SAUT), ko: lutin(KO), c: CHIEN.map(lutin), b: lutin(BERGER), m: lutin(MOUTON) }, J, raf = 0, avant = 0, reste = 0, touche = false, etat = 'pret', record = o.record || 0, coll = null, son = null;
    var etoiles = Array.from({ length: 40 }, function (_, i) { return [(i * 83) % 640, (i * 37) % 52 + 4, i % 4 ? .35 : .8]; });
    function neuf() { J = { x: 0, y: 0, v: 0, vit: 100, dist: 0, obs: [], pro: 130, t: 0, part: [], mou: [{ x: 120, y: 74 }, { x: 260, y: 70 }], tenu: 0, choc: 0, pal: 0, flash: 0 }; }
    function taille() { var r = cv.getBoundingClientRect(); if (!r.width) return; W = Math.max(200, Math.min(560, Math.round(H * r.width / r.height))); if (cv.width !== W || cv.height !== H) { cv.width = W; cv.height = H; } g.imageSmoothingEnabled = false; }
    function bip(f, d, v, f2) { if (o.muet || o.demo) return; try { son = son || new (R.AudioContext || R.webkitAudioContext)(); var a = son.createOscillator(), b = son.createGain(), t = son.currentTime; a.type = 'square'; a.frequency.setValueAtTime(f, t); if (f2) a.frequency.exponentialRampToValueAtTime(f2, t + d); b.gain.setValueAtTime(v || .035, t); b.gain.exponentialRampToValueAtTime(.0001, t + d); a.connect(b); b.connect(son.destination); a.start(t); a.stop(t + d); } catch (e) {} }
    function saute() { if (etat === 'pret' || etat === 'ko') return part(); if (etat === 'jeu' && J.y >= 0) { J.v = -196; J.tenu = .24; touche = true; bip(330, .11, .03, 620); poudre(5); } }
    function part() { if (etat === 'ko' && J.choc > 0) return; neuf(); etat = 'jeu'; J.v = -196; J.tenu = 0; bip(330, .11, .03, 620); if (o.surEtat) o.surEtat('jeu'); lance(); }
    function poudre(n) { for (var i = 0; i < n; i++) J.part.push({ x: 30 + Math.random() * 12, y: SOL - 1, vx: -30 - Math.random() * 50, vy: -Math.random() * 40, t: .4 }); }
    function pousse() { // un chien, deux chiens, ou le berger ; il faut toujours la place de retomber
      var n = J.dist / 10, a = Math.random(), k = n > 120 && a < .36 ? 'b' : n > 260 && a > .72 ? 'cc' : 'c', x = J.x + W + 20; J.obs.push({ k: k === 'b' ? 'b' : 'c', x: x, p: k === 'b' ? 0 : 14 + Math.random() * 16 }); if (k === 'cc') J.obs.push({ k: 'c', x: x + 19, p: J.obs[J.obs.length - 1].p }); J.pro = J.x + J.vit * (1 + Math.random() * .9) + (k === 'b' ? 40 : 12);
    }
    function pas(d) {
      J.t += d; if (etat !== 'jeu') { if (J.choc > 0) J.choc -= d; J.part.forEach(function (p) { p.t -= d; }); return; }
      J.vit = Math.min(250, 100 + J.dist * .018); J.x += J.vit * d; J.dist += J.vit * d; var av = Math.floor((J.dist - J.vit * d) / 1000), ap = Math.floor(J.dist / 1000); if (ap > av) { J.flash = .9; bip(620, .08); setTimeout(function () { bip(930, .14); }, 90); } if (J.flash > 0) J.flash -= d;
      if (J.x > J.pro) pousse(); if (o.demo) cerveau();
      if (touche && J.tenu > 0 && J.v < 0) { J.tenu -= d; J.v += 300 * d; } else J.v += (J.bas ? 2100 : 860) * d; J.y += J.v * d; if (J.y >= 0) { if (J.v > 120) poudre(4); J.y = 0; J.v = 0; J.bas = false; }
      J.obs.forEach(function (b) { b.x -= b.p * d; }); J.obs = J.obs.filter(function (b) { return b.x > J.x - 30; }); J.part.forEach(function (p) { p.x += p.vx * d; p.y += p.vy * d; p.vy += 160 * d; p.t -= d; }); J.part = J.part.filter(function (p) { return p.t > 0; });
      var fx = 22, fy = SOL - 13 + J.y; for (var i = 0; i < J.obs.length; i++) { var b = J.obs[i], s = b.k === 'b' ? S.b : S.c[0], bx = b.x - J.x; if (bx < fx + 21 && bx + s.width > fx && touchent(S.r[0].l, fx, fy, s.l, bx, SOL - s.height)) return perdu(); }
    }
    function touchent(a, ax, ay, b, bx, by) { bx = Math.round(bx - ax); by = Math.round(by - ay); var n = 0, x, y, r, q; for (y = Math.max(0, by); y < Math.min(10, by + b.length); y++) { r = a[y]; q = b[y - by]; if (!r || !q) continue; for (x = Math.max(2, bx); x < Math.min(r.length, bx + q.length); x++) if (r[x] && r[x] !== '.' && q[x - bx] && q[x - bx] !== '.' && ++n > 3) return true; } return false; }
    function cerveau() { var b = J.obs.filter(function (x) { return x.x - J.x > 24; })[0]; if (!b) return; var d = b.x - J.x - 43, l = b.k === 'b'; if (J.y >= 0 && d < (J.vit + b.p) * (l ? .19 : .12)) { J.v = -196; J.tenu = l ? .24 : .05; touche = true; } }
    function perdu() { etat = 'ko'; J.choc = .45; bip(210, .3, .05, 70); var s = score(), neuf2 = s > record; if (neuf2) record = s; if (o.demo) { setTimeout(function () { if (etat === 'ko') { J.choc = 0; part(); } }, 900); return; } if (o.surFin) o.surFin(s, neuf2, record); }
    function score() { return Math.floor(J.dist / 10); }
    function chiffres(n, x, y, c) { var F = { 0: 31599, 1: 11415, 2: 29671, 3: 29647, 4: 23497, 5: 31183, 6: 31215, 7: 29257, 8: 31727, 9: 31695 }, s = String(n).padStart(5, '0'); g.fillStyle = c; for (var i = 0; i < s.length; i++) for (var b = 0; b < 15; b++) if (F[s[i]] >> (14 - b) & 1) g.fillRect(x + i * 5 + b % 3, y + (b / 3 | 0), 1, 1); }
    function colline(y, a, f, v, c) { g.fillStyle = c; for (var x = 0; x < W; x += 2) { var u = (x + J.x * v) * f, h = Math.round(Math.sin(u) * a + Math.sin(u * 2.3 + 1) * a * .45); g.fillRect(x, y + h, 2, H); } }
    function dessine() {
      var n = score(), nuit = Math.floor(n / 500) % 2, x, i; g.save(); if (J.choc > 0) g.translate((Math.random() - .5) * 4 * J.choc, (Math.random() - .5) * 4 * J.choc);
      g.fillStyle = nuit ? '#010508' : '#03151b'; g.fillRect(-4, -4, W + 8, H + 8); g.fillStyle = '#eafcff'; etoiles.forEach(function (e) { var sx = ((e[0] - J.x * .03) % 640 + 640) % 640; if (sx < W) { g.globalAlpha = e[2] * (nuit ? 1 : .5); g.fillRect(sx | 0, e[1], 1, 1); } }); g.globalAlpha = 1;
      var lx = W * .78 | 0; g.fillStyle = nuit ? '#bfe9f1' : '#00e5ff'; for (i = -9; i <= 9; i++) { x = Math.round(Math.sqrt(81 - i * i)); g.fillRect(lx - x, 27 + i, x * 2, 1); } if (nuit) { g.fillStyle = '#010508'; for (i = -8; i <= 8; i++) { x = Math.round(Math.sqrt(64 - i * i)); g.fillRect(lx + 5 - x, 24 + i, x * 2, 1); } }
      colline(70, 8, .021, .08, nuit ? '#03222b' : '#063642'); colline(82, 5, .034, .22, nuit ? '#021920' : '#04262f');
      J.mou.forEach(function (m, k) { var mx = m.x - J.x * .22; if (mx < -12) { m.x += W + 60 + k * 50; } else { g.globalAlpha = .4; g.drawImage(S.m, mx | 0, 74 + k * 4); g.globalAlpha = 1; } });
      g.fillStyle = '#020d11'; g.fillRect(-4, SOL, W + 8, 40); g.fillStyle = '#00e5ff'; g.fillRect(-4, SOL, W + 8, 1); g.fillStyle = '#0c5563'; for (i = 0; i < 40; i++) { x = ((i * 47 - J.x) % (40 * 47) + 40 * 47) % (40 * 47); if (x < W) { g.fillRect(x | 0, SOL + 3 + (i * 7) % 11, 2 + i % 4, 1); if (i % 3 === 0) { g.fillRect(x + 9 | 0, SOL - 2, 1, 2); g.fillRect(x + 11 | 0, SOL - 3, 1, 3); } } }
      J.obs.forEach(function (b) { var s = b.k === 'b' ? S.b : S.c[(J.t * 9 | 0) % 2]; g.drawImage(s, Math.round(b.x - J.x), SOL - s.height + (b.k === 'b' && etat === 'jeu' ? (J.t * 5 | 0) % 2 * -1 + 1 : 0)); });
      g.fillStyle = '#5fc3d3'; J.part.forEach(function (p) { if (p.t > 0) g.fillRect(p.x | 0, p.y | 0, 1, 1); });
      g.drawImage(etat === 'ko' ? S.ko : J.y < 0 ? S.saut : S.r[etat === 'jeu' ? (J.t * 11 | 0) % 2 : 0], 22, Math.round(SOL - 13 + J.y)); g.restore();
      if (!o.sansScore) { if (record) { chiffres(record, W - 62, 5, '#5f97a3'); } if (!(J.flash > 0 && (J.flash * 8 | 0) % 2)) chiffres(n, W - 30, 5, '#eafcff'); }
    }
    function boucle(t) { raf = 0; var d = Math.min(.05, (t - avant) / 1000 || 0); avant = t; reste += d; while (reste > 1 / 120) { pas(1 / 120); reste -= 1 / 120; } dessine(); if (etat === 'jeu' || J.choc > 0) raf = requestAnimationFrame(boucle); else dessine(); }
    function lance() { if (!raf) { avant = performance.now(); raf = requestAnimationFrame(boucle); } }
    neuf(); if (o.graine) { J.obs.push({ k: 'c', x: 120, p: 0 }, { k: 'b', x: 210, p: 0 }); } taille(); dessine(); new ResizeObserver(function () { taille(); if (!raf) dessine(); }).observe(cv); document.addEventListener('visibilitychange', function () { if (document.hidden) { cancelAnimationFrame(raf); raf = 0; } else if (etat === 'jeu') lance(); });
    return { appuie: function () { saute(); }, relache: function () { touche = false; }, descend: function () { if (etat === 'jeu' && J.y < 0) J.bas = true; }, part: part, arret: function () { cancelAnimationFrame(raf); raf = 0; }, reprend: function () { if (etat === 'jeu') lance(); }, etat: function () { return etat; }, record: function (n) { record = Math.max(record, n); if (!raf) dessine(); return record; }, muet: function (m) { o.muet = m; }, _: function () { return J; } };
  };
})(window);
