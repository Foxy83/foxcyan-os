/* MySurf : adresses about:telechargements et about:historique. */
export function poseAPropos() {
  const R = Components.manager.QueryInterface(Ci.nsIComponentRegistrar);
  for (const [n, id] of [["telechargements", "{6d797375-7266-4c69-8001-74656c656368}"], ["historique", "{6d797375-7266-4c69-8002-686973746f72}"]]) {
    const m = { QueryInterface: ChromeUtils.generateQI(["nsIAboutModule"]), getURIFlags: () => Ci.nsIAboutModule.ALLOW_SCRIPT | Ci.nsIAboutModule.IS_SECURE_CHROME_UI, getChromeURI: () => Services.io.newURI("chrome://mysurf/content/listes.html"),
      newChannel(u, li) { const c = Services.io.newChannelFromURIWithLoadInfo(this.getChromeURI(), li); c.originalURI = u; c.owner = Services.scriptSecurityManager.getSystemPrincipal(); return c; } };
    R.registerFactory(Components.ID(id), "MySurf " + n, "@mozilla.org/network/protocol/about;1?what=" + n, { createInstance: iid => m.QueryInterface(iid), QueryInterface: ChromeUtils.generateQI(["nsIFactory"]) });
  }
}
