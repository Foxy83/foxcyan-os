/* Le cube de MyBuild : l'icône de l'application se construit bloc par bloc, au rythme de la fabrication. */
'use strict';
const Cube = (() => {
  const N = 9, P = 3, doux = k => k < 0 ? 0 : k > 1 ? 1 : k * k * (3 - 2 * k), elan = k => { k = Math.min(1, Math.max(0, k)); return 1 - Math.pow(1 - k, 4); }, hasard = i => { const v = Math.sin(i * 127.1 + 74.7) * 43758.5453; return v - Math.floor(v); };
  return (cv, src) => {
    const x = cv.getContext('2d'), calme = matchMedia('(prefers-reduced-motion:reduce)').matches; let but = 0, fait = 0, fini = 0, mort = false, avant = performance.now(), tours = 0, couleurs = [], image = null, moy = [0, 229, 255], ondes = [];
    const blocs = []; for (let i = 0; i < N; i++) for (let j = 0; j < N; j++) for (let k = 0; k < P; k++) blocs.push({ i, j, k, a: hasard(i * 81 + j * 9 + k) * 6.283, h: hasard(i * 7 + j * 31 + k * 3) * 2 - 1, d: 3.2 + hasard(i + j * 13 + k * 5) * 3.4, r: 0 });
    /* de bas en haut, et de l'arrière vers l'avant */
    [...blocs].sort((a, b) => (b.j - a.j) * 3 + (b.k - a.k) * 1.2 + (hasard(a.i * 5 + a.j) - hasard(b.i * 5 + b.j)) * 5).forEach((b, n) => { b.r = n / blocs.length; });
    const im = new Image(); im.onload = () => { const c = document.createElement('canvas'); c.width = c.height = N; const q = c.getContext('2d', { willReadFrequently: true }), m = Math.max(im.width, im.height) || 1; q.imageSmoothingQuality = 'high'; q.drawImage(im, (N - im.width / m * N) / 2, (N - im.height / m * N) / 2, im.width / m * N, im.height / m * N); try { const d = q.getImageData(0, 0, N, N).data; let r = 0, v = 0, b = 0, t = 0; for (let i = 0; i < N * N; i++) { const a = d[i * 4 + 3] / 255; couleurs[i] = [d[i * 4], d[i * 4 + 1], d[i * 4 + 2], a]; r += d[i * 4] * a; v += d[i * 4 + 1] * a; b += d[i * 4 + 2] * a; t += a; } if (t) moy = [r / t, v / t, b / t]; } catch (e) {} image = im; }; if (src) im.src = src;
    const teinte = (c, l) => `rgb(${c.map(v => Math.max(0, Math.min(255, Math.round(v * l)))).join()})`;
    function dessine(t) {
      if (mort) return; requestAnimationFrame(dessine); const dt = Math.min(0.05, (t - avant) / 1000); avant = t; tours += dt;
      const L = cv.clientWidth, H = cv.clientHeight, D = Math.min(2, devicePixelRatio || 1); if (!L || !H) return; if (cv.width !== Math.round(L * D) || cv.height !== Math.round(H * D)) { cv.width = Math.round(L * D); cv.height = Math.round(H * D); }
      fait += (but - fait) * Math.min(1, dt * 3.2); if (but >= 1 && fait > 0.985 && !fini) { fini = tours; for (let i = 0; i < 3; i++) ondes.push(tours + i * 0.16); }
      x.setTransform(D, 0, 0, D, 0, 0); x.clearRect(0, 0, L, H); const cx = L / 2, cy = H / 2, u = Math.min(L, H) * 0.056, f = fini ? tours - fini : 0, face = fini ? doux(f / 0.9) : 0, ray = (calme ? 0.5 : Math.sin(tours * 0.7) * 0.75) * (1 - face), tang = (0.42 + Math.sin(tours * 0.5) * 0.08) * (1 - face), sa = Math.sin(ray), ca = Math.cos(ray), sb = Math.sin(tang), cb = Math.cos(tang), foyer = 34;
      const proj = (X, Y, Z) => { const x1 = X * ca + Z * sa, z1 = -X * sa + Z * ca, y1 = Y * cb - z1 * sb, z2 = Y * sb + z1 * cb, s = foyer / (foyer + z2); return [cx + x1 * u * s, cy + y1 * u * s, z2]; };
      const g = x.createRadialGradient(cx, cy, 0, cx, cy, Math.min(L, H) * 0.6); g.addColorStop(0, `rgba(0,229,255,${0.1 + fait * 0.14 + (fini ? Math.max(0, 0.5 - f) : 0)})`); g.addColorStop(1, 'rgba(0,229,255,0)'); x.fillStyle = g; x.fillRect(0, 0, L, H);
      /* le socle */
      x.save(); x.globalAlpha = 1 - face; x.strokeStyle = 'rgba(0,229,255,.3)'; x.lineWidth = 1; for (let i = -8; i <= 8; i += 2) for (const v of [0, 1]) { const a = v ? proj(i, 5.6, -8) : proj(-8, 5.6, i), b = v ? proj(i, 5.6, 8) : proj(8, 5.6, i); x.globalAlpha = (1 - face) * (0.55 - Math.abs(i) * 0.06); x.beginPath(); x.moveTo(a[0], a[1]); x.lineTo(b[0], b[1]); x.stroke(); } x.restore();
      const liste = [];
      for (const b of blocs) {
        const q = (fait * 1.06 - b.r * 0.94) / 0.075, e = elan(q); if (q <= -1.6 && !calme) continue; const loin = 1 - (calme ? (q > 0 ? 1 : 0) : e), t2 = tours * 1.4 + b.a; let X = b.i - (N - 1) / 2, Y = b.j - (N - 1) / 2, Z = (b.k - (P - 1) / 2) * 1; if (calme && q <= 0) continue;
        X += Math.cos(t2) * b.d * loin * 1.9; Z += Math.sin(t2) * b.d * loin * 1.9; Y += (b.h * 5 - 1) * loin; const c = couleurs[b.j * N + b.i] || [0, 229, 255, 0.9], vide = c[3] < 0.35; if (vide && couleurs.length && loin < 0.02) { if (fini) continue; }
        const app = Math.max(0, Math.min(1, q <= 0 ? 1 + q / 1.6 : 1)); liste.push({ X, Y, Z, z: proj(X, Y, Z)[2], c: vide ? [10, 52, 64] : b.k === 0 ? c : [moy[0] * 0.5, moy[1] * 0.5 + 12, moy[2] * 0.5 + 18], a: app * (vide ? 0.4 : 1), t: 0.5 * (0.35 + 0.61 * (1 - loin)), neuf: q > 0.4 && q < 2.6 ? 1 - Math.abs(q - 1.2) / 1.5 : 0 });
      }
      liste.sort((a, b) => b.z - a.z); const net = fini ? doux((f - 0.75) / 0.5) : 0; x.globalAlpha = 1 - net;
      if (net < 1) for (const b of liste) {
        const { X, Y, Z, t: d } = b, s = (a, e, i) => proj(X + a * d, Y + e * d, Z + i * d), q = (l, k) => { x.fillStyle = teinte(b.c.map(v => v + (255 - v) * Math.max(0, b.neuf) * 0.8), k); x.beginPath(); l.forEach((p, i) => x[i ? 'lineTo' : 'moveTo'](p[0], p[1])); x.closePath(); x.fill(); }; x.globalAlpha = b.a * (1 - net);
        if (sb > 0.01) q([s(-1, -1, -1), s(1, -1, -1), s(1, -1, 1), s(-1, -1, 1)], 1.25); if (sa > 0.01) q([s(-1, -1, -1), s(-1, -1, 1), s(-1, 1, 1), s(-1, 1, -1)], 0.62); if (sa < -0.01) q([s(1, -1, -1), s(1, -1, 1), s(1, 1, 1), s(1, 1, -1)], 0.62); q([s(-1, -1, -1), s(1, -1, -1), s(1, 1, -1), s(-1, 1, -1)], 1);
      }
      x.globalAlpha = 1;
      if (net > 0) { const cote = u * N * (1 + 0.06 * Math.sin(Math.min(1, (f - 0.75) * 1.6) * Math.PI)); x.globalAlpha = net; if (image) { const m = Math.max(image.width, image.height); x.save(); x.shadowColor = 'rgba(0,229,255,.55)'; x.shadowBlur = 34; x.imageSmoothingQuality = 'high'; x.drawImage(image, cx - image.width / m * cote / 2, cy - image.height / m * cote / 2, image.width / m * cote, image.height / m * cote); x.restore(); } x.globalAlpha = 1; }
      ondes = ondes.filter(o => tours - o < 1.5); for (const o of ondes) { const k = (tours - o) / 1.5; if (k < 0) continue; x.strokeStyle = `rgba(0,229,255,${(1 - k) * 0.7})`; x.lineWidth = 3 * (1 - k) + 0.5; x.beginPath(); x.arc(cx, cy, u * 4 + elan(k) * Math.min(L, H) * 0.5, 0, 6.2832); x.stroke(); }
    }
    requestAnimationFrame(dessine);
    return { va(k) { but = Math.max(but, Math.min(1, k)); }, libre(k) { but = k; }, recommence() { but = fait = fini = 0; ondes = []; }, stop() { mort = true; }, get fini() { return fini && tours - fini > 1.3; } };
  };
})();
