package fr.foxcyan.mysurf

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import org.json.JSONArray
import org.json.JSONObject
import org.mozilla.geckoview.*
import java.io.File

class Onglet(val id: String, var url: String, var titre: String, val prive: Boolean) {
    var session: GeckoSession? = null
    var etat: String? = null
    var accueil = url == "" // page d'accueil par-dessus la page
    var recule = false; var avance = false; var progres = 100; var sur = true; var defile = 0
    var parent: String? = null
    var ordi = false
    var vu = System.currentTimeMillis()
    var erreur: Int = 0; var erreurUrl = ""
    var vignette: Bitmap? = null
    var langue: String? = null; var traduit = false
    var attente: String? = null // adresse à charger dès que la session s'ouvre
    val nom get() = when { accueil -> "Nouvel onglet"; titre.isNotBlank() -> titre; else -> Adresse.court(url) }
    val fichier get() = File(File(Donnees.dossier, "vignettes"), "$id.jpg")

    fun session(): GeckoSession {
        session?.let { if (it.isOpen) return it }
        val s = session ?: neuve(); session = s; s.open(Moteur.r); brancheIcone()
        val e = etat?.let { runCatching { GeckoSession.SessionState.fromString(it) }.getOrNull() }
        val a = attente; attente = null
        if (a != null) s.loadUri(a) else if (e != null && e.isNotEmpty()) s.restoreState(e) else if (url != "") s.loadUri(url)
        return s
    }
    fun neuve(): GeckoSession = GeckoSession(GeckoSessionSettings.Builder().usePrivateMode(prive).suspendMediaWhenInactive(false).useTrackingProtection(true).allowJavascript(true).userAgentMode(if (ordi) GeckoSessionSettings.USER_AGENT_MODE_DESKTOP else GeckoSessionSettings.USER_AGENT_MODE_MOBILE).viewportMode(if (ordi) GeckoSessionSettings.VIEWPORT_MODE_DESKTOP else GeckoSessionSettings.VIEWPORT_MODE_MOBILE).build()).also { Navigateur.moi?.branche(this, it) }
    fun brancheIcone() { val x = Moteur.pont ?: return; session?.webExtensionController?.setMessageDelegate(x, Pont, "mysurf") }
    fun charge(u: String) { accueil = false; erreur = 0; if (session?.isOpen == true) session!!.loadUri(u) else { etat = null; attente = u; url = u } }
    fun dort() { if (session == null) return; session?.close(); session = null; progres = 100 }
}

object Onglets {
    val liste = ArrayList<Onglet>()
    var actif: Onglet? = null; private set
    val change = ArrayList<() -> Unit>()
    private var fermes = ArrayList<JSONObject>()
    private const val EVEILLES = 6
    fun debut() {
        val j = Donnees.lis("onglets.json"); val l = j.optJSONArray("l") ?: JSONArray()
        for (i in 0 until l.length()) l.optJSONObject(i)?.let { x -> liste.add(Onglet(x.optString("id"), x.optString("u"), x.optString("t"), false).apply { etat = x.optString("e").ifBlank { null }; vu = x.optLong("v"); ordi = x.optBoolean("o") }) }
        val a = j.optString("a"); actif = liste.find { it.id == a } ?: liste.lastOrNull(); if (actif == null) neuf(false)
    }
    private var prevu = false
    fun garde() { if (prevu) return; prevu = true; principal.postDelayed({ prevu = false; val l = JSONArray(); liste.filter { !it.prive }.forEach { l.put(JSONObject().put("id", it.id).put("u", it.url).put("t", it.titre).put("e", it.etat ?: "").put("v", it.vu).put("o", it.ordi)) }; val j = JSONObject().put("l", l).put("a", actif?.id ?: ""); fond { Donnees.ecris("onglets.json", j.toString()) } }, 700) }
    fun dit() { garde(); change.toList().forEach { it() } }
    private fun id() = java.util.UUID.randomUUID().toString().take(8)
    fun neuf(prive: Boolean, url: String = "", parent: Onglet? = null, fond: Boolean = false): Onglet { val o = Onglet(id(), url, "", prive); o.parent = parent?.id; val k = if (parent != null) liste.indexOf(parent) + 1 else liste.size; liste.add(k, o); if (!fond) va(o) else dit(); return o }
    fun ouvre(u: String, prive: Boolean = false) { val a = actif; if (a != null && a.accueil && a.url == "" && a.prive == prive) { a.charge(u); va(a) } else neuf(prive, u, a?.takeIf { it.prive == prive }) }
    fun va(o: Onglet) { if (actif !== o) Navigateur.moi?.photo(actif); actif = o; o.vu = System.currentTimeMillis(); liste.filter { it.session != null && it !== o }.sortedByDescending { it.vu }.drop(EVEILLES).filter { !it.prive }.forEach { it.dort() }; Navigateur.moi?.montre(); dit() }
    fun ferme(o: Onglet, reouvre: Boolean = true) {
        val i = liste.indexOf(o); if (i < 0) return; liste.remove(o); if (!o.prive && o.url != "") { fermes.add(JSONObject().put("u", o.url).put("t", o.titre).put("e", o.etat ?: "")); if (fermes.size > 20) fermes.removeAt(0) }
        val s = o.session; o.session = null; if (actif === o) { actif = null; val p = liste.find { it.id == o.parent } ?: liste.filter { it.prive == o.prive }.let { l -> l.getOrNull(minOf(i, l.size - 1)) ?: l.lastOrNull() } ?: liste.lastOrNull(); if (p != null) { actif = p; p.vu = System.currentTimeMillis() } else if (reouvre) actif = Onglet(id(), "", "", false).also { liste.add(it) }; Navigateur.moi?.montre() }
        s?.close(); fond { o.fichier.delete() }; dit()
    }
    val dernierFerme get() = fermes.isNotEmpty()
    fun rouvre() { val x = fermes.removeLastOrNull() ?: return; val o = Onglet(id(), x.optString("u"), x.optString("t"), false).apply { etat = x.optString("e").ifBlank { null } }; liste.add(o); va(o) }
    fun vignette(o: Onglet, f: (Bitmap?) -> Unit) { o.vignette?.let { return f(it) }; if (o.prive || !o.fichier.exists()) return f(null); fond { val b = BitmapFactory.decodeFile(o.fichier.path); ui { if (o.vignette == null) o.vignette = b; f(o.vignette) } } }
}
