/* MySurf : les mêmes favoris sur tous les ordinateurs d'un Foxcyan ID.
   Comme pour les onglets : le dernier état commun, celui d'ici et celui des autres sont réunis. Une copie locale est faite avant tout grand changement. */
import { setTimeout, clearTimeout, setInterval } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {}; ChromeUtils.defineESModuleGetters(lazy, { PlacesUtils: "resource://gre/modules/PlacesUtils.sys.mjs", PlacesBackups: "resource://gre/modules/PlacesBackups.sys.mjs" });
const RAC = ["toolbar_____", "menu________", "unfiled_____", "mobile______"], MAX = 6000, GUID = /^[a-zA-Z0-9_-]{12}$/, pareil = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const url = u => typeof u === "string" && u.length <= 4000 && /^(https?|ftp|about|javascript|data|moz-extension|file|place|view-source|chrome):/i.test(u);
export const Favoris = {
  get d() { const D = this.C.D; return (D.fav && D.fav.uid === this.C.moi?.id ? D.fav : (D.fav = { uid: this.C.moi?.id || 0, v: 0, base: null, alias: {} })); }, // alias : identifiant d'ici -> identifiant commun
  get actif() { return Services.prefs.getBoolPref("mysurf.favoris.synchro", true); },
  debut(C) {
    if (this.C) return; this.C = C; const b = () => { if (this.pose) return; clearTimeout(this.att); this.att = setTimeout(() => this.synchro(), 3000); };
    lazy.PlacesUtils.observers.addListener(["bookmark-added", "bookmark-removed", "bookmark-moved", "bookmark-title-changed", "bookmark-url-changed"], b); setInterval(() => this.synchro(), 90000); Services.obs.addObserver(() => { this.fini = true; }, "quit-application-granted");
  },
  /* { t: { id: [genre, dossier, titre, adresse] }, c: { dossier: [ids dans l'ordre] } } ; genre 0 dossier, 1 favori, 2 séparateur */
  async ici() {
    const s = { t: {}, c: {} }, A = this.d.alias; this.guid = new Map(RAC.map(r => [r, r])); let n = 0;
    const va = (x, id) => { s.c[id] = []; for (const e of x.children || []) { if (n++ > MAX) return; const g = e.type === lazy.PlacesUtils.TYPE_X_MOZ_PLACE_CONTAINER ? 0 : e.type === lazy.PlacesUtils.TYPE_X_MOZ_PLACE ? 1 : 2; if (g === 1 && !url(e.uri)) continue; const i = A[e.guid] || e.guid; if (s.t[i]) continue; this.guid.set(i, e.guid); s.t[i] = [g, id, (e.title || "").slice(0, 1000), g === 1 ? e.uri : ""]; s.c[id].push(i); if (!g) va(e, i); } };
    for (const r of RAC) { const x = await lazy.PlacesUtils.promiseBookmarksTree(r); if (x) va(x, r); else s.c[r] = []; } this.trop = n > MAX; return s;
  },
  propre(d) {
    const r = { t: {}, c: {} }; for (const x of RAC) r.c[x] = []; const T = d?.t || {}, K = d?.c || {};
    const va = p => { for (const i of Array.isArray(K[p]) ? K[p] : []) { const x = T[i]; if (typeof i !== "string" || !GUID.test(i) || r.t[i] || RAC.includes(i) || !Array.isArray(x) || Object.keys(r.t).length >= MAX) continue; const g = x[0] === 0 ? 0 : x[0] === 1 ? 1 : 2; if (g === 1 && !url(x[3])) continue; r.t[i] = [g, p, String(x[2] ?? "").slice(0, 1000), g === 1 ? x[3] : ""]; r.c[p].push(i); if (!g) { r.c[i] = []; va(i); } } }; for (const x of RAC) va(x); return r;
  },
  reunit(b, l, r) {
    const m = { t: {}, c: {} }, suite = (x, S) => { const o = []; const va = p => { for (const i of S.c[p] || []) { o.push(i); va(i); } }; va(x); return o; };
    for (const i of new Set([...Object.keys(r.t), ...Object.keys(l.t)])) { const B = b.t[i], L = l.t[i], R = r.t[i]; let v; if (L && R) v = L.map((x, k) => (B && x !== B[k] ? x : R[k])); else if (L) v = B && pareil(L, B) ? null : L; else v = B && pareil(R, B) ? null : R; if (v) m.t[i] = [...v]; }
    for (const i in m.t) for (let p = m.t[i][1], n = 0; !RAC.includes(p); p = m.t[p][1], n++) { // un dossier retiré ailleurs mais où l'on vient d'ajouter quelque chose : il reste
      if (!m.t[p]) { const x = l.t[p] || r.t[p] || b.t[p]; if (x && !x[0]) m.t[p] = [...x]; else { m.t[i][1] = "unfiled_____"; break; } } if (m.t[p][0] || n > 60) { m.t[i][1] = "unfiled_____"; break; } }
    for (const p of [...RAC, ...Object.keys(m.t).filter(i => !m.t[i][0])]) {
      const L = l.c[p] || [], R = r.c[p] || [], B = b.c[p] || [], com = i => L.includes(i) && R.includes(i) && B.includes(i), chg = !pareil(L.filter(com), B.filter(com)), P = L.length && (chg || !R.length) ? L : R, S = P === L ? R : L, o = P.filter(i => m.t[i]?.[1] === p);
      S.forEach((i, k) => { if (m.t[i]?.[1] !== p || o.includes(i)) return; let q = -1; for (let j = k - 1; j >= 0 && q < 0; j--) q = o.indexOf(S[j]); o.splice(q + 1, 0, i); }); m.c[p] = o;
    }
    for (const i in m.t) if (!m.c[m.t[i][1]].includes(i)) m.c[m.t[i][1]].push(i); return m;
  },
  /* premier lien : un favori identique, au même endroit, n'est pas mis en double */
  rapproche(l, r) {
    const A = this.d.alias, neuf = new Map(), va = (pl, pr) => { const pris = new Set(); for (const i of l.c[pl] || []) { const x = l.t[i]; if (r.t[i]) { if (!x[0]) va(i, i); continue; } const k = (r.c[pr] || []).find(j => !pris.has(j) && !l.t[j] && r.t[j][0] === x[0] && (x[0] === 1 ? r.t[j][3] === x[3] : r.t[j][2] === x[2] && x[0] === 0)); if (!k) continue; pris.add(k); neuf.set(i, k); if (!x[0]) va(i, k); } }; for (const p of RAC) va(p, p);
    if (!neuf.size) return l; const n = i => neuf.get(i) || i, s = { t: {}, c: {} }; for (const i in l.t) { const x = [...l.t[i]]; x[1] = n(x[1]); s.t[n(i)] = x; } for (const p in l.c) s.c[n(p)] = l.c[p].map(n); for (const [i, k] of neuf) { const g = this.guid.get(i); A[g] = k; this.guid.set(k, g); this.guid.delete(i); } return s;
  },
  async applique(m, l) {
    const P = lazy.PlacesUtils.bookmarks, o = { source: P.SOURCES?.SYNC }, sup = Object.keys(l.t).filter(i => !m.t[i]); if (sup.length > 10 || !this.copie) { this.copie = true; await lazy.PlacesBackups.create(undefined, true).catch(console.error); }
    this.pose = true; const T = { 0: P.TYPE_FOLDER, 1: P.TYPE_BOOKMARK, 2: P.TYPE_SEPARATOR };
    try {
      const cree = async p => { for (const i of m.c[p] || []) { const x = m.t[i], par = this.guid.get(p); if (!l.t[i]) { const libre = !(await P.fetch(i).catch(() => null)); const e = await P.insert({ ...(libre ? { guid: i } : {}), parentGuid: par, type: T[x[0]], ...(x[0] === 2 ? {} : { title: x[2] }), ...(x[0] === 1 ? { url: x[3] } : {}), ...o }).catch(e => { console.error("MySurf favoris", x[3], e); }); if (!e) continue; this.guid.set(i, e.guid); if (e.guid !== i) this.d.alias[e.guid] = i; }
        else { const y = l.t[i], ch = {}; if (y[1] !== x[1]) { ch.parentGuid = par; ch.index = -1; } if (x[0] !== 2 && y[2] !== x[2]) ch.title = x[2]; if (x[0] === 1 && y[3] !== x[3]) ch.url = x[3]; if (Object.keys(ch).length) await P.update({ guid: this.guid.get(i), ...ch, ...o }).catch(console.error); } if (!x[0]) await cree(i); } };
      for (const r of RAC) await cree(r);
      for (const i of sup) { const g = this.guid.get(i); if (g && await P.fetch(g).catch(() => null)) await P.remove({ guid: g, ...o }).catch(console.error); delete this.d.alias[g]; }
      for (const p in m.c) { const g = this.guid.get(p), q = m.c[p].map(i => this.guid.get(i)).filter(Boolean); if (g && q.length > 1 && !pareil(m.c[p], l.c[p])) await P.reorder(g, q, o).catch(console.error); }
    } finally { setTimeout(() => { this.pose = false; }, 400); }
  },
  synchro() { return (this.vol ||= this.tour().catch(e => { if (e.s !== 401) console.error("MySurf favoris", e); }).finally(() => { this.vol = null; })); },
  async tour() {
    const C = this.C; if (!C?.moi || !this.actif || this.fini) return; const d = this.d;
    for (let n = 0; n < 4; n++) {
      const j = await C.api("onglets&cle=favoris&v=" + (this.R ? d.v : -1)); if (this.fini || this.d !== d) return; if (j.d) this.R = this.propre(j.d); else if (!j.v) this.R = null;
      let l = await this.ici(); if (this.trop) return; const r = this.R || this.propre({}), b = d.base && j.v ? d.base : { t: {}, c: {} }; if (!d.base) l = this.rapproche(l, r);
      const m = this.reunit(b, l, r); if (!this.egal(m, l)) await this.applique(m, l);
      if (this.R && this.egal(m, r)) { d.v = j.v; d.base = m; C.garde(); return; }
      if (JSON.stringify(m).length > 1900000) return; try { const k = await C.api("garder", { cle: "favoris", d: m, v: j.v }); d.v = k.v; d.base = m; this.R = m; C.garde(); return; } catch (e) { if (e.s !== 409) throw e; this.R = null; d.base = m; }
    }
  },
  egal(a, b) { const k = Object.keys(a.t); return k.length === Object.keys(b.t).length && k.every(i => b.t[i] && pareil(a.t[i], b.t[i])) && Object.keys(a.c).every(p => pareil(a.c[p], b.c[p] || [])); },
};
