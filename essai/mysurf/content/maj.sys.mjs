/* MySurf : mises à jour. Le fichier publié sur surf.foxcyan.fr est signé ; rien n'est lancé sans signature et empreinte exactes. */
import { AppConstants } from "resource://gre/modules/AppConstants.sys.mjs";
const URL_MAJ = "https://surf.foxcyan.fr/maj.json", CLE = "BF0m6pmJQl3gtfIlKiiJ9kiX2KWzGNgSnbZw5MY3Fwkm5gshj8CiVNx/lJGwU3bouRr/dqpSlYw+WT0GxqPkRmg=", WIN = AppConstants.platform === "win";
const octets = s => Uint8Array.from(atob(s), c => c.charCodeAt(0)), hexa = b => Array.from(b, x => (x < 16 ? "0" : "") + x.toString(16)).join("");
export const S = { NEVER_CHECKED: 0, CHECKING: 6, NO_UPDATES_FOUND: 7, DOWNLOADING: 8, DOWNLOAD_FAILED: 9, DOWNLOAD_AND_INSTALL: 10, READY_FOR_RESTART: 12, CHECKING_FAILED: 14 };
export const Maj = {
  version: "1.5.3", etat: S.NEVER_CHECKED, update: null, ecoute: new Set(), fichier: "",
  pose(e, ...a) { this.etat = e; for (const f of [...this.ecoute]) { try { f(e, ...a); } catch (x) { console.error(x); } } return e; },
  async cherche() {
    if ([S.CHECKING, S.DOWNLOADING, S.READY_FOR_RESTART].includes(this.etat)) return this.pose(this.etat); this.pose(S.CHECKING);
    try {
      const r = await fetch(URL_MAJ, { credentials: "omit", cache: "no-store" }), j = await r.json(), o = WIN ? j.win : j.lin; if (!/^\d+(\.\d+){1,3}$/.test(j.version)) throw new Error("version");
      if (Services.vc.compare(j.version, this.version) <= 0) return this.pose(S.NO_UPDATES_FOUND);
      const k = await crypto.subtle.importKey("raw", octets(CLE), { name: "ECDSA", namedCurve: "P-256" }, false, ["verify"]), t = ["MySurf", j.version, j.win.url, j.win.sha256, j.win.taille, j.lin.url, j.lin.sha256, j.lin.taille].join("|");
      if (!await crypto.subtle.verify({ name: "ECDSA", hash: "SHA-256" }, k, octets(j.sig), new TextEncoder().encode(t)) || !o.url.startsWith("https://surf.foxcyan.fr/")) throw new Error("signature");
      this.o = o; this.update = { displayVersion: j.version, appVersion: j.version, buildID: "", detailsURL: "https://surf.foxcyan.fr/nouveautes/", selectedPatch: { size: o.taille } }; return this.pose(S.DOWNLOAD_AND_INSTALL);
    } catch (e) { console.error("MySurf maj", e); return this.pose(S.CHECKING_FAILED); }
  },
  async telecharge() {
    if (!this.o || this.etat === S.DOWNLOADING || this.etat === S.READY_FOR_RESTART) return; const d = PathUtils.join(PathUtils.tempDir, "mysurf-maj"), f = PathUtils.join(d, WIN ? "MySurf-Installation.exe" : "MySurf-Linux.tar.xz"), n = this.o.taille; this.pose(S.DOWNLOADING, 0, n);
    try {
      await IOUtils.remove(d, { recursive: true, ignoreAbsent: true }); await IOUtils.makeDirectory(d); const r = await fetch(this.o.url, { credentials: "omit", cache: "no-store" }); if (!r.ok) throw new Error("HTTP " + r.status);
      const h = Cc["@mozilla.org/security/hash;1"].createInstance(Ci.nsICryptoHash), l = r.body.getReader(); h.init(h.SHA256); let q = 0, tas = [], tt = 0, der = 0; await IOUtils.write(f, new Uint8Array(0));
      const ecrit = async () => { const b = new Uint8Array(tt); let o = 0; for (const x of tas) { b.set(x, o); o += x.length; } tas = []; tt = 0; h.update(b, b.length); await IOUtils.write(f, b, { mode: "append" }); };
      for (;;) { const { done, value } = await l.read(); if (done) break; tas.push(value); tt += value.length; q += value.length; if (q > n) throw new Error("taille"); if (tt > 4194304) await ecrit(); if (Date.now() - der > 200) { der = Date.now(); this.pose(S.DOWNLOADING, q, n); } } if (tt) await ecrit();
      const s = h.finish(false); if (q !== n || hexa(Array.from(s, c => c.charCodeAt(0))) !== this.o.sha256) throw new Error("empreinte"); this.fichier = f; this.pose(S.READY_FOR_RESTART);
    } catch (e) { console.error("MySurf maj", e); IOUtils.remove(d, { recursive: true, ignoreAbsent: true }); this.pose(S.DOWNLOAD_FAILED); }
  },
  installe() { // ferme MySurf ; l'installeur attend la fermeture, remplace les fichiers puis rouvre le navigateur
    if (this.etat !== S.READY_FOR_RESTART) return false; const c = Cc["@mozilla.org/supports-PRBool;1"].createInstance(Ci.nsISupportsPRBool); Services.obs.notifyObservers(c, "quit-application-requested", "restart"); if (c.data) return false;
    const p = Cc["@mozilla.org/process/util;1"].createInstance(Ci.nsIProcess), x = Cc["@mozilla.org/file/local;1"].createInstance(Ci.nsIFile); Services.prefs.setBoolPref("browser.sessionstore.resume_session_once", true);
    if (WIN) { x.initWithPath(this.fichier); p.init(x); p.runw(false, ["/S", "/MAJ"], 2); }
    else { x.initWithPath("/bin/sh"); p.init(x); const s = 'P=$1; A=$2; D=$3; i=0; while kill -0 $P 2>/dev/null && [ $i -lt 300 ]; do sleep 0.2; i=$((i+1)); done; rm -rf "$D.neuf"; if mkdir "$D.neuf" && tar -xJf "$A" -C "$D.neuf" && [ -x "$D.neuf/mysurf/mysurf-bin" ]; then mv "$D" "$D.ancien" && mv "$D.neuf/mysurf" "$D" && rm -rf "$D.ancien" "$D.neuf"; else rm -rf "$D.neuf"; fi; exec "$D/mysurf-bin" -purgecaches'; const a = ["-c", s, "maj", String(Services.appinfo.processID), this.fichier, Services.dirsvc.get("GreD", Ci.nsIFile).path]; p.runw(false, a, a.length); }
    Services.startup.quit(Ci.nsIAppStartup.eAttemptQuit); return true;
  },
};
