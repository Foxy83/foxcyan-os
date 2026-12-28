/* MySurf : chargé une fois au démarrage. Pose le style, la page d'accueil, l'interface de chaque fenêtre et l'entretien (onglets endormis, mises à jour). */
const lazy = {};
ChromeUtils.defineESModuleGetters(lazy, {
  AddonManager: "resource://gre/modules/AddonManager.sys.mjs",
  AboutNewTab: "resource:///modules/AboutNewTab.sys.mjs",
  CustomizableUI: "moz-src:///browser/components/customizableui/CustomizableUI.sys.mjs",
  setInterval: "resource://gre/modules/Timer.sys.mjs",
  setTimeout: "resource://gre/modules/Timer.sys.mjs",
  Compte: "chrome://mysurf/content/compte.sys.mjs", Ids: "chrome://mysurf/content/ids.sys.mjs", Coffre: "chrome://mysurf/content/coffre.sys.mjs", Maj: "chrome://mysurf/content/maj.sys.mjs", PontParent: "chrome://mysurf/content/PontParent.sys.mjs", Applis: "chrome://mysurf/content/applis/applis.sys.mjs", SearchService: "moz-src:///toolkit/components/search/SearchService.sys.mjs",
});
const VERSION = "1.5.3", ACCUEIL = "accueil@mysurf.foxcyan.fr", BLOCAGE = "blocage@mysurf.foxcyan.fr", C = "chrome://mysurf/content/";
const B = Services.prefs, SUF = "@themes.mysurf.foxcyan.fr";
export const MySurf = {
  version: VERSION, accueil: "",
  get compte() { return lazy.Compte; }, get coffre() { return lazy.Coffre; }, get ids() { return lazy.Ids; }, get maj() { return lazy.Maj; }, get applis() { return lazy.Applis; },
  get themes() { return this.T ||= JSON.parse(Cu.readUTF8URI(Services.io.newURI(C + "themes.json"))); },
  get theme() { const k = B.getStringPref("mysurf.theme", "cyan"); return this.themes.find(t => t.k === k) || this.themes[0]; },
  /* le thème choisi dans « Extensions et thèmes » et celui du panneau « Apparence » sont le même */
  async poseTheme(k) { const t = this.themes.find(x => x.k === k), id = k + SUF; if (!t) return; if (B.getStringPref("extensions.activeThemeID", "") !== id) { const { BuiltInThemes } = ChromeUtils.importESModule("resource:///modules/BuiltInThemes.sys.mjs"); await BuiltInThemes.ensureBuiltInThemes(); await (await lazy.AddonManager.getAddonByID(id))?.enable(); } },
  themeActif() {
    const id = B.getStringPref("extensions.activeThemeID", ""); if (!id.endsWith(SUF)) return; const t = this.themes.find(x => x.k + SUF === id); if (!t || t.k === B.getStringPref("mysurf.theme", "")) return;
    B.setStringPref("mysurf.theme", t.k); B.setStringPref("mysurf.style", "neon"); B.setStringPref("mysurf.couleur", t.c); lazy.Compte.couleur(t.c);
  },
  debut() {
    try { ChromeUtils.importESModule(C + "apropos.sys.mjs").poseAPropos(); } catch (e) { console.error(e); }
    try { lazy.Applis.debut(this); } catch (e) { console.error(e); }
    try { ChromeUtils.importESModule(C + "prefs-tele.sys.mjs").PrefsTele.debut(); } catch (e) { console.error(e); }
    const s = Cc["@mozilla.org/content/style-sheet-service;1"].getService(Ci.nsIStyleSheetService);
    for (const f of ["navigateur.css", "pages.css", "defile.css"]) s.loadAndRegisterSheet(Services.io.newURI(C + f), s.USER_SHEET);
    for (const n of ["domwindowopened", "final-ui-startup", "browser-idle-startup-tasks-finished"]) Services.obs.addObserver(this, n);
    B.addObserver("mysurf.", this); ChromeUtils.registerWindowActor("Pont", { parent: { esModuleURI: C + "PontParent.sys.mjs" }, child: { esModuleURI: C + "PontChild.sys.mjs", events: { "MySurf:demande": { wantUntrusted: true, capture: true } } }, matches: ["moz-extension://*/*"] }); ChromeUtils.registerWindowActor("Photo", { parent: { esModuleURI: C + "photo.sys.mjs" }, child: { esModuleURI: C + "photo.sys.mjs", events: { pageshow: { capture: true } } }, matches: ["view-source:*"] }); ChromeUtils.registerWindowActor("Trad", { parent: { esModuleURI: C + "trad.sys.mjs" }, child: { esModuleURI: C + "trad.sys.mjs" }, matches: ["http://*/*", "https://*/*"] });
    B.addObserver("extensions.activeThemeID", this); this.google(); this.sombre(); lazy.Ids.debut(); this.idsLus = lazy.Compte.debut(this).then(() => lazy.Ids.lis());
  },
  observe(o, sujet, d) {
    if (sujet === "domwindowopened") o.addEventListener("DOMContentLoaded", () => { if (o.location.href === "chrome://browser/content/browser.xhtml") this.fenetre(o); }, { once: true });
    else if (sujet === "final-ui-startup") { this.page(); this.boutons(); }
    else if (sujet === "nsPref:changed") { if (d === "extensions.activeThemeID") { this.themeActif(); return; } if (d === "mysurf.theme") this.poseTheme(this.theme.k).catch(console.error); if (d === "mysurf.google") this.google(); if (/^mysurf\.sombre/.test(d)) this.sombre(); for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.applique(d); }
    else if (sujet === "browser-idle-startup-tasks-finished") { this.entretien(); lazy.Applis.barre(); }
  },
  fenetre(w) {
    try { for (const f of ["fenetre.js", "menu.js", "barre.js", "onglets.js", "partage.js"]) Services.scriptloader.loadSubScript(C + f, w); w.MySurfFenetre.pret(this); } catch (e) { console.error(e); }
  },
  sombre() { // pages sombres : l'acteur n'existe que si l'option est active
    const v = B.getBoolPref("mysurf.sombre", false); if (v && !this.S) { this.S = true; ChromeUtils.registerWindowActor("Sombre", { child: { esModuleURI: C + "sombre.sys.mjs", events: { DOMDocElementInserted: { capture: true }, DOMContentLoaded: { capture: true }, load: { capture: true } } }, matches: ["http://*/*", "https://*/*"], allFrames: true }); }
    if (this.S) for (const w of Services.wm.getEnumerator("navigator:browser")) for (const t of w.gBrowser?.tabs || []) { const f = b => { try { b.currentWindowGlobal?.getActor("Sombre").sendAsyncMessage("juge"); } catch (e) {} b.children.forEach(f); }; if (!t.hasAttribute("pending") && t.linkedBrowser.browsingContext) f(t.linkedBrowser.browsingContext); }
  },
  boutons() { // boutons de la barre d'outils, déplaçables comme les autres
    const U = lazy.CustomizableUI, f = (id, label, tooltiptext, n) => { try { U.createWidget({ id, type: "button", localized: false, label, tooltiptext, defaultArea: U.AREA_NAVBAR, onCommand: e => { const w = e.target?.documentGlobal || e.view || Services.wm.getMostRecentWindow("navigator:browser"); n(w.MySurfFenetre, w.document.getElementById(id)); } }); } catch (e) { console.error(e); } };
    f("ms-trad", "Traduire", "Traduire cette page avec MyIA", (F, b) => F.tradPanneau(b)); f("ms-prive", "Navigation privée", "Nouvelle fenêtre privée (Ctrl+Maj+P)", F => F.cmd("Tools:PrivateBrowsing")); f("ms-vault", "MyVault", "Mots de passe (MyVault)", F => F.va("https://vault.foxcyan.fr/")); f("ms-pipette", "Pipette", "Pipette à couleurs", F => F.panC());
  },
  range() { // une seule fois : la nouvelle disposition. Ensuite, chacun la change comme il veut
    if (B.getIntPref("mysurf.barre", 0) >= 1) return; B.setIntPref("mysurf.barre", 1); const U = lazy.CustomizableUI, Z = U.AREA_NAVBAR;
    U.beginBatchUpdate(); try { for (const id of U.getWidgetIdsInArea(Z)) if (/spring|spacer/.test(id) && id !== "vertical-spacer") U.removeWidgetFromArea(id); ["back-button", "forward-button", "stop-reload-button", "home-button", "vertical-spacer", "urlbar-container", "ms-trad", "ms-prive", "ms-vault", "ms-pipette", "downloads-button"].forEach((id, i) => { try { U.addWidgetToArea(id, Z, i); } catch (e) { console.error(id, e); } }); } finally { U.endBatchUpdate(); }
  },
  google() { // la recherche Google aux couleurs de Foxcyan, réglable dans « Apparence »
    const s = Cc["@mozilla.org/content/style-sheet-service;1"].getService(Ci.nsIStyleSheetService), u = Services.io.newURI(C + "google.css"), la = s.sheetRegistered(u, s.USER_SHEET), veut = B.getBoolPref("mysurf.google", true);
    if (veut && !la) s.loadAndRegisterSheet(u, s.USER_SHEET); else if (!veut && la) s.unregisterSheet(u, s.USER_SHEET);
    // sans compte Google, la page arrive claire : on lui demande sa version sombre (cs=1)
    if (veut && !this.gg) Services.obs.addObserver(this.gg = o => { try { const c = o.QueryInterface(Ci.nsIHttpChannel); if (/^www\.google\.[a-z]{2,3}(\.[a-z]{2})?$/.test(c.URI.host)) c.setRequestHeader("Sec-CH-Prefers-Color-Scheme", '"dark"', false); /* sans compte, Google choisit clair ou sombre d'après cet en-tête, y compris pour les morceaux chargés ensuite */ if (c.requestMethod !== "GET" || c.loadInfo?.externalContentPolicyType !== Ci.nsIContentPolicy.TYPE_DOCUMENT) return; const i = c.URI; if (!/^www\.google\.[a-z]{2,3}(\.[a-z]{2})?$/.test(i.host) || !/^\/search\?/.test(i.pathQueryRef) || /[?&]cs=/.test(i.query)) return; c.redirectTo(i.mutate().setQuery(i.query + "&cs=1").finalize()); } catch (e) {} }, "http-on-modify-request");
    else if (!veut && this.gg) { Services.obs.removeObserver(this.gg, "http-on-modify-request"); this.gg = null; }
  },
  compteChange() { for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.compte(); lazy.PontParent.pages("MySurf:maj", lazy.Compte.vue()); },
  pages(n, d, sauf) { lazy.PontParent.pages(n, d, sauf); },
  annonce(t) { Services.wm.getMostRecentWindow("navigator:browser")?.MySurfFenetre?.dit(t); },
  async page() { // page d'accueil et nouvel onglet : une extension interne, jamais envoyée sur Internet
    try {
      await lazy.AddonManager.maybeInstallBuiltinAddon(ACCUEIL, VERSION, "resource://mysurf/accueil/");
      await lazy.AddonManager.maybeInstallBuiltinAddon(BLOCAGE, VERSION, "resource://mysurf/blocage/");
      let p; for (let i = 0; i < 100 && !(p = WebExtensionPolicy.getByID(ACCUEIL)); i++) await new Promise(ok => lazy.setTimeout(ok, 50));
      this.accueil = p.getURL("index.html"); lazy.AboutNewTab.mysurf = lazy.AboutNewTab.newTabURL = this.accueil; B.getDefaultBranch("").setStringPref("browser.startup.homepage", this.accueil);
      for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.accueil();
    } catch (e) { console.error(e); }
  },
  vues() { B.setStringPref("mysurf.notes", lazy.Maj.version); for (const w of Services.wm.getEnumerator("navigator:browser")) if (w.MySurfFenetre?.neuf) w.MySurfFenetre.nouveautes(); },
  neuves() { // après une mise à jour, la pastille mène une fois aux nouveautés ; rien à la toute première ouverture
    const v = lazy.Maj.version, a = B.getStringPref("mysurf.notes", ""); if (a === v) return; if (!a && !B.getBoolPref("mysurf.menage", false)) { B.setStringPref("mysurf.notes", v); return; }
    if (lazy.Maj.etat !== 10) for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.nouveautes(v);
  },
  entretien() {
    this.neuves();
    lazy.setTimeout(() => this.refusees(), 90000); lazy.setInterval(() => this.refusees(), 6 * 3600000);
    lazy.setInterval(() => this.dort(), 120000); lazy.setInterval(() => ChromeUtils.importESModule(C + "perf.sys.mjs").Perf.surveille().catch(console.error), 20000); lazy.Maj.ecoute.add(e => { if (e === 10) for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.majDispo(); }); lazy.setTimeout(() => this.cherche(), 5000); lazy.setInterval(() => this.cherche(), 900000); Services.obs.addObserver(() => lazy.setTimeout(() => this.cherche(), 8000), "wake_notification"); lazy.Compte.attend().then(() => lazy.Compte.lance()); this.menage(); this.themesFoxcyan();
  },
  dort() { // les onglets oubliés libèrent leur mémoire ; ni ceux qui jouent du son, ni les épinglés
    const m = B.getIntPref("mysurf.dormir", 30); if (!m) return; const lim = Date.now() - m * 60000;
    for (const w of Services.wm.getEnumerator("navigator:browser")) for (const t of w.gBrowser.tabs) {
      if (t.selected || t.pinned || t.soundPlaying || t.multiselected || t.hasAttribute("pending") || t.hasAttribute("busy") || t.getAttribute("sharing") || t.lastAccessed > lim || !/^https?:/.test(t.linkedBrowser.currentURI.spec)) continue;
      try { w.gBrowser.discardBrowser(t); } catch (e) {}
    }
  },
  async cherche() { // au démarrage, au réveil du PC puis tous les quarts d'heure : y a-t-il une version plus récente ? La pastille suit, même si la recherche vient des paramètres.
    if (lazy.Maj.etat !== 10) await lazy.Maj.cherche();
  },
  async refusees() { // extensions signées par MyGit puis retirées par l'équipe Foxcyan : MySurf les éteint
    try {
      const r = await fetch("https://git.foxcyan.fr/extensions-refusees.json", { credentials: "omit", cache: "no-store" }); if (!r.ok) return; const l = (await r.json()).ids;
      if (Array.isArray(l)) for (const id of l) if (typeof id === "string" && id.endsWith(".mygit.foxcyan.fr")) { const a = await lazy.AddonManager.getAddonByID(id); if (a && !a.userDisabled) { await a.disable(); this.annonce("« " + a.name + " » est éteinte : l’équipe Foxcyan l’a signalée comme dangereuse."); } }
    } catch (e) {}
  },
  async themesFoxcyan() { // seuls les thèmes Foxcyan (et ceux que tu ajoutes) restent proposés
    try { const a = B.getStringPref("extensions.activeThemeID", ""); if (!a || a.endsWith("@mozilla.org")) await this.poseTheme(this.theme.k); for (const x of await lazy.AddonManager.getAddonsByTypes(["theme"])) if (/^firefox-(compact-(dark|light)|alpenglow)@mozilla\.org$/.test(x.id)) await x.uninstall(); } catch (e) { console.error(e); }
  },
  async menage() { // ce que la version 1.0 avait posé et que MySurf fait maintenant lui-même
    try {
      const a = await lazy.AddonManager.getAddonByID("uBlock0@raymondhill.net"); if (a && !B.getBoolPref("mysurf.menage", false) && a.installTelemetryInfo?.source === "enterprise-policy") await a.uninstall();
      await lazy.SearchService.init(); for (const e of await lazy.SearchService.getEngines()) if (e.name === "MySearch" && !e.isConfigEngine && e.id !== "mysearch") await lazy.SearchService.removeEngine(e, lazy.SearchService.CHANGE_REASON?.CONFIG);
      for (const id of ["testquick@mysurf.foxcyan.fr"]) await (await lazy.AddonManager.getAddonByID(id))?.uninstall(); // extensions que MySurf ne fournit plus
      B.setBoolPref("mysurf.menage", true);
    } catch (e) { console.error(e); }
  },
};
