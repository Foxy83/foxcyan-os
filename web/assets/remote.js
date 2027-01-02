/* MyRemote : liste des PC, puis écran à distance. Le code PIN est vérifié par le PC lui-même et n'est jamais envoyé, ni à Foxcyan ni au PC. */
(function () {
  'use strict';
  Element.prototype.replaceChildren = Element.prototype.replaceChildren || function () { while (this.lastChild) this.removeChild(this.lastChild); this.append.apply(this, arguments); }; // vieux navigateurs
  var B = document.body, csrf = B.dataset.csrf, $ = function (s) { return document.querySelector(s); }, pcs = $('#pcs'), fen = $('#fen'), ecran = $('#ecran'), video = $('#ecran video'), etat = $('#etat'), saisie = $('#saisie');
  var L = [], S = null, tDit, dernier = '', voir = false;
  function h(t, a) { var n = document.createElement(t); for (var k in a || {}) { if (a[k] === null || a[k] === false || a[k] === undefined) continue; if (k === 'text') n.textContent = a[k]; else if (k.slice(0, 2) === 'on') n.addEventListener(k.slice(2), a[k]); else n.setAttribute(k, a[k] === true ? '' : a[k]); } for (var i = 2; i < arguments.length; i++) if (arguments[i]) n.append(arguments[i]); return n; }
  function dit(t) { var d = $('#dit'); (document.fullscreenElement || B).append(d); d.textContent = t; void d.offsetWidth; d.classList.add('on'); clearTimeout(tDit); tDit = setTimeout(function () { d.classList.remove('on'); }, 4500); }
  function api(a, corps) { return fetch('api.php?a=' + a, corps ? { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Fx-CSRF': csrf }, body: JSON.stringify(corps) } : { cache: 'no-store' }).then(function (r) { return r.json().catch(function () { return { ok: false, message: 'MyRemote ne répond pas.' }; }).then(function (j) { if (j.ok) return j; if (r.status === 401 && j.error === 'connexion') location.href = B.dataset.login; throw Object.assign(new Error(j.message || 'Erreur.'), { c: j.error }); }); }, function () { throw new Error('Pas de connexion à Internet.'); }); }
  var SYS = { foxcyanos: 'FoxcyanOS', windows: 'Windows', linux: 'Linux', android: 'Android' };
  var LOGO = { android: 'M7 3h10a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1zM10.5 18h3', windows: 'M3 5.5l7.500-1v7H3zM11.500 4.350L21 3v8.500h-9.500zM3 12.500h7.500v7L3 18.500zM11.500 12.500H21V21l-9.500-1.350z', linux: 'M4 5h16v14H4zM7 9l3 3-3 3M12 15h4', foxcyanos: 'M5 5l4 3h6l4-3v8l-7 6-7-6zM9.500 12h.1M14.500 12h.1' };
  function sys(k) { var s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS(s.namespaceURI, 'path'); s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('class', 'sys ' + k); s.setAttribute('aria-hidden', 'true'); p.setAttribute('d', (LOGO[k] || LOGO.linux).replace(/(\.\d\d?)0+(?=\D|$)/g, '$1')); s.append(p); return s; }
  function duree(s) { return s < 90 ? 'à l’instant' : s < 5400 ? 'il y a ' + Math.round(s / 60) + ' min' : s < 129600 ? 'il y a ' + Math.round(s / 3600) + ' h' : 'il y a ' + Math.round(s / 86400) + ' jours'; }

  /* ---------------------------------------------------------------- liste */
  function liste() {
    if (S || document.hidden) return;
    api('liste').then(function (j) { var c = JSON.stringify(j.pcs.map(function (p) { return [p.pc, p.nom, p.etat, p.raison, p.masque, p.version, p.etat === 'eteint' ? duree(p.vu) : '']; })); L = j.pcs; if (c !== dernier) { dernier = c; dessine(); } passe(j.journal); }, function (e) { if (!dernier) pcs.replaceChildren(h('p', { class: 'att', text: e.message })); });
  }
  function dessine() {
    if (!L.length) { pcs.replaceChildren(h('div', { class: 'vide' }, h('h2', { text: 'Aucun appareil pour l’instant' }), h('p', { text: 'Un PC FoxcyanOS installé avec ton Foxcyan ID apparaît ici tout seul. Pour Windows, Android et les autres Linux, installe MyRemote dessus.' }), h('button', { type: 'button', class: 'bt p', onclick: function () { ajoute(); }, text: 'Relier un appareil' }))); return; }
    var mq = L.filter(function (p) { return p.masque; });
    pcs.replaceChildren.apply(pcs, L.filter(function (p) { return voir || !p.masque; }).map(function (p, i) {
      var fos = p.sys === 'foxcyanos', t = p.etat === 'pret' ? 'Prêt' : p.etat === 'eteint' ? 'Éteint ou hors ligne, vu ' + duree(p.vu) : p.raison === 'mdp' ? nomme('Ton mot de passe a changé, relie ce PC à nouveau', p) : 'MyRemote est installé, mais pas activé' + (p.pose ? '. FoxcyanOS installé le ' + new Date(p.pose * 1000).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' }) : '');
      return h('article', { class: 'pc ' + p.etat + (p.sys === 'android' ? ' tel' : '') + (p.masque ? ' masque' : ''), style: 'animation-delay:' + i * 50 + 'ms' }, h('div', { class: 'vue' }, sys(p.sys)), h('h2', { text: p.nom }), h('p', null, h('i'), t + (p.etat === 'pret' ? ', ' + (SYS[p.sys] + ' ' + p.version).trim() : '') + '.'),
        h('div', { class: 'ac' }, p.etat === 'ferme' ? h('button', { type: 'button', class: 'bt', onclick: function () { comment(p); }, text: 'Comment l’activer' }) : h('button', { type: 'button', class: 'bt p', disabled: p.etat !== 'pret', onclick: function () { ouvre(p); }, text: 'Ouvrir l’écran' }), p.masque ? h('button', { type: 'button', class: 'bt', 'aria-label': 'Réafficher ' + p.nom, onclick: function () { change('montre', p); }, text: 'Réafficher' }) : h('button', { type: 'button', class: 'bt', 'aria-label': (fos ? 'Masquer ' : 'Retirer ') + p.nom, onclick: function () { retire(p); }, text: fos ? 'Masquer' : 'Retirer' })));
    }));
    if (mq.length) pcs.append(h('p', { class: 'caches' }, mq.length + (mq.length > 1 ? ' appareils masqués' : ' appareil masqué'), h('button', { type: 'button', class: 'bt', onclick: function () { voir = !voir; dessine(); }, text: voir ? 'Cacher' : 'Afficher' })));
  }
  var MOTIF = { sansreponse: 'Pas de réponse', pin: 'Code PIN refusé', bloque: 'Trop de codes faux', remplace: 'Reprise ailleurs', panne: 'Coupure', pc: 'Coupée sur place' };
  function passe(l) {
    $('#passe').hidden = !l.length;
    $('#passe ul').replaceChildren.apply($('#passe ul'), l.map(function (x) { var d = new Date(x.cree.replace(' ', 'T') + 'Z'), m = x.ouvert && x.fin ? Math.max(1, Math.round((Date.parse(x.fin.replace(' ', 'T') + 'Z') - Date.parse(x.ouvert.replace(' ', 'T') + 'Z')) / 60000)) + ' min' : ''; return h('li', null, h('b', { text: x.nom }), h('span', { text: 'depuis ' + x.depuis + (x.etat !== 'fini' ? ', en cours' : m && !MOTIF[x.motif] ? ', ' + m : MOTIF[x.motif] ? '. ' + MOTIF[x.motif] : '') }), h('span', { text: d.toLocaleString('fr-FR', { day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' }) })); }));
  }
  function boite() { fen.replaceChildren.apply(fen, arguments); if (!fen.open) fen.showModal(); }
  function ferme(t) { return h('button', { type: 'button', class: 'bt', onclick: function () { fen.close(); }, text: t || 'Fermer' }); }
  function change(a, p) { api(a, { pc: p.pc }).then(function () { dernier = ''; liste(); }, function (e) { dit(e.message); }); }
  function comment(p) {
    if (p.sys === 'android') return boite(h('h2', { text: 'Activer ' + p.nom }), h('p', { text: 'Android redemande ton accord après chaque arrêt. Sur ce téléphone :' }), h('ol', null, h('li', { text: 'Ouvre MyRemote, puis « Ce téléphone ».' }), h('li', { text: 'Active « Autoriser l’accès à distance ».' }), h('li', { text: 'Accepte de partager tout l’écran.' })), h('div', { class: 'ac' }, ferme('Compris')));
    if (p.raison === 'mdp') return boite(h('h2', { text: 'Relier ' + p.nom + ' à nouveau' }), h('p', { text: 'Changer le mot de passe du compte coupe l’accès à tous les PC, par sécurité. Sur ce PC :' }), h('ol', null, h('li', { text: 'Ouvre MyRemote, puis « Relier ce PC ».' }), h('li', { text: 'Recopie ici le code affiché.' }), h('li', { text: 'Autorise à nouveau l’accès à distance.' })), h('div', { class: 'ac' }, ferme('Plus tard'), h('button', { type: 'button', class: 'bt p', onclick: function () { ajoute(); }, text: 'J’ai le code' })));
    boite(h('h2', { text: 'Activer ' + p.nom }), h('p', { text: 'Seul le PC peut donner l’autorisation. Sur ce PC :' }), h('ol', null, h('li', { text: 'Ouvre MyRemote depuis le menu Démarrer.' }), h('li', { text: 'Coche « Autoriser l’accès à distance ».' }), h('li', { text: 'Choisis un code PIN. Il te sera demandé ici.' })), h('div', { class: 'ac' }, ferme('Compris'))); }
  function retire(p) {
    if (p.sys === 'foxcyanos') return boite(h('h2', { text: 'Masquer ' + p.nom + ' ?' }), h('p', { text: 'L’accès à distance s’arrête tout de suite. Le PC reste rangé en bas de cette page, et revient si tu réactives MyRemote dessus.' }), h('div', { class: 'ac' }, ferme('Annuler'), h('button', { type: 'button', class: 'bt p', onclick: function () { fen.close(); change('masque', p); }, text: 'Masquer' })));
    boite(h('h2', { text: 'Retirer ' + p.nom + ' ?' }), h('p', { text: nomme('L’accès à distance s’arrête tout de suite. Rien n’est effacé sur le PC.', p) }), h('div', { class: 'ac' }, ferme('Annuler'), h('button', { type: 'button', class: 'bt p', onclick: function () { fen.close(); api('retire', { pc: p.pc }).then(function () { dernier = ''; liste(); }, function (e) { dit(e.message); }); }, text: 'Retirer' }))); }
  function ajoute(code) {
    var i = h('input', { class: 'code', 'aria-label': 'Code de l’appareil', maxlength: 9, autocomplete: 'off', spellcheck: 'false', placeholder: 'ABCD EFGH' }), m = h('p', { class: 'mal', role: 'alert' }), ok = h('button', { class: 'bt p', text: 'Relier' });
    i.addEventListener('input', function () { var v = i.value.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 8); i.value = v.length > 4 ? v.slice(0, 4) + ' ' + v.slice(4) : v; });
    boite(h('h2', { text: 'Relier un appareil' }), h('p', { text: 'Ouvre MyRemote sur le PC ou le téléphone, puis recopie le code affiché.' }), h('form', { onsubmit: function (e) { e.preventDefault(); ok.disabled = true; m.textContent = ''; api('lie', { code: i.value }).then(function (j) { fen.close(); dit(j.nom + ' est relié à ton compte.'); dernier = ''; liste(); }, function (x) { m.textContent = x.message; ok.disabled = false; i.select(); }); } }, i, m, h('div', { class: 'ac' }, ferme('Annuler'), ok))); if (typeof code === 'string') { i.value = code; i.dispatchEvent(new Event('input')); ok.focus(); fen.children[1].textContent = 'Ce code vient-il bien de ton appareil ? Relie-le à ton compte.'; } else {
      var d = []; try { d = JSON.parse(B.dataset.applis || '[]'); } catch (e) {}
      if (d.length) fen.append(h('div', { class: 'tel' }, h('p', { text: 'MyRemote n’est pas encore dessus ? Il est déjà dans FoxcyanOS, et se télécharge pour les autres :' }), h.apply(null, ['div', null].concat(d.map(function (x) { return h('a', { class: 'bt', href: x[1], title: x[2] }, sys(x[3]), x[0]); })))));
      i.focus();
    }
  }
  $('#ajout').addEventListener('click', function () { ajoute(); });

  /* ---------------------------------------------------------------- preuve du code PIN */
  var enc = new TextEncoder(); function hex(b) { return Array.from(new Uint8Array(b), function (x) { return x.toString(16).padStart(2, '0'); }).join(''); }
  function octets(x) { return new Uint8Array((x.match(/../g) || []).map(function (y) { return parseInt(y, 16); })); }
  function empreinte(sdp) { var m = /^a=fingerprint:sha-256 ([0-9A-F:]+)/im.exec(sdp || ''); return m ? m[1].toUpperCase() : ''; }
  async function cle(pin, sel, n) { var k = await crypto.subtle.importKey('raw', enc.encode(pin), 'PBKDF2', false, ['deriveBits']); return crypto.subtle.importKey('raw', await crypto.subtle.deriveBits({ name: 'PBKDF2', hash: 'SHA-256', salt: octets(sel), iterations: n }, k, 256), { name: 'HMAC', hash: 'SHA-256' }, false, ['sign']); }
  async function signe(k, t) { return hex(await crypto.subtle.sign('HMAC', k, enc.encode(t))); }

  /* ---------------------------------------------------------------- connexion */
  function nomme(t, p) { return p && p.sys === 'android' ? t.replace(/\bPC\b/g, 'téléphone') : t; }
  function dis(t, d, mal) { d = nomme(d || '', S && S.p); if (t.slice(0, 3) === 'Le ') t = nomme(t, S && S.p); etat.classList.remove('fin'); etat.classList.toggle('mal', !!mal); etat.children[1].textContent = t; etat.children[2].textContent = d || ''; etat.children[3].textContent = mal ? 'Retour à mes appareils' : 'Annuler'; }
  function attend(ms) { return new Promise(function (ok) { setTimeout(ok, ms); }); }
  async function ouvre(p) {
    var s = S = { p: p, bas: {}, q: 'auto', fini: false }; B.classList.add('loin'); $('#accueil').hidden = true; ecran.hidden = false; range(); dis('Connexion à ' + p.nom, 'Le PC est prévenu.');
    history.pushState({ loin: 1 }, '');
    try {
      var j = await api('appel', { pc: p.pc }); if (s.fini) return api('fin', { appel: j.appel }); s.appel = j.appel;
      var pc = s.pc = new RTCPeerConnection({ iceServers: j.ice }), flux = new MediaStream(); video.srcObject = flux;
      pc.ontrack = function (e) { flux.addTrack(e.track); try { e.receiver.jitterBufferTarget = 0; } catch (x) {} };
      pc.ondatachannel = function (e) { s.canal = e.channel; e.channel.onmessage = function (m) { var d; try { d = JSON.parse(m.data); } catch (x) { return; } recoit(s, d); }; e.channel.onclose = function () { if (!s.fini) coupe(s, 'La connexion est terminée', s.motif || 'Le PC a coupé la connexion.'); }; };
      pc.onconnectionstatechange = function () { if (s.fini) return; if (pc.connectionState === 'failed') coupe(s, 'Le PC est injoignable', s.vu ? 'La liaison s’est coupée.' : 'Un des deux réseaux bloque la liaison directe. Essaie depuis un autre réseau, ou en partage de connexion.'); else if (pc.connectionState === 'disconnected' && s.vu) dis('Reprise de l’image', 'Le réseau est instable.'); else if (pc.connectionState === 'connected' && s.vu) etat.classList.add('fin'); };
      var o = null, t0 = Date.now();
      while (!o) { if (s.fini) return; if (Date.now() - t0 > 35000) throw new Error('Le PC n’a pas répondu.'); await attend(700); var r = await api('offre&appel=' + s.appel); if (r.etat === 'fini') throw new Error(MOTIF[r.motif] || 'La connexion est terminée.'); o = r.sdp; }
      await pc.setRemoteDescription({ type: 'offer', sdp: o }); await pc.setLocalDescription(await pc.createAnswer());
      if (pc.iceGatheringState !== 'complete') await Promise.race([attend(2500), new Promise(function (ok) { pc.addEventListener('icegatheringstatechange', function () { if (pc.iceGatheringState === 'complete') ok(); }); })]);
      s.lie = empreinte(o) + '|' + empreinte(pc.localDescription.sdp); if (s.fini) return;
      dis('Connexion à ' + p.nom, 'Liaison directe et chiffrée en cours.'); await api('reponse', { appel: s.appel, sdp: pc.localDescription.sdp });
      setTimeout(function () { if (!s.fini && !s.canal) coupe(s, 'Le PC est injoignable', 'Un des deux réseaux bloque la liaison directe. Essaie depuis un autre réseau, ou en partage de connexion.'); }, 25000);
    } catch (e) { if (!s.fini) coupe(s, 'Connexion impossible', e.message); }
  }
  function range() { ouvreVolet(false); $('#cote').hidden = bas.hidden = true; zoome(1, 0, 0); T = null; }
  function veille(on) { if (!on) { if (reste) reste.release().catch(function () {}); reste = null; } else if (navigator.wakeLock) navigator.wakeLock.request('screen').then(function (x) { if (S) reste = x; else x.release(); }, function () {}); } var reste = null;
  function coupe(s, t, d) {
    if (!s || s.fini) return; s.fini = true; clearInterval(s.net); if (fen.open) fen.close(); veille(false); if (s.appel) api('fin', { appel: s.appel }).catch(function () {}); try { s.pc && s.pc.close(); } catch (e) {} video.srcObject = null; if ($('#nondoigt')) $('#nondoigt').remove(); range(); appli('ecran:0'); if (document.fullscreenElement) document.exitFullscreen().catch(function () {});
    if (t) dis(t, d, true); else retour();
  }
  function retour() { S = null; B.classList.remove('loin'); ecran.hidden = true; $('#accueil').hidden = false; dernier = ''; liste(); if (history.state && history.state.loin) history.back(); }
  etat.children[3].addEventListener('click', function () { if (S && !S.fini) coupe(S); else retour(); });
  addEventListener('popstate', function () { if (S) { if (!S.fini) coupe(S); else retour(); } });
  addEventListener('pagehide', function () { if (S && S.appel && !S.fini) fetch('api.php?a=fin', { method: 'POST', keepalive: true, headers: { 'Content-Type': 'application/json', 'X-Fx-CSRF': csrf }, body: JSON.stringify({ appel: S.appel }) }); });
  function dis2(o) { var c = S && S.canal; if (c && c.readyState === 'open' && S.ok) c.send(JSON.stringify(o)); }

  function demandePin(s, d) {
    dis('Code PIN de ' + s.p.nom, 'Celui que tu as choisi sur ce PC.');
    var i = h('input', { type: 'password', inputmode: 'numeric', 'aria-label': 'Code PIN', maxlength: 32, autocomplete: 'off' }), m = h('p', { class: 'mal', role: 'alert', text: d.faux ? 'Ce code n’est pas bon. ' + (d.reste > 1 ? 'Il reste ' + d.reste + ' essais.' : 'Dernier essai.') : '' }), ok = h('button', { class: 'bt p', text: 'Continuer' });
    boite(h('h2', { text: 'Code PIN' }), h('p', { text: 'Choisi sur ' + s.p.nom + nomme('. Seul ce PC le connaît.', s.p) }), h('form', { onsubmit: function (e) {
      e.preventDefault(); if (!i.value) return; ok.disabled = true; video.play().catch(function () {}); s.geste = true;
      cle(i.value, d.sel, d.n).then(async function (k) { s.k = k; s.alea = d.alea; s.canal.send(JSON.stringify({ t: 'pin', preuve: await signe(k, 'client|' + d.alea + '|' + s.lie) })); });
    } }, i, m, h('div', { class: 'ac' }, h('button', { type: 'button', class: 'bt', onclick: function () { coupe(s); }, text: 'Annuler' }), ok))); i.focus();
  }
  fen.addEventListener('cancel', function (e) { if (S && !S.ok) { e.preventDefault(); coupe(S); } });
  async function recoit(s, d) {
    if (d.t === 'defi') { if (!(d.n >= 100000 && d.n <= 5000000)) return coupe(s, 'Connexion refusée', 'Ce PC répond de façon inattendue.'); demandePin(s, d); }
    else if (d.t === 'ok') { // le PC prouve à son tour qu'il connaît le code : personne ne s'est glissé au milieu
      if (d.preuve !== await signe(s.k, 'hote|' + s.alea + '|' + s.lie)) return coupe(s, 'Connexion refusée', 'Ce PC n’a pas pu prouver son identité. Rien ne lui a été envoyé.');
      s.ok = true; s.k = null; if (fen.open) fen.close(); video.muted = false; video.play().catch(function () { video.muted = true; video.play().catch(function () {}); }); dis('Ouverture de l’écran', ''); barre(s); appli('ecran:1'); veille(true); if (!garde('vu')) { garde('vu', 1); setTimeout(function () { if (!s.fini) dit('Le bouton sur le bord ouvre le panneau : écrans, clavier, image.'); }, 1200); }
      var vu = function () { if (s.fini || s.vu) return; s.vu = true; etat.classList.add('fin'); ecran.focus(); }; if (video.requestVideoFrameCallback) { var voit = function (n, m) { if (m.width > 320) vu(); else if (!s.fini) video.requestVideoFrameCallback(voit); }; video.requestVideoFrameCallback(voit); } else video.addEventListener('resize', vu); s.net = setInterval(function () { mesure(s); }, 2000);
    }
    else if (d.t === 'non') coupe(s, 'Accès refusé', d.bloque ? 'Trop de codes faux. Ce PC refuse les connexions pendant ' + d.bloque + ' minutes.' : 'Le code n’est pas bon.');
    else if (d.t === 'copie') { try { if (d.v) await metsPP(d.v); dit(d.v ? 'Texte copié ici.' : s.tel ? 'Choisis d’abord un texte sur le téléphone.' : 'Le presse-papiers du PC est vide.'); } catch (e) { dit('Ton navigateur refuse le presse-papiers.'); } }
    else if (d.t === 'ecrans') recoitEcrans(s, d);
    else if (d.t === 'doigt') commande(s, !!d.v);
    else if (d.t === 'dit' && s.p.sys === 'android' && /sans pouvoir le toucher/.test(d.v)) commande(s, false); // MyRemote Android 1.0.0
    else if (d.t === 'dit') dit(String(d.v || '').slice(0, 200));
    else if (d.t === 'panne') coupe(s, 'L’écran ne s’ouvre pas', d.v || 'Le PC n’a pas pu partager son écran.');
    else if (d.t === 'fin') { s.motif = d.v || 'Connexion coupée depuis le PC.'; setTimeout(function () { coupe(s, 'La connexion est terminée', s.motif); }, 400); }
  }
  /* le téléphone montre son écran, mais son propriétaire n'a pas encore permis qu'on le touche */
  function commande(s, ok) {
    var a = $('#nondoigt'), avant = s.muet; s.muet = !ok; if (a) a.remove();
    if (ok) { if (avant) { if (fen.open) fen.close(); dit('C’est bon, tu peux commander le téléphone.'); } return; }
    ecran.append(h('div', { id: 'nondoigt', role: 'status' }, h('p', null, h('b', { text: 'Tu vois le téléphone, mais tu ne peux pas encore le toucher.' }), ' Il manque une autorisation dessus.'), h('button', { type: 'button', class: 'bt p', onclick: aideDoigt, text: 'Comment faire' })));
  }
  function aideDoigt() {
    boite(h('h2', { text: 'Commander le téléphone' }), h('p', { text: 'Android demande que tu le permettes toi-même, sur le téléphone. Une seule fois suffit.' }), h('ol', null,
      h('li', { text: 'Dans MyRemote, onglet « Ce téléphone », touche « Activer » à côté de « Commander ce téléphone », puis « Ouvrir les réglages ».' }),
      h('li', { text: 'Ouvre « Applications installées » ou « Services téléchargés », choisis MyRemote et active-le.' }),
      h('li', { text: 'Android répond « Paramètre restreint » ? Ouvre la fiche de l’appli MyRemote, touche ⋮ en haut à droite, « Autoriser les paramètres restreints », puis recommence l’étape 2.' })), h('div', { class: 'ac' }, h('button', { type: 'button', class: 'bt p', onclick: function () { fen.close(); ecran.focus(); }, text: 'Compris' })));
  }
  function mesure(s) { if (!s.pc) return; s.pc.getStats().then(function (r) { r.forEach(function (x) { if (x.type === 'inbound-rtp' && x.kind === 'video') { var a = s.av || {}, dp = x.packetsLost - (a.l || 0), dr = x.packetsReceived - (a.r || 0), img = (x.framesDecoded || 0) - (a.f || 0); s.av = { l: x.packetsLost, r: x.packetsReceived, f: x.framesDecoded || 0 }; var pt = dp > 0 ? dp / (dp + dr) : 0; dis2({ t: 'net', p: Math.round(pt * 1000) / 1000 }); if (s.info) { var oc = x.bytesReceived - (a.o || 0); s.av.o = x.bytesReceived; s.info.textContent = x.frameWidth ? x.frameWidth + ' × ' + x.frameHeight + ', ' + Math.round(img / 2) + ' i/s' + (a.o ? ', ' + (oc * 4 / 1e6).toFixed(1).replace('.', ',') + ' Mbit/s' : '') : ''; } } }); }).catch(function () {}); }

  /* ---------------------------------------------------------------- panneau latéral */
  var IC = { ecran: 'M3 5h18v11H3zM9 20h6M12 16v4', tous: 'M2 6h9v8H2zM13 6h9v8h-9zM5 18h3M16 18h3', plein: 'M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5', clavier: 'M3 6h18v12H3zM7 10h.1M11 10h.1M15 10h.1M8 14h8', doigt: 'M9 12V5.500a1.500 1.500 0 0 1 3 0V11l5 1.200a2 2 0 0 1 1.500 2.300L17.700 20H10l-4-5.500a1.500 1.500 0 0 1 2.300-1.900z', pave: 'M4 5h16v14H4zM4 14h16M12 14v5', menu: 'M5 7h14M5 12h14M5 17h14', fleche: 'M14 6l-6 6 6 6', retour: 'M15 5l-8 7 8 7z', accueil: 'M12 5a7 7 0 1 0 0 14 7 7 0 0 0 0-14z', recents: 'M6 6h12v12H6z', stop: 'M12 3v9M6.500 7a8 8 0 1 0 11 0' };
  function ic(k) { var s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS(s.namespaceURI, 'path'); s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('aria-hidden', 'true'); p.setAttribute('d', IC[k]); s.append(p); return s; }
  function combi() { var l = [].slice.call(arguments); l.forEach(function (c) { dis2({ t: 'k', c: c, e: 1 }); }); l.reverse().forEach(function (c) { dis2({ t: 'k', c: c, e: 0 }); }); }
  var volet = $('#volet'), poignee = $('#poignee'), passeur = $('#passeur'), bas = $('#bas'), TACT = matchMedia('(pointer:coarse)').matches;
  function garde(k, v) { try { if (v === undefined) return localStorage.getItem('rm_' + k); localStorage.setItem('rm_' + k, v); } catch (e) { return null; } }
  function appli(m) { try { window.FxAppli && FxAppli.postMessage(m); } catch (e) {} } // l'appli Android : écran allumé, presse-papiers
  function lisPP() { if (!window.FxAppli) return navigator.clipboard.readText(); return new Promise(function (ok, non) { var t = setTimeout(non, 3000); FxAppli.onmessage = function (e) { clearTimeout(t); ok(String(e.data || '')); }; appli('lire'); }); }
  function metsPP(v) { if (!window.FxAppli) return navigator.clipboard.writeText(v); appli('copier:' + v); return Promise.resolve(); }
  function inter(n, on, f, sous) { var b = h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': String(!!on), onclick: function () { var v = b.getAttribute('aria-checked') !== 'true'; if (f(v) !== false) b.setAttribute('aria-checked', String(v)); } }, h('span', null, n, sous ? h('small', { text: sous }) : null), h('i')); return b; }
  function choix(nom, l, cur, f) { var d = h('div', { class: 'seg', role: 'radiogroup', 'aria-label': nom }); l.forEach(function (x) { d.append(h('button', { type: 'button', role: 'radio', 'aria-checked': String(x[0] === cur), title: x[2] || null, onclick: function (e) { d.querySelectorAll('button').forEach(function (y) { y.setAttribute('aria-checked', String(y === e.currentTarget)); }); f(x[0]); } }, x[3] ? ic(x[3]) : null, x[1])); }); return d; }
  function bloc(t) { var s = h('section', null, h('h3', { text: t })); for (var i = 1; i < arguments.length; i++) if (arguments[i]) s.append(arguments[i]); return s; }
  function puce(t, f, titre) { return h('button', { type: 'button', class: 'pu', title: titre || null, onclick: f, text: t }); }
  function ouvreVolet(v) { volet.classList.toggle('on', v); poignee.classList.toggle('on', v); poignee.setAttribute('aria-expanded', String(v)); poignee.setAttribute('aria-label', v ? 'Fermer le panneau' : 'Ouvrir le panneau'); volet.inert = !v; if (!v && S && S.ok) ecran.focus(); }

  function plein(v) {
    if (v === false || document.fullscreenElement && v === undefined) { if (document.fullscreenElement) document.exitFullscreen(); return true; }
    if (!ecran.requestFullscreen) { dit('Le plein écran n’est pas possible ici.'); return false; }
    ecran.requestFullscreen().then(function () { navigator.keyboard && navigator.keyboard.lock && navigator.keyboard.lock().catch(function () {}); }, function () { dit('Le plein écran n’est pas possible ici.'); barre(S); }); return true;
  }
  document.addEventListener('fullscreenchange', function () { var b = volet.querySelector('[data-plein]'); if (b) b.setAttribute('aria-checked', String(!!document.fullscreenElement)); if (S) vueNette(); });

  /* le plan des écrans du PC, comme sur le bureau */
  function plan(s) {
    var l = s.ecrans || []; if (l.length < 2) return null; var d = h('div', { class: 'ecs', role: 'radiogroup', 'aria-label': 'Écran affiché' });
    l.forEach(function (e, i) { var c = e.h ? Math.min(2.4, Math.max(.5, e.l / e.h)) : 1.78; d.append(h('button', { type: 'button', role: 'radio', class: e.tous ? 'tous' : null, 'aria-checked': String(i === s.ecran), onclick: function () { montre(s, i); } }, h('span', { class: 'mo', style: 'aspect-ratio:' + c.toFixed(3) }, e.tous ? ic('tous') : h('b', { text: String(i + 1) })), h('span', null, e.tous ? 'Tous les écrans' : 'Écran ' + (i + 1), h('small', { text: e.tous ? 'D’un seul coup' : e.l + ' × ' + e.h + (e.p ? ', principal' : '') })))); });
    return bloc('Écrans du PC', d);
  }
  function montre(s, i) { if (!s.ecrans || !s.ecrans[i] || i === s.ecran) return; relache(); s.ecran = i; dis2({ t: 'ecran', i: i }); dit(s.ecrans[i].tous ? 'Tous les écrans' : 'Écran ' + (i + 1)); zoome(1, 0, 0); barre(s); }
  function recoitEcrans(s, d) {
    if (!Array.isArray(d.l) || d.l.length > 32) return; s.ecrans = d.l.map(function (e) { return { l: e.l | 0, h: e.h | 0, p: !!e.p, tous: !!e.tous }; }); s.ecran = d.i | 0; if (s.ok) barre(s);
  }
  passeur.addEventListener('click', function () { if (S && S.ecrans) montre(S, (S.ecran + 1) % S.ecrans.length); });

  function raccourcis(s) {
    if (s.tel) return bloc('Téléphone', h('div', { class: 'pus' }, puce('Notifications', function () { dis2({ t: 'nav', v: 'notifs' }); }), puce('Réglages rapides', function () { dis2({ t: 'nav', v: 'rapides' }); }), puce('Capture d’écran', function () { dis2({ t: 'nav', v: 'capture' }); }), puce('Verrouiller', function () { dis2({ t: 'nav', v: 'verrou' }); }), puce('Son +', function () { dis2({ t: 'nav', v: 'plus' }); }), puce('Son −', function () { dis2({ t: 'nav', v: 'moins' }); })));
    return bloc('Touches du PC', h('div', { class: 'pus' }, puce('Menu Démarrer', function () { combi('MetaLeft'); }, 'Windows'), puce('Changer de fenêtre', function () { combi('AltLeft', 'Tab'); }, 'Alt + Tab'), puce('Bureau', function () { combi('MetaLeft', 'KeyD'); }, 'Windows + D'), puce('Fermer la fenêtre', function () { combi('AltLeft', 'F4'); }, 'Alt + F4'), puce('Tâches', function () { combi('ControlLeft', 'ShiftLeft', 'Escape'); }, 'Ctrl + Maj + Échap'), puce('Verrouiller', function () { combi('MetaLeft', 'KeyL'); }, 'Windows + L'), puce('Échap', function () { combi('Escape'); }), puce('Tab', function () { combi('Tab'); }), puce('Impr. écran', function () { combi('PrintScreen'); })));
  }
  function barre(s) {
    if (!s || s.fini) return; s.tel = s.p.sys === 'android'; var multi = s.ecrans && s.ecrans.length > 1; ecran.classList.toggle('tact', TACT); ecran.classList.toggle('tel', s.tel); if (!s.mode) s.mode = s.tel ? 'doigt' : garde('mode') || 'doigt'; s.info = s.info || h('p', { class: 'inf' });
    volet.replaceChildren.apply(volet, [
      h('header', null, h('div', null, h('h2', { text: s.p.nom }), s.info), h('button', { type: 'button', class: 'bt fin', onclick: function () { coupe(s); } }, ic('stop'), 'Quitter cet écran')),
      plan(s),
      bloc('Affichage', (function () { var b = inter('Plein écran', document.fullscreenElement, plein, s.tel || TACT ? null : 'Les touches système vont aussi au PC'); b.dataset.plein = ''; return b; })(), s.tel ? null : inter('Ajuster à la fenêtre', !s.reel, function (v) { s.reel = !v; vueNette(); }, 'Sinon, taille réelle'), h('p', { class: 'lb', text: 'Qualité de l’image' }), choix('Qualité de l’image', [['auto', 'Auto', 'Suit ta connexion'], ['fluide', 'Fluide', 'Image plus légère'], ['nette', 'Nette', 'Pour lire du texte']], s.q, function (v) { s.q = v; dis2({ t: 'q', v: v }); })),
      TACT && !s.tel ? bloc('Commander avec', choix('Commander avec', [['doigt', 'Le doigt', 'Tu touches là où tu veux cliquer', 'doigt'], ['pave', 'Un pavé', 'Le doigt déplace la flèche', 'pave']], s.mode, function (v) { s.mode = v; garde('mode', v); barre(s); }), h('p', { class: 'as', text: s.mode === 'pave' ? 'Glisse pour déplacer la flèche, touche pour cliquer, touche à deux doigts pour le clic droit. Appui long pour attraper.' : 'Touche pour cliquer, touche à deux doigts ou appui long pour le clic droit. Écarte deux doigts pour zoomer.' })) : null,
      raccourcis(s),
      bloc('Presse-papiers', h('div', { class: 'pus' }, puce(s.tel ? 'Coller mon texte sur le téléphone' : 'Envoyer mon texte copié', colleLa), puce(s.tel ? 'Récupérer le texte choisi' : 'Récupérer celui du PC', function () { dis2({ t: 'copie' }); }))),
      s.tel ? null : bloc('Son', inter('Écouter le son du PC', !video.muted, function (v) { video.muted = !v; }))
    ].filter(Boolean));
    passeur.hidden = !multi; if (multi) { var e = s.ecrans[s.ecran] || {}; passeur.replaceChildren(e.tous ? ic('tous') : h('b', { text: (s.ecran + 1) + '/' + s.ecrans.filter(function (x) { return !x.tous; }).length })); passeur.title = 'Écran suivant'; passeur.setAttribute('aria-label', (e.tous ? 'Tous les écrans' : 'Écran ' + (s.ecran + 1)) + '. Passer au suivant'); }
    var bo = function (k, n, f, on) { return h('button', { type: 'button', title: n, 'aria-label': n, 'aria-pressed': on === undefined ? null : String(on), onclick: f }, ic(k)); };
    bas.hidden = !(s.tel || TACT); bas.replaceChildren.apply(bas, (s.tel ? [bo('retour', 'Retour', function () { dis2({ t: 'nav', v: 'retour' }); }), bo('accueil', 'Accueil', function () { dis2({ t: 'nav', v: 'accueil' }); }), bo('recents', 'Applis ouvertes', function () { dis2({ t: 'nav', v: 'recents' }); })] : []).concat(TACT ? [bo('clavier', 'Clavier', function () { saisie.value = ' '; saisie.focus(); })] : []).concat(TACT && !s.tel ? [bo(s.mode === 'pave' ? 'pave' : 'doigt', s.mode === 'pave' ? 'Mode pavé, passer au doigt' : 'Mode doigt, passer au pavé', function () { s.mode = s.mode === 'pave' ? 'doigt' : 'pave'; garde('mode', s.mode); dit(s.mode === 'pave' ? 'Pavé : ton doigt déplace la flèche.' : 'Doigt : touche là où tu veux cliquer.'); barre(s); })] : []));
    poignee.hidden = false; $('#cote').hidden = false;
  }
  function colleLa() { lisPP().then(function (t) { if (!t) return dit('Ton presse-papiers est vide.'); if (t.length > 200000) return dit('Ce texte est trop long.'); dis2({ t: 'colle', v: t }); dit(S.tel ? 'Texte envoyé au téléphone.' : 'Copié sur le PC. Colle-le avec Ctrl + V.'); }, function () { dit('Ton navigateur refuse le presse-papiers.'); }); }

  /* la poignée se clique, et se glisse le long du bord */
  (function () {
    var cote = $('#cote'), y0 = null, h0, glisse = false, pos = function (v) { cote.style.top = Math.max(12, Math.min(88, v)) + '%'; }; pos(parseFloat(garde('poignee')) || 50);
    poignee.addEventListener('pointerdown', function (e) { y0 = e.clientY; h0 = parseFloat(cote.style.top); glisse = false; poignee.setPointerCapture(e.pointerId); });
    poignee.addEventListener('pointermove', function (e) { if (y0 === null) return; if (Math.abs(e.clientY - y0) > 6) glisse = true; if (glisse) pos(h0 + (e.clientY - y0) / innerHeight * 100); });
    poignee.addEventListener('pointerup', function () { y0 = null; if (glisse) garde('poignee', parseFloat(cote.style.top)); }); poignee.addEventListener('pointercancel', function () { y0 = null; });
    poignee.addEventListener('click', function () { if (glisse) { glisse = false; return; } ouvreVolet(!volet.classList.contains('on')); });
  })();
  $('#cote').addEventListener('keydown', function (e) { if (e.key === 'Escape' && volet.classList.contains('on')) { e.stopPropagation(); ouvreVolet(false); } });

  /* ---------------------------------------------------------------- zoom de l'image */
  var Z = { k: 1, x: 0, y: 0 };
  function zoome(k, x, y) { var w = ecran.clientWidth, H = ecran.clientHeight; Z.k = Math.max(1, Math.min(8, k)); Z.x = Math.min(0, Math.max(w - w * Z.k, x)); Z.y = Math.min(0, Math.max(H - H * Z.k, y)); video.style.transform = Z.k === 1 ? '' : 'translate(' + Z.x.toFixed(1) + 'px,' + Z.y.toFixed(1) + 'px) scale(' + Z.k.toFixed(4) + ')'; }
  function autour(k, cx, cy) { var r = k / Z.k; zoome(k, cx - (cx - Z.x) * r, cy - (cy - Z.y) * r); }
  function pleinK() { var w = ecran.clientWidth, H = ecran.clientHeight, l = video.videoWidth || 16, t = video.videoHeight || 9; return l / (l * Math.min(w / l, H / t)) / (devicePixelRatio || 1); }
  function vueNette() { if (!S) return; var k = S.reel ? pleinK() : 1; zoome(k, (ecran.clientWidth - ecran.clientWidth * k) / 2, (ecran.clientHeight - ecran.clientHeight * k) / 2); }
  function suis(cx, cy) { var w = ecran.clientWidth, H = ecran.clientHeight; if (Z.k > 1) zoome(Z.k, -(w * Z.k - w) * Math.max(0, Math.min(1, (cx / w - .08) / .84)), -(H * Z.k - H) * Math.max(0, Math.min(1, (cy / H - .08) / .84))); }
  addEventListener('resize', function () { if (S) { if (S.reel) vueNette(); else zoome(Z.k, Z.x, Z.y); } }); video.addEventListener('resize', function () { if (S && S.reel) vueNette(); });

  /* ---------------------------------------------------------------- souris, doigts, clavier */
  var prochain = null, img = 0; ecran.tabIndex = -1;
  function cadre() { var r = video.getBoundingClientRect(), l = video.videoWidth || 16, H = video.videoHeight || 9, k = Math.min(r.width / l, r.height / H), w = l * k, z = H * k; return { x: r.left + (r.width - w) / 2, y: r.top + (r.height - z) / 2, w: w, h: z }; }
  function lieu(e) { var c = cadre(); return { x: Math.max(0, Math.min(1, (e.clientX - c.x) / c.w)), y: Math.max(0, Math.min(1, (e.clientY - c.y) / c.h)) }; }
  function va(p) { if (S) S.pos = p; prochain = p; if (!img) img = requestAnimationFrame(vide); } function vide() { if (img) cancelAnimationFrame(img); img = 0; if (prochain) { dis2({ t: 'm', x: +prochain.x.toFixed(5), y: +prochain.y.toFixed(5) }); prochain = null; } }
  function bouton(b, e) { vide(); S.bas['b' + b] = e; dis2({ t: 'b', b: b, e: e ? 1 : 0 }); }
  function clic(b) { bouton(b, true); bouton(b, false); }
  var T = null;
  video.addEventListener('pointerdown', function (e) {
    if (!S || !S.ok) return; e.preventDefault(); if (volet.classList.contains('on')) { ouvreVolet(false); if (e.pointerType === 'touch') return; }
    if (e.pointerType !== 'touch') { ecran.focus(); video.setPointerCapture(e.pointerId); va(lieu(e)); bouton(e.button, true); return; }
    if (!T) T = { d: {}, n: 0, t: Date.now(), bouge: 0, pave: S.mode === 'pave' && !S.tel }; T.d[e.pointerId] = { x: e.clientX, y: e.clientY }; var l = Object.values(T.d); T.n = Math.max(T.n, l.length);
    if (T.n === 1) {
      T.p = lieu(e); if (S.tel) T.long = setTimeout(function () { if (T && T.n === 1 && !T.tire) { va(T.p); bouton(0, true); T.tire = true; } }, 90); // un vrai doigt posé : le téléphone fait le reste
      else T.long = setTimeout(function () { if (T && T.n === 1 && T.bouge < 12) { if (!T.pave) va(T.p); bouton(0, true); T.tire = true; navigator.vibrate && navigator.vibrate(15); } }, 420);
    } else { clearTimeout(T.long); if (l.length === 2) { T.ecart = Math.hypot(l[0].x - l[1].x, l[0].y - l[1].y); T.k = Z.k; T.de = 0; } }
  });
  video.addEventListener('pointermove', function (e) {
    if (!S || !S.ok) return; if (e.pointerType !== 'touch') { if (Z.k > 1 && !S.bas.b0) { var r = ecran.getBoundingClientRect(); suis(e.clientX - r.left, e.clientY - r.top); } va(lieu(e)); return; }
    if (!T || !T.d[e.pointerId]) return; var a = T.d[e.pointerId], dx = e.clientX - a.x, dy = e.clientY - a.y; T.bouge += Math.abs(dx) + Math.abs(dy); a.x = e.clientX; a.y = e.clientY;
    if (T.n >= 2) {
      var l = Object.values(T.d); if (l.length !== 2) return; var ec = Math.hypot(l[0].x - l[1].x, l[0].y - l[1].y), cx = (l[0].x + l[1].x) / 2, cy = (l[0].y + l[1].y) / 2; if (!T.sens) { T.de += Math.hypot(dx, dy); if (Math.abs(ec - T.ecart) > 28) T.sens = 'zoom'; else if (T.de > 34) T.sens = Z.k > 1.02 ? 'zoom' : 'roule'; T.cx = cx; T.cy = cy; return; }
      if (T.sens === 'roule') dis2({ t: 'r', x: -dx * 1.1, y: -dy * 1.1 }); else { var k = Math.max(1, T.k * ec / T.ecart); if (k < 1.04) k = 1; autour(k, cx, cy); zoome(Z.k, Z.x + cx - T.cx, Z.y + cy - T.cy); T.cx = cx; T.cy = cy; } return;
    }
    if (T.pave) { var c = cadre(), p = S.pos || { x: .5, y: .5 }, v = Math.min(2.6, 1 + Math.hypot(dx, dy) / 14); p = { x: Math.max(0, Math.min(1, p.x + dx * v / c.w)), y: Math.max(0, Math.min(1, p.y + dy * v / c.h)) }; if (T.bouge > 5) { va(p); if (Z.k > 1) { zoome(Z.k, ecran.clientWidth / 2 - (c.x - Z.x + p.x * c.w), ecran.clientHeight / 2 - (c.y - Z.y + p.y * c.h)); } } return; }
    if (S.tel && !T.tire && T.bouge > 7) { clearTimeout(T.long); va(T.p); bouton(0, true); T.tire = true; }
    va(lieu(e));
  });
  function leve(e) {
    if (!S || !S.ok) { T = null; return; } if (e.pointerType !== 'touch') { va(lieu(e)); bouton(e.button, false); return; } if (!T) return; delete T.d[e.pointerId]; if (Object.keys(T.d).length) return; clearTimeout(T.long);
    if (T.tire) { bouton(0, false); if (!S.tel && T.bouge < 12) clic(2); } else if (T.bouge < 14 && Date.now() - T.t < 420) { if (!T.pave) va(T.p); if (S.tel && T.n >= 2) dis2({ t: 'nav', v: 'retour' }); else clic(T.n >= 2 ? 2 : 0); } T = null;
  }
  video.addEventListener('pointerup', leve); video.addEventListener('pointercancel', leve);
  ecran.addEventListener('contextmenu', function (e) { e.preventDefault(); });
  video.addEventListener('wheel', function (e) { if (!S || !S.ok) return; e.preventDefault(); var k = e.deltaMode === 1 ? 32 : e.deltaMode === 2 ? 600 : 1; dis2({ t: 'r', x: e.deltaX * k, y: e.deltaY * k }); }, { passive: false });
  function touche(e, bas) {
    if (!S || !S.ok || fen.open || e.target === saisie && !e.code) return; if (!e.code || e.isComposing) return; if (e.target.closest && e.target.closest('#volet,#cote,#bas')) return;
    e.preventDefault(); e.stopPropagation(); if (S.tel) { if (!bas) return; if (e.key.length === 1 && !e.ctrlKey && !e.metaKey) dis2({ t: 'txt', v: e.key }); else if (e.code === 'KeyV' && e.ctrlKey) colleLa(); else dis2({ t: 'k', c: e.code, e: 1 }); return; }
    if (bas && e.repeat) { dis2({ t: 'k', c: e.code, e: 2 }); return; }
    if (e.code === 'AltRight' && S.bas.ControlLeft) { dis2({ t: 'k', c: 'ControlLeft', e: 0 }); delete S.bas.ControlLeft; } // AltGr sous Windows se présente comme Ctrl + Alt
    if (bas) S.bas[e.code] = 1; else delete S.bas[e.code]; dis2({ t: 'k', c: e.code, e: bas ? 1 : 0 });
  }
  addEventListener('keydown', function (e) { touche(e, true); }, true); addEventListener('keyup', function (e) { touche(e, false); }, true);
  function relache() { if (!S || !S.ok) return; for (var k in S.bas) if (S.bas[k]) dis2(k[0] === 'b' && k.length === 2 ? { t: 'b', b: +k[1], e: 0 } : { t: 'k', c: k, e: 0 }); S.bas = {}; }
  addEventListener('blur', relache); document.addEventListener('visibilitychange', function () { if (document.hidden) relache(); else { liste(); if (S && S.ok) veille(true); } });
  saisie.addEventListener('beforeinput', function (e) { // clavier d'un téléphone : du texte, pas des touches
    if (!S || !S.ok) return; var i = e.inputType; e.preventDefault(); if (i === 'insertLineBreak' || i === 'insertParagraph') combi('Enter'); else if (i.indexOf('deleteContentBackward') === 0) combi('Backspace'); else if (e.data) dis2({ t: 'txt', v: e.data.slice(0, 500) });
  });
  saisie.addEventListener('input', function () { saisie.value = ' '; });
  var lie = /^#lier=([A-Z0-9]{8})$/.exec(location.hash); if (lie) { history.replaceState(null, '', location.pathname); ajoute(lie[1]); } // ouvert depuis la fenêtre MyRemote du PC
  liste(); setInterval(liste, 5000);
})();
