/* Si la recherche Google arrive quand même claire, MySurf l'assombrit et laisse les images comme elles sont. */
(function () {
  'use strict'; if (location.pathname !== '/search' || !matchMedia('(prefers-color-scheme: dark)').matches) return;
  const c = (getComputedStyle(document.body).backgroundColor.match(/[\d.]+/g) || []).map(Number); if (c.length > 2 && c[3] !== 0 && c[0] + c[1] + c[2] < 300) return;
  const s = document.createElement('style'); s.textContent = 'html{background:#fff!important;filter:invert(.94) hue-rotate(180deg)!important}img,video,canvas,iframe{filter:invert(1) hue-rotate(180deg)!important}'; document.documentElement.append(s);
})();
