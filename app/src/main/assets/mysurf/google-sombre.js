/* La recherche Google reste claire sans compte : MySurf l'assombrit, et laisse les images comme elles sont. */
(function () {
  'use strict'; if (!matchMedia('(prefers-color-scheme: dark)').matches || !/^\/(search)?$/.test(location.pathname)) return;
  const s = document.createElement('style'); s.textContent = 'html{background:#fff!important;filter:invert(.94) hue-rotate(180deg)!important}img,video,canvas,iframe,[style*="background-image"]{filter:invert(1) hue-rotate(180deg)!important}[style*="background-image"] img{filter:none!important}'; document.documentElement.append(s);
  document.addEventListener('DOMContentLoaded', () => { const c = (getComputedStyle(document.body).backgroundColor.match(/[\d.]+/g) || []).map(Number); if (c.length > 2 && c[3] !== 0 && c[0] + c[1] + c[2] < 300) s.remove(); });
})();
