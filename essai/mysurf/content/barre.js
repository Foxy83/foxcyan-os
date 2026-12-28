/* MySurf : barre d'outils, mise à jour, traduction, téléchargements, vidage du cache et pipette. Ajouté à MySurfFenetre dans chaque fenêtre. */
"use strict";
Object.assign(MySurfFenetre.ICO, { bas: "M6 9.500l6 6 6-6" });
Object.defineProperties(MySurfFenetre, Object.getOwnPropertyDescriptors({
  /* ---- pose ---- */
  barre() {
    const r = document.documentElement, b = document.getElementById("PanelUI-button"); if (this.pm || !b) return;
    this.pm = this.el("button", { type: "button", id: "ms-pmaj", hidden: true, onclick: e => { if (this.neuf) { this.M.vues(); this.va(this.M.accueil ? this.M.accueil.replace(/index\.html$/, "nouveautes.html") : "https://surf.foxcyan.fr/nouveautes/"); } else this.menuP(e); } }, this.el("i"), this.el("span")); b.prepend(this.pm);
    const rl = document.getElementById("reload-button"); rl?.addEventListener("contextmenu", e => { e.preventDefault(); e.stopPropagation(); this.menuVide(e); }, true); if (rl) rl.setAttribute("tooltiptext", "Actualiser (clic droit : vider le cache)");
    this.bt = this.el("div", { id: "ms-tele", role: "region", "aria-label": "Téléchargements", hidden: true }); document.getElementById("browser").after(this.bt); this.T = ChromeUtils.importESModule("chrome://mysurf/content/tele.sys.mjs").Tele; this.outils(); this.clicDroit(); this.pages(); this.T.lance().catch(console.error);
    gBrowser.addTabsProgressListener({ onStateChange: (br, p, q, f) => { if (p.isTopLevel && f & Ci.nsIWebProgressListener.STATE_STOP && f & Ci.nsIWebProgressListener.STATE_IS_WINDOW) this.tradVoit(br); }, onLocationChange: (br, p, q, u, f) => { if (p.isTopLevel && !(f & Ci.nsIWebProgressListener.LOCATION_CHANGE_SAME_DOCUMENT)) { this.tr.delete(br); this.tradBouton(); } } });
    gBrowser.tabContainer.addEventListener("TabSelect", () => this.tradBouton());
  },
  outils() { const r = document.documentElement; r.toggleAttribute("ms-pip", !!this.lit("pipette")); const P = this.P, k = "browser.download.alwaysOpenPanel"; if (this.lit("tele.barre")) P.setBoolPref(k, false); else P.clearUserPref(k); this.tele(); },

  /* ---- mise à jour : pastille à côté du menu ---- */
  pastille(t, p) { const b = this.pm; if (!b) return; b.hidden = !t; document.documentElement.toggleAttribute("ms-maj", !!t); if (!t) return; b.querySelector("span").textContent = t; b.toggleAttribute("charge", p !== undefined); b.style.setProperty("--p", p || 0); },
  nouveautes(v) { this.neuf = !!v; this.pastille(v ? "Quoi de neuf dans MySurf " + v : ""); },
  majDispo() { this.neuf = false; this.pastille("Nouvelle version de MySurf disponible"); },
  async metAJour() {
    const M = this.M.maj; if (M.etat === 8) return; const v = M.update?.displayVersion || "";
    if (M.etat !== 12) {
      let d = -1; const suit = (e, q, m) => { if (e !== 8 || !m) return; const p = Math.floor(q / m * 100); if (p !== d) { d = p; this.pastille("Téléchargement : " + p + " %", q / m); } }; this.pastille("Téléchargement…", 0); M.ecoute.add(suit); try { await M.telecharge(); } finally { M.ecoute.delete(suit); }
      if (M.etat !== 12) { this.majDispo(); this.dit("Le téléchargement n’a pas abouti. Réessaie dans un moment."); return; } this.pastille("Redémarrage…", 1); await new Promise(r => setTimeout(r, 900));
    }
    if (M.installe() === false) this.pastille("MySurf " + v + " est prêt à être installé");
  },

  /* ---- traduction par MyIA ---- */
  tr: new WeakMap(),
  acteur(br) { try { return /^https?$/.test(br.currentURI.scheme) ? br.browsingContext.currentWindowGlobal.getActor("Trad") : null; } catch (e) { return null; } },
  async tradVoit(br) {
    const a = this.acteur(br); if (!a || br !== gBrowser.selectedBrowser) return; let i; try { i = await a.sendQuery("langue"); } catch (e) { return; } if (!i) return; const e = this.tr.get(br) || {}; Object.assign(e, i, { ici: i.actif, a }); this.tr.set(br, e); this.tradBouton();
    if (this.tradEtrangere(e) && !e.actif && (this.lit("trad.auto") || this.lit("trad.langues").split(",").includes(e.l)) && !i.non && !i.mdp && !PrivateBrowsingUtils.isWindowPrivate(window) && this.M.compte.moi && !this.tradJamais().includes(this.hote(br))) this.tradVa(br, undefined, true);
  },
  hote(br) { try { return br.currentURI.host; } catch (e) { return ""; } },
  tradJamais() { return this.lit("trad.jamais").split(",").filter(Boolean); },
  LANGUES: ["fr", "en", "es", "de", "it", "pt", "nl", "pl", "ru", "uk", "tr", "ar", "ja", "zh", "ko"],
  get cible() { const v = this.lit("trad.vers"); return this.LANGUES.includes(v) ? v : this.LANGUES.includes(this.langue) ? this.langue : "fr"; },
  nomL(l) { try { return new Intl.DisplayNames([this.langue], { type: "language" }).of(l); } catch (e) { return l; } },
  async tradTexte(t, vers = this.cible) { // un passage sélectionné : la traduction s'affiche dans le petit panneau
    const E = this.el.bind(this), b = document.getElementById("ms-trad"), z = E("div", { class: "tt" }, "MyIA traduit…"), src = t.replace(/\r/g, "").split("\n").map(x => x.trim()).filter(Boolean).slice(0, 40); let n = 0; const l = src.filter(x => (n += x.length) <= 6000);
    this.panneau(b, E("h3", null, "Traduction en " + this.nomL(vers)), z); if (!this.M.compte.moi) { z.textContent = "Connecte-toi avec ton Foxcyan ID pour traduire avec MyIA."; return; } if (!l.length) { z.textContent = "Passage trop long : sélectionne moins de texte."; return; }
    try { const r = (await this.M.compte.api("traduire", { l, vers })).l.map((x, i) => x || l[i]).join("\n"); z.textContent = r; z.after(E("button", { type: "button", class: "gros", onclick: () => { this.copie(r); this.pan2.hidePopup(); this.dit("Traduction copiée."); } }, "Copier")); if (l.length < src.length) z.after(E("small", null, "Seul le début est traduit : le passage est très long.")); } catch (e) { z.textContent = e.message; }
  },
  clicDroit() { // menu de la page : « Traduire en français », à la place du robot de discussion
    const m = document.getElementById("contentAreaContextMenu"), av = document.getElementById("context-sep-viewsource-commands") && document.getElementById("context-ask-chat"); if (!m || !av) return; const X = (n, a, f) => { const x = document.createXULElement(n); for (const k in a) x.setAttribute(k, a[k]); if (f) x.addEventListener("command", f); return x; }; let sel = "";
    const va = l => (sel ? this.tradTexte(sel, l) : this.tradVa(undefined, l)), un = X("menuitem", { id: "ms-ctrad" }, () => va(this.cible)), me = X("menu", { id: "ms-ctradl", label: "Traduire dans une autre langue" }), mp = X("menupopup", {}); me.append(mp); av.after(un, me);
    m.addEventListener("popupshowing", e => { if (e.target !== m) return; const g = window.gContextMenu; sel = (g?.selectionInfo?.fullText || g?.selectedText || "").trim(); const ok = /^https?$/.test(gBrowser.currentURI.scheme) && !g?.onLink && !g?.onImage && !g?.onVideo && !g?.onTextInput || !!sel; un.hidden = me.hidden = !ok; un.setAttribute("label", (sel ? "Traduire la sélection en " : "Traduire en ") + this.nomL(this.cible)); mp.replaceChildren(...this.LANGUES.filter(l => l !== this.cible).map(l => X("menuitem", { label: this.nomL(l).replace(/^./, c => c.toUpperCase()) }, () => va(l)))); });
  },
  get langue() { return (Services.locale.appLocaleAsBCP47 || "fr").slice(0, 2); },
  tradEtrangere(e) { return !!e?.l && e.sur && e.l !== this.cible && e.l !== "un"; },
  tradBouton() { const b = document.getElementById("ms-trad"), br = gBrowser.selectedBrowser, e = this.tr.get(br); if (!b) return; b.toggleAttribute("ms-dispo", this.tradEtrangere(e) && !e.actif); b.toggleAttribute("ms-actif", !!e?.actif); b.toggleAttribute("ms-occupe", !!e?.occupe); if (this.bul && this.bul.br !== br) this.pan2.hidePopup(); else if (this.bul && this.pan2.state === "open" && e?.actif && !this.tradDeb) this.tradMaj(); if (e === undefined && /^https?$/.test(br.currentURI.scheme) && !br.webProgress?.isLoadingDocument && !this.tv?.has(br)) { (this.tv ||= new WeakSet()).add(br); this.tradVoit(br); setTimeout(() => this.tv.delete(br), 1500); } },
  tradEtat(br, o) { const e = this.tr.get(br); if (e) { e.occupe = o; this.tradBouton(); } }, tradFin(br) { const e = this.tr.get(br); if (e) { e.actif = e.occupe = false; this.tradBouton(); } },
  tradVa(br = gBrowser.selectedBrowser, vers = this.cible, seul) {
    const a = this.acteur(br); if (!a) return; if (!this.M.compte.moi) { this.dit("Connecte-toi avec ton Foxcyan ID pour traduire les pages avec MyIA."); this.montre("compte"); return; }
    const e = this.tr.get(br) || {}; if (e.actif) a.sendAsyncMessage("original"); e.actif = e.occupe = true; e.vers = vers; this.tr.set(br, e); a.sendAsyncMessage("va", { vers }); this.tradBouton(); if (br === gBrowser.selectedBrowser) this.tradOuvre(seul);
  },
  tradOriginal(br = gBrowser.selectedBrowser) { this.acteur(br)?.sendAsyncMessage("original"); this.tradFin(br); },
  tradPanneau(b, seul) { // la bulle : deux langues, un trait qui glisse de l'une à l'autre
    const br = gBrowser.selectedBrowser, e = this.tr.get(br) || {}, E = this.el.bind(this), h = this.hote(br), maj = x => x.replace(/^./, c => c.toUpperCase()), ico = (d, p) => { const s = document.createElementNS("http://www.w3.org/2000/svg", "svg"); s.setAttribute("viewBox", "0 0 24 24"); const q = document.createElementNS(s.namespaceURI, "path"); q.setAttribute("d", d); s.append(q); return s; };
    if (!/^https?$/.test(br.currentURI.scheme)) { this.panneau(b, E("h3", null, "Traduire avec MyIA"), E("p", null, "Ouvre un site, puis clique ici pour le lire dans ta langue.")); return; }
    const src = e.l && e.l !== "un" ? e.l : "", n = src ? this.nomL(src) : "", meme = src === (e.actif && e.vers || this.cible);
    const T = (k, nom, f) => { const x = E("button", { type: "button", class: "lg", onclick: f }, nom); x.setAttribute("role", "tab"); x.dataset.k = k; return x; };
    const o = T("o", n || "Original", () => { const y = this.tr.get(br); if (y?.actif) this.tradOriginal(br); this.tradMaj(); }), c = T("c", this.nomL(e.actif && e.vers || this.cible), () => { if (this.tr.get(br)?.actif) return; this.tradVa(br); this.tradMaj(); }); c.disabled = meme && !e.actif;
    const tabs = E("div", { class: "lgs" }, o, c, E("i", { class: "trait" })); tabs.setAttribute("role", "tablist");
    const plus = E("div", { class: "plus" }, E("div", null,
      E("label", { class: "ra2" }, "Traduire en", E("select", { onchange: x => { this.met("trad.vers", x.target.value); const y = this.tr.get(br); c.textContent = this.nomL(this.cible); c.disabled = false; this.tradVa(br); if (!y?.actif) this.tradBouton(); requestAnimationFrame(() => this.tradMaj()); } }, this.LANGUES.map(l => E("option", { value: l, selected: l === (e.actif && e.vers || this.cible) }, maj(this.nomL(l)))))),
      E("label", { class: "ck" }, E("input", { type: "checkbox", checked: this.lit("trad.auto"), onchange: x => { this.met("trad.auto", x.target.checked); if (x.target.checked && !this.tr.get(br)?.actif) this.tradVoit(br); } }), "Traduire toutes les langues étrangères"),
      h ? E("label", { class: "ck" }, E("input", { type: "checkbox", checked: this.tradJamais().includes(h), onchange: x => { const j = this.tradJamais().filter(y => y !== h); this.met("trad.jamais", (x.target.checked ? [...j, h] : j).join(",")); } }), "Ne jamais traduire " + h) : null,
      E("small", null, "Le texte est envoyé à MyIA, sur les serveurs Foxcyan. En automatique, MySurf laisse de côté la navigation privée et les pages avec un mot de passe.")));
    const pt = E("button", { type: "button", class: "rd", title: "Options de traduction", "aria-expanded": "false", onclick: () => { const v = plus.classList.toggle("ouv"); pt.setAttribute("aria-expanded", v); clearTimeout(this.tradT); } }, ico("M12 5.500h.01M12 12h.01M12 18.500h.01")), x = E("button", { type: "button", class: "rd", title: "Fermer", onclick: () => this.pan2.hidePopup() }, ico("M6 6l12 12M18 6L6 18"));
    const L = () => this.lit("trad.langues").split(",").filter(Boolean);
    this.panneau(b, E("div", { class: "bul" }, tabs, pt, x),
      src && !(meme && !e.actif) ? E("label", { class: "ck tj" }, E("input", { type: "checkbox", checked: L().includes(src), onchange: y => { this.met("trad.langues", (y.target.checked ? [...L(), src] : L().filter(z => z !== src)).join(",")); if (y.target.checked && !this.tr.get(br)?.actif) { this.tradVa(br); this.tradMaj(); } } }), "Toujours traduire les pages rédigées en " + n) : E("p", { class: "tj" }, src ? "Cette page est déjà en " + n + "." : "Langue de la page non reconnue. Tu peux quand même la traduire."), plus);
    const P = this.pan2.firstChild; P.classList.add("trad"); this.bul = { br, tabs, o, c }; this.tradMaj(true);
    if (!this.pan2.dataset.t) { this.pan2.dataset.t = "1"; this.pan2.addEventListener("popuphidden", y => { if (y.target === this.pan2) { this.bul = null; clearTimeout(this.tradT); } }); this.pan2.addEventListener("popupshown", () => this.tradMaj(true)); this.pan2.addEventListener("mouseover", () => clearTimeout(this.tradT)); }
    clearTimeout(this.tradT); if (seul) this.tradT = setTimeout(() => this.bul && this.pan2.hidePopup(), 5000);
  },
  tradMaj(net) { // place le trait sous la langue affichée
    const u = this.bul; if (!u || this.pan2.state === "closed") return; const e = this.tr.get(u.br) || {}, k = e.actif ? u.c : u.o, r = k.getBoundingClientRect(), z = u.tabs.getBoundingClientRect(), t = u.tabs.lastChild; if (!r.width) return;
    if (net) t.style.setProperty("transition", "none", "important"); t.style.setProperty("width", r.width - 20 + "px", "important"); t.style.setProperty("transform", "translateX(" + (r.left - z.left + 10) + "px)", "important"); if (net) { t.getBoundingClientRect(); t.style.removeProperty("transition"); }
    u.o.setAttribute("aria-selected", !e.actif); u.c.setAttribute("aria-selected", !!e.actif); u.tabs.classList.toggle("oc", !!e.occupe);
  },
  tradOuvre(seul) { // la traduction démarre : la bulle s'ouvre sur l'ancienne langue, puis le trait glisse
    const b = document.getElementById("ms-trad"), br = gBrowser.selectedBrowser, e = this.tr.get(br); if (!b?.getBoundingClientRect().width || !e?.actif || document.fullscreenElement) return; if (this.pan2?.state === "open") { if (this.bul) this.tradMaj(); return; }
    e.actif = false; this.libre = seul; this.tradPanneau(b, seul); this.libre = false; e.actif = true; if (!this.bul) return; this.bul.c.textContent = this.nomL(e.vers); this.bul.c.disabled = false; setTimeout(() => this.tradMaj(), 380);
  },

  /* ---- petit panneau sous un bouton ---- */
  panneau(anc, ...c) {
    let p = this.pan2; if (!p) { p = this.pan2 = document.createXULElement("panel"); p.id = "ms-pan2"; p.setAttribute("type", "arrow"); p.setAttribute("consumeoutsideclicks", "true"); p.append(this.el("div", { id: "ms-p2" })); document.getElementById("mainPopupSet").append(p); p.addEventListener("popuphidden", e => { if (e.target === p) this.ancre?.removeAttribute("open"); }); }
    p.firstChild.classList.remove("trad"); this.bul = null; p.firstChild.replaceChildren(...c.filter(Boolean)); if (p.state !== "open") { p.setAttribute("consumeoutsideclicks", this.libre ? "false" : "true"); p.toggleAttribute("noautofocus", !!this.libre); this.ancre = anc; anc.setAttribute("open", "true"); p.openPopup(anc.icon?.getBoundingClientRect().width ? anc.icon : anc, { position: "bottomright topright" }); }
  },

  /* ---- clic droit sur Actualiser : vider le cache ---- */
  VIDE: { cache: ["Images et fichiers en cache", ["CLEAR_ALL_CACHES"]], cookies: ["Cookies et données des sites", ["CLEAR_COOKIES", "CLEAR_DOM_STORAGES", "CLEAR_DOM_QUOTA", "CLEAR_EME"]], hist: ["Historique de navigation", ["CLEAR_HISTORY"]], tele: ["Liste des téléchargements", ["CLEAR_DOWNLOADS"]], droits: ["Autorisations des sites", ["CLEAR_PERMISSIONS", "CLEAR_CONTENT_PREFERENCES"]] },
  DUREE: [["tout", "Depuis toujours", 0], ["h", "Dernière heure", 1], ["j", "24 dernières heures", 24], ["s", "7 derniers jours", 168], ["m", "4 dernières semaines", 672]],
  get vide() { try { return { q: ["cache"], p: "tout", r: true, ...JSON.parse(this.lit("vide")) }; } catch (e) { return { q: ["cache"], p: "tout", r: true }; } },
  purge(f, site, h) { const C = Services.clearData, fl = f.reduce((a, n) => a | (Ci.nsIClearDataService[n] || 0), 0); return new Promise(ok => { const cb = { onDataDeleted: ok }; if (site) C.deleteDataFromSite(site, {}, true, fl, cb); else if (h) C.deleteDataInTimeRange((Date.now() - h * 3600000) * 1000, Date.now() * 1000, true, fl, cb); else C.deleteData(fl, cb); }); },
  async videMaintenant() {
    const v = this.vide, h = this.DUREE.find(x => x[0] === v.p)?.[2] || 0, l = v.q.filter(k => this.VIDE[k]); if (!l.length) { this.dit("Choisis d’abord ce qu’il faut vider."); return; }
    if (l.some(k => k !== "cache") && !Services.prompt.confirm(window, "Vider les données", l.map(k => "• " + this.VIDE[k][0]).join("\n") + "\n\n" + (h ? "Période : " + this.DUREE.find(x => x[0] === v.p)[1].toLowerCase() + "." : "Depuis toujours.") + (l.includes("cookies") ? " Tu seras déconnecté des sites." : "") + "\nC’est définitif.")) return;
    const t = l.filter(k => k !== "cache").flatMap(k => this.VIDE[k][1]); if (l.includes("cache")) await this.purge(this.VIDE.cache[1]); if (t.length) await this.purge(t, "", h); this.dit(l.length === 1 && l[0] === "cache" ? "Cache vidé." : "Données vidées."); if (v.r) BrowserCommands.reloadSkipCache();
  },
  menuVide(e) {
    document.getElementById("ms-mvide")?.remove(); const X = (t, a = {}, f) => { const n = document.createXULElement(t); for (const k in a) n.setAttribute(k, a[k]); if (f) n.addEventListener("command", f); return n; }, m = X("menupopup", { id: "ms-mvide" }), it = (l, f, k) => m.append(X("menuitem", { label: l, ...(k ? { acceltext: k } : {}) }, f)), sep = () => m.append(X("menuseparator")), v = this.vide, met = o => this.met("vide", JSON.stringify(Object.assign(this.vide, o)));
    let site = ""; try { if (/^https?$/.test(gBrowser.currentURI.scheme)) site = Services.eTLD.getSchemelessSite(gBrowser.currentURI); } catch (x) {}
    it("Actualiser", () => BrowserCommands.reload(), "Ctrl+R"); it("Actualiser sans le cache", () => BrowserCommands.reloadSkipCache(), "Ctrl+Maj+R"); sep(); it("Vider le cache et actualiser", async () => { await this.purge(["CLEAR_ALL_CACHES"]); this.dit("Cache vidé."); BrowserCommands.reloadSkipCache(); });
    if (site) { it("Vider le cache de " + site, async () => { await this.purge(["CLEAR_ALL_CACHES"], site); this.dit("Cache de " + site + " vidé."); BrowserCommands.reloadSkipCache(); }); it("Effacer les cookies de " + site + "…", async () => { if (!Services.prompt.confirm(window, "Effacer les cookies", "Les cookies et les données gardées par " + site + " seront effacés. Tu seras déconnecté de ce site.")) return; await this.purge(this.VIDE.cookies[1], site); this.dit("Cookies de " + site + " effacés."); BrowserCommands.reloadSkipCache(); }); }
    sep(); it("Vider selon mes choix", () => this.videMaintenant()); const q = X("menu", { label: "Que faut-il vider ?" }), qp = X("menupopup"), p = X("menu", { label: "Période" }), pp = X("menupopup"); q.append(qp); p.append(pp); m.append(q, p);
    for (const k in this.VIDE) qp.append(X("menuitem", { type: "checkbox", closemenu: "none", label: this.VIDE[k][0], ...(v.q.includes(k) ? { checked: "true" } : {}) }, x => { const s = new Set(this.vide.q); if (x.target.hasAttribute("checked")) s.add(k); else s.delete(k); met({ q: [...s] }); }));
    for (const [k, n] of this.DUREE) pp.append(X("menuitem", { type: "radio", name: "ms-duree", closemenu: "none", label: n, ...(v.p === k ? { checked: "true" } : {}) }, () => met({ p: k }))); pp.append(X("menuseparator"), X("menuitem", { disabled: "true", label: "Le cache se vide toujours en entier" }));
    m.append(X("menuitem", { type: "checkbox", label: "Actualiser la page ensuite", ...(v.r ? { checked: "true" } : {}) }, x => met({ r: x.target.hasAttribute("checked") }))); document.getElementById("mainPopupSet").append(m); m.openPopup(document.getElementById("reload-button"), "after_start", 0, 0, true, false, e);
  },

  /* ---- pages Téléchargements et Historique, bulle des téléchargements récents ---- */
  pageL(n) { const u = "about:" + n, t = [...gBrowser.tabs].find(x => x.linkedBrowser.currentURI?.spec === u); if (t) gBrowser.selectedTab = t; else if (/^about:(blank|newtab|home)$/.test(gBrowser.currentURI.spec) || gBrowser.currentURI.spec === this.M.accueil) openTrustedLinkIn(u, "current"); else openTrustedLinkIn(u, "tab"); },
  pages() {
    addEventListener("DOMContentLoaded", e => { const d = e.target; if (!/^about:(preferences|settings)/.test(d.documentURI || "")) return; const pose = () => { const g = d.querySelector('setting-group[groupid="downloads"]'); if (!g || d.getElementById("ms-tele")) return !!g; const H = (t, a, ...c) => { const n = d.createElementNS("http://www.w3.org/1999/xhtml", t); for (const k in a) n.setAttribute(k, a[k]); n.append(...c); return n; }, r = (v, t, s) => { const i = H("input", { type: "radio", name: "ms-tele", value: v }); i.checked = !!this.lit("tele.barre") === (v === "barre"); i.addEventListener("change", () => this.met("tele.barre", v === "barre")); return H("label", {}, i, H("span", {}, H("b", {}, t), H("small", {}, s))); }; g.prepend(H("fieldset", { id: "ms-tele" }, H("legend", {}, "Affichage des téléchargements"), r("bulle", "Bulle", "Elle s’ouvre en haut à droite, puis se referme."), r("barre", "Barre en bas", "Les fichiers restent visibles en bas de la fenêtre."))); return true; }; if (!pose()) { const o = new d.defaultView.MutationObserver(() => { if (pose()) o.disconnect(); }); o.observe(d.documentElement, { childList: true, subtree: true }); } }, true);
    const o = PlacesCommandHook.showPlacesOrganizer; PlacesCommandHook.showPlacesOrganizer = i => (i === "Downloads" ? this.pageL("telechargements") : /^History/.test(i) ? this.pageL("historique") : o.call(PlacesCommandHook, i)); BrowserCommands.downloadsUI = () => this.pageL("telechargements");
    DownloadsPanel.showPanel = clic => this.bulle(!!clic); addEventListener("keydown", e => { if (e.ctrlKey && !e.shiftKey && !e.altKey && e.key.toLowerCase() === "h") { e.preventDefault(); e.stopPropagation(); this.pageL("historique"); } }, true);
  },
  async bulle(clic) {
    const E = this.el.bind(this), b = document.getElementById("downloads-button"), { Downloads } = ChromeUtils.importESModule("resource://gre/modules/Downloads.sys.mjs"), L = await Downloads.getList(PrivateBrowsingUtils.isWindowPrivate(window) ? Downloads.PRIVATE : Downloads.PUBLIC); if (!b?.getBoundingClientRect().width) { if (clic) this.pageL("telechargements"); return; } if (clic && this.bz?.isConnected && this.pan2?.state === "open") { this.pan2.hidePopup(); return; }
    const z = this.bz = E("div", { class: "bl" }), va = (f, x = true) => () => { if (x) this.pan2.hidePopup(); f(); }, tout = await L.getAll(); for (const d of tout.filter(d => d.succeeded)) d.refresh().catch(() => {});
    const des = async () => {
      if (!z.isConnected && z.childNodes.length) return; const l = (await L.getAll()).sort((x, y) => (y.startTime || Date.now()) - (x.startTime || Date.now())).slice(0, 6);
      z.replaceChildren(...(l.length ? l.map(d => { const nom = PathUtils.filename(d.target.path), fini = d.succeeded, sup = fini && d.target.exists === false, cours = !d.stopped, im = E("img", { alt: "" }); this.T.miniature(d, im);
        const s = sup ? "Supprimé" : d.error ? (d.error.becauseBlockedByReputationCheck ? "Bloqué : fichier à risque" : "Échec du téléchargement") : d.canceled ? (d.hasPartialData ? "En pause" : "Annulé") : cours ? this.oct(d.currentBytes) + (d.hasProgress ? " sur " + this.oct(d.totalBytes) : "") : this.oct(d.target.size || d.totalBytes || 0) + " • " + this.depuis(+d.startTime);
        return E("div", { class: "bi" + (sup || (!fini && !cours) ? " non" : fini && this.T.l.some(x => x.d === d) && !this.T.vus.has(d) ? " neuf" : "") }, E("button", { type: "button", class: "bo", title: nom, onclick: va(() => this.teleOuvre(d), fini) }, im, E("span", null, E("b", null, nom), E("small", null, s), cours ? E("i", { style: "--p:" + (d.hasProgress ? d.progress / 100 : 0.3) }) : null)), cours ? E("button", { type: "button", class: "px", title: "Annuler", "aria-label": "Annuler " + nom, onclick: () => d.cancel() }, this.ico("x")) : fini && !sup ? E("button", { type: "button", class: "px", title: "Afficher dans le dossier", "aria-label": "Afficher " + nom + " dans le dossier", onclick: va(() => d.showContainingDirectory().catch(() => this.dit("Dossier introuvable."))) }, this.ico("dossier")) : null); }) : [E("p", null, "Aucun téléchargement récent.")]));
    };
    await des(); this.panneau(b, E("h3", null, "Téléchargements récents"), z, E("button", { type: "button", class: "bh", onclick: va(() => this.pageL("telechargements")) }, "Tous les téléchargements", this.ico("sort")), clic ? E("button", { type: "button", class: "bh bd", onclick: va(() => { this.met("tele.barre", !this.lit("tele.barre")); this.dit(this.lit("tele.barre") ? "Tes téléchargements s’affichent maintenant en bas." : "Tes téléchargements s’affichent maintenant dans la bulle."); }) }, this.lit("tele.barre") ? "Revenir à la bulle" : "Afficher plutôt une barre en bas") : null);
    let p = false; const vue = { onDownloadAdded: () => maj(), onDownloadChanged: () => maj(), onDownloadRemoved: () => maj() }, maj = () => { if (p) return; p = true; setTimeout(() => { p = false; if (z.isConnected && this.pan2.state === "open") des(); }, 250); }; await L.addView(vue); const f = e => { if (e.target !== this.pan2) return; this.pan2.removeEventListener("popuphidden", f); L.removeView(vue); z.remove(); }; this.pan2.addEventListener("popuphidden", f);
    clearTimeout(this.bt0); if (!clic) this.bt0 = setTimeout(() => { if (z.isConnected && !this.pan2.matches(":hover")) this.pan2.hidePopup(); }, 5000);
  },

  /* ---- téléchargements en bas ---- */
  tele(neuf) {
    const b = this.bt, T = this.T; if (!b || !T) return; const priv = PrivateBrowsingUtils.isWindowPrivate(window), l = T.l.filter(x => x.prive === priv); if (neuf) this.teleFerme = false; const vu = !!this.lit("tele.barre") && !this.teleFerme && l.length > 0; b.hidden = !vu; if (!vu) { b.replaceChildren(); this.te = null; return; }
    const E = this.el.bind(this), taille = n => { const u = ["o", "Ko", "Mo", "Go"]; let i = 0; while (n >= 1000 && i < 3) { n /= 1000; i++; } return n.toLocaleString("fr", { maximumFractionDigits: i > 1 ? 1 : 0 }) + " " + u[i]; };
    if (!this.te) { this.te = new Map(); b.replaceChildren(this.tl = E("div", { class: "tl" }), E("button", { type: "button", class: "tt", onclick: () => this.cmd("Tools:Downloads") }, "Tout afficher"), E("button", { type: "button", class: "tx", title: "Fermer la barre", "aria-label": "Fermer la barre des téléchargements", onclick: () => { this.teleFerme = true; this.tele(); } }, this.ico("x"))); }
    for (const [d, n] of this.te) if (!l.some(x => x.d === d)) { n.r.remove(); this.te.delete(d); }
    l.slice().reverse().forEach(({ d }) => {
      let n = this.te.get(d); if (!n) { const nom = PathUtils.filename(d.target.path); n = { i: E("img", { alt: "" }), s: E("small"), ok: false }; this.T.miniature(d, n.i); n.ok = !!d.succeeded; n.a = E("button", { type: "button", class: "ta", title: nom + " (glisse vers MyCloud ou clique pour ouvrir)", draggable: "true", ondragstart: e => { if (!d.succeeded || d.target.exists === false) { e.preventDefault(); return; } try { const f = Cc["@mozilla.org/file/local;1"].createInstance(Ci.nsIFile); f.initWithPath(d.target.path); e.dataTransfer.mozSetDataAt("application/x-moz-file", f, 0); e.dataTransfer.setData("text/plain", d.target.path); e.dataTransfer.effectAllowed = "copyMove"; } catch (x) { console.error(x); } }, onclick: () => this.teleOuvre(d) }, E("span", { class: "tc" }, n.i), E("span", { class: "tn" }, E("b", null, nom), n.s)); n.r = E("div", { class: "ti" }, n.a, E("button", { type: "button", class: "tm", title: "Actions", "aria-label": "Actions pour " + nom, onclick: e => this.teleMenu(e, d) }, this.ico("bas"))); this.te.set(d, n); this.tl.prepend(n.r); }
      const fini = d.succeeded, err = d.error, vus = T.vus.has(d), eff = fini && d.target.exists === false; if (fini && !n.ok) { n.ok = true; this.T.miniature(d, n.i); } n.r.className = "ti" + (fini && !eff ? (vus ? " vu" : " neuf") : err || eff ? " rate" : d.canceled ? " stop" : " cours"); n.r.style.setProperty("--p", d.hasProgress ? d.progress / 100 : 0);
      n.s.textContent = eff ? "Fichier supprimé ou déplacé" : fini ? (vus ? "Ouvert au moins une fois" : "Prêt, " + taille(d.target.size || d.totalBytes || 0)) : err ? (err.becauseBlockedByReputationCheck || err.becauseBlockedByParentalControls ? "Bloqué : fichier à risque" : "Échec du téléchargement") : d.canceled ? (d.hasPartialData ? "En pause" : "Annulé") : taille(d.currentBytes) + (d.hasProgress ? " sur " + taille(d.totalBytes) : "") + (d.speed ? ", " + taille(d.speed) + "/s" : "");
    });
  },
  teleOuvre(d) { if (d.succeeded) { if (d.target.exists === false) { this.dit("Ce fichier n’est plus à sa place."); return; } d.launch().catch(e => this.dit("Impossible d’ouvrir ce fichier.")); } else if (d.error?.becauseBlockedByReputationCheck) this.cmd("Tools:Downloads"); else if (d.canceled || d.error) d.start().catch(() => {}); },
  teleMenu(e, d) {
    document.getElementById("ms-menu")?.remove(); const m = document.createXULElement("menupopup"); m.id = "ms-menu"; const it = (l, f) => { const i = document.createXULElement("menuitem"); i.setAttribute("label", l); i.addEventListener("command", () => i.fx ? i.fx() : f()); m.append(i); return i; };
    if (d.succeeded) { it("Ouvrir", () => this.teleOuvre(d)); this.teleDansDrive(d, it("Envoyer dans MyCloud", () => this.teleVersDrive(d))); it("Afficher dans le dossier", () => d.showContainingDirectory().catch(() => this.dit("Dossier introuvable."))); } else if (!d.canceled && !d.error) { if (d.tryToKeepPartialData) it("Mettre en pause", () => d.cancel()); it("Annuler", async () => { await d.cancel(); await d.removePartialData(); }); } else if (!d.error?.becauseBlockedByReputationCheck) it(d.hasPartialData ? "Reprendre" : "Réessayer", () => d.start().catch(() => {}));
    if (/^https?:/.test(d.source.url)) it("Copier l’adresse du fichier", () => { this.copie(d.source.url); this.dit("Adresse copiée."); }); it("Retirer de la barre", () => this.T.retire(d)); document.getElementById("mainPopupSet").append(m); m.openPopup(e.target.closest("button"), "before_end");
  },
  /* déjà dans MyCloud : on propose de l'ouvrir là-bas plutôt que de le renvoyer. En privé, rien n'est demandé au serveur. */
  async teleDansDrive(d, i) {
    const C = this.M.compte, V = this.dansDrive ||= new WeakMap(), met = f => { if (!f?.url) { i.fx = null; i.setAttribute("label", "Envoyer dans MyCloud"); return; } i.setAttribute("label", "Ouvrir dans MyCloud"); i.fx = () => window.openTrustedLinkIn(f.url, "tab"); }; if (!C?.moi || PrivateBrowsingUtils.isWindowPrivate(window)) return;
    met(V.get(d)); try { const f = await C.dansDrive(PathUtils.filename(d.target.path), d.target.size || d.totalBytes || 0); V.set(d, f); met(f); } catch (e) {}
  },
  async teleVersDrive(d) {
    if (!d.succeeded || d.target.exists === false) { this.dit("Ce fichier n’est plus sur ton ordinateur."); return; }
    const C = this.M.compte;
    if (!C?.moi) { this.dit("Connecte-toi à Foxcyan ID pour envoyer dans MyCloud."); return; }
    const nom = PathUtils.filename(d.target.path);
    this.dit("Envoi de " + nom + " dans MyCloud…");
    try {
      const r = await C.envoieDrive(nom, d.target.path);
      if (r.ok) {
        this.dit(nom + " ajouté dans MyCloud › Téléchargements.");
      } else if (r.quota) {
        const msg = r.max300
          ? nom + " dépasse la limite de 300 Mo par envoi direct.\n\nConserver ce fichier sur ton stockage physique ?"
          : nom + " dépasse l’espace restant dans ton MyCloud.\n\nConserver ce fichier sur ton stockage physique ?";
        if (!Services.prompt.confirm(window, "MyCloud plein — Stockage physique", msg)) {
          try { await IOUtils.remove(d.target.path, { ignoreAbsent: true }); } catch {}
          this.T.retire(d);
        } else this.dit(nom + " conservé sur ton ordinateur.");
      }
    } catch (e) { this.dit("Impossible d’envoyer dans MyCloud : " + (e?.message || e)); }
  },
  copie(t) { Cc["@mozilla.org/widget/clipboardhelper;1"].getService(Ci.nsIClipboardHelper).copyString(t); },

  /* ---- pages sombres, à la carte ---- */
  get sombreNon() { return this.lit("sombre.non").split(",").filter(Boolean); },
  sombreSite(h, v) { this.met("sombre.non", (v ? this.sombreNon.filter(x => x !== h) : [...new Set([...this.sombreNon, h])]).join(",")); },
  sombreListe() { if (!this.lit("sombre")) return null; const E = this.el.bind(this), l = this.sombreNon, h = /^https?$/.test(gBrowser.currentURI.scheme) ? this.hote(gBrowser.selectedBrowser) : ""; return E("div", { class: "exc" }, h ? E("label", { class: "ck" }, E("input", { type: "checkbox", checked: !l.includes(h), onchange: e => this.sombreSite(h, e.target.checked) }), "Aussi sur " + h) : null, l.length ? E("p", null, "Sites laissés clairs :") : null, E("div", { class: "ch" }, l.map(x => E("button", { type: "button", title: "Assombrir de nouveau " + x, onclick: () => this.sombreSite(x, true) }, x + "  ✕")))); },

  /* ---- pipette ---- */
  get couleurs() { try { return JSON.parse(Cu.readUTF8File(this.fcoul)); } catch (e) { return []; } },
  get fcoul() { const f = Services.dirsvc.get("ProfD", Ci.nsIFile); f.append("mysurf-couleurs.json"); return f; },
  gardeC(l) { return IOUtils.writeJSON(this.fcoul.path, l.slice(0, 200)); },
  formats(h) { const [r, g, b] = [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16)), M = Math.max(r, g, b) / 255, m = Math.min(r, g, b) / 255, d = M - m, l = (M + m) / 2, s = d ? d / (1 - Math.abs(2 * l - 1)) : 0, x = d ? (M === r / 255 ? ((g - b) / 255 / d + 6) % 6 : M === g / 255 ? (b - r) / 255 / d + 2 : (r - g) / 255 / d + 4) * 60 : 0; return [h.toUpperCase(), "rgb(" + r + ", " + g + ", " + b + ")", "hsl(" + Math.round(x) + ", " + Math.round(s * 100) + "%, " + Math.round(l * 100) + "%)"]; },
  async prendC() {
    this.pan2?.hidePopup(); const t = gBrowser.selectedTab, u = gBrowser.currentURI, titre = t.label; try {
      const { require } = ChromeUtils.importESModule("resource://devtools/shared/loader/Loader.sys.mjs"), K = require("devtools/shared/commands/commands-factory").CommandsFactory; const k = await K.forTab(t); await k.targetCommand.startListening(); const i = await k.targetCommand.targetFront.getFront("inspector");
      i.once("color-pick-canceled", () => k.destroy()); i.once("color-picked", async c => { k.destroy(); const m = /^#?([0-9a-f]{6})/i.exec(c), x = /rgba?\((\d+)\D+(\d+)\D+(\d+)/.exec(c), h = m ? "#" + m[1].toLowerCase() : x ? "#" + x.slice(1, 4).map(n => (+n).toString(16).padStart(2, "0")).join("") : ""; if (!h) return; this.copie(h.toUpperCase()); if (!PrivateBrowsingUtils.isWindowPrivate(window)) await this.gardeC([{ c: h, t: titre.slice(0, 120), u: /^https?:/.test(u.spec) ? u.spec.slice(0, 1000) : "", d: Date.now() }, ...this.couleurs]); this.dit(h.toUpperCase() + " copiée."); this.panC(h); });
      await i.pickColorFromPage({ copyOnSelect: false, fromMenu: true });
    } catch (e) { console.error(e); this.dit("La pipette ne marche pas sur cette page."); }
  },
  panC(choisie) {
    const b = document.getElementById("ms-pipette"), E = this.el.bind(this), l = this.couleurs, c = choisie || l[0]?.c; if (!b) return; const dit = t => () => { this.copie(t); this.dit(t + " copiée."); };
    this.panneau(b, E("h3", null, "Pipette"), E("button", { type: "button", class: "gros", onclick: () => this.prendC() }, "Prendre une couleur sur la page"),
      c ? E("div", { class: "pc" }, E("i", { style: "background:" + c }), E("div", null, this.formats(c).map(f => E("button", { type: "button", title: "Copier", onclick: dit(f) }, f)))) : null,
      l.length ? E("h4", null, "Historique", E("button", { type: "button", onclick: async () => { if (!Services.prompt.confirm(window, "Vider l’historique", "Les " + l.length + " couleurs gardées seront effacées.")) return; await this.gardeC([]); this.panC(); } }, "Tout effacer")) : E("p", null, "Les couleurs que tu prends sont gardées ici, avec la page d’où elles viennent."),
      l.length ? E("div", { class: "ph" }, l.map((x, i) => { let h = ""; try { h = new URL(x.u).hostname; } catch (e) {} return E("div", null, E("button", { type: "button", class: "pr", title: "Copier " + x.c.toUpperCase(), onclick: () => { dit(x.c.toUpperCase())(); this.panC(x.c); } }, E("i", { style: "background:" + x.c }), E("b", null, x.c.toUpperCase())), E("button", { type: "button", class: "po", title: x.u || x.t, disabled: !x.u, onclick: () => { this.pan2.hidePopup(); this.va(x.u); } }, E("span", null, x.t || h), E("small", null, (h ? h + ", " : "") + new Date(x.d).toLocaleString("fr", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }))), E("button", { type: "button", class: "px", title: "Retirer", "aria-label": "Retirer " + x.c, onclick: async () => { const n = this.couleurs; n.splice(i, 1); await this.gardeC(n); this.panC(); } }, this.ico("x"))); })) : null);
  },
}));
