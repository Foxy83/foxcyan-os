/* MyBlock est piloté par l'application : la fiche du site, les réglages et les exceptions du Foxcyan ID passent ici. */
(function () {
  'use strict';
  const p = browser.runtime.connectNative('mysurf');
  p.onMessage.addListener(async m => {
    if (m.a === 'exceptions') { window.dispatchEvent(new CustomEvent('MySurf:blocage', { detail: JSON.stringify(m.d) })); return; }
    let r = {}; try { const [t] = await browser.tabs.query({ active: true }); const q = Object.assign({ id: t ? t.id : -1, url: t ? t.url : '' }, m.m); r = await globalThis.MSTraite(q, {}) || {}; } catch (e) { r = { erreur: String(e) }; }
    p.postMessage({ a: 'reponse', i: m.i, r });
  });
  window.addEventListener('MySurf:demande', e => { try { const d = JSON.parse(e.detail); if (d.a === 'blocage') p.postMessage({ a: 'blocage', d: d.d }); } catch (x) {} });
})();
