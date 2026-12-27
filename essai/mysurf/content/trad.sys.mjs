/* MySurf : traduction des pages par MyIA. Côté page : on lit les phrases visibles, on les remplace, et on suit la page quand elle change. */
const HORS = "script,style,noscript,template,code,pre,kbd,samp,textarea,input,select,svg,math,canvas,iframe,object,[translate=no],.notranslate,[contenteditable=''],[contenteditable=true]";
const LIGNE = /^(A|ABBR|B|BDI|BDO|CITE|DFN|EM|FONT|I|INS|LABEL|MARK|Q|S|SMALL|SPAN|STRONG|SUB|SUP|TIME|U|VAR|WBR|DEL)$/;
export class TradChild extends JSWindowActorChild {
  async receiveMessage({ name, data }) {
    if (name === "langue") return this.langue(); if (name === "va") return this.va(data); if (name === "original") return this.original(); return null;
  }
  async langue() {
    const d = this.document, b = d?.body; if (!b) return null; const h = (d.documentElement.lang || "").slice(0, 2).toLowerCase(), non = !!d.querySelector("meta[name=google][content=notranslate],html[translate=no]"), mdp = !!d.querySelector("input[type=password]");
    let t = ""; const w = d.createTreeWalker(b, 4, n => (n.parentElement?.closest(HORS) || !/\p{L}{3}/u.test(n.nodeValue) ? 2 : 1)); while (t.length < 3000 && w.nextNode()) t += w.currentNode.nodeValue.trim() + "\n";
    let l = h, sur = false; if (t.length > 120) try { const { LanguageDetector } = ChromeUtils.importESModule("resource://gre/modules/translations/LanguageDetector.sys.mjs"), r = await LanguageDetector.detectLanguage({ text: t }); if (r.confident && r.language) { l = r.language.slice(0, 2); sur = true; } } catch (e) {}
    return { l, sur: sur || (!!h && t.length > 120), non, mdp, actif: !!this.actif };
  }
  bloc(n) { let e = n.parentElement; while (e && LIGNE.test(e.tagName) && e.parentElement && e.parentElement !== this.document.body && !["flex", "grid", "inline-flex", "inline-grid"].includes(this.contentWindow.getComputedStyle(e.parentElement)?.display)) e = e.parentElement; return e; }
  va({ vers }) {
    if (this.actif) return; const w = this.contentWindow, d = this.document; this.actif = true; this.vers = vers; this.avant ||= new Map(); this.fait = new WeakSet(); this.file = []; this.cours = 0; this.compte = 0; this.dehors = new w.IntersectionObserver(l => { for (const x of l) if (x.isIntersecting) { this.dehors.unobserve(x.target); this.unite(x.target); } this.pompe(); }, { rootMargin: "600px 0px" });
    this.cherche(d.body); this.vue = new w.MutationObserver(l => { if (!this.actif) return; for (const m of l) { if (m.type === "characterData") { if (!this.miens?.has(m.target)) this.note(m.target); } else for (const n of m.addedNodes) if (n.nodeType === 1) this.cherche(n); else if (n.nodeType === 3) this.note(n); } });
    this.vue.observe(d.body, { childList: true, subtree: true, characterData: true }); this.lang0 = d.documentElement.lang;
  }
  cherche(r) { if (!r || r.closest?.(HORS)) return; const w = this.document.createTreeWalker(r, 4, n => (/\p{L}{2}/u.test(n.nodeValue) && !n.parentElement?.closest(HORS) ? 1 : 2)); while (w.nextNode()) this.note(w.currentNode); }
  note(n) { const b = n.parentElement && !n.parentElement.closest(HORS) && this.bloc(n); if (b) { (this.blocs ||= new WeakMap()); const s = this.blocs.get(b) || new Set(); s.add(n); this.blocs.set(b, s); this.dehors.observe(b); } }
  unite(b) {
    const s = [...(this.blocs.get(b) || [])].filter(n => n.isConnected && !this.fait.has(n)); this.blocs.delete(b); if (!s.length) return; s.sort((x, y) => (x.compareDocumentPosition(y) & 4 ? -1 : 1)); s.forEach(n => this.fait.add(n));
    const t = s.map(n => n.nodeValue.replace(/\s+/g, " ").trim().replaceAll("¦", "|")); if (s.length > 1 && s.length < 9 && t.join("").length < 1200) this.file.push({ n: s, t: t.join(" ¦ ") }); else s.forEach((n, i) => this.file.push({ n: [n], t: t[i].slice(0, 2500) }));
  }
  pompe() { while (this.actif && this.cours < 2 && this.file.length) { const l = []; let k = 0; while (this.file.length && l.length < 24 && (k < 900 || !l.length)) { const u = this.file.shift(); k += u.t.length; l.push(u); } this.cours++; this.lot(l).finally(() => { this.cours--; this.pompe(); this.etat(); }); } this.etat(); }
  etat() { const v = this.actif ? this.cours + this.file.length : 0; if (!!v !== this.occupe) { this.occupe = !!v; try { this.sendAsyncMessage("etat", { occupe: !!v }); } catch (e) {} } }
  async lot(l) {
    let r; for (let i = 0; i < 6 && this.actif; i++) { r = await this.sendQuery("lot", { l: l.map(u => u.t), vers: this.vers }).catch(e => ({ e: e.message })); if (r.l || r.fin) break; await new Promise(ok => this.contentWindow?.setTimeout(ok, 4000)); }
    if (r?.fin) { this.original(); return; } if (!r?.l || !this.actif) return; (this.miens ||= new WeakSet());
    l.forEach((u, i) => { const t = r.l[i]; if (!t) { if (u.n.length > 1) u.n.forEach(n => this.file.push({ n: [n], t: n.nodeValue.replace(/\s+/g, " ").trim() })); return; } const p = u.n.length > 1 ? t.split("¦") : [t]; u.n.forEach((n, j) => { if (!n.isConnected) return; const o = n.nodeValue; this.avant.set(n, o); this.miens.add(n); n.nodeValue = /^\s*/.exec(o)[0] + p[j].trim() + /\s*$/.exec(o)[0]; }); });
    if (l.length) this.document.documentElement.lang = this.vers;
  }
  original() { this.actif = false; this.vue?.disconnect(); this.dehors?.disconnect(); this.file = []; for (const [n, o] of this.avant || []) n.nodeValue = o; this.avant = new Map(); if (this.lang0 !== undefined) this.document.documentElement.lang = this.lang0; this.etat(); }
  didDestroy() { this.actif = false; }
}
export class TradParent extends JSWindowActorParent {
  get f() { return this.browsingContext?.topChromeWindow?.MySurfFenetre; }
  async receiveMessage({ name, data }) {
    if (name === "etat") { this.f?.tradEtat(this.browsingContext.top.embedderElement, data.occupe); return null; }
    if (name !== "lot") return null; const { Compte } = ChromeUtils.importESModule("chrome://mysurf/content/compte.sys.mjs");
    try { return { l: (await Compte.api("traduire", { l: data.l.map(String), vers: String(data.vers) })).l }; }
    catch (e) { const fin = e.s === 401 || e.s === 413 || e.j?.error === "ia_pause" || e.j?.error === "ia"; if (fin) { this.f?.dit(e.s === 401 ? "Connecte-toi avec ton Foxcyan ID pour traduire les pages." : e.message); this.f?.tradFin(this.browsingContext.top.embedderElement); } return { e: e.message, fin }; }
  }
}
