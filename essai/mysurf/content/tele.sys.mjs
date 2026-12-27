/* MySurf : barre de téléchargements, à l'ancienne + modes Ordinateur / MyDrive / Dual DL avec dossier au choix et repli stockage local. */
import { Downloads } from "resource://gre/modules/Downloads.sys.mjs";
const lazy = {};
ChromeUtils.defineESModuleGetters(lazy, { Compte: "chrome://mysurf/content/compte.sys.mjs" });
function fmtOct(n) { const u = ["o", "Ko", "Mo", "Go"]; let i = 0; while (n >= 1024 && i < 3) { n /= 1024; i++; } return n.toFixed(i > 1 ? 1 : 0).replace(".", ",") + " " + u[i]; }
function teleMode() {
  const m = Services.prefs.getStringPref("mysurf.tele.mode", "pc");
  if (m === "drive" || m === "dual") return m;
  if (Services.prefs.getBoolPref("mysurf.tele.drive", false)) return "dual";
  return "pc";
}
export const Tele = {
  l: [], vus: new WeakSet(), finis: new WeakSet(), vids: new Map(), debut: Date.now(), pret: null,
  miniature(d, img) {
    const p = d?.target?.path || "", nom = p ? PathUtils.filename(p) : "fichier";
    const extIco = "moz-icon://" + nom.replace(/[^\w.-]/g, "_") + "?size=32";
    const defIco = "chrome://mysurf/content/ico/fichier.svg";
    img.classList.remove("ms-apercu");
    img.onerror = () => {
      if (!img.dataset.msf) { img.dataset.msf = "1"; img.classList.remove("ms-apercu"); img.src = extIco; }
      else if (img.dataset.msf === "1") { img.dataset.msf = "2"; img.src = defIco; }
    };
    delete img.dataset.msf;
    if (!d?.succeeded || !p || d.target.exists === false) { img.src = extIco; return; }
    let uri = "";
    try { uri = PathUtils.toFileURI(p); } catch { img.src = extIco; return; }
    if (/\.(png|jpe?g|gif|webp|avif|bmp|svg|ico)$/i.test(nom)) {
      img.classList.add("ms-apercu");
      img.src = uri;
      return;
    }
    if (/\.(mp4|webm|ogv|mov|m4v|mkv)$/i.test(nom)) {
      const hit = this.vids.get(p);
      if (hit) { img.classList.add("ms-apercu"); img.src = hit; return; }
      img.src = "moz-icon://" + uri + "?size=32";
      this.frameVideo(p, uri, img);
      return;
    }
    img.src = "moz-icon://" + uri + "?size=32";
  },
  frameVideo(path, uri, img) {
    try {
      const doc = img.ownerDocument; if (!doc) return;
      const NS = "http://www.w3.org/1999/xhtml";
      const v = doc.createElementNS(NS, "video");
      v.muted = true; v.preload = "auto"; v.src = uri;
      let done = false;
      const fin = () => { if (done) return; done = true; try { v.pause(); v.removeAttribute("src"); v.load(); } catch {} };
      const capte = () => {
        if (done || !v.videoWidth || !v.videoHeight) return;
        try {
          const c = doc.createElementNS(NS, "canvas"); c.width = 72; c.height = 54;
          const x = c.getContext("2d");
          const sr = v.videoWidth / v.videoHeight, dr = c.width / c.height;
          let sw = v.videoWidth, sh = v.videoHeight, sx = 0, sy = 0;
          if (sr > dr) { sw = sh * dr; sx = (v.videoWidth - sw) / 2; }
          else { sh = sw / dr; sy = (v.videoHeight - sh) / 2; }
          x.drawImage(v, sx, sy, sw, sh, 0, 0, c.width, c.height);
          // Badge lecture discret en bas à droite
          x.fillStyle = "rgba(2,14,20,.72)"; x.beginPath(); x.arc(58, 41, 9, 0, Math.PI * 2); x.fill();
          x.fillStyle = "#00e5ff"; x.beginPath(); x.moveTo(55, 36); x.lineTo(63, 41); x.lineTo(55, 46); x.closePath(); x.fill();
          const url = c.toDataURL("image/jpeg", 0.8);
          if (this.vids.size > 80) this.vids.clear();
          this.vids.set(path, url);
          if (img.isConnected) { img.classList.add("ms-apercu"); img.src = url; }
        } catch {}
        fin();
      };
      v.addEventListener("loadeddata", () => {
        try { const t = isFinite(v.duration) && v.duration > 0.3 ? Math.min(1, v.duration * 0.15) : 0; if (t > 0.05) v.currentTime = t; else capte(); } catch { capte(); }
      }, { once: true });
      v.addEventListener("seeked", capte, { once: true });
      v.addEventListener("error", fin, { once: true });
      doc.defaultView?.setTimeout(fin, 4000);
    } catch {}
  },
  lance() { return (this.pret ||= Promise.all([[Downloads.PUBLIC, false], [Downloads.PRIVATE, true]].map(async ([t, p]) => (await Downloads.getList(t)).addView({ onDownloadAdded: d => this.ajoute(d, p), onDownloadChanged: d => { if (d.succeeded && !this.finis.has(d) && this.l.some(x => x.d === d)) { this.finis.add(d); const w = Services.wm.getMostRecentWindow("navigator:browser"); w?.MySurfFenetre?.son("tele"); const m = teleMode(); if (!p && (m === "drive" || m === "dual")) this.versDriveAuto(d, w, m); } this.dit(); }, onDownloadRemoved: d => { this.l = this.l.filter(x => x.d !== d); this.dit(); } })))); },
  async versDriveAuto(d, w, mode) {
    try {
      const C = lazy.Compte; if (!C?.moi || !d.target?.path) return;
      const nom = PathUtils.filename(d.target.path);
      const fid = Services.prefs.getIntPref("mysurf.tele.drive.dossier", 0);
      const fnom = Services.prefs.getStringPref("mysurf.tele.drive.nom", "Téléchargements") || "Téléchargements";
      const r = await C.envoieDrive(nom, d.target.path, fid);
      if (r.ok) {
        if (mode === "drive") {
          try { await IOUtils.remove(d.target.path, { ignoreAbsent: true }); } catch {}
          w?.MySurfFenetre?.dit(nom + " enregistré dans MyDrive › " + fnom + ".");
        } else {
          w?.MySurfFenetre?.dit(nom + " enregistré sur le PC et dans MyDrive › " + fnom + ".");
        }
      } else if (r.quota && w) {
        if (mode === "dual") {
          w.MySurfFenetre?.dit(nom + " conservé sur le PC (MyDrive : " + (r.max300 ? "limite 300 Mo dépassée" : "espace insuffisant") + ").");
        } else {
          const msg = r.max300
            ? nom + " (" + fmtOct(r.needed) + ") dépasse la limite d’envoi direct vers MyDrive (300 Mo).\n\nVeux-tu le garder sur le stockage physique de ton ordinateur ?"
            : nom + " (" + fmtOct(r.needed) + ") dépasse l’espace restant dans ton MyDrive (" + fmtOct(r.free) + " libres).\n\nVeux-tu le conserver sur le stockage physique de ton ordinateur ?";
          const keep = Services.prompt.confirm(w, "MyDrive plein — Stockage physique", msg);
          if (!keep) { try { await IOUtils.remove(d.target.path, { ignoreAbsent: true }); } catch {} this.retire(d); }
          else w.MySurfFenetre?.dit(nom + " conservé sur ton ordinateur.");
        }
      }
    } catch (e) { console.error("MySurf tele->drive:", e); }
  },
  ajoute(d, prive) {
    if (d.startTime && +d.startTime < this.debut - 2000) return; const T = this, o = d.launch; d.launch = function (...a) { T.vus.add(d); T.dit(); return o.apply(this, a); }; // ouvert d'ici, du menu Téléchargements ou tout seul : ça compte
    this.l.unshift({ d, prive }); this.l.length = Math.min(this.l.length, 20); this.dit(true);
  },
  retire(d) { this.l = this.l.filter(x => x.d !== d); this.dit(); },
  dit(neuf) { if (this.att && !neuf) return; const t = Services.tm; this.att = true; t.dispatchToMainThread(() => { this.att = false; for (const w of Services.wm.getEnumerator("navigator:browser")) w.MySurfFenetre?.tele?.(neuf); }); },
};
