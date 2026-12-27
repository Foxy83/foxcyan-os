/* MySurf : le gestionnaire de mots de passe, c'est MyVault. Remplissage et enregistrement automatiques, lus et écrits dans le coffre du Foxcyan ID.
   Tout est chiffré et déchiffré ici, sur l'ordinateur : le serveur ne voit ni le mot de passe maître, ni les mots de passe. */
import { LoginManagerStorage_json } from "resource://gre/modules/storage-json.sys.mjs";
import { LoginManager } from "resource://gre/modules/LoginManager.sys.mjs";
import { setTimeout, clearTimeout, setInterval } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {};
ChromeUtils.defineESModuleGetters(lazy, { Compte: "chrome://mysurf/content/compte.sys.mjs", OSKeyStore: "resource://gre/modules/OSKeyStore.sys.mjs", BrowserUtils: "resource://gre/modules/BrowserUtils.sys.mjs" });
const V = "https://vault.foxcyan.fr/", B = Services.prefs, te = new TextEncoder(), td = new TextDecoder(), aes = crypto.subtle;
const b64 = b => { let s = ""; b = new Uint8Array(b); for (let i = 0; i < b.length; i += 8192) s += String.fromCharCode(...b.subarray(i, i + 8192)); return btoa(s); }, un = s => Uint8Array.from(atob(s), c => c.charCodeAt(0));
const chiffre = async (k, o, a) => { const iv = crypto.getRandomValues(new Uint8Array(12)), c = new Uint8Array(await aes.encrypt({ name: "AES-GCM", iv, additionalData: te.encode(a) }, k, o)), r = new Uint8Array(12 + c.length); r.set(iv); r.set(c, 12); return b64(r); };
const ouvre = async (k, s, a) => { const r = un(s); return new Uint8Array(await aes.decrypt({ name: "AES-GCM", iv: r.subarray(0, 12), additionalData: te.encode(a) }, k, r.subarray(12))); };
const vide = () => ({ logins: [], nextId: 1, potentiallyVulnerablePasswords: [], dismissedBreachAlertsByLoginGUID: {}, version: 3 });
const origine = u => { try { if (!/^[a-z][a-z0-9+.-]*:/i.test(u)) u = "https://" + u; const x = new URL(u); return /^https?:$/.test(x.protocol) ? x.origin : ""; } catch (e) { return ""; } };
class Memoire { // même usage que le fichier d'origine, mais rien n'est écrit sur le disque
  data = vide(); path = "MyVault"; async load() {} ensureDataReady() {} saveSoon() { Coffre.touche(); } get _saver() { return { disarm() {} }; } async _save() {}
}
const CLAIR = { encrypt: x => x, decrypt: x => x, async encryptMany(l) { return [...l]; }, async decryptMany(l) { return [...l]; }, get isLoggedIn() { return Coffre.etat === "ouvert"; }, uiBusy: false, defaultEncType: 0 };
class StockCoffre extends LoginManagerStorage_json { get _crypto() { return CLAIR; } initialize() { this._store = new Memoire(); return Promise.resolve(); } terminate() {} }

export const Coffre = {
  etat: "absent", // absent (pas de compte), nouveau (coffre à créer), verrou, ouvert, erreur
  items: new Map(), stock: null, attente: [], infos: {}, importables: 0,
  pose(e) { if (this.etat === e) return; this.etat = e; B.setBoolPref("mysurf.coffre", e === "ouvert" || e === "verrou"); lazy.Compte.dit(); },
  async api(a, corps, essai) {
    const o = { credentials: "include", cache: "no-store" }; if (corps) Object.assign(o, { method: "POST", headers: { "Content-Type": "application/json", "X-Fx-CSRF": this.csrf || "" }, body: JSON.stringify(corps) });
    const r = await fetch(V + "api.php?a=" + a, o), j = await r.json().catch(() => ({ ok: false, message: "MyVault ne répond pas." }));
    if (!j.ok && !essai && (j.error === "login" || j.error === "csrf")) { if (j.error === "login") await fetch(V + "auth/login.php?silent=1", { credentials: "include", cache: "no-store" }).catch(() => {}); const s = await (await fetch(V + "api.php?a=state", { credentials: "include", cache: "no-store" })).json().catch(() => ({})); if (s.ok) this.csrf = s.csrf; return this.api(a, corps, true); }
    if (!j.ok) throw Object.assign(new Error(j.message || "Erreur de MyVault."), { c: j.error }); return j;
  },
  /* appelé après chaque synchronisation du compte */
  async compte(moi) {
    if (!moi) return; if (this.uid === moi.id && this.etat !== "absent" && this.etat !== "erreur") return; this.uid = moi.id;
    try { const s = await this.api("state"); this.csrf = s.csrf; this.infos = s; if (!s.setup) return this.pose("nouveau"); await this.prend(); this.pose("verrou"); if (!await this.memoire()) this.pose("verrou"); }
    catch (e) { console.error("MyVault", e); this.pose("erreur"); setTimeout(() => this.etat === "erreur" && this.compte(lazy.Compte.moi), 60000); }
    if (!this.min) this.min = setInterval(() => this.rafraichit(), 180000);
  },
  async prend() { // le navigateur lit et écrit désormais dans le coffre
    await Services.logins.initializationPromise; const lm = LoginManager.courant; if (this.stock && lm._storage === this.stock) return; this.origine = lm._storage; this.stock = new StockCoffre(); this.stock.initialize();
    try { this.importables = (await this.origine.getAllLogins()).filter(l => l.password && /^https?:/.test(l.origin)).length; } catch (e) { this.importables = 0; } lm._storage = this.stock;
  },
  async derive(mdp) {
    const s = this.infos, b = await aes.deriveBits({ name: "PBKDF2", hash: "SHA-256", salt: un(s.salt), iterations: s.iterations }, await aes.importKey("raw", te.encode(mdp.normalize("NFC")), "PBKDF2", false, ["deriveBits"]), 256), h = await aes.importKey("raw", b, "HKDF", false, ["deriveBits", "deriveKey"]), p = i => ({ name: "HKDF", hash: "SHA-256", salt: te.encode("foxcyan-vault-v1"), info: te.encode(i) });
    return { kek: await aes.deriveKey(p("kek"), h, { name: "AES-GCM", length: 256 }, false, ["decrypt"]), auth: b64(await aes.deriveBits(p("auth"), h, 256)) };
  },
  async deverrouille(mdp, code, garder) {
    this.infos = await this.api("state"); this.csrf = this.infos.csrf; const { kek, auth } = await this.derive(mdp), r = await this.api("unlock", { auth, code: code || "", garder: !!garder }), brut = await ouvre(kek, r.wrapped, "fxv-key");
    if (garder && await IOUtils.exists("/run/initramfs/live").catch(() => false)) garder = false; // clé USB d'essai : rien à retenir
    if (garder) { try { B.setStringPref("mysurf.coffre.cle", await lazy.OSKeyStore.encrypt(JSON.stringify({ u: this.uid, k: b64(brut), a: auth }))); } catch (e) { console.error(e); lazy.Compte.M.annonce("Le trousseau de cet ordinateur n’est pas disponible : MyVault redemandera ton mot de passe maître au prochain démarrage."); } } else B.clearUserPref("mysurf.coffre.cle");
    await this.remplit(brut, r.items);
  },
  async memoire() { // ordinateur de confiance : la clé est rangée par le système, chiffrée avec la session de l'ordinateur
    const c = B.getStringPref("mysurf.coffre.cle", ""); if (!c) return false;
    try { const o = JSON.parse(await lazy.OSKeyStore.decrypt(c)); if (o.u !== this.uid) return false; let r; try { r = await this.api("items"); } catch (e) { if (e.c !== "locked") throw e; r = await this.api("unlock", { auth: o.a, code: "", garder: true }); } await this.remplit(un(o.k), r.items); return true; } catch (e) { if (e.c === "bad_password") B.clearUserPref("mysurf.coffre.cle"); return false; }
  },
  async remplit(brut, items) { this.cle = await aes.importKey("raw", brut, "AES-GCM", false, ["encrypt", "decrypt"]); brut.fill(0); const neufs = this.stock._store.data.logins.filter(l => !l.deleted && !this.vu?.has(l.guid)); this.items.clear(); this.guids = new Map(); await this.lit(items); this.pose("ouvert"); if (neufs.length) { for (const l of neufs) l.id = this.stock._store.data.nextId++; this.stock._store.data.logins.push(...neufs); this.touche(); } this.attente.splice(0).forEach(f => f()); lazy.Compte.dit(); },
  async lit(items) {
    const ids = new Set(); for (const i of items) { if (i.deleted) continue; ids.add(i.id); const a = this.items.get(i.id); if (a && a.updated === i.updated) continue; try { this.items.set(i.id, { d: JSON.parse(td.decode(await ouvre(this.cle, i.data, "fxv-item"))), updated: i.updated }); } catch (e) {} } for (const k of this.items.keys()) if (!ids.has(k)) this.items.delete(k); this.range();
  },
  range() { // éléments du coffre -> identifiants du navigateur
    const n = vide(), vieux = new Map(this.stock._store.data.logins.map(l => [l.guid, l])); this.vu = new Map(); const parCle = new Map([...this.guids].map(([g, k]) => [k, g]));
    for (const [id, { d }] of this.items) {
      if (d.type !== "login" || !d.pass) continue; const org = [...new Set((d.urls || []).map(origine).filter(Boolean))];
      for (const o of org) { const k = id + " " + o, g = parCle.get(k) || Services.uuid.generateUUID().toString(); this.guids.set(g, k); const v = vieux.get(g), t = Date.parse(d.passAt || "") || Date.now(); n.logins.push({ id: n.nextId++, hostname: o, httpRealm: null, formSubmitURL: "", usernameField: "", passwordField: "", encryptedUsername: d.user || "", encryptedPassword: d.pass, guid: g, encType: 0, timeCreated: v?.timeCreated || t, timeLastUsed: v?.timeLastUsed || t, timePasswordChanged: t, timesUsed: v?.timesUsed || 1, timeLastBreachAlertDismissed: null, syncCounter: 0, everSynced: false, encryptedUnknownFields: null }); this.vu.set(g, (d.user || "") + "\n" + d.pass); }
    }
    this.stock._store.data = n;
  },
  async rafraichit() { if (this.etat !== "ouvert" || this.occupe || this.ta) return; try { await this.lit((await this.api("items")).items); } catch (e) { if (e.c === "locked" && !await this.memoire()) this.verrouille(true); } },

  /* ---- enregistrement automatique vers MyVault ---- */
  touche() { clearTimeout(this.ta); this.ta = setTimeout(() => { this.ta = 0; this.occupe = (this.occupe || Promise.resolve()).then(() => this.ecrit()).catch(e => { console.error("MyVault", e); this.ta = setTimeout(() => { this.ta = 0; this.touche(); }, 30000); }).finally(() => { this.occupe = null; }); }, 250); },
  async sauve(id, d) { const r = await this.api("save", { id: id || 0, data: await chiffre(this.cle, te.encode(JSON.stringify(d)), "fxv-item") }), s = r.saved[0]; this.items.set(s.id, { d, updated: s.updated }); return s.id; },
  async ecrit() {
    if (this.etat !== "ouvert") return; const L = this.stock._store.data.logins.filter(l => !l.deleted), la = new Set(L.map(l => l.guid)), parti = [...this.vu.keys()].filter(g => !la.has(g)), now = new Date().toISOString();
    if (parti.length > 5 && parti.length > this.vu.size / 2) { this.range(); lazy.Compte.M.annonce("Tes mots de passe restent dans MyVault. Pour vider le coffre, passe par son site."); return; } // un nettoyage du navigateur ne vide jamais le coffre
    for (const l of L) {
      const s = l.encryptedUsername + "\n" + l.encryptedPassword; if (this.vu.get(l.guid) === s) continue; const k = this.guids.get(l.guid), it = k && this.items.get(+k.split(" ")[0]);
      if (it) { const d = { ...it.d }; if (d.pass !== l.encryptedPassword) { d.history = [{ pass: d.pass, at: d.passAt || now }, ...(d.history || [])].slice(0, 10); d.pass = l.encryptedPassword; d.passAt = now; } d.user = l.encryptedUsername; await this.sauve(+k.split(" ")[0], d); }
      else { let h = l.hostname; try { h = new URL(h).hostname.replace(/^www\./, ""); } catch (e) {} const id = await this.sauve(0, { type: "login", name: h, user: l.encryptedUsername, pass: l.encryptedPassword, urls: [l.hostname], totp: "", notes: "", passAt: now, history: [] }); this.guids.set(l.guid, id + " " + l.hostname); }
      this.vu.set(l.guid, s);
    }
    for (const g of parti) { const [id, o] = this.guids.get(g).split(" "), it = this.items.get(+id); this.vu.delete(g); this.guids.delete(g); if (!it) continue; const u = (it.d.urls || []).filter(x => origine(x) !== o); if (u.length) await this.sauve(+id, { ...it.d, urls: u }); else { await this.api("trash", { ids: [+id] }); this.items.delete(+id); } }
  },
  async importe() { // mots de passe déjà gardés dans MySurf : vers MyVault, puis effacés de l'ordinateur
    const l = (await this.origine.getAllLogins()).filter(x => x.password && /^https?:/.test(x.origin)), la = new Set([...this.items.values()].flatMap(i => (i.d.urls || []).map(u => origine(u) + "\n" + (i.d.user || "") + "\n" + i.d.pass))), many = [], now = new Date().toISOString();
    for (const x of l) if (!la.has(x.origin + "\n" + x.username + "\n" + x.password)) many.push({ id: 0, data: await chiffre(this.cle, te.encode(JSON.stringify({ type: "login", name: new URL(x.origin).hostname.replace(/^www\./, ""), user: x.username, pass: x.password, urls: [x.origin], totp: "", notes: "", passAt: now, history: [] })), "fxv-item") });
    for (let i = 0; i < many.length; i += 500) await this.api("save", { many: many.slice(i, i + 500) }); for (const x of l) await this.origine.removeLoginAsync(x); this.importables = 0; await this.lit((await this.api("items")).items); lazy.Compte.dit(); return many.length;
  },
  verrouille(auto) { this.cle = null; this.items.clear(); this.guids = new Map(); this.vu = new Map(); if (this.stock) this.stock._store.data = vide(); if (!auto) { B.clearUserPref("mysurf.coffre.cle"); this.api("lock", {}).catch(() => {}); } this.pose("verrou"); },
  oublie() { if (this.stock) { this.verrouille(); LoginManager.courant._storage = this.origine; this.stock = null; } this.uid = 0; this.pose("absent"); },

  /* ---- appels du moteur quand une page a un champ de mot de passe ---- */
  attendOuvert(navigateur) { if (this.etat !== "verrou") return null; this.propose(navigateur); return new Promise(ok => this.attente.push(ok)); },
  propose(b) {
    const w = b?.documentGlobal; if (!w?.PopupNotifications || this.etat !== "verrou" || Date.now() - (this.refus || 0) < 600000) return;
    try { w.PopupNotifications.show(b, "mysurf-coffre", "Déverrouille MyVault pour remplir tes mots de passe.", "password-notification-icon", { label: "Déverrouiller", accessKey: "D", callback: () => { if (w.MySurfFenetre.ouvert !== "compte") w.MySurfFenetre.ouvre("compte"); } }, [{ label: "Plus tard", accessKey: "P", callback: () => { this.refus = Date.now(); } }], { persistent: false, hideClose: true }); } catch (e) { console.error(e); }
  },
};
