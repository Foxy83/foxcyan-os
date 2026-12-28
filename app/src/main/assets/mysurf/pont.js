/* Relie la page du jeu à l'application, comme dans MySurf sur ordinateur. */
window.addEventListener('MySurf:demande', function (e) {
  var d = e.detail, r = function (o) { window.dispatchEvent(new CustomEvent('MySurf:reponse', { detail: Object.assign({ i: d.i }, o) })); };
  browser.runtime.sendNativeMessage('mysurf', { a: d.a, d: d.d }).then(function (t) { var j = JSON.parse(t); r(j && j.ok ? { ok: true, r: j.r } : { ok: false, m: j && j.m || 'Erreur' }); }, function () { r({ ok: false, m: 'Erreur' }); });
});
