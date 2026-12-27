/* Foxcyan Code — Capture : une belle image de ton code, aux couleurs Foxcyan.
   FxCodeShot.open({ monaco, text, lang, title, tabSize, save(blob, nom) → Promise, toast(texte, erreur) })
   MySurf s'en sert aussi dans son code source, avec copy(blob), down(blob, nom) et saveLabel. */
(function () {
  'use strict';

  var THEMES = [
    { id: 'foxcyan', name: 'Foxcyan', stops: ['#00e1ef', '#00a6b4', '#043c46'] },
    { id: 'abysse', name: 'Abysse', stops: ['#0a3b47', '#062530', '#020d12'] },
    { id: 'aurore', name: 'Aurore', stops: ['#3ff7f2', '#4f8dff', '#7a4dff'] },
    { id: 'lagon', name: 'Lagon', stops: ['#9bfff0', '#2fd1c1', '#0a7f86'] },
    { id: 'neon', name: 'Néon', stops: ['#00f0ff', '#7b5cff', '#ff3dbd'] },
    { id: 'braise', name: 'Braise', stops: ['#ffcf70', '#ff7a59', '#c2185b'] },
    { id: 'graphite', name: 'Graphite', stops: ['#27363c', '#141e22', '#080d10'] }
  ];
  var PAL = {
    dark: { card: '#071116', bar: '#0b1a20', border: 'rgba(0,255,255,.28)', text: '#e3f6f8', muted: '#5f7f88', gutter: '#3b5a62',
      keyword: '#4ff3f0', string: '#a8e6a1', number: '#ffb86b', comment: '#5f7f88', type: '#7cc7ff', tag: '#4ff3f0', attr: '#9ad7ff', delim: '#a7c4ca', variable: '#eafcff', regexp: '#ff9ecf', fn: '#ffe08a', meta: '#c3a6ff' },
    light: { card: '#f7fcfd', bar: '#eaf4f6', border: 'rgba(0,120,130,.25)', text: '#0b2228', muted: '#7a8f94', gutter: '#9fb3b8',
      keyword: '#0091a8', string: '#2e7d32', number: '#c25e00', comment: '#7a8f94', type: '#1565c0', tag: '#00838f', attr: '#1b6fa8', delim: '#55707a', variable: '#0b2228', regexp: '#ad1457', fn: '#8a6d00', meta: '#6a3fbf' }
  };
  var FONT = "'Cascadia Code','Fira Code','JetBrains Mono',Consolas,'Courier New',monospace";
  var UIF = "Roboto,'Segoe UI',system-ui,sans-serif";

  function colorFor(type, p, text) {
    var t = type || '';
    if (/comment/.test(t)) return [p.comment, true];
    if (/^(string|attribute\.value)/.test(t)) return [p.string];
    if (/^(number|constant)/.test(t)) return [p.number];
    if (/^regexp/.test(t)) return [p.regexp];
    if (/^keyword/.test(t)) return [p.keyword];
    if (/^(metatag|meta)/.test(t)) return [p.meta];
    if (/^tag/.test(t)) return [p.tag];
    if (/^attribute\.name/.test(t)) return [p.attr];
    if (/^type/.test(t)) return [p.type];
    if (/^(delimiter|operator)/.test(t)) return [p.delim];
    if (/^variable/.test(t)) return [p.variable];
    return [p.text];
  }

  function el(tag, attrs, kids) {
    var n = document.createElement(tag);
    for (var k in attrs || {}) {
      if (k === 'text') n.textContent = attrs[k];
      else if (k.slice(0, 2) === 'on') n.addEventListener(k.slice(2), attrs[k]);
      else if (k === 'class') n.className = attrs[k];
      else if (attrs[k] !== false && attrs[k] != null) n.setAttribute(k, attrs[k] === true ? '' : attrs[k]);
    }
    (kids || []).forEach(function (c) { if (c) n.appendChild(typeof c === 'string' ? document.createTextNode(c) : c); });
    return n;
  }

  // retire l'indentation commune (pratique pour une sélection au milieu d'un fichier)
  function dedent(lines) {
    var min = Infinity;
    lines.forEach(function (l) { if (l.trim()) min = Math.min(min, /^ */.exec(l)[0].length); });
    if (!isFinite(min) || !min) return lines;
    return lines.map(function (l) { return l.slice(min); });
  }

  function render(canvas, o, scale) {
    var monaco = o.monaco, p = PAL[o.dark ? 'dark' : 'light'];
    var raw = o.text.replace(/\r\n?/g, '\n').replace(/\t/g, ' '.repeat(o.tabSize || 4));
    var lines = dedent(raw.split('\n'));
    while (lines.length > 1 && !lines[lines.length - 1].trim()) lines.pop();
    while (lines.length > 1 && !lines[0].trim()) lines.shift();
    if (lines.length > 400) lines = lines.slice(0, 400);
    var tokens = null;
    try { tokens = monaco.editor.tokenize(lines.join('\n'), o.lang); } catch (e) { tokens = null; }

    var ctx = canvas.getContext('2d');
    var fs = o.fontSize || 15, lh = Math.round(fs * 1.65);
    ctx.font = fs + 'px ' + FONT;
    var cw = ctx.measureText('MMMMMMMMMM').width / 10;
    var cols = lines.reduce(function (m, l) { return Math.max(m, l.length); }, 0);
    var gut = o.numbers ? (String(lines.length).length * cw + 22) : 0;
    var inX = 22, inY = 18, barH = 42;
    var codeW = Math.max(cols * cw, 220);
    var cardW = Math.ceil(inX * 2 + gut + codeW), cardH = Math.ceil(barH + inY * 2 + lines.length * lh - 6);
    var pad = o.padding;
    var W = cardW + pad * 2, H = cardH + pad * 2;
    canvas.width = Math.round(W * scale); canvas.height = Math.round(H * scale);
    canvas.style.aspectRatio = W + ' / ' + H;
    ctx = canvas.getContext('2d');
    ctx.setTransform(scale, 0, 0, scale, 0, 0);
    ctx.clearRect(0, 0, W, H);

    // fond
    if (o.background) {
      var th = THEMES.filter(function (t) { return t.id === o.theme; })[0] || THEMES[0];
      var g = ctx.createLinearGradient(0, 0, W, H);
      th.stops.forEach(function (c, i) { g.addColorStop(i / (th.stops.length - 1), c); });
      ctx.fillStyle = g; ctx.fillRect(0, 0, W, H);
      var rg = ctx.createRadialGradient(W * 0.15, H * 0.1, 0, W * 0.15, H * 0.1, Math.max(W, H) * 0.8);
      rg.addColorStop(0, 'rgba(255,255,255,.22)'); rg.addColorStop(1, 'rgba(255,255,255,0)');
      ctx.fillStyle = rg; ctx.fillRect(0, 0, W, H);
      // trame Foxcyan discrète
      ctx.save(); ctx.globalAlpha = 0.07; ctx.strokeStyle = '#ffffff'; ctx.lineWidth = 1;
      for (var x = -H; x < W; x += 26) { ctx.beginPath(); ctx.moveTo(x, H); ctx.lineTo(x + H, 0); ctx.stroke(); }
      ctx.restore();
    }

    // carte
    var cx = pad, cy = pad, r = 14;
    ctx.save();
    ctx.shadowColor = 'rgba(0,0,0,' + (o.background ? .45 : .25) + ')'; ctx.shadowBlur = 40; ctx.shadowOffsetY = 18;
    ctx.beginPath(); ctx.roundRect(cx, cy, cardW, cardH, r); ctx.fillStyle = p.card; ctx.fill();
    ctx.restore();
    ctx.save();
    ctx.beginPath(); ctx.roundRect(cx, cy, cardW, cardH, r); ctx.clip();
    ctx.fillStyle = p.bar; ctx.fillRect(cx, cy, cardW, barH);
    var lg = ctx.createLinearGradient(cx, 0, cx + cardW, 0);
    lg.addColorStop(0, 'rgba(0,255,255,0)'); lg.addColorStop(0.5, 'rgba(0,255,255,.55)'); lg.addColorStop(1, 'rgba(0,255,255,0)');
    ctx.fillStyle = lg; ctx.fillRect(cx, cy + barH - 1, cardW, 1);
    ctx.restore();
    ctx.beginPath(); ctx.roundRect(cx + .5, cy + .5, cardW - 1, cardH - 1, r); ctx.strokeStyle = p.border; ctx.lineWidth = 1; ctx.stroke();

    // barre : logo Foxcyan Code + nom du fichier
    ctx.save();
    ctx.translate(cx + 16, cy + 11); ctx.scale(20 / 64, 20 / 64);
    ctx.beginPath(); ctx.roundRect(2, 2, 60, 60, 14); ctx.fillStyle = o.dark ? '#0f2a31' : '#d9f3f5'; ctx.fill();
    ctx.lineCap = 'round'; ctx.lineJoin = 'round'; ctx.lineWidth = 5; ctx.strokeStyle = '#2fe3e6';
    ctx.stroke(new Path2D('M24 20 12 32l12 12M40 20l12 12-12 12'));
    ctx.lineWidth = 4; ctx.strokeStyle = '#00d8e6'; ctx.stroke(new Path2D('M35 16 29 48'));
    ctx.restore();
    ctx.font = '500 13px ' + UIF; ctx.fillStyle = p.muted; ctx.textBaseline = 'middle';
    if (o.title) { ctx.textAlign = 'center'; ctx.fillText(o.title, cx + cardW / 2, cy + barH / 2); }
    if (o.mark) { ctx.textAlign = 'right'; ctx.font = '600 11px ' + UIF; ctx.fillStyle = o.dark ? 'rgba(0,255,255,.55)' : 'rgba(0,131,143,.7)'; ctx.fillText('MyCode', cx + cardW - 16, cy + barH / 2); }
    ctx.textAlign = 'left';

    // code
    var y0 = cy + barH + inY + lh / 2 - 3;
    lines.forEach(function (line, i) {
      var y = y0 + i * lh;
      if (o.numbers) { ctx.font = fs + 'px ' + FONT; ctx.fillStyle = p.gutter; ctx.textAlign = 'right'; ctx.fillText(String(i + 1), cx + inX + gut - 18, y); ctx.textAlign = 'left'; }
      var x0 = cx + inX + gut;
      var tl = tokens && tokens[i] ? tokens[i] : [{ offset: 0, type: '' }];
      for (var k = 0; k < tl.length; k++) {
        var s = tl[k].offset, e = k + 1 < tl.length ? tl[k + 1].offset : line.length;
        var part = line.slice(s, e); if (!part) continue;
        var c = colorFor(tl[k].type, p, part);
        // appel de fonction : nom suivi de « ( »
        if (c[0] === p.text && /^[A-Za-z_$][\w$]*$/.test(part) && line.charAt(e) === '(') c = [p.fn];
        ctx.font = (c[1] ? 'italic ' : '') + fs + 'px ' + FONT;
        ctx.fillStyle = c[0];
        ctx.fillText(part, x0 + s * cw, y);
      }
    });
    return { W: W, H: H };
  }

  function open(o) {
    var st = {};
    try { st = JSON.parse(localStorage.getItem('fxc-shot') || '{}'); } catch (e) {}
    var opt = { theme: st.theme || 'foxcyan', background: st.background !== false, dark: true, numbers: !!st.numbers, padding: st.padding || 64, mark: true, title: o.title || '', fontSize: st.fontSize || 15 };
    var keep = function () { try { localStorage.setItem('fxc-shot', JSON.stringify({ theme: opt.theme, background: opt.background, dark: opt.dark, numbers: opt.numbers, padding: opt.padding, mark: opt.mark, fontSize: opt.fontSize })); } catch (e) {} };

    var canvas = el('canvas', { class: 'shot-canvas' });
    var stage = el('div', { class: 'shot-stage' }, [el('div', { class: 'shot-frame' }, [canvas])]);
    var langs = o.monaco.languages.getLanguages().map(function (l) { return [l.id, (l.aliases && l.aliases[0]) || l.id]; }).sort(function (a, b) { return a[1].localeCompare(b[1]); });
    var lang = o.lang;
    var draw = function () { render(canvas, Object.assign({ monaco: o.monaco, text: o.text, lang: lang, tabSize: o.tabSize }, opt), 2); };

    function tog(label, key) {
      var b = el('button', { class: 'shot-tog' + (opt[key] ? ' on' : ''), 'aria-pressed': opt[key] ? 'true' : 'false', onclick: function () { opt[key] = !opt[key]; b.classList.toggle('on', opt[key]); b.setAttribute('aria-pressed', opt[key]); keep(); draw(); } }, [el('i')]);
      return el('label', { class: 'shot-ctl' }, [el('span', { text: label }), b]);
    }
    var swatches = el('div', { class: 'shot-sw' });
    THEMES.forEach(function (t) {
      var b = el('button', { class: 'sw' + (t.id === opt.theme ? ' on' : ''), title: t.name, 'aria-label': t.name, onclick: function () { opt.theme = t.id; opt.background = true; swatches.querySelectorAll('.sw').forEach(function (x) { x.classList.toggle('on', x === b); }); bgTog.querySelector('button').classList.add('on'); keep(); draw(); } });
      b.style.background = 'linear-gradient(135deg,' + t.stops.join(',') + ')';
      swatches.appendChild(b);
    });
    var pads = el('div', { class: 'shot-seg' });
    [16, 32, 64, 128].forEach(function (n) {
      var b = el('button', { class: n === opt.padding ? 'on' : '', text: String(n), onclick: function () { opt.padding = n; pads.querySelectorAll('button').forEach(function (x) { x.classList.toggle('on', x === b); }); keep(); draw(); } });
      pads.appendChild(b);
    });
    var sel = el('select', { class: 'shot-sel', onchange: function () { lang = sel.value; draw(); } }, langs.map(function (l) { return el('option', { value: l[0], text: l[1], selected: l[0] === lang }); }));
    var title = el('input', { class: 'shot-in', value: opt.title, placeholder: 'Titre', spellcheck: 'false', oninput: function () { opt.title = title.value; draw(); } });
    var bgTog = tog('Fond', 'background');

    function blob() { return new Promise(function (res) { canvas.toBlob(res, 'image/png'); }); }
    function fileName() { return (opt.title || 'code').replace(/\.[^.]+$/, '').replace(/[^\w.-]+/g, '-') + '-capture.png'; }
    var close = function () { back.remove(); document.removeEventListener('keydown', key, true); };
    var key = function (e) { if (e.key === 'Escape') { e.stopPropagation(); close(); } };

    var bar = el('div', { class: 'shot-bar' }, [
      el('div', { class: 'shot-ctl' }, [el('span', { text: 'Thème' }), swatches]),
      bgTog, tog('Numéros', 'numbers'),
      el('div', { class: 'shot-ctl' }, [el('span', { text: 'Marge' }), pads]),
      el('div', { class: 'shot-ctl' }, [el('span', { text: 'Langage' }), sel]),
      el('div', { class: 'shot-ctl' }, [el('span', { text: 'Titre' }), title])
    ]);
    var head = el('div', { class: 'shot-head' }, [
      el('b', { class: 'shot-name' }, ['Capture ', el('span', { text: 'du code' })]),
      el('span', { class: 'shot-sp' }),
      el('button', { class: 'btn', onclick: function () {
        (o.copy ? blob().then(o.copy) : blob().then(function (b) { return navigator.clipboard.write([new ClipboardItem({ 'image/png': b })]); })).then(function () { o.toast('Image copiée : colle-la où tu veux.'); }, function () { o.toast('Copie impossible dans ce navigateur : utilise Télécharger.', true); });
      } }, ['Copier']),
      o.save ? el('button', { class: 'btn', onclick: function () { blob().then(function (b) { return o.save(b, fileName()); }).then(function () { o.toast('Image enregistrée dans ton Drive.'); }, function (e) { o.toast((e && e.message) || 'Enregistrement impossible.', true); }); } }, [o.saveLabel || 'Enregistrer dans le Drive']) : null,
      el('button', { class: 'btn primary', onclick: function () { blob().then(function (b) { if (o.down) return o.down(b, fileName()); var u = URL.createObjectURL(b); var a = el('a', { href: u, download: fileName() }); document.body.appendChild(a); a.click(); a.remove(); setTimeout(function () { URL.revokeObjectURL(u); }, 4000); }); } }, ['Télécharger PNG']),
      el('button', { class: 'ib shot-x', 'aria-label': 'Fermer', title: 'Fermer (Échap)', onclick: close }, ['✕'])
    ]);
    var back = el('div', { class: 'shot-back', role: 'dialog', 'aria-label': 'Capture du code' }, [head, stage, bar]);
    document.body.appendChild(back);
    document.addEventListener('keydown', key, true);
    if (!o.copy && document.fonts && document.fonts.ready) document.fonts.ready.then(draw);
    draw();
  }

  window.FxCodeShot = { open: open, render: render, themes: THEMES };
})();
