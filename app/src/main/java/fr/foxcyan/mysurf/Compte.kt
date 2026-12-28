package fr.foxcyan.mysurf

import org.json.JSONArray
import org.json.JSONObject
import org.mozilla.geckoview.GeckoWebExecutor
import org.mozilla.geckoview.WebRequest
import org.mozilla.geckoview.WebResponse
import java.net.URLEncoder
import java.nio.ByteBuffer

/** Foxcyan ID : les mêmes réglages, favoris et historique que MySurf sur ordinateur. */
object Compte {
    const val SURF = "https://surf.foxcyan.fr/"
    class Refus(m: String, val s: Int, val j: JSONObject? = null, val c: String = j?.optString("error") ?: "") : Exception(m)
    var d = JSONObject(); private set
    @Volatile var moi: JSONObject? = null; private set
    @Volatile var etat = ""; private set
    private var csrf = ""
    private var morceau = 1048576
    val change = ArrayList<() -> Unit>()
    var appareils: List<Triple<String, String, String>> = emptyList(); private set // adresse, titre, dossier : les onglets des ordinateurs

    fun debut() { d = Donnees.lis("compte.json"); if (d.optInt("uid") != 0 && !d.optBoolean("deco")) moi = d.optJSONObject("compte"); lisOnglets(d.optJSONObject("onglets")) }
    private fun garde() { val s = synchronized(d) { d.toString() }; fond { Donnees.ecris("compte.json", s) } }
    private fun dit() = ui { change.toList().forEach { it() } }

    fun appel(u: String, corps: Any? = null, entetes: Map<String, String> = emptyMap(), drapeaux: Int = GeckoWebExecutor.FETCH_FLAGS_NONE): WebResponse {
        val b = WebRequest.Builder(u).cacheMode(WebRequest.CACHE_MODE_NO_STORE); entetes.forEach { (k, v) -> b.header(k, v) }
        if (corps != null) { b.method("POST"); if (corps is ByteArray) b.body(ByteBuffer.allocateDirect(corps.size).put(corps).also { it.flip() }) else b.body(corps.toString()) }
        return Moteur.web.fetch(b.build(), drapeaux).poll(60000) ?: throw Refus("Pas de réponse.", 0)
    }
    fun texte(r: WebResponse) = r.body?.use { it.readBytes().toString(Charsets.UTF_8) } ?: ""
    private fun neufCsrf(): Boolean { val e = appel(SURF + "api.php?a=etat"); val t = texte(e); if (e.statusCode != 200) return false; csrf = JSONObject(t).optString("csrf"); return true }
    fun api(q: String, corps: Any? = null, essai: Boolean = false): JSONObject {
        val h = if (corps == null) emptyMap() else mapOf("X-Fx-CSRF" to csrf, "Content-Type" to if (corps is ByteArray) "application/octet-stream" else "application/json")
        val r = try { appel(SURF + "api.php?a=$q", corps, h) } catch (e: Refus) { throw e } catch (e: Throwable) { throw Refus("Pas de connexion.", 0) }; val t = texte(r)
        if (!essai && r.statusCode == 401 && !d.optBoolean("deco") && d.optInt("uid") != 0) { runCatching { texte(appel(SURF + "auth/login.php?silent=1")) }; if (corps != null) neufCsrf(); return api(q, corps, true) }
        if (!essai && r.statusCode == 403 && corps != null && neufCsrf()) return api(q, corps, true)
        val j = runCatching { JSONObject(t) }.getOrNull() ?: throw Refus("Le serveur Foxcyan ne répond pas.", r.statusCode)
        if (!j.optBoolean("ok")) throw Refus(j.optString("message", "Erreur du serveur."), r.statusCode, j); return j
    }

    fun change(cle: String, v: JSONObject) { synchronized(d) { d.put(cle, v); d.put("sale", (d.optJSONObject("sale") ?: JSONObject()).put(cle, true)) }; garde(); bientot() }
    private var prevu = false
    fun bientot(ms: Long = 2500) { if (moi == null || prevu) return; prevu = true; principal.postDelayed({ prevu = false; synchro() }, ms) }
    fun synchro(fini: (() -> Unit)? = null) = serie { try { tour() } finally { if (fini != null) ui(fini) } }
    private fun tour() {
        if (d.optBoolean("deco") || (d.optInt("uid") == 0 && !attend)) return
        val e = try { api("etat") } catch (x: Refus) { if (x.s == 401) { if (moi != null) { moi = null; etat = "expire"; dit() } } else { etat = "horsligne"; dit() }; return }
        csrf = e.optString("csrf"); morceau = e.optInt("morceau", morceau); val c = e.getJSONObject("compte"); val neuf = d.optInt("uid") != c.optInt("id"); attend = false
        val reg = e.optJSONObject("reglages") ?: JSONObject()
        synchronized(d) { if (neuf) { listOf("histo", "sale", "v", "onglets", "ov").forEach { d.remove(it) }; if (!reg.isNull("accueil")) d.remove("accueil"); if (!reg.isNull("apparence")) d.remove("apparence") }; d.put("uid", c.optInt("id")).put("compte", c) }
        moi = c; if (neuf) { Favoris.compteNeuf(); photo = null }
        val v = d.optJSONObject("v") ?: JSONObject().also { d.put("v", it) }
        try {
            for (k in listOf("accueil", "apparence", "blocage")) {
                val s = reg.optJSONObject(k); val sale = d.optJSONObject("sale")?.optBoolean(k) == true
                if (sale) pousse(k, v) else if (s != null && s.optInt("v") != v.optInt(k, -1)) { v.put(k, s.optInt("v")); s.optJSONObject("d")?.let { x -> synchronized(d) { d.put(k, x) }; ui { recu(k, x) } } }
            }
            garde(); Favoris.synchro(); histo(); val o = api("onglets&v=" + d.optInt("ov", -1)); if (!o.isNull("d")) { synchronized(d) { d.put("onglets", o.getJSONObject("d")).put("ov", o.optInt("v")) }; lisOnglets(o.getJSONObject("d")) }
            etat = "ok"; d.put("sync", System.currentTimeMillis())
        } catch (x: Refus) { etat = if (x.s == 401) "expire" else "horsligne" }
        garde(); dit(); prendPhoto(); Coffre.compte()
    }
    private fun pousse(k: String, v: JSONObject) {
        val x = d.optJSONObject(k) ?: return; var n = v.optInt(k, 0)
        for (i in 0 until 4) try { v.put(k, api("garder", JSONObject().put("cle", k).put("d", x).put("v", n)).optInt("v")); d.optJSONObject("sale")?.remove(k); return } catch (e: Refus) { if (e.s != 409) throw e; n = e.j?.optInt("v") ?: 0 }
    }
    private fun recu(k: String, x: JSONObject) { when (k) { "blocage" -> Blocage.exceptions(x); "apparence" -> Theme.recu(x.optString("theme"), x.optString("couleur")) } }
    private fun lisOnglets(o: JSONObject?) {
        val l = o?.optJSONArray("o"); val t = o?.optJSONObject("t"); if (l == null || t == null) { appareils = emptyList(); return }; val g = o.optJSONObject("g")
        appareils = (0 until l.length()).mapNotNull { t.optJSONArray(l.optString(it)) }.filter { it.optString(0).startsWith("http") }.map { Triple(it.optString(0), it.optString(1).ifBlank { it.optString(0) }, g?.optJSONArray(it.optString(2))?.optString(0) ?: "") }
    }
    /** Envoie une page aux ordinateurs : elle s'ouvre dans leur barre d'onglets à la prochaine synchronisation. */
    fun envoieOnglet(u: String, titre: String, fini: (String) -> Unit) = serie {
        val m = try {
            for (n in 0..4) { val r = api("onglets&v=-1"); val o = r.optJSONObject("d") ?: JSONObject().put("o", JSONArray()).put("t", JSONObject()).put("g", JSONObject()).put("n", 2); val i = java.util.UUID.randomUUID().toString().take(8) + System.currentTimeMillis().toString(36)
                o.getJSONArray("o").put(i); o.getJSONObject("t").put(i, JSONArray().put(u.take(2000)).put(titre.take(200)).put("").put(0)); try { api("garder", JSONObject().put("cle", "onglets").put("d", o).put("v", r.optInt("v"))); break } catch (e: Refus) { if (e.s != 409 || n == 4) throw e } }
            "Envoyé sur tes ordinateurs."
        } catch (e: Exception) { e.message ?: "Envoi impossible." }; ui { fini(m) }
    }

    /* historique commun */
    val histoActif get() = Donnees.b("histo", true)
    private fun h() = d.optJSONObject("histo") ?: JSONObject().put("n", 0).put("t", 0L).put("sup", JSONArray()).put("vide", 0L).also { d.put("histo", it) }
    fun oublieVisite(u: String) { Donnees.oublie(u); if (moi != null) synchronized(d) { h().getJSONArray("sup").put(u) }; garde(); bientot() }
    fun videHisto() { Donnees.videHisto(); if (moi != null) synchronized(d) { h().put("sup", JSONArray()).put("vide", System.currentTimeMillis()) }; garde(); bientot() }
    private fun histo() {
        if (!histoActif) return
        for (i in 0 until 60) {
            val h = h(); val l = Donnees.depuis(h.optLong("t"), 400); val a = JSONArray(); l.filter { it.url.length <= 2000 && it.url.startsWith("http") }.forEach { a.put(JSONArray().put(it.url).put(it.titre.take(300)).put(it.quand)) }
            val sup = h.getJSONArray("sup"); val vide = h.optLong("vide"); val envoi = JSONArray(); val ns = minOf(400, sup.length()); for (k in 0 until ns) envoi.put(sup.get(k))
            val j = api("histo", JSONObject().put("n", h.optInt("n")).put("l", a).put("sup", envoi).put("vide", vide))
            if (l.isNotEmpty()) h.put("t", l.last().quand); val reste = JSONArray(); for (k in ns until sup.length()) reste.put(sup.get(k)); h.put("sup", reste); if (h.optLong("vide") == vide) h.put("vide", 0L)
            if (j.optLong("vide") > 0) Donnees.videHisto(j.optLong("vide"))
            val r = j.optJSONArray("l") ?: JSONArray(); for (k in 0 until r.length()) { val x = r.getJSONArray(k); if (x.optInt(3) != 0) Donnees.oublie(x.optString(0)) else Donnees.visite(x.optString(0), x.optString(1), minOf(x.optLong(2), System.currentTimeMillis())) }
            h.put("n", j.optInt("n")); garde(); if (l.size < 400 && !j.optBoolean("suite") && reste.length() == 0) break
        }
    }

    /* connexion */
    private var attend = false
    fun connexion(creer: Boolean = false) { synchronized(d) { d.put("deco", false) }; garde(); Onglets.ouvre(SURF + "auth/login.php" + if (creer) "?creer=1" else "") }
    fun retour(fini: () -> Unit) { attend = true; synchro(fini) }
    fun deconnexion() {
        val j = csrf; Coffre.oublie(); moi = null; etat = ""; photo = null; synchronized(d) { listOf("uid", "compte", "v", "sale", "histo", "onglets", "ov", "sync").forEach { d.remove(it) }; d.put("deco", true) }; appareils = emptyList(); garde(); Favoris.oublie(); dit()
        serie { appel(SURF + "auth/logout.php", "csrf=" + URLEncoder.encode(j, "UTF-8"), mapOf("Content-Type" to "application/x-www-form-urlencoded")) }
    }
    @Volatile var photo: android.graphics.Bitmap? = null; private set
    private fun prendPhoto() { val u = moi?.optString("photo").orEmpty(); if (photo != null || !u.startsWith("https://")) return; runCatching { val b = appel(u).body!!.use { it.readBytes() }; photo = Images.decode(b, 256); dit() } }

    /** Range un fichier dans MyCloud > Téléchargements. */
    fun versCloud(nom: String, flux: java.io.InputStream, avance: (Long) -> Unit): JSONObject {
        val jeton = api("debut", JSONObject()).getString("jeton"); val b = ByteArray(morceau); var i = 0; var fait = 0L
        while (true) { var n = 0; while (n < b.size) { val k = flux.read(b, n, b.size - n); if (k < 0) break; n += k }; if (n == 0 && i > 0) break; api("morceau&jeton=$jeton&i=$i", b.copyOf(n)); fait += n; avance(fait); i++; if (n < b.size) break }
        return api("telechargement", JSONObject().put("jeton", jeton).put("nom", nom).put("folder", 0))
    }
}
