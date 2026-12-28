/* MySurf : interface ajoutée à chaque fenêtre (volet d'applis et panneau « Apparence »). */
"use strict";
var MySurfFenetre = {
  P: Services.prefs, H: "http://www.w3.org/1999/xhtml", web: {}, ouvert: "",
  APPS: { serv: ["MyServ", "https://social.foxcyan.fr/myserv/"], music: ["MyMusic", "https://music.foxcyan.fr/"], note: ["MyNote", "https://doc.foxcyan.fr/note/"], ia: ["MyIA", "https://ia.foxcyan.fr/"], mail: ["MyMail", "https://mail.foxcyan.fr/"], calendar: ["MyCalendar", "https://calendar.foxcyan.fr/"], cloud: ["MyCloud", "https://cloud.foxcyan.fr/"], tube: ["MyTube", "https://tube.foxcyan.fr/"], stream: ["MyStream", "https://stream.foxcyan.fr/"], social: ["MySocial", "https://social.foxcyan.fr/"] },
  COUL: ["#00e5ff", "#4cc9ff", "#5dffb0", "#a8e35f", "#ffd84a", "#ff9e5e", "#ff8fc7", "#e6f3f5"],
  ICO: { regl: "M4 7h9M17 7h3M4 17h3M11 17h9M15 4.500a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5zM9 14.500a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z", plus: "M12 5v14M5 12h14", x: "M6 6l12 12M18 6 6 18", tour: "M20 11a8 8 0 1 0-2 6M20 5v6h-6", sort: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6", maison: "M4 11l8-7 8 7v9h-5v-6H9v6H4z" },

  el(t, a, ...f) { const n = document.createElementNS(this.H, t); for (const k in a || {}) { const v = a[k]; if (v === null || v === false || v === undefined) continue; if (k.startsWith("on")) n.addEventListener(k.slice(2), v); else if (k === "value" || k === "checked") n[k] = v; else n.setAttribute(k, v === true ? "" : v); } n.append(...f.flat().filter(x => x !== null && x !== undefined && x !== false)); return n; },
  svg(vb, l) { const N = "http://www.w3.org/2000/svg", s = document.createElementNS(N, "svg"); s.setAttribute("viewBox", vb); for (const a of l) { const p = document.createElementNS(N, "path"); for (const k in a) p.setAttribute(k, a[k]); s.append(p); } return s; },
  ico(n) { return this.svg("0 0 24 24", [{ d: this.ICO[n], class: "t" }]); },
  glyphe(n) { return this.svg("9 9 46 46", (this.G[n] || []).map(d => /^F /.test(d) ? { d: d.slice(2), class: "p" } : /^D /.test(d) ? { d: d.slice(2), class: "c" } : { d, class: "t3" })); },
  lit(k) { const p = this.P; k = "mysurf." + k; try { switch (p.getPrefType(k)) { case p.PREF_BOOL: return p.getBoolPref(k); case p.PREF_INT: return p.getIntPref(k); default: return p.getStringPref(k); } } catch (e) { return ""; } },
  met(k, v) { k = "mysurf." + k; if (typeof v === "boolean") this.P.setBoolPref(k, v); else if (typeof v === "number") this.P.setIntPref(k, v); else this.P.setStringPref(k, v); },
  perso() { try { return JSON.parse(this.lit("perso")).filter(x => /^https?:/.test(x.u)); } catch (e) { return []; } },

  pret(moteur) {
    this.M = moteur; this.G = JSON.parse(Cu.readUTF8URI(Services.io.newURI("chrome://mysurf/content/glyphes.json")));
    if (document.documentElement.getAttribute("chromehidden")?.includes("toolbar")) { this.applique(); return; }
    const b = document.getElementById("browser"); this.rail = this.el("div", { id: "ms-rail", role: "toolbar", "aria-label": "Applis Foxcyan", "aria-orientation": "vertical" }); this.volet = this.el("div", { id: "ms-volet", hidden: true });
    b.append(this.volet, this.rail); this.poignee = this.el("div", { id: "ms-poignee" }); this.volet.append(this.poignee, this.tete = this.el("div", { id: "ms-tete" }), this.corps = this.el("div", { id: "ms-corps" }));
    this.poignee.addEventListener("pointerdown", e => { const x = e.clientX, l = this.volet.getBoundingClientRect().width, s = this.lit("volet.cote") === "gauche" ? 1 : -1; this.poignee.setPointerCapture(e.pointerId); this.volet.classList.add("tire"); const f = m => { this.larg = Math.round(Math.max(300, Math.min(innerWidth * 0.6, l + (m.clientX - x) * s))); this.volet.style.width = this.larg + "px"; }; this.poignee.addEventListener("pointermove", f); this.poignee.addEventListener("pointerup", () => { this.poignee.removeEventListener("pointermove", f); this.volet.classList.remove("tire"); if (this.larg) this.met("volet.largeur", this.larg); }, { once: true }); });
    this.applique(); addEventListener("DOMContentLoaded", () => this.ecranId().catch(console.error), { once: true }); if (document.readyState !== "loading") this.ecranId().catch(console.error); addEventListener("load", () => setTimeout(() => { this.bouton(); try { this.M.range(); this.barre(); this.poseOnglets(); setTimeout(() => { this.sonsPrets = true; }, 3000); } catch (x) { console.error(x); } PanelUI.toggle = e => this.menuP(e); gBrowser.addTabsProgressListener(this.vieille); gBrowser.addProgressListener(this.suivi); this.suivi.onLocationChange(null, null, gBrowser.currentURI); if (this.M.accueil) this.accueil(); if ([10, 12].includes(this.M.maj.etat)) this.majDispo(); }, 0), { once: true });
  },
  accueil() { // première fenêtre : la page d'accueil arrive dès qu'elle est prête
    if (!window.gBrowser) return; for (const t of gBrowser.tabs) { const u = t.linkedBrowser.currentURI.spec; if (/^about:(home|newtab|welcome|privatebrowsing)$/.test(u) && !PrivateBrowsingUtils.isWindowPrivate(window)) t.linkedBrowser.fixupAndLoadURIString(this.M.accueil, { triggeringPrincipal: Services.scriptSecurityManager.getSystemPrincipal() }); }
  },
  vieille: { onLocationChange(b, p, r, u) { if (p.isTopLevel && /^about:(home|newtab|welcome)\b/.test(u.spec) && MySurfFenetre.M.accueil && !PrivateBrowsingUtils.isWindowPrivate(window)) b.fixupAndLoadURIString(MySurfFenetre.M.accueil, { triggeringPrincipal: Services.scriptSecurityManager.getSystemPrincipal(), loadFlags: Ci.nsIWebNavigation.LOAD_FLAGS_REPLACE_HISTORY }); } },
  suivi: { onLocationChange(p, r, u, fl) { if (p?.isTopLevel && fl & Ci.nsIWebProgressListener.LOCATION_CHANGE_ERROR_PAGE && /[?&]e=(netOffline|dnsNotFound|netTimeout|connectionFailure|netInterrupt|proxyResolveFailure)/.test(p.browsingContext?.currentWindowGlobal?.documentURI?.spec || gBrowser.selectedBrowser.documentURI?.spec || "")) MySurfFenetre.jeu(); document.documentElement.toggleAttribute("ms-accueil", !!MySurfFenetre.M.accueil && u.spec.startsWith(MySurfFenetre.M.accueil)); if (p && u.spec.startsWith("https://surf.foxcyan.fr/connecte.html")) MySurfFenetre.M.compte.retour(window, gBrowser.selectedTab).catch(console.error); }, QueryInterface: ChromeUtils.generateQI(["nsIWebProgressListener", "nsISupportsWeakReference"]) },
  bouton() {
    if (document.getElementById("ms-app")) return; const b = document.createXULElement("toolbarbutton"); b.id = "ms-app"; b.className = "toolbarbutton-1 chromeclass-toolbar-additional"; b.setAttribute("label", "Foxcyan ID"); b.addEventListener("command", () => this.ouvre("compte"));
    document.getElementById("PanelUI-button").before(b); this.compte();
  },

  /* ---- application des réglages ---- */
  applique(k) {
    const r = document.documentElement, c = this.lit("couleur"), T = this.M.theme, s = this.lit("style") || "neon", tt = s === "neon" || s === "verre"; for (const k of ["b0", "b1", "b2"]) if (tt) r.style.setProperty("--ms-" + k, T[k]); else r.style.removeProperty("--ms-" + k); r.toggleAttribute("ms-hdr", !!(tt && T.h)); if (tt && T.h) r.style.setProperty("--ms-hdr", 'url("' + T.h + '")'); else r.style.removeProperty("--ms-hdr"); r.style.setProperty("--ms", /^#[0-9a-f]{6}$/i.test(c) ? c : "#00e5ff"); r.style.setProperty("--ms-r", this.lit("arrondi") + "px"); r.setAttribute("ms-style", this.lit("style") || "neon"); r.toggleAttribute("ms-dense", !!this.lit("dense"));
    const f = this.lit("fond"); r.toggleAttribute("ms-fond", !!f); if (f) r.style.setProperty("--ms-img", 'url("' + CSS.escape(f).replace(/\\([:/.%_-])/g, "$1") + '")'); else r.style.removeProperty("--ms-img");
    if (!this.rail) return; const g = this.lit("volet.cote") === "gauche"; r.toggleAttribute("ms-gauche", g); this.rail.hidden = !this.lit("volet"); this.volet.style.width = this.lit("volet.largeur") + "px";
    if (k && /sombre/.test(k) && this.ouvert === "apparence") setTimeout(() => this.regl(), 30); if (k && /pipette|tele/.test(k)) this.outils?.();
    if (!k || /applis|perso|couleur|volet$/.test(k)) this.dessine(); if (k === "mysurf.theme" && this.ouvert === "apparence") setTimeout(() => this.regl(), 30);
  },
  onglets(v) { // en haut, sur le côté, ou cachés jusqu'au survol
    const p = this.P; p.setStringPref("mysurf.onglets", v); if (v === "haut") { p.setBoolPref("sidebar.verticalTabs", false); p.setBoolPref("sidebar.revamp", false); return; }
    p.setBoolPref("sidebar.revamp", true); p.setBoolPref("sidebar.verticalTabs", true); p.setStringPref("sidebar.visibility", v === "cote" ? "always-show" : "expand-on-hover"); p.setStringPref("sidebar.main.tools", "history,bookmarks");
  },

  /* ---- volet d'applis ---- */
  dessine() {
    const l = this.lit("applis").split(",").filter(a => this.APPS[a]), pr = this.perso();
    this.rail.replaceChildren(...l.map(a => this.el("button", { type: "button", class: "ra" + (this.ouvert === a ? " on" : "") + (this.web[a] ? " vit" : ""), title: this.APPS[a][0], "aria-label": this.APPS[a][0], onclick: () => this.ouvre(a), oncontextmenu: e => { e.preventDefault(); this.menu(e, a); } }, this.glyphe(a))),
      ...pr.map((x, i) => this.el("button", { type: "button", class: "ra" + (this.ouvert === "p" + x.i ? " on" : "") + (this.web["p" + x.i] ? " vit" : ""), title: x.n, "aria-label": x.n, onclick: () => this.ouvre("p" + x.i), oncontextmenu: e => { e.preventDefault(); this.menu(e, "p" + x.i); } }, this.el("img", { src: "page-icon:" + x.u, alt: "" }))),
      this.el("button", { type: "button", class: "ra pl", title: "Ajouter la page ouverte au volet", "aria-label": "Ajouter la page ouverte au volet", onclick: () => this.ajoute() }, this.ico("plus")), this.el("i"),
      ...Object.entries(this.PANS || {}).map(([k, [n, i]]) => this.el("button", { type: "button", class: "ra" + (this.ouvert === k ? " on" : ""), title: n, "aria-label": n, onclick: () => this.ouvre(k) }, this.ico(i))),
      this.el("button", { type: "button", class: "ra" + (this.ouvert === "apparence" ? " on" : ""), title: "Apparence", "aria-label": "Apparence", onclick: () => this.ouvre("apparence") }, this.ico("regl")));
  },
  def(a) { if (this.APPS[a]) return this.APPS[a]; const x = this.perso().find(p => "p" + p.i === a); return x ? [x.n, x.u] : null; },
  ajoute() { const u = gBrowser.currentURI.spec; if (!/^https?:/.test(u)) { this.dit("Ouvre d’abord un site, puis ajoute-le au volet."); return; } const l = this.perso(); if (l.some(x => x.u === u)) return; const i = Date.now().toString(36); l.push({ i, n: gBrowser.selectedTab.label.slice(0, 60), u }); this.met("perso", JSON.stringify(l.slice(0, 12))); },
  dit(t) { this.toast?.remove(); this.toast = this.el("div", { id: "ms-dit", role: "status" }, t); document.getElementById("browser").append(this.toast); setTimeout(() => this.toast?.remove(), 3200); },
  menu(e, a) {
    document.getElementById("ms-menu")?.remove(); const m = document.createXULElement("menupopup"); m.id = "ms-menu"; const it = (l, f) => { const i = document.createXULElement("menuitem"); i.setAttribute("label", l); i.addEventListener("command", f); m.append(i); };
    it("Ouvrir dans un onglet", () => openTrustedLinkIn(this.def(a)[1], "tab")); if (this.web[a]) it("Fermer et libérer la mémoire", () => this.ferme(a)); it("Retirer du volet", () => { this.ferme(a); if (this.APPS[a]) this.met("applis", this.lit("applis").split(",").filter(x => x !== a).join(",")); else this.met("perso", JSON.stringify(this.perso().filter(x => "p" + x.i !== a))); });
    document.getElementById("mainPopupSet").append(m); m.openPopupAtScreen(e.screenX, e.screenY, true);
  },
  ferme(a) { const w = this.web[a]; if (w) { w.remove(); delete this.web[a]; } if (this.ouvert === a) this.ouvre(a); else this.dessine(); },
  ouvre(a) {
    if (this.ouvert === a) { this.ouvert = ""; this.volet.hidden = true; this.dessine(); return; }
    this.ouvert = a; this.volet.hidden = false; for (const n of this.corps.children) n.hidden = true; const act = (i, t, f) => this.el("button", { type: "button", title: t, "aria-label": t, onclick: f }, this.ico(i));
    clearInterval(this.battement); if (this.PANS[a]) { this.tete.replaceChildren(this.el("b", null, this.PANS[a][0]), act("tour", "Actualiser", () => this[a]()), act("x", "Fermer", () => this.ouvre(a))); this[a](); this.dessine(); return; }
    if (a === "apparence") { this.tete.replaceChildren(this.el("b", null, "Apparence"), act("x", "Fermer", () => this.ouvre(a))); this.regl(); this.dessine(); return; }
    if (a === "compte") { this.tete.replaceChildren(this.el("b", null, "Foxcyan ID"), act("x", "Fermer", () => this.ouvre(a))); this.pid(); this.dessine(); return; }
    const d = this.def(a); let w = this.web[a];
    if (!w) {
      w = this.web[a] = document.createXULElement("browser"); for (const [k, v] of Object.entries({ type: "content", remote: "true", maychangeremoteness: "true", disableglobalhistory: "true", messagemanagergroup: "browsers", context: "contentAreaContextMenu", tooltip: "aHTMLTooltip", autocompletepopup: "PopupAutoComplete", flex: "1" })) w.setAttribute(k, v);
      if (PrivateBrowsingUtils.isWindowPrivate(window)) w.setAttribute("usercontextid", "0"); this.corps.append(w); w.fixupAndLoadURIString(d[1], { triggeringPrincipal: Services.scriptSecurityManager.createNullPrincipal({}) });
    }
    w.hidden = false; this.tete.replaceChildren(this.el("b", null, d[0]), act("maison", "Accueil de l’appli", () => w.fixupAndLoadURIString(d[1], { triggeringPrincipal: Services.scriptSecurityManager.createNullPrincipal({}) })), act("tour", "Recharger", () => w.reload()), act("sort", "Ouvrir dans un onglet", () => { openTrustedLinkIn(/^https?:/.test(w.currentURI.spec) ? w.currentURI.spec : d[1], "tab"); }), act("x", "Fermer", () => this.ouvre(a))); this.dessine();
  },

  /* ---- panneau Apparence ---- */
  regl() {
    this.pan?.remove(); const E = this.el.bind(this), ch = (t, l, v, f) => E("div", { class: "gr" }, E("h3", null, t), E("div", { class: "ch" }, l.map(([k, n, s]) => E("button", { type: "button", class: (s ? "vue " + s : "") + (v === k ? " on" : ""), "aria-pressed": String(v === k), onclick: () => { f(k); this.regl(); } }, s ? E("i") : null, n))));
    const ck = (n, k) => E("label", { class: "ck" }, E("input", { type: "checkbox", checked: this.lit(k), onchange: e => this.met(k, e.target.checked) }), n);
    const c = this.lit("couleur"), act = this.lit("applis").split(",");
    this.pan = E("div", { id: "ms-pan" },
      E("div", { class: "gr" }, E("h3", null, "Thème"), E("div", { class: "th" }, this.M.themes.map(t => E("button", { type: "button", class: "tm" + (this.M.theme.k === t.k ? " on" : ""), title: t.d, "aria-pressed": String(this.M.theme.k === t.k), onclick: async () => { await this.M.poseTheme(t.k); this.regl(); } }, E("img", { src: "resource://mysurf/themes/" + t.k + "/preview.svg", alt: "" }), t.n)))),
      E("div", { class: "gr" }, E("h3", null, "Couleur"), E("div", { class: "co" }, this.COUL.map(x => E("button", { type: "button", style: "background:" + x, class: c === x ? "on" : "", "aria-label": "Couleur " + x, onclick: () => { this.met("couleur", x); this.regl(); } })), E("input", { type: "color", value: c, title: "Autre couleur", "aria-label": "Autre couleur", oninput: e => this.met("couleur", e.target.value) }))),
      ch("Style", [["neon", "Néon", "v1"], ["verre", "Verre", "v2"], ["epure", "Épuré", "v3"], ["nuit", "Noir", "v4"]], this.lit("style"), k => this.met("style", k)),
      E("div", { class: "gr" }, E("h3", null, "Sites"), ck("Google aux couleurs de Foxcyan", "google"), ck("Assombrir toutes les pages", "sombre"), this.sombreListe()),
      ch("Onglets", [["haut", "En haut"], ["cote", "Sur le côté"], ["caches", "Cachés"]], this.lit("onglets") || "haut", k => this.onglets(k)),
      E("div", { class: "gr" }, E("h3", null, "Formes"), E("label", { class: "ra2" }, "Arrondi", E("input", { type: "range", min: 0, max: 18, value: this.lit("arrondi"), oninput: e => this.met("arrondi", +e.target.value) })), ck("Barres compactes", "dense")),
      E("div", { class: "gr" }, E("h3", null, "Image de fond"), E("div", { class: "ch" }, E("button", { type: "button", onclick: () => this.image() }, "Choisir une image"), this.lit("fond") ? E("button", { type: "button", onclick: () => { this.met("fond", ""); this.met("fond.id", 0); this.regl(); } }, "Retirer") : null)),
      ch("Téléchargements", [["bulle", "Bulle en haut"], ["barre", "Barre en bas"]], this.lit("tele.barre") ? "barre" : "bulle", k => this.met("tele.barre", k === "barre")),
      ch("Destination des téléchargements", [["pc", "PC"], ["drive", "MyCloud"], ["dual", "Dual DL"]], this.lit("tele.mode") || "pc", k => { this.met("tele.mode", k); this.met("tele.drive", k !== "pc"); }),
      E("div", { class: "gr" }, E("h3", null, "Outils"), ck("Pipette à couleurs dans la barre d’outils", "pipette"), ck("Traduire les pages étrangères automatiquement", "trad.auto")),
      this.reglSons(),
      ch("Volet d’applis", [["droite", "À droite"], ["gauche", "À gauche"], ["non", "Caché"]], this.lit("volet") ? this.lit("volet.cote") : "non", k => { this.met("volet", k !== "non"); if (k !== "non") this.met("volet.cote", k); }),
      E("div", { class: "gr" }, E("h3", null, "Applis du volet"), E("div", { class: "ap" }, Object.keys(this.APPS).map(a => E("label", { class: "ck" }, E("input", { type: "checkbox", checked: act.includes(a), onchange: e => { const l = this.lit("applis").split(",").filter(x => x && x !== a); if (e.target.checked) l.push(a); else this.ferme(a); this.met("applis", l.join(",")); } }), this.APPS[a][0])))),
      E("div", { class: "ch" }, E("button", { type: "button", onclick: () => { for (const k of this.P.getChildList("mysurf.")) if (!/coffre|menage|ids|bienvenue|theme|barre|perf/.test(k)) this.P.clearUserPref(k); this.onglets("haut"); this.M.poseTheme("cyan"); this.regl(); } }, "Tout remettre d’origine")), E("p", null, "MySurf " + this.M.version + ", basé sur le moteur libre Gecko."));
    this.corps.append(this.pan);
  },
  image() {
    const fp = Cc["@mozilla.org/filepicker;1"].createInstance(Ci.nsIFilePicker); fp.init(window.browsingContext, "Image de fond de MySurf", Ci.nsIFilePicker.modeOpen); fp.appendFilters(Ci.nsIFilePicker.filterImages);
    fp.open(async r => { if (r !== Ci.nsIFilePicker.returnOK) return; const d = PathUtils.join(PathUtils.profileDir, "mysurf-fond-" + Date.now() + ".img"); await IOUtils.copy(fp.file.path, d); this.met("fond", PathUtils.toFileURI(d)); this.regl(); const c = this.M.compte; if (c.moi) try { const p = await c.envoie(fp.file.leafName, (await IOUtils.read(d)).buffer); c.D.fondId = p.id; this.met("fond.id", p.id); } catch (e) { this.dit("L’image reste sur cet ordinateur : " + e.message); } });
  },
  /* ---- Foxcyan ID : profil, synchronisation, MyVault, sauvegarde ---- */
  compte() {
    const b = document.getElementById("ms-app"), c = this.M.compte; if (b) { const m = c.moi; b.toggleAttribute("ms-photo", !!(m && c.D.photo)); b.setAttribute("tooltiptext", m ? m.nom + " (Foxcyan ID)" : "Se connecter avec Foxcyan ID"); if (m && c.D.photo) b.style.setProperty("--ms-av", 'url("' + c.D.photo + '")'); else b.style.removeProperty("--ms-av"); }
    if (this.ouvert === "compte" && !this.pc?.contains(document.activeElement?.matches?.("input:not([type=checkbox])") ? document.activeElement : null)) this.pid();
  },
  quand(t) { if (!t) return "jamais"; const s = (Date.now() - t) / 1000; return s < 90 ? "à l’instant" : s < 5400 ? "il y a " + Math.round(s / 60) + " min" : s < 86400 ? "il y a " + Math.round(s / 3600) + " h" : new Date(t).toLocaleDateString("fr-FR", { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit" }); },
  pid() {
    const E = this.el.bind(this), c = this.M.compte, v = this.M.coffre, m = c.moi, bt = (t, f, x) => E("button", { type: "button", class: x || "", onclick: async e => { const b = e.currentTarget; b.disabled = true; try { await f(b); } catch (err) { console.error(err); this.dit(err.message); } b.disabled = false; } }, t), y = this.pc?.scrollTop || 0;
    this.pc?.remove(); this.pc = E("div", { id: "ms-pan", class: "pid" });
    const I = this.M.ids, au = I.liste.filter(x => !x.ici), profils = I.range && (m || au.length) ? E("div", { class: "gr" }, E("h3", null, "Profils de ce navigateur"), E("p", null, "Chaque Foxcyan ID a son espace : favoris, historique, sites ouverts, extensions et réglages."), au.map(x => E("div", { class: "sv" }, E("span", null, E("b", null, x.nom), "@" + x.pseudo), bt("Changer", () => I.change(x)), bt("Retirer", async () => { if (Services.prompt.confirm(window, "Retirer " + x.nom, "Les favoris, l’historique et les réglages de " + x.nom + " gardés sur cet ordinateur seront effacés. Son Foxcyan ID et ses sauvegardes dans MyCloud ne changent pas.")) { await I.retire(x); await I.lis(); this.pid(); } }))), E("div", { class: "ch" }, bt("Ajouter un Foxcyan ID", () => I.nouveau())), au.length ? E("label", { class: "ck" }, E("input", { type: "checkbox", checked: this.lit("choix"), onchange: e => this.met("choix", e.target.checked) }), "Choisir le profil à l’ouverture") : null) : null;
    if (!m) this.pc.append(E("div", { class: "id0" }, E("i", { class: "av" }), E("h2", null, "Ton navigateur, partout"), E("p", null, "Relie MySurf à ton Foxcyan ID : page d’accueil, apparence, mots de passe et sauvegarde te suivent sur chaque ordinateur."), bt(c.etat === "expire" ? "Se reconnecter" : "Se connecter avec Foxcyan ID", () => c.connexion(window), "p"), bt("Créer un Foxcyan ID", () => c.connexion(window, true))));
    else {
      this.pc.append(E("div", { class: "id1" }, E("i", { class: "av", style: c.D.photo ? "background-image:url('" + c.D.photo + "')" : null }), E("div", null, E("b", null, m.nom), E("span", null, m.mail || "@" + m.pseudo))), profils || "",
        E("div", { class: "gr" }, E("h3", null, "Synchronisation"), E("p", null, c.etat === "horsligne" ? "Serveur injoignable. Tes réglages partiront dès qu’il répond." : "À jour, " + this.quand(c.D.sync) + ". Page d’accueil, apparence, favoris, historique, onglets et exceptions de MyBlock."), E("label", { class: "ck" }, E("input", { type: "checkbox", checked: Services.prefs.getBoolPref("mysurf.favoris.synchro", true), onchange: e => { Services.prefs.setBoolPref("mysurf.favoris.synchro", e.target.checked); if (e.target.checked) c.synchro(); } }), "Synchroniser les favoris et leurs dossiers."), E("label", { class: "ck" }, E("input", { type: "checkbox", checked: Services.prefs.getBoolPref("mysurf.histo", true), onchange: e => { Services.prefs.setBoolPref("mysurf.histo", e.target.checked); if (e.target.checked) c.synchro(); } }), "Synchroniser l’historique. Ce que tu effaces ici s’efface partout."), E("label", { class: "ck" }, E("input", { type: "checkbox", checked: Services.prefs.getBoolPref("mysurf.fil", true), onchange: e => { Services.prefs.setBoolPref("mysurf.fil", e.target.checked); c.D.fil = null; c.garde(); if (e.target.checked) c.synchro(); } }), "Synchroniser les onglets et les dossiers. Un onglet fermé ici se ferme partout."), E("div", { class: "ch" }, bt("Synchroniser", () => c.synchro()), bt("Gérer mon compte", () => openTrustedLinkIn("https://account.foxcyan.fr/", "tab")))),
        E("div", { class: "gr" }, E("h3", null, "Mots de passe"), this.pvault(E, v, bt)), this.psauve(E, c, bt), E("div", { class: "ch" }, bt("Se déconnecter de MySurf", () => c.deconnexion())));
    }
    if (!m && profils) this.pc.append(profils);
    this.corps.append(this.pc); this.pc.scrollTop = y;
  },
  pvault(E, v, bt) {
    const site = bt("Ouvrir MyVault", () => openTrustedLinkIn("https://vault.foxcyan.fr/", "tab"));
    if (v.etat === "nouveau") return [E("p", null, "Crée ton coffre MyVault une fois : MySurf y rangera ensuite tes mots de passe."), E("div", { class: "ch" }, bt("Créer mon coffre", () => openTrustedLinkIn("https://vault.foxcyan.fr/", "tab"), "p"), bt("C’est fait", async () => { v.etat = "erreur"; await v.compte(this.M.compte.moi); }))];
    if (v.etat === "ouvert") return [E("p", null, [...v.items.values()].filter(i => i.d.type === "login").length + " mots de passe dans MyVault, remplis et enregistrés tout seuls."), v.importables ? E("div", { class: "note" }, E("p", null, v.importables + " mots de passe sont encore gardés seulement sur cet ordinateur."), bt("Les ranger dans MyVault", async () => { const n = await v.importe(); this.dit(n + " mots de passe rangés dans MyVault."); }, "p")) : null, E("div", { class: "ch" }, site, bt("Verrouiller", () => v.verrouille()))];
    if (v.etat !== "verrou") return [E("p", null, "MyVault ne répond pas pour le moment."), E("div", { class: "ch" }, bt("Réessayer", () => v.compte(this.M.compte.moi)), site)];
    const p = E("input", { type: "password", placeholder: "Mot de passe maître", "aria-label": "Mot de passe maître", autocomplete: "off" }), k = E("input", { type: "text", inputmode: "numeric", placeholder: "Code à 6 chiffres", "aria-label": "Code de double authentification", hidden: !v.infos.totp, autocomplete: "off" }), g = E("input", { type: "checkbox", checked: true }), r = E("p", { class: "err", role: "alert" });
    const f = E("form", { onsubmit: async e => { e.preventDefault(); r.textContent = ""; if (!p.value) return p.focus(); b.disabled = true; b.textContent = "Déverrouillage…"; try { await v.deverrouille(p.value, k.value.trim(), g.checked); p.value = ""; document.activeElement?.blur?.(); this.pid(); } catch (x) { if (x.c === "need_totp") k.hidden = false; r.textContent = x.message; b.disabled = false; b.textContent = "Déverrouiller"; (x.c === "need_totp" || x.c === "bad_totp" ? k : p).focus(); } } }, p, k, E("label", { class: "ck" }, g, "Rester déverrouillé sur cet ordinateur")), b = E("button", { type: "submit", class: "p" }, "Déverrouiller"); f.append(r, E("div", { class: "ch" }, b, site));
    return [E("p", null, "MyVault est verrouillé. Déverrouille-le pour remplir et enregistrer tes mots de passe."), f];
  },
  psauve(E, c, bt) {
    const z = E("div", { class: "lsv" }); return E("div", { class: "gr" }, E("h3", null, "Sauvegarde dans MyCloud"), E("p", null, "Favoris, historique, onglets ouverts et réglages. Dernière : " + this.quand(c.D.svg.date) + "."), E("label", { class: "ck" }, E("input", { type: "checkbox", checked: c.D.svg.auto !== false, onchange: e => { c.D.svg.auto = e.target.checked; c.garde(); } }), "Une fois par jour, automatiquement"),
      E("div", { class: "ch" }, bt("Sauvegarder maintenant", async () => { await c.sauve(); this.dit("Sauvegarde rangée dans MyCloud."); }), bt("Restaurer", async () => {
        const l = await c.sauvegardes(); if (!l.length) { z.replaceChildren(E("p", null, "Aucune sauvegarde pour le moment.")); return; }
        z.replaceChildren(...l.map(s => E("div", { class: "sv" }, E("span", null, E("b", null, s.nom), this.quand(Date.parse(s.date.replace(" ", "T") + (/[zZ+]/.test(s.date) ? "" : "Z")))), bt("Restaurer", async () => { if (!Services.prompt.confirm(window, "Restaurer cette sauvegarde", "Tes favoris actuels seront remplacés par ceux de « " + s.nom + " ». Une copie est gardée sur cet ordinateur. L’historique est ajouté au tien.")) return; await c.restaure(await c.lisSauvegarde(s.id)); this.dit("Sauvegarde restaurée."); }), bt("Ses onglets", async () => { const j = await c.lisSauvegarde(s.id); for (const o of (j.onglets || []).slice(0, 60)) gBrowser.addTrustedTab(o[0], { createLazyBrowser: true, lazyTabTitle: o[1] || o[0], inBackground: true }); }))));
      })), z);
  },

  jeu() { const b = gBrowser.getNotificationBox(gBrowser.selectedBrowser); if (!this.M.accueil || b.getNotificationWithValue("mysurf-jeu")) return; b.appendNotification("mysurf-jeu", { label: "Cette page ne répond pas. Une partie avec le renard en attendant ?", priority: b.PRIORITY_INFO_LOW }, [{ label: "Jouer", callback: () => { openTrustedLinkIn(this.M.accueil.replace(/index\.html$/, "jeu.html"), "tab"); } }]); },
};
