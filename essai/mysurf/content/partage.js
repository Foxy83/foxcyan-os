/* MySurf : sélecteur de partage d'écran natif façon Discord, centré avec aperçu en direct (MyStream, MyServ, etc.). */
(function () {
  "use strict";
  function initPartage() {
    const panel = document.getElementById("notification-popup");
    if (!panel || panel._msPartageInit) return;
    panel._msPartageInit = true;

    let modal = null, tour = 0; const flux = new Set();

    // Le moteur n'expose plus sa vidéo d'aperçu : MySurf capture lui-même la source choisie, puis coupe tout à la fermeture.
    const coupe = st => { flux.delete(st); st?.getTracks().forEach(t => t.stop()); };
    async function capte(it, img) {
      Services.perms.addFromPrincipal(Services.scriptSecurityManager.getSystemPrincipal(), "MediaManagerVideo", Services.perms.ALLOW_ACTION, Services.perms.EXPIRE_SESSION);
      const n = tour, st = await navigator.mediaDevices.getUserMedia({ video: { mediaSource: it.mediaSource, deviceId: { exact: it.deviceId }, frameRate: { max: img } } });
      if (n !== tour || !modal) { st.getTracks().forEach(t => t.stop()); throw new Error("fermé"); }
      flux.add(st); return st;
    }

    function closeModal(cancelNative) {
      tour++; for (const st of [...flux]) coupe(st);
      if (modal) { modal.remove(); modal = null; }
      panel.style.opacity = "";
      panel.style.pointerEvents = "";
      if (cancelNative) {
        const notif = document.getElementById("webRTC-shareDevices-notification");
        const sec = notif?.secondaryButton || notif?.querySelector(".popup-notification-secondary-button");
        if (sec) sec.click();
        else panel.hidePopup();
      }
    }

    function openDiscordPicker(notif) {
      const menu = document.getElementById("webRTC-selectWindow-menulist");
      if (!menu || menu.hidden) return;
      const items = Array.from(menu.querySelectorAll("menupopup > menuitem")).filter(m => {
        const v = m.getAttribute("value");
        return v !== null && v !== "" && v !== "-1" && !m.hidden && !m.disabled;
      });
      if (!items.length) return;

      closeModal(false);
      panel.style.opacity = "0";
      panel.style.pointerEvents = "none";

      const screens = [], windows = [];
      items.forEach(it => {
        const lbl = (it.getAttribute("label") || it.label || "").trim();
        const isScreen = /^(\u00c9cran|Ecran|Screen|Display|Entire screen|Tout l)/i.test(lbl) || it.getAttribute("devicetype") === "screen";
        (isScreen ? screens : windows).push({ item: it, label: lbl || "Source" });
      });

      const host = (() => {
        try { return new URL(gBrowser.currentURI.spec).hostname; } catch { return "ce site"; }
      })();

      const h = (tag, cls, txt) => {
        const el = document.createElementNS("http://www.w3.org/1999/xhtml", tag);
        if (cls) el.className = cls;
        if (txt !== undefined) el.textContent = txt;
        return el;
      };

      modal = h("div", "ms-share-ov");
      modal.id = "ms-share-modal";
      modal.style.cssText = "position:fixed;inset:0;z-index:2147483640;background:rgba(2,10,14,.74);backdrop-filter:blur(8px);display:flex;align-items:center;justify-content:center;font-family:Roboto,'Segoe UI',system-ui,sans-serif;color:#e9f8fb";

      const card = h("div");
      card.style.cssText = "width:800px;max-width:calc(100vw - 40px);max-height:calc(100vh - 48px);background:#061319;border:1px solid rgba(0,229,255,.45);border-radius:16px;box-shadow:0 24px 64px rgba(0,0,0,.75);display:flex;flex-direction:column;overflow:hidden";

      const head = h("div");
      head.style.cssText = "display:flex;align-items:center;justify-content:space-between;padding:16px 20px;border-bottom:1px solid #133240";
      const hTitle = h("div");
      const b1 = h("div", "", "Partager ton \u00e9cran");
      b1.style.cssText = "font-size:16px;font-weight:700;color:#e9f8fb";
      const b2 = h("div", "", "Choisis ce que " + host + " peut voir");
      b2.style.cssText = "font-size:12.5px;color:#8cb0bc;margin-top:2px";
      hTitle.append(b1, b2);
      const bClose = h("button", "", "\u2715");
      bClose.type = "button";
      bClose.style.cssText = "width:32px;height:32px;border:0;border-radius:8px;background:rgba(255,255,255,.06);color:#9dbac2;font-size:16px;cursor:pointer";
      bClose.onclick = () => closeModal(true);
      head.append(hTitle, bClose);

      const prevWrap = h("div");
      prevWrap.style.cssText = "margin:14px 20px 6px;height:min(300px,32vh);flex:none;border-radius:12px;background:#020a0e;border:1px solid #153442;display:flex;align-items:center;justify-content:center;overflow:hidden;position:relative";
      const prevHint = h("div", "", "S\u00e9lectionne un \u00e9cran ou une fen\u00eatre pour voir l\u2019aper\u00e7u en direct");
      prevHint.style.cssText = "font-size:12.5px;color:#6c93a0;position:absolute;pointer-events:none;text-align:center;padding:12px";
      prevWrap.append(prevHint);

      const video = h("video"); video.muted = true; video.autoplay = true;
      video.style.cssText = "width:100%;height:100%;object-fit:contain;display:block;position:relative;opacity:0;transition:opacity .2s";
      prevWrap.append(video);
      let direct = null, choix = 0;
      async function montre(entry) {
        const n = ++choix; video.style.opacity = "0"; prevHint.textContent = "Aper\u00e7u en cours\u2026"; prevHint.style.opacity = "1";
        if (direct) { video.srcObject = null; coupe(direct); direct = null; }
        try {
          const st = await capte(entry.item, 15); if (n !== choix) return coupe(st);
          direct = st; video.srcObject = st; await video.play(); if (n === choix) { video.style.opacity = "1"; prevHint.style.opacity = "0"; }
        } catch (e) { if (n === choix) prevHint.textContent = portail ? "Ton syst\u00e8me te demandera ensuite quoi partager" : "Pas d\u2019aper\u00e7u pour cette fen\u00eatre. Elle est peut-\u00eatre r\u00e9duite."; }
      }
      // une image fixe par vignette, deux captures à la fois
      const portail = items.length === 1 && !items[0].deviceId;
      let file = [], actifs = 0;
      async function vignette(entry) {
        const st = await capte(entry.item, 5), v = h("video"); v.muted = true;
        try {
          v.srcObject = st; await v.play(); for (let i = 0; i < 20 && !v.videoWidth; i++) await new Promise(r => setTimeout(r, 60)); await new Promise(r => setTimeout(r, 120));
          if (!v.videoWidth) return; const c = h("canvas"), r = Math.min(1, 400 / v.videoWidth); c.width = Math.max(1, v.videoWidth * r); c.height = Math.max(1, v.videoHeight * r);
          c.style.cssText = "width:100%;height:100%;object-fit:contain;display:block"; c.getContext("2d").drawImage(v, 0, 0, c.width, c.height); entry.image = c; entry.pose?.();
        } finally { v.srcObject = null; coupe(st); }
      }
      function avance() { while (modal && actifs < 2 && file.length) { const e = file.shift(); if (e.image || e.vu) continue; e.vu = true; actifs++; vignette(e).catch(() => {}).finally(() => { actifs--; avance(); }); } }

      const tabs = h("div");
      tabs.style.cssText = "display:flex;gap:8px;padding:8px 20px 0";
      let curTab = screens.length ? "screens" : "windows";
      let selected = null;

      const grid = h("div");
      grid.style.cssText = "padding:12px 20px;display:grid;grid-template-columns:repeat(auto-fill,minmax(180px,1fr));gap:10px;overflow:auto;min-height:0;flex:1";

      const btnShare = h("button", "", "Partager");
      btnShare.type = "button";
      btnShare.disabled = true;
      btnShare.style.cssText = "height:38px;padding:0 22px;border:0;border-radius:10px;background:#00e5ff;color:#02161b;font-weight:700;font-size:13.5px;cursor:pointer;opacity:.45";

      function pickSource(entry, cardEl) {
        if (selected === entry) return;
        selected = entry;
        grid.querySelectorAll(".ms-scard").forEach(c => {
          c.style.borderColor = "#153442";
          c.style.background = "#0a1d26";
        });
        cardEl.style.borderColor = "#00e5ff";
        cardEl.style.background = "rgba(0,229,255,.14)";
        btnShare.disabled = false;
        btnShare.style.opacity = "1";
        try {
          // le moteur garde son contrôle, mais sans lancer une deuxième capture cachée
          const P = "media.getdisplaymedia.previews.enabled", av = Services.prefs.getBoolPref(P, true);
          Services.prefs.setBoolPref(P, false);
          try { menu.selectedItem = entry.item; entry.item.doCommand(); } finally { Services.prefs.setBoolPref(P, av); }
          montre(entry);
        } catch (e) { console.error("MySurf partage select:", e); }
      }

      function renderTabs() {
        tabs.replaceChildren();
        [["screens", "\u00c9crans (" + screens.length + ")"], ["windows", "Fen\u00eatres (" + windows.length + ")"]].forEach(([k, lbl]) => {
          const tb = h("button", "", lbl);
          tb.type = "button";
          const on = curTab === k;
          tb.style.cssText = "padding:7px 14px;border-radius:8px;border:1px solid " + (on ? "#00e5ff" : "#153442") + ";background:" + (on ? "rgba(0,229,255,.16)" : "#0a1d26") + ";color:" + (on ? "#00e5ff" : "#9dbac2") + ";font-weight:600;font-size:12.5px;cursor:pointer";
          tb.onclick = () => { curTab = k; renderTabs(); renderGrid(); };
          tabs.append(tb);
        });
      }

      function renderGrid() {
        grid.replaceChildren();
        const list = curTab === "screens" ? screens : windows;
        if (!list.length) {
          const emp = h("div", "", curTab === "screens" ? "Aucun \u00e9cran disponible." : "Aucune fen\u00eatre disponible.");
          emp.style.cssText = "grid-column:1/-1;text-align:center;color:#7ca1ae;padding:24px";
          grid.append(emp);
          return;
        }
        list.forEach((entry, idx) => {
          const c = h("button", "ms-scard");
          c.type = "button";
          c.style.cssText = "display:flex;flex-direction:column;align-items:stretch;gap:8px;padding:8px;border-radius:12px;border:2px solid #153442;background:#0a1d26;color:#e9f8fb;cursor:pointer;text-align:center;min-width:0;transition:border-color .15s,background .15s";
          const ico = h("div");
          ico.style.cssText = "aspect-ratio:16/9;border-radius:7px;background:#020a0e;overflow:hidden;display:flex;align-items:center;justify-content:center;color:#2b5a6a";
          entry.pose = () => ico.replaceChildren(entry.image);
          if (entry.image) entry.pose();
          else { const g = document.createElementNS("http://www.w3.org/2000/svg", "svg"), t = document.createElementNS(g.namespaceURI, "path"); g.setAttribute("viewBox", "0 0 24 24"); g.style.cssText = "width:30px;height:30px;fill:none;stroke:currentColor;stroke-width:1.6"; t.setAttribute("d", curTab === "screens" ? "M3 5h18v11H3zM9 20h6M12 16v4" : "M3 5h18v14H3zM3 9h18"); g.append(t); ico.append(g); }
          const txt = h("div", "", entry.label);
          txt.style.cssText = "font-size:12.5px;font-weight:600;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap";
          c.title = entry.label;
          c.append(ico, txt);
          c.onclick = () => pickSource(entry, c);
          c.ondblclick = () => { pickSource(entry, c); btnShare.click(); };
          grid.append(c);
          if (selected === entry) { c.style.borderColor = "#00e5ff"; c.style.background = "rgba(0,229,255,.14)"; }
          if (!selected && idx === 0) setTimeout(() => { if (modal && !selected) pickSource(entry, c); }, 60);
        });
        file = list.filter(e => e.item.deviceId); avance();
      }

      const foot = h("div");
      foot.style.cssText = "display:flex;justify-content:flex-end;gap:10px;padding:14px 20px;border-top:1px solid #133240;background:#040e13";
      const btnCancel = h("button", "", "Annuler");
      btnCancel.type = "button";
      btnCancel.style.cssText = "height:38px;padding:0 18px;border:1px solid #1f4b5c;border-radius:10px;background:#0d2530;color:#ccebf2;font-size:13.5px;cursor:pointer";
      btnCancel.onclick = () => closeModal(true);
      btnShare.onclick = () => {
        if (!selected) return;
        const pri = notif.button || notif.querySelector(".popup-notification-primary-button");
        closeModal(false);
        if (pri) pri.click();
      };
      foot.append(btnCancel, btnShare);

      card.append(head, prevWrap, tabs, grid, foot);
      modal.append(card);
      modal.addEventListener("click", e => { if (e.target === modal) closeModal(true); });
      document.documentElement.append(modal);
      renderTabs();
      renderGrid();
    }

    panel.addEventListener("popupshown", () => {
      const notif = document.getElementById("webRTC-shareDevices-notification");
      if (notif && !notif.hidden) setTimeout(() => openDiscordPicker(notif), 80);
    });
    panel.addEventListener("popuphidden", () => { if (modal) closeModal(false); });
    window.addEventListener("keydown", e => { if (modal && e.key === "Escape") { e.preventDefault(); closeModal(true); } }, true);
  }

  if (document.readyState === "complete") initPartage();
  else window.addEventListener("load", initPartage, { once: true });
})();
