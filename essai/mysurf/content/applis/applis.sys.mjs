/* Applis natives Foxcyan : fenêtres du même moteur que MySurf, sur Linux et Windows. Elles partagent le compte, les couleurs et les sons. */
import { AppConstants } from "resource://gre/modules/AppConstants.sys.mjs";
import { setTimeout } from "resource://gre/modules/Timer.sys.mjs";
const lazy = {}; ChromeUtils.defineESModuleGetters(lazy, { Subprocess: "resource://gre/modules/Subprocess.sys.mjs", Compte: "chrome://mysurf/content/compte.sys.mjs" });
const WIN = AppConstants.platform === "win";
export const LISTE = {
  fichiers: { n: "MyFiles", t: "L’explorateur de fichiers, avec MyCloud", l: 1180, h: 760 },
  taches: { n: "Gestionnaire des tâches", t: "Processus, performances et démarrage", l: 1080, h: 720 },
  capteurs: { n: "MySensor", t: "Ton panneau de capteurs, à ta façon", l: 1280, h: 800 },
  debit: { n: "MySpeed", t: "Mesure ta connexion", l: 460, h: 680 },
  chroma: { n: "MyChroma", t: "Les lumières de ton matériel", l: 860, h: 640 },
  parametres: { n: "Paramètres", t: "Les réglages de FoxcyanOS", l: 1180, h: 800, os: true },
};
/* ---- dialogue avec les outils : une demande, une réponse ---- */
export const Outils = {
  n: 0, att: new Map(),
  get chemin() { return PathUtils.join(Services.dirsvc.get("GreD", Ci.nsIFile).path, "outils", "mysurf-outils" + (WIN ? ".exe" : "")); },
  async lance() {
    const p = await lazy.Subprocess.call({ command: this.chemin, arguments: [], stderr: "ignore" }); this.p = p;
    (async () => { let r = ""; try { for (let s; (s = await p.stdout.readString());) { r += s; const l = r.split("\n"); r = l.pop(); for (const x of l) { let j; try { j = JSON.parse(x); } catch (e) { continue; } const a = this.att.get(j.i); if (!a) continue; this.att.delete(j.i); j.e ? a[1](new Error(j.e)) : a[0](j.r); } } } catch (e) {} this.va = null; for (const a of this.att.values()) a[1](new Error("Les outils se sont arrêtés.")); this.att.clear(); })();
    return p;
  },
  async demande(c, o = {}) { const p = await (this.va ||= this.lance().catch(e => { this.va = null; throw new Error("Les outils de MySurf manquent : réinstalle MySurf."); })); const i = ++this.n; return new Promise((ok, non) => { this.att.set(i, [ok, non]); p.stdin.write(JSON.stringify({ i, c, ...o }) + "\n").catch(non); }); },
};
/* commande du système, réponse en texte. Jamais de ligne de commande assemblée : une liste d'arguments. */
export async function commande(cmd, args = [], entree) {
  const c = cmd.includes("/") ? cmd : await lazy.Subprocess.pathSearch(cmd), p = await lazy.Subprocess.call({ command: c, arguments: args, stderr: "stdout" }); if (entree !== undefined) await p.stdin.write(entree); await p.stdin.close(); let r = ""; for (let s; (s = await p.stdout.readString());) r += s; const { exitCode } = await p.wait(); if (exitCode) throw Object.assign(new Error(r.trim() || cmd + " a échoué."), { code: exitCode }); return r;
}
export const Applis = {
  LISTE, foxcyanos: false,
  debut(M) {
    this.M = M; try { this.foxcyanos = !WIN && /^NAME="?FoxcyanOS/m.test(Cu.readUTF8File(this.fic("/etc/os-release"))); } catch (e) {}
    const f = { QueryInterface: ChromeUtils.generateQI(["nsICommandLineHandler"]), helpInfo: "", handle: c => this.ligne(c) }, id = Components.ID("{7f0c5a52-6f0e-4b57-9d0e-0f0c5a5263a1}"), ct = "@foxcyan.fr/applis;1";
    Components.manager.QueryInterface(Ci.nsIComponentRegistrar).registerFactory(id, "Applis Foxcyan", ct, { createInstance: i => f.QueryInterface(i), QueryInterface: ChromeUtils.generateQI(["nsIFactory"]) }); Services.catMan.addCategoryEntry("command-line-handler", "a-foxcyan", ct, false, true);
  },
  fic(p) { const f = Cc["@mozilla.org/file/local;1"].createInstance(Ci.nsIFile); f.initWithPath(p); return f; },
  barre() { // Windows : l'icône épinglée porte l'identifiant de la fenêtre, sinon MySurf apparaît deux fois dans la barre
    if (!WIN) return; try { const id = Cc["@mozilla.org/windows-taskbar;1"].getService(Ci.nsIWinTaskbar).defaultGroupId, p = Cc["@mozilla.org/process/util;1"].createInstance(Ci.nsIProcess), a = ["barre", id]; if (!id) return; p.init(this.fic(Outils.chemin)); p.startHidden = true; p.runwAsync(a, a.length); } catch (e) { console.error(e); }
  },
  dispo(k) { return LISTE[k] && (!LISTE[k].os || this.foxcyanos || Services.prefs.getBoolPref("mysurf.applis.essai", false)); },
  ligne(c) { // mysurf --appli fichiers [dossier]
    let k; try { k = c.handleFlagWithParam("appli", false); } catch (e) { return; } if (!k) return; let a = ""; if (c.length) { a = c.getArgument(0); if (/^file:/.test(a)) try { a = Services.io.newURI(a).QueryInterface(Ci.nsIFileURL).file.path; } catch (e) {} else if (k !== "parametres" && !/^[a-z]+:|^\/|^\\\\/i.test(a)) a = c.resolveFile(a).path; }
    while (c.length) c.removeArguments(0, 0); c.preventDefault = true; if (this.dispo(k)) this.ouvre(k, a); if (!this.L) { this.L = true; lazy.Compte.attend().then(() => { if (!Services.wm.getMostRecentWindow("navigator:browser")) lazy.Compte.relier().finally(() => lazy.Compte.synchro()); }); }
  },
  ouvre(k, arg = "") {
    const d = LISTE[k]; if (!d) return null; if (!["fichiers"].includes(k)) { const w = Services.wm.getMostRecentWindow("foxcyan:" + k); if (w) { if (arg) w.vaPage?.(arg); w.focus(); return w; } }
    const a = Cc["@mozilla.org/supports-string;1"].createInstance(Ci.nsISupportsString); a.data = arg; const w = Services.ww.openWindow(null, "chrome://mysurf/content/applis/" + k + ".xhtml", "_blank", "chrome,dialog=no,all,centerscreen,width=" + d.l + ",height=" + d.h, a);
    if (WIN) w.addEventListener("load", () => { try { Cc["@mozilla.org/windows-taskbar;1"].getService(Ci.nsIWinTaskbar).setGroupIdForWindow(w, "Foxcyan.MySurf." + k); this.icone(w, k); } catch (e) { console.error(e); } }, { once: true });
    return w;
  },
  async icone(w, k) { // Windows : chaque appli a sa propre icône dans la barre
    const s = Cc["@mozilla.org/image/tools;1"].getService(Ci.imgITools), b = await (await fetch("chrome://mysurf/content/applis/ico/" + k + ".png")).arrayBuffer(), i = s.decodeImageFromArrayBuffer(b, "image/png"); Cc["@mozilla.org/windows-ui-utils;1"].getService(Ci.nsIWindowsUIUtils).setWindowIcon(w, i, i);
  },
};
