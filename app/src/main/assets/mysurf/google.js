/* Sans compte Google, la recherche arrive claire : on lui demande sa version sombre, comme MySurf sur ordinateur. */
(function () {
  'use strict'; const G = /^www\.google\.[a-z]{2,3}(\.[a-z]{2})?$/, sombre = () => matchMedia('(prefers-color-scheme: dark)').matches;
  browser.webRequest.onBeforeSendHeaders.addListener(d => { if (!G.test(new URL(d.url).host) || !sombre()) return {}; const h = d.requestHeaders.filter(x => x.name.toLowerCase() !== 'sec-ch-prefers-color-scheme'); h.push({ name: 'Sec-CH-Prefers-Color-Scheme', value: '"dark"' }); return { requestHeaders: h }; }, { urls: ['https://*/*'], types: ['main_frame', 'xmlhttprequest'] }, ['blocking', 'requestHeaders']);
})();
