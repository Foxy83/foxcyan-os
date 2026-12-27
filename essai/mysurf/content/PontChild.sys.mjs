/* MySurf : côté page du pont (voir PontParent). */
export class PontChild extends JSWindowActorChild {
  async handleEvent(e) {
    let m; const w = this.contentWindow, id = this.document.nodePrincipal.addonId; if (!["accueil@mysurf.foxcyan.fr", "blocage@mysurf.foxcyan.fr"].includes(id)) return;
    try { m = typeof e.detail === "string" ? JSON.parse(e.detail) : { i: e.detail.i, a: e.detail.a, d: Cu.cloneInto(e.detail.d, {}) }; } catch (x) { return; }
    let o; try { o = { i: m.i, ok: true, r: await this.sendQuery("d", { a: m.a, d: m.d }) }; } catch (x) { o = { i: m.i, ok: false, m: String(x.message || "Erreur").replace(/^Error: /, "") }; }
    try { if (m.i) w.dispatchEvent(new w.CustomEvent("MySurf:reponse", { detail: Cu.cloneInto(o, w) })); } catch (x) {}
  }
  receiveMessage({ data }) { const w = this.contentWindow; w?.dispatchEvent(new w.CustomEvent(data.nom, { detail: JSON.stringify(data.d) })); }
}
