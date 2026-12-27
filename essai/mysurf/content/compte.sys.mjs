/* MySurf : Foxcyan ID. Réglages synchronisés entre ordinateurs, photos et sauvegardes rangées dans MyDrive. */
import { AppConstants } from "resource://gre/modules/AppConstants.sys.mjs";
import { setTimeout, clearTimeout, setInterval } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {};
ChromeUtils.defineESModuleGetters(lazy, {
  PlacesUtils: "resource://gre/modules/PlacesUtils.sys.mjs", PlacesBackups: "resource://gre/modules/PlacesBackups.sys.mjs", BookmarkJSONUtils: "resource://gre/modules/BookmarkJSONUtils.sys.mjs",
  AddonManager: "resource://gre/modules/AddonManager.sys.mjs", Coffre: "chrome://mysurf/content/coffre.sys.mjs", Histo: "chrome://mysurf/content/histo.sys.mjs", Fil: "chrome://mysurf/content/fil.sys.mjs", Favoris: "chrome://mysurf/content/favoris.sys.mjs",
});
const SURF = "https://surf.foxcyan.fr/", CLES = ["accueil", "apparence", "blocage"], B = Services.prefs;
const PREFS = ["couleur", "style", "arrondi", "dense", "volet", "volet.cote", "volet.largeur", "applis", "perso", "dormir", "onglets", "google", "fond.id", "theme", "trad.auto", "trad.langues", "trad.jamais", "trad.vers", "tele.barre", "tele.mode", "tele.drive.dossier", "tele.drive.nom", "pipette", "vide", "sombre", "sombre.non", "sons", "sons.pack", "sons.volume", "sons.non"];
const val = k => { k = "mysurf." + k; try { switch (B.getPrefType(k)) { case B.PREF_BOOL: return B.getBoolPref(k); case B.PREF_INT: return B.getIntPref(k); case B.PREF_STRING: return B.getStringPref(k); } } catch (e) {} return null; };
const pose = (k, v) => { k = "mysurf." + k; const t = B.getPrefType(k); if (typeof v === "boolean" && (!t || t === B.PREF_BOOL)) B.setBoolPref(k, v); else if (Number.isInteger(v) && (!t || t === B.PREF_INT)) B.setIntPref(k, v); else if (typeof v === "string" && (!t || t === B.PREF_STRING)) B.setStringPref(k, v.slice(0, 20000)); };
export const Compte = {
  D: { uid: 0, compte: null, photo: "", v: {}, sale: {}, accueil: null, blocage: null, vu: false, deco: false, svg: { auto: true, date: 0 } }, moi: null, csrf: "", etat: "", morceau: 1048576, muet: false,
  get fichier() { return PathUtils.join(PathUtils.profileDir, "mysurf-compte.json"); },
  async debut(M) {
    this.M = M; try { Object.assign(this.D, await IOUtils.readJSON(this.fichier)); } catch (e) {}
    this.charge = true; this.prets?.forEach(f => f()); B.addObserver("mysurf.", (s, t, d) => { if (!this.muet && PREFS.includes(d.slice(7))) this.change("apparence"); }); this.obs = true;
    if (this.D.uid && !this.D.deco) this.moi = this.D.compte; this.dit();
  },
  lance() { lazy.Histo.debut(this); lazy.Fil.debut(this); lazy.Favoris.debut(this); this.relier().finally(() => this.synchro()); setInterval(() => this.synchro(), 300000); setInterval(() => this.quotidien(), 1800000); setTimeout(() => this.quotidien(), 120000); },
  async relier() { // FoxcyanOS relié pendant l'installation : MySurf s'ouvre déjà connecté, sans rien demander
    if (AppConstants.platform !== "linux" || this.D.deco || this.D.uid) return; const f = PathUtils.join(Services.dirsvc.get("Home", Ci.nsIFile).path, ".config", "foxcyan", "appareil.json"); let j; try { j = await IOUtils.readJSON(f); } catch (e) { return; }
    try { const r = await this.appel("https://account.foxcyan.fr/appareil.php", { method: "POST", headers: { "Content-Type": "application/json", "X-Foxcyan-Appareil": "1" }, body: JSON.stringify({ jeton: String(j.jeton || "") }) }); if (r.status === 401) { await IOUtils.remove(f, { ignoreAbsent: true }); return; } if (!r.ok) return; await this.appel(SURF + "auth/login.php?silent=1"); this.D.vu = true; this.relie = true; } catch (e) { console.error(e); }
  },
  attend() { return this.charge ? Promise.resolve() : new Promise(ok => (this.prets ||= []).push(ok)); },
  garde() { clearTimeout(this.tg); this.tg = setTimeout(() => IOUtils.writeJSON(this.fichier, this.D, { tmpPath: this.fichier + ".tmp" }).catch(console.error), 150); },
  dit() { this.M.compteChange(); },

  /* ---- dialogue avec les serveurs ---- */
  async appel(u, o = {}) { const r = await fetch(u, { credentials: "include", cache: "no-store", ...o }); return r; },
  async muette(base) { try { await this.appel(base + "auth/login.php?" + (this.D.uid ? "silent=1" : "auto=1")); } catch (e) {} }, // reprend la session Foxcyan ID sans rien afficher
  async api(q, corps, brut, reessai) {
    const t = {}; if (corps !== undefined) t["X-Fx-CSRF"] = this.csrf; const bin = typeof corps?.byteLength === "number";
    const r = await this.appel(SURF + "api.php?a=" + q, corps === undefined ? {} : { method: "POST", headers: { ...t, "Content-Type": bin ? "application/octet-stream" : "application/json" }, body: bin ? corps : JSON.stringify(corps) });
    if (r.status === 401 && !reessai && !this.D.deco) { await this.muette(SURF); if (corps !== undefined) { const e = await this.appel(SURF + "api.php?a=etat"); if (e.ok) this.csrf = (await e.json()).csrf; } return this.api(q, corps, brut, true); }
    if (r.status === 403 && corps !== undefined && !reessai) { const e = await this.appel(SURF + "api.php?a=etat"); if (e.ok) { this.csrf = (await e.json()).csrf; return this.api(q, corps, brut, true); } }
    if (brut && r.ok) return r.arrayBuffer(); let j; try { j = await r.json(); } catch (e) { throw Object.assign(new Error("Le serveur Foxcyan ne répond pas."), { s: r.status }); }
    if (!j.ok) throw Object.assign(new Error(j.message || "Erreur du serveur."), { s: r.status, j }); return j;
  },

  /* ---- synchronisation ---- */
  donnees(c) { if (c === "accueil") return this.D.accueil; if (c === "blocage") return this.D.blocage; const o = {}; for (const k of PREFS) { const v = val(k); if (v !== null) o[k] = v; } return o; },
  change(c) { this.D.sale[c] = Date.now(); this.garde(); if (!this.moi) return; clearTimeout(this.tp); this.tp = setTimeout(() => this.synchro(), 1500); },
  couleur(c) { const a = this.D.accueil; if (!this.charge || !a || a.coul === c) { this.M.pages("MySurf:couleur", c); return; } this.poseAccueil({ ...a, coul: c }); }, // la page d'accueil suit le thème
  poseAccueil(d, sauf) { this.D.accueil = d; this.change("accueil"); this.M.pages("MySurf:maj", this.vue(), sauf); },
  recoit(c, d) {
    if (!d) return; if (c === "accueil") { this.D.accueil = d; this.M.pages("MySurf:maj", this.vue()); } else if (c === "blocage") { this.D.blocage = d; this.M.pages("MySurf:blocage", d); }
    else { this.muet = true; try { for (const k of PREFS) if (k in d && k !== "onglets") pose(k, d[k]); if (d.onglets && d.onglets !== val("onglets")) Services.wm.getMostRecentWindow("navigator:browser")?.MySurfFenetre?.onglets(d.onglets); } finally { this.muet = false; } this.fond(); }
  },
  synchro() { return (this.vol ||= this.synchro1().finally(() => { this.vol = null; })); },
  async synchro1() {
    if (this.D.deco) return; let e;
    try { e = await this.api("etat"); } catch (x) { if (x.s === 401) { if (this.moi && this.D.uid) { this.moi = null; this.etat = "expire"; this.dit(); } } else { this.etat = "horsligne"; this.dit(); } return; }
    this.csrf = e.csrf; this.morceau = e.morceau || this.morceau; const neuf = this.D.uid !== e.compte.id; this.moi = this.D.compte = e.compte;
    if (neuf) { // premier lien avec ce compte : ses réglages commandent ; ceux d'ici ne montent que s'il n'en a pas
      const local = { ...this.D.sale }; Object.assign(this.D, { uid: e.compte.id, v: {}, sale: {}, photo: "", photoU: "" }); for (const c of CLES) if (!e.reglages[c] && this.donnees(c) && (local[c] || c !== "blocage")) this.D.sale[c] = 1;
    }
    this.D.vu = true;
    if (e.compte.photo !== this.D.photoU) { this.D.photoU = e.compte.photo; this.D.photo = e.compte.photo ? await this.data(e.compte.photo) : ""; }
    try { for (const c of CLES) { if (this.D.sale[c]) await this.pousse(c); else if (e.reglages[c] && e.reglages[c].v !== this.D.v[c]) { this.D.v[c] = e.reglages[c].v; this.recoit(c, e.reglages[c].d); }
      if (c === "apparence" && e.reglages[c]?.d && !this.D.sale[c] && PREFS.some(k => !(k in e.reglages[c].d) && B.prefHasUserValue("mysurf." + k))) { this.D.sale[c] = Date.now(); await this.pousse(c); } } this.etat = "ok"; this.D.sync = Date.now(); } catch (x) { this.etat = "horsligne"; }
    this.garde(); this.dit(); lazy.Histo.synchro(); lazy.Fil.synchro(); lazy.Favoris.synchro(); lazy.Coffre.compte(this.moi); if (neuf) setTimeout(() => this.M.ids.lis(), 600); if (e.aide && e.aide !== this.D.aide) { this.D.aide = e.aide; this.garde(); this.M.annonce("Nouveau message de l’assistance MySurf : menu, Aide."); }
  },
  async pousse(c) {
    let v = this.D.v[c] || 0; const d = this.donnees(c), t = this.D.sale[c]; if (!d) { delete this.D.sale[c]; return; }
    for (let i = 0; i < 4; i++) { try { const r = await this.api("garder", { cle: c, d, v }); this.D.v[c] = r.v; if (this.D.sale[c] === t) delete this.D.sale[c]; return; } catch (x) { if (x.s !== 409) throw x; v = x.j.v; } }
  },
  async data(u) { try { const r = await this.appel(u); if (!r.ok) return ""; const b = new Uint8Array(await r.arrayBuffer()), t = r.headers.get("content-type") || "image/png"; if (!t.startsWith("image/") || b.length > 6e6) return ""; return "data:" + t + ";base64," + ChromeUtils.base64URLEncode(b, { pad: true }).replace(/-/g, "+").replace(/_/g, "/"); } catch (e) { return ""; } },
  vue() { return { accueil: this.D.accueil, compte: this.moi ? { nom: this.moi.nom, pseudo: this.moi.pseudo, photo: this.D.photo, admin: !!this.moi.admin } : null, etat: this.etat }; },

  /* ---- connexion ---- */
  connexion(w, creer) { this.D.deco = false; this.D.vu = true; this.garde(); (w || Services.wm.getMostRecentWindow("navigator:browser")).openTrustedLinkIn(SURF + "auth/login.php" + (creer ? "?creer=1" : ""), "tab"); },
  async retour(w, t) { await this.synchro(); if (!this.moi) return; if (t && w.gBrowser.tabs.length > 1) w.gBrowser.removeTab(t); w.MySurfFenetre.dit("Bonjour " + this.moi.nom + ", MySurf est relié à ton Foxcyan ID."); if (w.MySurfFenetre.ouvert !== "compte") w.MySurfFenetre.ouvre("compte"); },
  async deconnexion() { const j = this.csrf; lazy.Coffre.oublie(); this.moi = null; this.csrf = ""; Object.assign(this.D, { deco: true, uid: 0, compte: null, photo: "", photoU: "", v: {}, sale: {}, histo: null, fil: null, fav: null }); this.garde(); this.dit(); try { await this.appel(SURF + "auth/logout.php", { method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" }, body: "csrf=" + encodeURIComponent(j) }); } catch (e) {} },

  /* ---- photos & téléchargements dans MyDrive ---- */
  async espaceDrive() {
    if (!this.moi) throw new Error("Connecte-toi d’abord avec ton Foxcyan ID.");
    return this.api("espace");
  },
  async dossiersDrive() {
    if (!this.moi) throw new Error("Connecte-toi d’abord avec ton Foxcyan ID.");
    return (await this.api("dossiers")).dossiers || [];
  },
  async dansDrive(nom, taille) { return this.moi ? (await this.api("present&nom=" + encodeURIComponent(nom) + "&taille=" + Number(taille))).fichier : null; },
  async envoieDrive(nom, path, folder) {
    if (!this.moi) throw new Error("Connecte-toi d’abord avec ton Foxcyan ID.");
    const st = await IOUtils.stat(path);
    const esp = await this.espaceDrive();
    if (st.size > esp.free) return { ok: false, quota: true, free: esp.free, needed: st.size };
    if (st.size > 300 * 1024 * 1024) return { ok: false, quota: true, free: esp.free, needed: st.size, max300: true };
    const buf = await IOUtils.read(path);
    const { jeton } = await this.api("debut", {});
    for (let i = 0, o = 0; o < buf.byteLength || !i; i++, o += this.morceau) {
      await this.api("morceau&jeton=" + jeton + "&i=" + i, buf.slice(o, o + this.morceau));
    }
    const r = await this.api("telechargement", { jeton, nom, folder: folder || 0 });
    return { ok: true, fichier: r.fichier };
  },
  async envoie(nom, buf) {
    if (!this.moi) throw new Error("Connecte-toi d’abord avec ton Foxcyan ID."); const { jeton } = await this.api("debut", {}); for (let i = 0, o = 0; o < buf.byteLength || !i; i++, o += this.morceau) await this.api("morceau&jeton=" + jeton + "&i=" + i, buf.slice(o, o + this.morceau)); return (await this.api("photo", { jeton, nom })).photo;
  },
  async photo(id, mini) { return this.api("photo&id=" + Number(id) + (mini ? "&mini=1" : ""), undefined, true); },
  async fond() { // image de fond de la fenêtre, choisie sur un autre ordinateur
    const id = val("fond.id"), f = val("fond"); if (!id) { if (f && this.D.fondId) { B.clearUserPref("mysurf.fond"); this.D.fondId = ""; this.garde(); } return; } if (id === this.D.fondId) return;
    try { const d = PathUtils.join(PathUtils.profileDir, "mysurf-fond-" + Date.now() + ".img"); await IOUtils.write(d, new Uint8Array(await this.photo(id))); this.D.fondId = id; this.garde(); B.setStringPref("mysurf.fond", PathUtils.toFileURI(d)); } catch (e) { console.error(e); }
  },

  /* ---- sauvegarde du navigateur ---- */
  get appareil() { let n = ""; try { n = Services.dns.myHostName; } catch (e) {} return (n || (AppConstants.platform === "win" ? "Windows" : "Linux")).replace(/\.local$/, ""); },
  quotidien() { if (this.moi && this.D.svg.auto !== false && Date.now() - (this.D.svg.date || 0) > 86400000) this.sauve().catch(() => {}); },
  async sauve() {
    const db = await lazy.PlacesUtils.promiseDBConnection(), h = await db.execute("SELECT url, title, last_visit_date d FROM moz_places WHERE hidden = 0 AND last_visit_date IS NOT NULL AND substr(url, 1, 4) = 'http' ORDER BY last_visit_date DESC LIMIT 20000"), ong = [];
    for (const w of Services.wm.getEnumerator("navigator:browser")) if (!w.PrivateBrowsingUtils?.isWindowPrivate(w)) for (const t of w.gBrowser.tabs) { const u = t.linkedBrowser.currentURI.spec; if (/^https?:/.test(u)) ong.push([u, t.label, t.pinned ? 1 : 0]); }
    const ext = (await lazy.AddonManager.getAddonsByTypes(["extension"])).filter(a => !a.isSystem && !a.isBuiltin && !a.hidden).map(a => ({ id: a.id, nom: a.name, version: a.version }));
    const j = { format: "mysurf-sauvegarde", v: 1, version: this.M.version, date: new Date().toISOString(), appareil: this.appareil, favoris: await lazy.PlacesUtils.promiseBookmarksTree("root________"), historique: h.map(r => [r.getResultByName("url"), r.getResultByName("title") || "", Math.round(r.getResultByName("d") / 1000)]), onglets: ong, extensions: ext, reglages: this.donnees("apparence"), accueil: this.D.accueil };
    const r = await this.api("sauvegarde&appareil=" + encodeURIComponent(this.appareil), new TextEncoder().encode(JSON.stringify(j))); this.D.svg.date = Date.now(); this.garde(); this.dit(); return r;
  },
  async sauvegardes() { return (await this.api("sauvegardes")).liste; },
  async lisSauvegarde(id) { const j = JSON.parse(new TextDecoder().decode(await this.api("sauvegarde&id=" + Number(id), undefined, true))); if (j.format !== "mysurf-sauvegarde") throw new Error("Ce fichier n’est pas une sauvegarde MySurf."); return j; },
  async restaure(j) { // les favoris actuels sont d'abord copiés sur l'ordinateur
    await lazy.PlacesBackups.create(); const f = PathUtils.join(PathUtils.tempDir, "mysurf-favoris-" + Date.now() + ".json"); await IOUtils.writeJSON(f, j.favoris);
    try { await lazy.BookmarkJSONUtils.importFromFile(f, { replace: true }); } finally { IOUtils.remove(f, { ignoreAbsent: true }); }
    const l = (j.historique || []).filter(x => /^https?:/.test(x[0]) && x[2] > 0).map(x => ({ url: x[0], title: x[1] || undefined, visits: [{ date: new Date(Math.min(x[2], Date.now())) }] })); for (let i = 0; i < l.length; i += 1000) await lazy.PlacesUtils.history.insertMany(l.slice(i, i + 1000)).catch(() => {});
    if (j.accueil) this.poseAccueil(j.accueil); if (j.reglages) { this.recoit("apparence", j.reglages); this.change("apparence"); }
  },
};
