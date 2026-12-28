/* Page du jeu : la même dans MySurf (même sans Internet) et sur surf.foxcyan.fr/jeu. Les scores vont dans MyCloud avec un Foxcyan ID. */
(function () {
  'use strict';
  var $ = function (i) { return document.getElementById(i); }, ICI = location.protocol === 'moz-extension:', Q = new URLSearchParams(location.search), CADRE = Q.get('embed') === '1', defi = Math.max(0, Math.min(999999, parseInt(Q.get('s'), 10) || 0)), nom = (Q.get('p') || '').replace(/[<>]/g, '').slice(0, 40), nb = function (n) { return n.toLocaleString('fr-FR'); };
  if (CADRE) document.body.classList.add('cadre'); if (ICI) $('ret').href = 'index.html';
  var L = { record: 0, attente: 0 }; try { Object.assign(L, JSON.parse(localStorage.getItem('renard') || '{}')); } catch (e) {} function garde() { try { localStorage.setItem('renard', JSON.stringify(L)); } catch (e) {} }

  /* serveur : par le navigateur dans MySurf, directement sur le site */
  var num = 0, att = {}, csrf = ''; addEventListener('MySurf:reponse', function (e) { var o = e.detail, a = att[o.i]; if (a) { delete att[o.i]; if (o.ok) a[0](o.r); else a[1](new Error(o.m)); } });
  function pont(a, d) { return new Promise(function (ok, ko) { var i = ++num; att[i] = [ok, ko]; window.dispatchEvent(new CustomEvent('MySurf:demande', { detail: { i: i, a: a, d: d === undefined ? null : d } })); }); }
  function api(q, corps) { return fetch('/api.php?a=' + q, corps ? { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Fx-CSRF': csrf }, body: JSON.stringify(corps) } : { cache: 'no-store' }).then(function (r) { return r.json().then(function (j) { if (!j.ok) throw Object.assign(new Error(j.message), { c: j.error }); return j; }); }); }
  function lis() { return ICI ? pont('scores') : api('score').then(function (j) { csrf = j.csrf; return j; }); }
  function envoie(s) { return ICI ? pont('score', s) : api('score', { s: s }); }
  var relie = false;
  function dis(t, lien) { var e = $('etat'); e.textContent = t; if (lien) { var a = document.createElement('a'); a.textContent = lien[0]; a.href = lien[1] || '#'; if (lien[2]) a.onclick = function (x) { x.preventDefault(); lien[2](); }; e.append(' ', a); } }
  function recu(j) { relie = true; L.record = Math.max(L.record, j.record || 0); L.attente = 0; garde(); J.record(L.record); affiche(); dis('Scores rangés dans MyCloud.'); }
  function rate(e) { if (e && e.c === 'connexion' || /Foxcyan ID/.test(e && e.message || '')) dis('Scores gardés ici.', ICI ? ['Les garder dans MyCloud', '', function () { pont('connexion'); }] : ['Se connecter pour les garder dans MyCloud', '/auth/login.php?next=jeu/']); else dis('Hors ligne : ton score partira dans MyCloud au retour d’Internet.'); }
  function affiche() { $('rec').textContent = (defi ? 'Défi' + (nom ? ' de ' + nom : '') + ' : ' + nb(defi) + '. ' : '') + (L.record ? 'Ton record : ' + nb(L.record) : 'Pas encore de record'); }

  var fini = 0, J = Renard($('jeu'), { record: L.record, graine: 1, surEtat: function () { $('msg').hidden = true; },
    surFin: function (s, neuf, record) {
      fini = s; L.record = record; L.attente = Math.max(L.attente, s); garde(); affiche(); var bat = defi && s > defi;
      setTimeout(function () { $('msg').hidden = false; $('msg').classList.toggle('neuf', neuf || !!bat); $('t').textContent = bat ? 'Défi réussi !' : neuf ? 'Nouveau record !' : 'Attrapé !'; $('p').textContent = nb(s) + ' points' + (defi && !bat ? ', il en faut ' + nb(defi + 1) + ' pour gagner le défi.' : neuf ? '.' : '. Record : ' + nb(record) + '.'); $('go').textContent = 'Rejouer'; $('part').hidden = !s; }, 380);
      envoie(s).then(recu).catch(rate);
    } });
  if (defi) { $('t').textContent = 'Bats ' + nb(defi) + ' points'; if (nom) $('p').prepend(nom + ' te défie. '); } affiche();
  lis().then(function (j) { var a = L.attente; recu(j); if (a) envoie(a).then(recu).catch(rate); }).catch(rate); addEventListener('online', function () { if (L.attente) envoie(L.attente).then(recu).catch(rate); });

  /* commandes */
  var c = $('jeu'), pret = function () { return J.etat() !== 'ko' || !$('msg').hidden; }, bas = false;
  function appuie() { if (pret()) J.appuie(); }
  addEventListener('keydown', function (e) { if (e.target.closest('button,a') && e.code !== 'ArrowUp') return; if (e.code === 'Space' || e.code === 'ArrowUp' || e.code === 'KeyW') { e.preventDefault(); if (!e.repeat && !bas) { bas = true; appuie(); } } else if (e.code === 'ArrowDown') { e.preventDefault(); J.descend(); } else if (e.key === 'Escape' && ICI) location.href = 'index.html'; });
  addEventListener('keyup', function (e) { if (/^(Space|ArrowUp|KeyW)$/.test(e.code)) { bas = false; J.relache(); } });
  c.addEventListener('pointerdown', function (e) { if (e.button) return; e.preventDefault(); c.focus({ preventScroll: true }); try { c.setPointerCapture(e.pointerId); } catch (x) {} appuie(); }); ['pointerup', 'pointercancel'].forEach(function (n) { c.addEventListener(n, function () { J.relache(); }); }); c.addEventListener('contextmenu', function (e) { e.preventDefault(); });
  $('go').onclick = function () { c.focus({ preventScroll: true }); J.part(); };
  var muet = false; try { muet = localStorage.getItem('renard-muet') === '1'; } catch (e) {} function son() { J.muet(muet); $('son').textContent = muet ? 'Son coupé' : 'Son activé'; $('son').setAttribute('aria-pressed', String(!muet)); } son(); $('son').onclick = function () { muet = !muet; try { localStorage.setItem('renard-muet', muet ? '1' : '0'); } catch (e) {} son(); };
  $('part').onclick = function () { // publication MySocial : le lien s'affiche en jeu jouable, avec le score à battre
    var u = 'https://surf.foxcyan.fr/jeu/?s=' + fini + (MOI ? '&p=' + encodeURIComponent(MOI) : ''), x = 'https://social.foxcyan.fr/mypage/?partager=' + encodeURIComponent(u); if (ICI) pont('social', x); else window.open(x, '_blank', 'noopener'); };
  var MOI = ''; if (ICI) pont('lire').then(function (v) { MOI = v.compte ? v.compte.nom : ''; }).catch(function () {}); else api('etat').then(function (j) { MOI = j.compte.nom; }).catch(function () {});
  if (!CADRE) c.focus({ preventScroll: true });
})();
