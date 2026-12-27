/* MySurf : historique commun à tous les ordinateurs d'un Foxcyan ID. Chaque page garde sa dernière visite ; effacer ici efface partout. */
import { setTimeout, clearTimeout } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {}; ChromeUtils.defineESModuleGetters(lazy, { PlacesUtils: "resource://gre/modules/PlacesUtils.sys.mjs" });
const http = u => /^https?:\/\//.test(u) && u.length <= 2000;
export const Histo = {
  ici: new Set(), // adresses que la synchronisation est en train de retirer : à ne pas renvoyer
  get d() { return (this.C.D.histo ||= { n: 0, t: 0, sup: [], vide: 0, uid: 0 }); },
  get actif() { return Services.prefs.getBoolPref("mysurf.histo", true); },
  debut(C) {
    if (this.C) return; this.C = C;
    lazy.PlacesUtils.observers.addListener(["page-visited", "page-removed", "history-cleared"], l => {
      if (!this.C.moi || !this.actif || Services.startup.shuttingDown) return; let v = false;
      for (const e of l) {
        if (e.type === "page-visited") { if (!e.hidden && http(e.url)) { v = true; const t = e.visitTime * 1000; if (t < this.d.t && !this.pose1) this.d.t = t - 1; } } // import ou restauration : des visites plus anciennes que la dernière envoyée
        else if (e.type === "history-cleared") { if (!this.recoit) { this.d.sup = []; this.d.vide = Date.now(); v = true; } }
        else if (e.type === "page-removed" && !e.isPartialVisistsRemoval && e.reason !== PlacesVisitRemoved.REASON_EXPIRED && http(e.url) && !this.ici.delete(e.url)) { this.d.sup.push(e.url); if (this.d.sup.length > 5000) this.d.sup.splice(0, this.d.sup.length - 5000); v = true; }
      }
      if (v) { this.C.garde(); this.bientot(); }
    });
  },
  bientot() { if (this.att) return; this.att = setTimeout(() => { this.att = 0; this.synchro(); }, 15000); },
  synchro() { return (this.vol ||= this.tour().catch(e => console.error("MySurf historique", e)).finally(() => { this.vol = null; })); },
  async tour() {
    const C = this.C; if (!C?.moi || !this.actif) return; if (this.d.uid !== C.moi.id) C.D.histo = { n: 0, t: 0, sup: [], vide: 0, uid: C.moi.id };
    const P = lazy.PlacesUtils, d = this.d, db = await P.promiseDBConnection();
    for (let i = 0; i < 60; i++) { // par paquets : un premier lien peut avoir des milliers de pages à envoyer ou à recevoir
      const r = await db.execute("SELECT url, title, last_visit_date d FROM moz_places WHERE hidden = 0 AND last_visit_date > :t AND substr(url, 1, 4) = 'http' ORDER BY last_visit_date LIMIT 400", { t: d.t });
      const l = r.map(x => [x.getResultByName("url"), (x.getResultByName("title") || "").slice(0, 300), Math.round(x.getResultByName("d") / 1000)]).filter(x => http(x[0])), sup = d.sup.slice(0, 400), vide = d.vide, fin = r.length ? r[r.length - 1].getResultByName("d") : d.t;
      const j = await C.api("histo", { n: d.n, l, sup, vide }); if (this.d !== d) return; // compte changé entre-temps
      d.t = fin; d.sup.splice(0, sup.length); if (d.vide === vide) d.vide = 0; await this.pose(j, db); d.n = j.n; C.garde(); if (r.length < 400 && !j.suite && !d.sup.length) break;
    }
  },
  async pose(j, db) {
    const P = lazy.PlacesUtils; let change = false;
    if (j.vide) { this.recoit = true; try { await P.history.removeByFilter({ beginDate: new Date(0), endDate: new Date(j.vide) }, null); } catch (e) { console.error(e); } setTimeout(() => { this.recoit = false; }, 500); change = true; }
    const non = j.l.filter(x => x[3]).map(x => x[0]); if (non.length) { non.forEach(u => this.ici.add(u)); await P.history.remove(non).catch(console.error); setTimeout(() => non.forEach(u => this.ici.delete(u)), 2000); change = true; }
    const neuf = []; for (const [u, t, v] of j.l.filter(x => !x[3])) { const r = await db.executeCached("SELECT last_visit_date d FROM moz_places WHERE url_hash = hash(:u) AND url = :u", { u }); if (((r[0]?.getResultByName("d") || 0) / 1000) < v - 1) neuf.push({ url: u, title: t || undefined, visits: [{ date: new Date(Math.min(v, Date.now())) }] }); }
    if (neuf.length) { this.pose1 = true; await P.history.insertMany(neuf).catch(console.error); setTimeout(() => { this.pose1 = false; }, 1000); change = true; }
    if (change) Services.obs.notifyObservers(null, "mysurf-histo");
  },
};
