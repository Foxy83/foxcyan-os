/* MySurf : ajoute le choix Ordinateur / MyDrive / Dual DL (avec dossier MyDrive au choix) dans about:preferences. */
import { setTimeout } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {};
ChromeUtils.defineESModuleGetters(lazy, { Compte: "chrome://mysurf/content/compte.sys.mjs" });
const P = Services.prefs, H = "http://www.w3.org/1999/xhtml";

function getMode() {
  const m = P.getStringPref("mysurf.tele.mode", "pc");
  if (m === "drive" || m === "dual" || m === "pc") {
    if (m === "pc" && P.getBoolPref("mysurf.tele.drive", false)) return "dual";
    return m;
  }
  return "pc";
}
function setMode(m) {
  P.setStringPref("mysurf.tele.mode", m);
  P.setBoolPref("mysurf.tele.drive", m !== "pc");
}

function el(doc, tag, attrs, ...kids) {
  const n = doc.createElementNS(H, tag);
  for (const k in attrs || {}) {
    const v = attrs[k];
    if (v === null || v === false || v === undefined) continue;
    if (k.startsWith("on")) n.addEventListener(k.slice(2), v);
    else if (k === "value" || k === "checked" || k === "disabled" || k === "selected") n[k] = v;
    else n.setAttribute(k, v === true ? "" : String(v));
  }
  for (const k of kids.flat()) if (k !== null && k !== undefined && k !== false) n.append(k);
  return n;
}

function injectStyle(doc) {
  if (doc.getElementById("ms-tele-css")) return;
  const st = el(doc, "style", { id: "ms-tele-css" }, `
    #ms-tele-dest { margin-top: 12px; padding: 16px 20px; border-radius: 14px; background: #0b2029; border: 1px solid rgba(0,229,255,.22); color: #eafcff; font-family: inherit; }
    #ms-tele-dest h3 { margin: 0 0 4px; font-size: 14px; font-weight: 700; color: #5ff0ff; display: flex; align-items: center; gap: 8px; }
    #ms-tele-dest .ms-sub { margin: 0 0 12px; font-size: 12.5px; color: #9ec0ca; }
    #ms-tele-dest .ms-modes { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
    #ms-tele-dest .ms-opt { display: flex; flex-direction: column; gap: 4px; padding: 11px 12px; border-radius: 11px; border: 1px solid rgba(255,255,255,.12); background: #06161d; color: #dff7fc; cursor: pointer; text-align: left; transition: border-color .15s, background .15s, box-shadow .15s; }
    #ms-tele-dest .ms-opt:hover { border-color: rgba(0,229,255,.55); background: #08202a; }
    #ms-tele-dest .ms-opt.on { border-color: #00e5ff; background: rgba(0,229,255,.12); box-shadow: 0 0 0 1px rgba(0,229,255,.35) inset; }
    #ms-tele-dest .ms-opt b { font-size: 13px; color: #fff; }
    #ms-tele-dest .ms-opt.on b { color: #5ff0ff; }
    #ms-tele-dest .ms-opt span { font-size: 11.5px; line-height: 1.35; color: #9ec0ca; }
    #ms-tele-dest .ms-drive-box { margin-top: 14px; padding-top: 12px; border-top: 1px solid rgba(0,229,255,.14); display: flex; flex-direction: column; gap: 8px; }
    #ms-tele-dest .ms-drive-box[hidden] { display: none !important; }
    #ms-tele-dest .ms-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
    #ms-tele-dest label.ms-lbl { font-size: 12.5px; font-weight: 600; color: #d6f4fa; }
    #ms-tele-dest select { flex: 1; min-width: 220px; height: 34px; padding: 0 10px; border-radius: 9px; border: 1px solid rgba(0,229,255,.35); background: #04141b; color: #eafcff; font-size: 13px; }
    #ms-tele-dest select:focus { outline: none; border-color: #00e5ff; }
    #ms-tele-dest .ms-btn { height: 34px; padding: 0 13px; border-radius: 9px; border: 1px solid rgba(0,229,255,.35); background: #0d2b36; color: #eafcff; font-size: 12.5px; font-weight: 600; cursor: pointer; }
    #ms-tele-dest .ms-btn:hover { border-color: #00e5ff; background: #123847; }
    #ms-tele-dest .ms-btn.pri { background: #00e5ff; color: #02161b; border-color: #00e5ff; }
    #ms-tele-dest .ms-note { font-size: 12px; color: #9ec0ca; margin: 0; }
    @media (max-width: 680px) { #ms-tele-dest .ms-modes { grid-template-columns: 1fr; } }
  `);
  (doc.head || doc.documentElement).append(st);
}

function buildPanel(doc) {
  let mode = getMode();
  const box = el(doc, "div", { id: "ms-tele-dest" });
  const title = el(doc, "h3", null, "Destination MyDrive & Dual DL");
  const sub = el(doc, "p", { class: "ms-sub" }, "Par défaut, tes fichiers vont dans le dossier choisi sur ton ordinateur ci-dessus. Tu peux aussi les envoyer dans MyDrive ou activer le Dual DL (PC + MyDrive en même temps).");

  const opts = [
    ["pc", "Ordinateur (par défaut)", "Enregistre uniquement dans le dossier choisi ci-dessus sur ce PC."],
    ["drive", "MyDrive uniquement", "Envoie dans le dossier MyDrive choisi sans garder de copie sur le PC."],
    ["dual", "Dual DL (PC + MyDrive)", "Enregistre dans le dossier PC ci-dessus ET dans le dossier MyDrive choisi."],
  ];

  const btns = {};
  const modesRow = el(doc, "div", { class: "ms-modes" }, ...opts.map(([k, t, d]) => {
    const b = el(doc, "button", { type: "button", class: "ms-opt" + (mode === k ? " on" : ""), onclick: () => { mode = k; setMode(k); refreshUI(); } }, el(doc, "b", null, t), el(doc, "span", null, d));
    btns[k] = b;
    return b;
  }));

  const sel = el(doc, "select", {
    "aria-label": "Dossier MyDrive de destination",
    onchange: () => {
      const id = parseInt(sel.value, 10) || 0;
      const opt = sel.options[sel.selectedIndex];
      const nom = opt?.dataset?.nom || (id === -1 ? "Mon Drive" : "Téléchargements");
      P.setIntPref("mysurf.tele.drive.dossier", id);
      P.setStringPref("mysurf.tele.drive.nom", nom);
    },
  });

  const btnReload = el(doc, "button", { type: "button", class: "ms-btn", onclick: () => loadFolders() }, "Actualiser");
  const btnLogin = el(doc, "button", { type: "button", class: "ms-btn pri", hidden: true, onclick: () => { const w = Services.wm.getMostRecentWindow("navigator:browser"); lazy.Compte.connexion(w); } }, "Se connecter (Foxcyan ID)");
  const note = el(doc, "p", { class: "ms-note" });
  const driveBox = el(doc, "div", { class: "ms-drive-box", hidden: mode === "pc" },
    el(doc, "label", { class: "ms-lbl" }, "Dossier MyDrive de destination"),
    el(doc, "div", { class: "ms-row" }, sel, btnReload, btnLogin),
    note
  );

  function fillSelect(dossiers) {
    const curId = P.getIntPref("mysurf.tele.drive.dossier", 0);
    const curNom = P.getStringPref("mysurf.tele.drive.nom", "Téléchargements");
    sel.replaceChildren();
    const oDef = el(doc, "option", { value: "0" }, "Téléchargements (par défaut)");
    oDef.dataset.nom = "Téléchargements";
    const oRoot = el(doc, "option", { value: "-1" }, "Mon Drive (racine)");
    oRoot.dataset.nom = "Mon Drive";
    sel.append(oDef, oRoot);
    let found = curId === 0 || curId === -1;
    for (const d of dossiers || []) {
      const o = el(doc, "option", { value: String(d.id) }, d.chemin || d.nom);
      o.dataset.nom = d.chemin || d.nom;
      if (d.id === curId) found = true;
      sel.append(o);
    }
    if (!found && curId > 0) {
      const o = el(doc, "option", { value: String(curId) }, curNom);
      o.dataset.nom = curNom;
      sel.append(o);
    }
    sel.value = String(curId);
  }

  async function loadFolders() {
    fillSelect([]);
    if (!lazy.Compte?.moi) {
      sel.disabled = true;
      btnReload.hidden = true;
      btnLogin.hidden = false;
      note.textContent = "Connecte-toi avec ton Foxcyan ID pour choisir un dossier dans ton MyDrive.";
      return;
    }
    sel.disabled = false;
    btnReload.hidden = false;
    btnLogin.hidden = true;
    btnReload.disabled = true;
    note.textContent = "Chargement de tes dossiers MyDrive…";
    try {
      const list = await lazy.Compte.dossiersDrive();
      fillSelect(list);
      note.textContent = mode === "dual"
        ? "Dual DL actif : chaque téléchargement sera enregistré dans le dossier PC ci-dessus ET envoyé dans le dossier MyDrive choisi."
        : "Mode MyDrive : le fichier est envoyé dans le dossier MyDrive choisi, puis retiré du stockage local du PC (avec repli sur le PC si MyDrive manque d’espace).";
    } catch (e) {
      note.textContent = "Impossible de charger les dossiers MyDrive (" + (e.message || "hors ligne") + "). Le dossier sélectionné sera utilisé dès le retour d’Internet.";
    } finally {
      btnReload.disabled = false;
    }
  }

  function refreshUI() {
    for (const k in btns) btns[k].classList.toggle("on", mode === k);
    driveBox.hidden = mode === "pc";
    if (mode !== "pc") loadFolders();
  }

  box.append(title, sub, modesRow, driveBox);
  refreshUI();
  return box;
}

function tryInject(doc) {
  if (!doc || doc.getElementById("ms-tele-dest")) return true;
  const anchor = doc.querySelector('setting-group[groupid="downloads"]')
    || doc.getElementById("downloadsGroup")
    || doc.getElementById("downloadFolder")?.closest("groupbox, vbox, moz-card, setting-group");
  if (!anchor) return false;
  injectStyle(doc);
  anchor.after(buildPanel(doc));
  return true;
}

export const PrefsTele = {
  actif: false,
  debut() {
    if (this.actif) return;
    this.actif = true;
    Services.obs.addObserver(this, "chrome-document-loaded");
  },
  observe(doc) {
    try {
      const u = doc?.documentURI || "";
      if (!/^about:(preferences|settings)\b/.test(u)) return;
      const run = () => {
        if (tryInject(doc)) return;
        const obs = new doc.defaultView.MutationObserver(() => {
          if (tryInject(doc)) obs.disconnect();
        });
        obs.observe(doc.documentElement, { childList: true, subtree: true });
        setTimeout(() => { tryInject(doc); obs.disconnect(); }, 8000);
      };
      if (doc.readyState === "complete") run();
      else doc.defaultView?.addEventListener("load", run, { once: true });
    } catch (e) { console.error("MySurf PrefsTele:", e); }
  },
};
