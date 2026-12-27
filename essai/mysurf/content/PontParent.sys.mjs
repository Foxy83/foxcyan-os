/* MySurf : la page d'accueil et MyBlock parlent au navigateur par ici, et personne d'autre. */
import { Compte } from "chrome://mysurf/content/compte.sys.mjs";
const ICI = { "accueil@mysurf.foxcyan.fr": 1, "blocage@mysurf.foxcyan.fr": 1 }, vivants = new Set();
export class PontParent extends JSWindowActorParent {
  get qui() { return this.manager?.documentPrincipal?.addonId; }
  actorCreated() { vivants.add(this); }
  didDestroy() { vivants.delete(this); }
  async receiveMessage({ data: { a, d } }) {
    const q = this.qui; if (!ICI[q]) throw new Error("refusé"); await Compte.attend();
    if (q.startsWith("blocage")) { if (a === "blocage" && Array.isArray(d?.sites)) { Compte.D.blocage = { actif: !!d.actif, sites: d.sites.map(String) }; Compte.change("blocage"); } else if (a === "lire") return Compte.D.blocage; return null; }
    const w = this.browsingContext.topChromeWindow;
    switch (a) {
      case "lire": return Compte.vue();
      case "ecrire": if (d && d.v >= 2) Compte.poseAccueil(d, this); return null;
      case "connexion": Compte.connexion(w); return null;
      case "plusTard": Compte.D.vu = true; Compte.garde(); return null;
      case "ouvre": if (["apparence", "compte"].includes(d) && w.MySurfFenetre.ouvert !== d) w.MySurfFenetre.ouvre(d); return null;
      case "scores": return Compte.api("score");
      case "score": return Compte.api("score", { s: Math.floor(Number(d)) });
      case "social": if (typeof d === "string" && d.startsWith("https://social.foxcyan.fr/mypage/?partager=")) w.openTrustedLinkIn(d, "tab"); return null;
      case "photos": return Compte.api("photos&q=" + encodeURIComponent(d.q || "") + "&off=" + Number(d.off || 0));
      case "photo": return Compte.photo(d.id, d.mini);
      case "envoi": return Compte.envoie(String(d.nom || "photo").slice(0, 120), d.buf);
    }
    return null;
  }
  static pages(nom, d, sauf) { for (const p of vivants) { try { if (p !== sauf && ICI[p.qui] && (nom === "MySurf:blocage") === p.qui.startsWith("blocage")) p.sendAsyncMessage("pousse", { nom, d }); } catch (e) {} } }
}
