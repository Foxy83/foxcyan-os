/* MySurf : les mêmes onglets et les mêmes dossiers sur tous les ordinateurs d'un Foxcyan ID.
   Une seule liste commune. Chaque ordinateur compare trois états (le dernier commun, le sien, celui des autres) et réunit les changements. */
import { setTimeout, clearTimeout, setInterval } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {}; ChromeUtils.defineESModuleGetters(lazy, { SessionStore: "resource:///modules/sessionstore/SessionStore.sys.mjs", PrivateBrowsingUtils: "resource://gre/modules/PrivateBrowsingUtils.sys.mjs" });
const web = u => /^https?:\/\//.test(u) && u.length <= 2000, MAX = 500, CLE = "ms-fil", VIDE = "about:newtab"; // VIDE : un nouvel onglet rangé dans un dossier, pour que le dossier voyage même sans site dedans
const pareil = (a, b) => JSON.stringify(a) === JSON.stringify(b);
export const Fil = {
  arrive: new WeakMap(), // onglets venus d'un autre ordinateur, pas encore utilisés ici : leur adresse d'origine
  get actif() { return Services.prefs.getBoolPref("mysurf.fil", true); },
  get d() { const D = this.C.D; return (D.fil && D.fil.uid === this.C.moi?.id ? D.fil : (D.fil = { uid: this.C.moi?.id || 0, v: 0, base: null })); },
  fenetres() { return [...Services.wm.getEnumerator("navigator:browser")].filter(w => !w.closed && w.gBrowser && w.toolbar.visible && !lazy.PrivateBrowsingUtils.isWindowPrivate(w)); },
  debut(C) {
    if (this.C) return; this.C = C; this.neuf = true; // au démarrage, un onglet absent n'est pas un onglet fermé
    lazy.SessionStore.promiseAllWindowsRestored.then(() => { this.pret = true; for (const w of this.fenetres()) this.suit(w); this.synchro(); setInterval(() => this.tic(), 20000); });
    Services.obs.addObserver(() => { this.fini = true; }, "quit-application-granted");
    Services.obs.addObserver(w => w.addEventListener("load", () => setTimeout(() => { if (!w.closed && w.gBrowser) this.suit(w); }, 1500), { once: true }), "domwindowopened");
  },
  tic() { const i = Cc["@mozilla.org/widget/useridleservice;1"].getService(Ci.nsIUserIdleService).idleTime, n = Date.now(); if (i > 300000 && n - (this.der || 0) < 110000) return; this.synchro(); },
  suit(w) {
    if (w.mysurfFil) return; w.mysurfFil = true; const b = () => this.bientot(), c = w.gBrowser.tabContainer;
    for (const e of ["TabOpen", "TabMove", "TabPinned", "TabUnpinned", "TabGrouped", "TabUngrouped", "TabGroupCreate", "TabGroupUpdate", "TabGroupCollapse", "TabGroupExpand", "TabAttrModified"]) w.addEventListener(e, b); c.addEventListener("TabClose", b);
    const main = () => { const t = w.gBrowser.selectedTab; if (this.arrive.has(t)) this.arrive.delete(t); }; w.gBrowser.tabpanels.addEventListener("mousedown", main, true); w.gBrowser.tabpanels.addEventListener("keydown", main, true); w.gURLBar.inputField.addEventListener("keydown", main, true);
    w.gBrowser.addTabsProgressListener({ onLocationChange: (x, p) => { if (p.isTopLevel) b(); } });
  },
  bientot() { if (this.pose || this.fini || !this.pret) return; clearTimeout(this.att); this.att = setTimeout(() => this.synchro(), 2500); },
  id(t) { let i = lazy.SessionStore.getCustomTabValue(t, CLE); if (!i || this.vus.has(i)) { i = Services.uuid.generateUUID().toString().slice(1, 9) + Date.now().toString(36); lazy.SessionStore.setCustomTabValue(t, CLE, i); } this.vus.add(i); return i; },
  adresse(t) { if (this.arrive.has(t)) return this.arrive.get(t); const b = t.linkedBrowser; let u = b.currentURI.spec; if (t.hasAttribute("pending") || u === "about:blank") { try { const s = JSON.parse(lazy.SessionStore.getTabState(t)); u = s.entries?.[(s.index || s.entries.length) - 1]?.url || s.userTypedValue || u; } catch (e) {} } return u; },
  vide(u) { return u === VIDE || u === "about:home" || u === "about:blank" || !!this.C.M.accueil && u.startsWith(this.C.M.accueil); },
  /* l'état d'ici : { o: ordre, t: { id: [adresse, titre, dossier, épinglé] }, g: { id: [nom, couleur, replié] } } */
  ici() {
    const s = { o: [], t: {}, g: {}, n: 2 }; this.vus = new Set(); this.ou = new Map();
    for (const w of this.fenetres()) for (const t of [...w.gBrowser.tabs]) {
      if (t.closing || s.o.length >= MAX) continue; let u = this.adresse(t); const g = t.group; if (!web(u)) { if (!g || !this.vide(u)) continue; u = VIDE; } const i = this.id(t);
      s.o.push(i); s.t[i] = [u, u === VIDE ? "" : (t.label || "").slice(0, 200), g?.id || "", t.pinned ? 1 : 0]; this.ou.set(i, t); if (g) s.g[g.id] = [g.label || "", g.color || "", g.collapsed ? 1 : 0];
    }
    return s;
  },
  reunit(b, l, r) { // b : dernier état commun, l : ici, r : les autres
    const m = { o: [], t: {}, g: {}, n: 2 }, ids = new Set([...r.o, ...l.o]);
    for (const i of ids) {
      const B = b.t[i], L = l.t[i], R = r.t[i]; let v;
      if (L && R) v = L.map((x, k) => (B && x !== B[k] ? x : R[k])); else if (L) v = B && L[0] === B[0] && !(L[0] === VIDE && r.n !== 2) ? null : L; else v = B && R[0] === B[0] ? null : R; // fermé d'un côté, sauf si l'autre a continué dedans
      if (v) m.t[i] = v;
    }
    const chg = !pareil(l.o.filter(i => b.t[i] && r.t[i]), b.o.filter(i => l.t[i] && r.t[i])), P = chg ? l.o : r.o, S = chg ? r.o : l.o; m.o = P.filter(i => m.t[i]);
    S.forEach((i, k) => { if (!m.t[i] || m.o.includes(i)) return; let p = -1; for (let j = k - 1; j >= 0 && p < 0; j--) p = m.o.indexOf(S[j]); m.o.splice(p + 1, 0, i); }); m.o = m.o.slice(0, MAX);
    for (const i in m.t) if (!m.o.includes(i)) delete m.t[i];
    for (const g of new Set(Object.values(m.t).map(x => x[2]).filter(Boolean))) { const B = b.g[g], L = l.g[g], R = r.g[g]; m.g[g] = L && R ? L.map((x, k) => (B && x !== B[k] ? x : R[k])) : L || R || ["", "", 0]; }
    return m;
  },
  synchro() { return (this.vol ||= this.tour().catch(e => { if (e.s !== 401) console.error("MySurf onglets", e); }).finally(() => { this.vol = null; })); },
  async tour() {
    const C = this.C; if (!C?.moi || !this.actif || !this.pret || this.fini || !this.fenetres().length) return; this.der = Date.now(); const d = this.d;
    for (let n = 0; n < 4; n++) {
      const j = await C.api("onglets&v=" + (this.R ? d.v : -1)); if (this.fini || this.d !== d || !this.fenetres().length) return; if (j.d) this.R = this.propre(j.d); else if (!j.v) this.R = { o: [], t: {}, g: {}, n: 2 }; const r = this.R, l = this.ici(); let b = d.base;
      if (!b) { // premier lien : on réunit, sans ouvrir deux fois la même page
        const pris = new Set(l.o); for (const i of [...l.o]) { const k = r.o.find(x => !pris.has(x) && r.t[x][0] === l.t[i][0]); if (!k) continue; pris.add(k); lazy.SessionStore.setCustomTabValue(this.ou.get(i), CLE, k); l.o[l.o.indexOf(i)] = k; l.t[k] = [...l.t[i].slice(0, 2), r.t[k][2] || l.t[i][2], r.t[k][3]]; delete l.t[i]; this.ou.set(k, this.ou.get(i)); this.ou.delete(i); }
        b = { o: [], t: {}, g: {} };
      } else if (this.neuf) { b = structuredClone(b); for (const i of b.o) if (!l.t[i]) delete b.t[i]; b.o = b.o.filter(i => b.t[i]); }
      const m = this.reunit(b, l, r); this.neuf = false; if (!pareil(m, l)) this.applique(m, l);
      if (pareil(m, r)) { d.v = j.v; d.base = m; C.garde(); return; }
      try { const k = await C.api("garder", { cle: "onglets", d: m, v: j.v }); d.v = k.v; d.base = m; this.R = m; C.garde(); return; } catch (e) { if (e.s !== 409) throw e; this.R = null; d.base = l.o.length ? m : d.base; }
    }
  },
  propre(d) { const r = { o: [], t: {}, g: {}, n: d.n === 2 ? 2 : 1 }, s = (x, n) => String(x ?? "").slice(0, n); for (const i of Array.isArray(d.o) ? d.o.slice(0, MAX) : []) { const x = d.t?.[i]; if (typeof i !== "string" || r.t[i] || !Array.isArray(x) || !(web(s(x[0], 2001)) || x[0] === VIDE && x[2])) continue; r.o.push(i); r.t[i] = [s(x[0], 2000), s(x[1], 200), s(x[2], 60), x[3] ? 1 : 0]; } for (const i of r.o) { const g = r.t[i][2], x = d.g?.[g]; if (g && !r.g[g]) r.g[g] = Array.isArray(x) ? [s(x[0], 100), s(x[1], 20), x[2] ? 1 : 0] : ["", "", 0]; } return r; },
  applique(m, l) {
    this.pose = true; const nul = Services.scriptSecurityManager.createNullPrincipal({}), w = Services.wm.getMostRecentWindow("navigator:browser"), W = this.fenetres().includes(w) ? w : this.fenetres()[0], G = W.gBrowser; let ouverts = 0;
    try {
      for (const i of l.o) if (!m.t[i]) { const t = this.ou.get(i); if (!t || t.closing) continue; const g = t.documentGlobal.gBrowser; if (g.tabs.length === 1) g.addTrustedTab(this.C.M.accueil || "about:newtab", { inBackground: false }); g.removeTab(t, { animate: false, skipPermitUnload: true }); this.ou.delete(i); }
      for (const i of m.o) {
        const [u, ti, , ep] = m.t[i]; let t = this.ou.get(i);
        if (!t && u === VIDE) { t = G.addTrustedTab(this.C.M.accueil || VIDE, { inBackground: true, skipAnimation: true }); lazy.SessionStore.setCustomTabValue(t, CLE, i); this.ou.set(i, t); }
        else if (!t) { t = G.addTab(u, { createLazyBrowser: true, lazyTabTitle: ti || u, inBackground: true, skipAnimation: true, pinned: !!ep, triggeringPrincipal: nul }); lazy.SessionStore.setCustomTabValue(t, CLE, i); this.arrive.set(t, u); this.ou.set(i, t); ouverts++; if (ep && !t.pinned) G.pinTab(t); }
        else { if (l.t[i] && l.t[i][0] !== u && u !== VIDE && !t.selected && !t.soundPlaying) { lazy.SessionStore.setTabState(t, { entries: [{ url: u, title: ti, triggeringPrincipal_base64: null }], extData: { [CLE]: i } }); this.arrive.set(t, u); } const g = t.documentGlobal.gBrowser; if (!!ep !== t.pinned) ep ? g.pinTab(t) : g.unpinTab(t); }
      }
      for (const g in m.g) { // dossiers
        const T = m.o.filter(i => m.t[i][2] === g).map(i => this.ou.get(i)).filter(t => t && !t.pinned), [n, c, r] = m.g[g]; if (!T.length) continue; let x = this.fenetres().map(f => f.gBrowser.getTabGroupById?.(g)).find(Boolean);
        if (!x) { const f = T[0].documentGlobal.gBrowser; x = f.addTabGroup(T.filter(t => t.documentGlobal.gBrowser === f), { id: g, label: n, color: c || undefined, insertBefore: T[0] }); } else { const y = T.filter(t => t.group !== x && t.documentGlobal === x.documentGlobal); if (y.length) x.addTabs(y); }
        if (x) { if ((x.label || "") !== n) x.label = n; if (c && x.color !== c) x.color = c; if (!!r !== x.collapsed && !T.some(t => t.selected)) x.collapsed = !!r; }
      }
      for (const i of m.o) { const t = this.ou.get(i); if (t?.group && !m.t[i][2]) t.documentGlobal.gBrowser.ungroupTab(t); }
      this.ordonne(m);
    } finally { setTimeout(() => { this.pose = false; }, 600); }
    if (ouverts) this.C.M.annonce(ouverts > 1 ? ouverts + " onglets retrouvés depuis tes autres ordinateurs." : "Un onglet retrouvé depuis un autre ordinateur.");
  },
  ordonne(m) { // remet dans l'ordre commun, fenêtre par fenêtre
    for (const w of this.fenetres()) { const g = w.gBrowser, veut = m.o.map(i => this.ou.get(i)).filter(t => t && t.documentGlobal === w && !t.closing), a = [...g.tabs].filter(t => veut.includes(t)); if (a.every((t, k) => t === veut[k])) continue; let p = null; for (const t of veut) { if (p && t.group === p.group && t.pinned === p.pinned && t._tPos !== p._tPos + 1 && g.moveTabAfter) try { g.moveTabAfter(t, p); } catch (e) { console.error(e); } p = t; } }
  },
};
