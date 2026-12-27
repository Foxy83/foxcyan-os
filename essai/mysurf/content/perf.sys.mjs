/* MySurf : mesures de MyPerf et limite de mémoire. */
let avant = null;
export const Perf = {
  async mesure() { // mémoire (octets) et processeur (part de 1) de MySurf, par processus
    const i = await ChromeUtils.requestProcInfo(), t = Date.now(), l = [i, ...i.children], c = new Map(l.map(p => [p.pid, p.cpuTime])), n = navigator_coeurs(), r = new Map(); let mem = 0, cpu = 0;
    for (const p of l) { const d = avant?.c.has(p.pid) ? Math.max(0, p.cpuTime - avant.c.get(p.pid)) / 1e6 / Math.max(1, t - avant.t) / n : 0; r.set(p.pid, { m: p.memory, c: d }); mem += p.memory; cpu += d; } avant = { t, c }; return { mem, cpu: Math.min(1, cpu), p: r };
  },
  get totale() { return Services.sysinfo.getProperty("memsize"); },
  fenetres() { return [...Services.wm.getEnumerator("navigator:browser")]; },
  libres(actif) { return this.fenetres().flatMap(w => [...w.gBrowser.tabs]).filter(t => !t.selected && !t.pinned && !t.soundPlaying && !t.multiselected && !t.hasAttribute("pending") && !t.hasAttribute("busy") && !t.getAttribute("sharing") && (!actif || t.lastAccessed < Date.now() - actif)).sort((a, b) => a.lastAccessed - b.lastAccessed); },
  dort(t) { try { return t.documentGlobal.gBrowser.discardBrowser(t); } catch (e) { return false; } },
  menage() { Cu.forceGC(); Cu.forceCC(); Services.obs.notifyObservers(null, "memory-pressure", "heap-minimize"); },
  async libere() { const a = (await this.mesure()).mem; let n = 0; for (const t of this.libres()) if (this.dort(t)) n++; this.menage(); await new Promise(r => ChromeUtils.importESModule("resource://gre/modules/Timer.sys.mjs").setTimeout(r, 1800)); return { n, gain: Math.max(0, a - (await this.mesure()).mem) }; },
  async surveille() { // au-dessus de la limite, l'onglet le plus ancien s'endort, un ou deux à la fois
    const P = Services.prefs; if (!P.getBoolPref("mysurf.perf.limite", false) || this.enCours) return; this.enCours = true;
    try { const max = P.getIntPref("mysurf.perf.go", 4) * 1024 ** 3; if ((await this.mesure()).mem > max) { let n = 0; for (const t of this.libres(20000)) if (this.dort(t) && ++n >= 2) break; if (!n) this.menage(); } } finally { this.enCours = false; }
  },
  leger(v) { const P = Services.prefs, L = [["ui.prefersReducedMotion", 1], ["browser.sessionhistory.max_total_viewers", 1], ["dom.ipc.processCount", 3], ["image.mem.surfacecache.max_size_kb", 262144], ["browser.cache.memory.capacity", 65536]]; for (const [k, n] of L) if (v) P.setIntPref(k, n); else P.clearUserPref(k); },
};
function navigator_coeurs() { try { return Math.max(1, Services.sysinfo.getProperty("cpucount")); } catch (e) { return 4; } }
