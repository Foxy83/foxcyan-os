/* Si la recherche Google arrive quand même claire, MySurf l'assombrit dès les premiers mots et laisse les images comme elles sont. */
(function () {
  'use strict'; if (location.pathname !== '/search' || !matchMedia('(prefers-color-scheme: dark)').matches) return;
  const s = document.createElement('style'); s.textContent = 'html{background:#fff!important;filter:invert(.94) hue-rotate(180deg)!important}img,video,canvas,iframe{filter:invert(1) hue-rotate(180deg)!important}';
  const clair = () => { for (const e of [document.body, document.documentElement]) { const c = (getComputedStyle(e).backgroundColor.match(/[\d.]+/g) || []).map(Number); if (c.length > 2 && c[3] !== 0) return c[0] + c[1] + c[2] > 380; } const t = (getComputedStyle(document.body).color.match(/[\d.]+/g) || []).map(Number); return t[0] + t[1] + t[2] < 380; };
  const juge = () => { if (s.isConnected) return; if (document.body && document.body.childElementCount && clair()) document.documentElement.append(s); };
  let n = 0; const t = setInterval(() => { juge(); if (++n > 100 || s.isConnected || document.readyState === 'complete') clearInterval(t); }, 60); document.addEventListener('DOMContentLoaded', juge);
})();
