/* MySurf : pages sombres. Un site déjà sombre n'est jamais touché ; un site clair est retourné, sauf ses photos, vidéos et cadres. */
const P = Services.prefs, R = "invert(1) hue-rotate(180deg)", CSS_ = `html{filter:${R}!important;background:#f4f9fa!important;min-height:100%}
:is(img,video,canvas,picture>img,iframe,embed,object,svg image,[style*="background-image"],[style*="url("]):not(:is(img,video,canvas,iframe,embed,object,svg image,[style*="background-image"],[style*="url("]) *){filter:invert(1) hue-rotate(180deg)!important}
[style*="background-image"] :is(img,video,canvas,iframe){filter:none!important}:fullscreen{filter:none!important}video:fullscreen,iframe:fullscreen{filter:invert(1) hue-rotate(180deg)!important}@media print{html,html *{filter:none!important}}`;
const FEUILLE = "data:text/css;charset=utf-8," + encodeURIComponent(CSS_), clairs = new Set(); // sites déjà vus clairs : assombris dès l'arrivée, sans éclair blanc
export const exceptions = () => P.getStringPref("mysurf.sombre.non", "").split(",").filter(Boolean);
export class SombreChild extends JSWindowActorChild {
  get hote() { try { return this.browsingContext.top === this.browsingContext ? this.document.location.hostname : new URL(this.document.referrer || this.document.location.href).hostname; } catch (e) { return ""; } }
  veut() { return P.getBoolPref("mysurf.sombre", false) && !exceptions().includes(this.document?.location?.hostname || ""); }
  handleEvent(e) {
    const d = this.document; if (e.target !== d || !d.documentElement || !/html/.test(d.contentType)) return;
    if (e.type === "DOMDocElementInserted") { if (this.veut() && clairs.has(d.location.hostname)) this.pose(true); return; }
    this.juge(); if (e.type === "DOMContentLoaded") for (const t of [900, 3000]) this.contentWindow?.setTimeout(() => this.contentWindow && this.juge(), t);
  }
  receiveMessage() { this.juge(); }
  juge() { if (!this.document?.body) return; const v = this.veut() && !this.sombre(); if (v) clairs.add(this.document.location.hostname); else clairs.delete(this.document.location.hostname); this.pose(v); }
  pose(v) { const u = this.contentWindow?.windowUtils; if (!u || !!v === !!this.la) return; this.la = v; try { if (v) u.loadSheetUsingURIString(FEUILLE, u.AUTHOR_SHEET); else u.removeSheetUsingURIString(FEUILLE, u.AUTHOR_SHEET); } catch (e) { console.error(e); } }
  sombre() { // le vrai fond, à cinq endroits de la page
    const w = this.contentWindow, d = this.document, W = w.innerWidth, H = w.innerHeight; if (W < 40 || H < 40) return true; const lum = c => { const m = /([\d.]+)[, ]+([\d.]+)[, ]+([\d.]+)(?:[,/ ]+([\d.]+))?/.exec(c); return !m || (m[4] !== undefined && +m[4] < 0.5) ? null : (0.2126 * m[1] + 0.7152 * m[2] + 0.0722 * m[3]) / 255; }; let n = 0, s = 0;
    const base = /dark/.test(w.getComputedStyle(d.documentElement).colorScheme) ? 0.1 : 1;
    for (const [x, y] of [[0.5, 0.5], [0.04, 0.5], [0.96, 0.5], [0.5, 0.2], [0.5, 0.92]]) { let v = null, im = false; for (const e of d.elementsFromPoint(W * x, H * y)) { if (/^(IMG|VIDEO|CANVAS|IFRAME)$/.test(e.tagName)) { im = true; continue; } const c = w.getComputedStyle(e); v = lum(c.backgroundColor); if (v !== null) break; if (c.backgroundImage.includes("gradient")) { v = lum(c.backgroundImage.slice(c.backgroundImage.search(/rgba?\(/))); if (v !== null) break; } } if (v === null && im) continue; n++; s += v ?? base; }
    return n ? s / n < 0.45 : false;
  }
}
