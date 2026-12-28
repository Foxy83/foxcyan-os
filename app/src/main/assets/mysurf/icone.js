/* L'icône du site, pour les cartes d'onglets et l'historique. */
(function () {
  'use strict'; let der = '';
  function dis() {
    const l = [...document.querySelectorAll('link[rel~="icon" i],link[rel="apple-touch-icon" i]')].filter(x => /^https?:/.test(x.href) && !/svg/.test(x.type) && !/\.svg(\?|$)/.test(x.href)), n = x => /apple/i.test(x.rel) ? 120 : Math.max(0, ...String(x.sizes || '').split(' ').map(y => parseInt(y, 10) || 0)) || 32;
    l.sort((a, b) => Math.abs(n(a) - 96) - Math.abs(n(b) - 96)); const u = l.length ? l[0].href : location.origin + '/favicon.ico', c = document.querySelector('meta[name="theme-color" i]');
    if (u === der) return; der = u; browser.runtime.sendNativeMessage('mysurf', { a: 'icone', u, h: location.host, s: matchMedia('(prefers-color-scheme: dark)').matches, c: c ? String(c.content).slice(0, 40) : '' }).catch(() => {});
  }
  dis(); setTimeout(dis, 2500);
})();
