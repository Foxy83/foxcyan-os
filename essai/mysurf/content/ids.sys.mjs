/* MySurf : un Foxcyan ID, un espace de navigation. Un seul ID : MySurf s'ouvre directement. Plusieurs : on choisit à l'ouverture. */
const B = Services.prefs, dir = k => Services.dirsvc.get(k, Ci.nsIFile).path;
const svc = () => Cc["@mozilla.org/toolkit/profile-service;1"].getService(Ci.nsIToolkitProfileService);
const file = p => { const f = Cc["@mozilla.org/file/local;1"].createInstance(Ci.nsIFile); f.initWithPath(p); return f; };
const ouvert = d => { // cet espace est-il utilisé en ce moment ?
  if (Services.appinfo.OS === "WINNT") { const f = file(PathUtils.join(d, "parent.lock")); if (!f.exists()) return false; try { f.remove(false); return false; } catch (e) { return true; } }
  try { return file(PathUtils.join(d, "lock")).isSymlink(); } catch (e) { return false; }
};
export const Ids = {
  liste: [], choix: false,
  get ici() { return PathUtils.profileDir; },
  get range() { try { return PathUtils.parent(this.ici) === dir("DefProfRt"); } catch (e) { return false; } }, // faux pour un profil lancé à la main
  async lis() {
    const l = new Set([this.ici]), o = [];
    if (this.range) { for (const d of await IOUtils.getChildren(dir("DefProfRt")).catch(() => [])) l.add(d); try { for (const p of svc().profiles) l.add(p.rootDir.path); } catch (e) {} }
    for (const d of l) { try { const j = await IOUtils.readJSON(PathUtils.join(d, "mysurf-compte.json")); if (j.uid && j.compte && !j.deco) o.push({ uid: j.uid, nom: j.compte.nom, pseudo: j.compte.pseudo, mail: j.compte.mail || "", photo: j.photo || "", sync: j.sync || 0, chemin: d, ici: d === this.ici }); } catch (e) {} }
    o.sort((a, b) => b.ici - a.ici || b.sync - a.sync); this.liste = o.filter((x, i) => o.findIndex(y => y.uid === x.uid) === i); B.setIntPref("mysurf.ids", this.liste.length); return this.liste;
  },
  debut() { // le dernier espace ouvert est celui qui se rouvrira, et l'ancien choix de profil ne revient plus
    const saute = Services.env.get("MYSURF_ID") === "1"; Services.env.set("MYSURF_ID", ""); if (!this.range) return;
    try {
      const s = svc(); let m = false; for (const p of s.profiles) if (p.showProfileSelector) { p.showProfileSelector = false; m = true; }
      if (s.currentProfile) { if (s.defaultProfile !== s.currentProfile) { s.defaultProfile = s.currentProfile; m = true; } }
      else if (s.defaultProfile && s.defaultProfile.rootDir.path !== this.ici) { s.defaultProfile.rootDir = file(this.ici); m = true; }
      if (m) s.asyncFlush().catch(console.error);
    } catch (e) { console.error(e); }
    this.choix = !saute && B.getBoolPref("mysurf.choix", true) && B.getIntPref("mysurf.ids", 0) > 1;
  },
  lance(chemin) {
    const p = Cc["@mozilla.org/process/util;1"].createInstance(Ci.nsIProcess), a = ["--profile", chemin]; p.init(Services.dirsvc.get("XREExeF", Ci.nsIFile)); Services.env.set("MYSURF_ID", "1");
    try { p.runw(false, a, a.length); } finally { Services.env.set("MYSURF_ID", ""); }
  },
  change(x) { this.lance(x.chemin); if (this.choix) { this.choix = false; Services.startup.quit(Ci.nsIAppStartup.eAttemptQuit); } },
  async nouveau() { const d = PathUtils.join(dir("DefProfRt"), Services.uuid.generateUUID().toString().slice(1, 9) + ".foxcyan"); await IOUtils.makeDirectory(d); this.change({ chemin: d }); },
  async retire(x) { // efface de cet ordinateur seulement ; le compte et MyDrive ne changent pas
    if (x.ici) throw new Error("Cet espace est ouvert : utilise « Se déconnecter »."); if (ouvert(x.chemin)) throw new Error("Ferme d’abord la fenêtre MySurf de " + x.nom + ".");
    const n = PathUtils.filename(x.chemin); if (PathUtils.parent(x.chemin) !== dir("DefProfRt")) throw new Error("Cet espace n’est pas rangé avec les autres."); await IOUtils.remove(x.chemin, { recursive: true });
    try { await IOUtils.remove(PathUtils.join(dir("DefProfLRt"), n), { recursive: true, ignoreAbsent: true }); } catch (e) {} return this.lis();
  },
};
