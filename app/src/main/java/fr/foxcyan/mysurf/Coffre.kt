package fr.foxcyan.mysurf

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import fr.foxcyan.mysurf.Chiffre.b64
import fr.foxcyan.mysurf.Chiffre.chiffre
import fr.foxcyan.mysurf.Chiffre.derive
import fr.foxcyan.mysurf.Chiffre.ouvre
import fr.foxcyan.mysurf.Chiffre.un
import org.json.JSONArray
import org.json.JSONObject
import org.mozilla.geckoview.Autocomplete
import org.mozilla.geckoview.GeckoResult
import java.net.URI
import java.security.KeyStore
import java.time.Instant
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/** MyVault : les mots de passe du Foxcyan ID. Tout est chiffré et déchiffré sur le téléphone, le serveur ne voit rien. */
object Coffre : Autocomplete.StorageDelegate {
    private const val V = "https://vault.foxcyan.fr/"
    @Volatile var etat = "absent"; private set // absent, nouveau, verrou, ouvert, erreur
    val change = ArrayList<() -> Unit>()
    var demande: (() -> Unit)? = null // une page attend un mot de passe et le coffre est fermé
    private class Item(val d: JSONObject, val maj: String)
    private val items = LinkedHashMap<Int, Item>()
    private var cle: ByteArray? = null
    private var csrf = ""
    private var uid = 0
    private fun pose(e: String) { if (etat != e) { etat = e; ui { change.toList().forEach { it() } } } }
    private fun api(a: String, corps: JSONObject? = null, essai: Boolean = false): JSONObject {
        val j = JSONObject(Compte.texte(Compte.appel(V + "api.php?a=$a", corps, if (corps == null) emptyMap() else mapOf("Content-Type" to "application/json", "X-Fx-CSRF" to csrf)))); if (j.optBoolean("ok")) return j; val e = j.optString("error")
        if (!essai && (e == "login" || e == "csrf")) { if (e == "login") Compte.texte(Compte.appel(V + "auth/login.php?silent=1")); csrf = JSONObject(Compte.texte(Compte.appel(V + "api.php?a=state"))).optString("csrf"); return api(a, corps, true) }
        throw Compte.Refus(j.optString("message", "MyVault ne répond pas."), 0, j)
    }
    fun compte() { // après chaque synchronisation
        val m = Compte.moi ?: return; if (uid == m.optInt("id") && etat != "absent" && etat != "erreur") { if (etat == "ouvert") rafraichit(); return }; uid = m.optInt("id")
        try { val s = api("state"); csrf = s.optString("csrf"); if (!s.optBoolean("setup")) return pose("nouveau"); if (!memoire()) pose("verrou") } catch (e: Exception) { pose("erreur") }
    }
    fun deverrouille(mdp: String, code: String, garder: Boolean, fini: (String?, String) -> Unit) = serie {
        try {
            val s = api("state"); csrf = s.optString("csrf"); val (kek, auth) = derive(mdp, un(s.getString("salt")), s.getInt("iterations")); val r = api("unlock", JSONObject().put("auth", auth).put("code", code).put("garder", garder)); val brut = ouvre(kek, r.getString("wrapped"), "fxv-key")
            if (garder) runCatching { Donnees.pose("coffre", scelle(JSONObject().put("u", uid).put("k", b64(brut)).put("a", auth).toString())) } else Donnees.pose("coffre", null)
            cle = brut; lit(r.optJSONArray("items") ?: JSONArray(), true); pose("ouvert"); ui { fini(null, "") }
        } catch (e: Compte.Refus) { ui { fini(e.message, e.c) } } catch (e: Exception) { ui { fini("Impossible d’ouvrir le coffre pour l’instant.", "") } }
    }
    private fun memoire(): Boolean {
        val c = Donnees.s("coffre"); if (c == "") return false
        return try { val o = JSONObject(descelle(c)); if (o.optInt("u") != uid) return false; val r = try { api("items") } catch (e: Compte.Refus) { if (e.c != "locked") throw e; api("unlock", JSONObject().put("auth", o.getString("a")).put("code", "").put("garder", true)) }
            cle = un(o.getString("k")); lit(r.optJSONArray("items") ?: JSONArray(), true); pose("ouvert"); true } catch (e: Compte.Refus) { if (e.c == "bad_password") Donnees.pose("coffre", null); false } catch (e: Exception) { false }
    }
    private fun rafraichit() { try { lit(api("items").optJSONArray("items") ?: JSONArray(), false) } catch (e: Compte.Refus) { if (e.c == "locked" && !memoire()) ferme() } catch (e: Exception) {} }
    @Synchronized private fun lit(l: JSONArray, tout: Boolean) {
        val k = cle ?: return; if (tout) items.clear(); val la = HashSet<Int>()
        for (i in 0 until l.length()) { val x = l.getJSONObject(i); if (x.optInt("deleted") != 0 || x.optBoolean("deleted") || (!x.isNull("deleted") && x.optString("deleted").length > 5)) continue; val id = x.getInt("id"); la.add(id); if (items[id]?.maj == x.optString("updated")) continue; runCatching { items[id] = Item(JSONObject(String(ouvre(k, x.getString("data"), "fxv-item"))), x.optString("updated")) } }
        items.keys.retainAll(la)
    }
    @Synchronized private fun ferme() { cle?.fill(0); cle = null; items.clear(); pose("verrou") }
    fun verrouille() { ferme(); Donnees.pose("coffre", null); serie { api("lock", JSONObject()) } }
    fun oublie() { ferme(); Donnees.pose("coffre", null); uid = 0; pose("absent") }
    val nombre @Synchronized get() = items.values.count { it.d.optString("type") == "login" }

    /* clé gardée par la puce du téléphone */
    private fun puce(): SecretKey { val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }; (ks.getKey("coffre", null) as? SecretKey)?.let { return it }
        return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").run { init(KeyGenParameterSpec.Builder("coffre", KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256).build()); generateKey() } }
    private fun scelle(t: String) = Cipher.getInstance("AES/GCM/NoPadding").run { init(Cipher.ENCRYPT_MODE, puce()); val c = doFinal(t.toByteArray()); b64(iv) + "." + b64(c) }
    private fun descelle(t: String): String { val (a, b) = t.split("."); return Cipher.getInstance("AES/GCM/NoPadding").run { init(Cipher.DECRYPT_MODE, puce(), GCMParameterSpec(128, un(a))); String(doFinal(un(b))) } }

    /* ---- le moteur demande et donne les mots de passe ---- */
    private fun origine(u: String): String? = runCatching { val x = URI(if (Regex("^[a-z][a-z0-9+.-]*:", RegexOption.IGNORE_CASE).containsMatchIn(u)) u else "https://$u"); if (x.scheme != "https" && x.scheme != "http" || x.host == null) null else x.scheme + "://" + x.host.lowercase() + if (x.port > 0) ":" + x.port else "" }.getOrNull()
    private fun urls(d: JSONObject): List<String> { val l = d.optJSONArray("urls") ?: return emptyList(); return (0 until l.length()).mapNotNull { origine(l.optString(it)) }.distinct() }
    override fun onLoginFetch(domaine: String): GeckoResult<Array<Autocomplete.LoginEntry>>? {
        if (etat == "verrou") { ui { demande?.invoke() }; return GeckoResult.fromValue(emptyArray()) }
        val o = ArrayList<Autocomplete.LoginEntry>(); val h = domaine.lowercase()
        synchronized(this) { for ((id, x) in items) if (x.d.optString("type") == "login" && x.d.optString("pass") != "") for (u in urls(x.d)) { val n = URI(u).host; if (n == h || n.endsWith(".$h")) o.add(Autocomplete.LoginEntry.Builder().guid("$id $u").origin(u).formActionOrigin(u).username(x.d.optString("user")).password(x.d.optString("pass")).build()) } }
        return GeckoResult.fromValue(o.toTypedArray())
    }
    fun connu(e: Autocomplete.LoginEntry): Boolean = synchronized(this) { items.values.any { it.d.optString("user") == e.username && urls(it.d).contains(origine(e.origin)) } }
    override fun onLoginSave(e: Autocomplete.LoginEntry) = serie {
        val k = cle ?: return@serie; val o = origine(e.origin) ?: return@serie; val now = Instant.now().toString(); val it = synchronized(this) { items.entries.find { x -> x.value.d.optString("user") == e.username && urls(x.value.d).contains(o) } }
        val d = if (it != null) JSONObject(it.value.d.toString()).also { d -> if (d.optString("pass") == e.password) return@serie; val h = JSONArray().put(JSONObject().put("pass", d.optString("pass")).put("at", d.optString("passAt", now))); d.optJSONArray("history")?.let { a -> for (i in 0 until minOf(9, a.length())) h.put(a.get(i)) }; d.put("history", h).put("pass", e.password).put("passAt", now) }
            else JSONObject().put("type", "login").put("name", URI(o).host.removePrefix("www.")).put("user", e.username).put("pass", e.password).put("urls", JSONArray().put(o)).put("totp", "").put("notes", "").put("passAt", now).put("history", JSONArray())
        val s = api("save", JSONObject().put("id", it?.key ?: 0).put("data", chiffre(k, d.toString().toByteArray(), "fxv-item"))).getJSONArray("saved").getJSONObject(0); synchronized(this) { items[s.getInt("id")] = Item(d, s.optString("updated")) }
    }
}
