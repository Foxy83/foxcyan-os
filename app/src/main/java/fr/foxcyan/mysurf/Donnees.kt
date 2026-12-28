package fr.foxcyan.mysurf

import android.content.ContentValues
import android.content.Context
import android.content.SharedPreferences
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

class Visite(val url: String, val titre: String, val quand: Long)

/** Tout ce qui reste sur le téléphone : réglages, historique, onglets, téléchargements. */
object Donnees {
    private lateinit var p: SharedPreferences
    lateinit var dossier: File
    lateinit var cache: File
    private lateinit var base: Base
    private class Base(c: Context) : SQLiteOpenHelper(c, "mysurf.db", null, 1) {
        override fun onCreate(d: SQLiteDatabase) {
            d.execSQL("CREATE TABLE histo (url TEXT PRIMARY KEY, titre TEXT NOT NULL DEFAULT '', vu INTEGER NOT NULL, fois INTEGER NOT NULL DEFAULT 1)"); d.execSQL("CREATE INDEX histo_vu ON histo (vu)")
            d.execSQL("CREATE TABLE telech (id INTEGER PRIMARY KEY AUTOINCREMENT, nom TEXT NOT NULL, uri TEXT NOT NULL, type TEXT NOT NULL, taille INTEGER NOT NULL, vu INTEGER NOT NULL, page TEXT NOT NULL DEFAULT '')")
        }
        override fun onUpgrade(d: SQLiteDatabase, a: Int, b: Int) {}
    }
    fun debut(c: Context) { p = c.getSharedPreferences("mysurf", 0); dossier = c.filesDir; cache = c.cacheDir; base = Base(c); File(cache, "icones").mkdirs(); File(dossier, "vignettes").mkdirs() }
    fun b(k: String, d: Boolean) = p.getBoolean(k, d)
    fun i(k: String, d: Int) = p.getInt(k, d)
    fun s(k: String, d: String = "") = p.getString(k, d) ?: d
    fun pose(k: String, v: Any?) { p.edit().apply { when (v) { null -> remove(k); is Boolean -> putBoolean(k, v); is Int -> putInt(k, v); else -> putString(k, v.toString()) } }.apply() }
    fun lis(nom: String): JSONObject = runCatching { JSONObject(File(dossier, nom).readText()) }.getOrDefault(JSONObject())
    @Synchronized fun ecris(nom: String, texte: String) { val f = File(dossier, "$nom.neuf"); f.writeText(texte); f.renameTo(File(dossier, nom)) }

    /* historique */
    fun visite(u: String, titre: String = "", quand: Long = System.currentTimeMillis()) {
        base.writableDatabase.execSQL("INSERT OR IGNORE INTO histo (url, titre, vu, fois) VALUES (?, ?, ?, 0)", arrayOf<Any>(u, titre, quand))
        base.writableDatabase.execSQL("UPDATE histo SET vu = MAX(vu, ?), fois = fois + 1, titre = CASE WHEN ? = '' THEN titre ELSE ? END WHERE url = ?", arrayOf<Any>(quand, titre, titre, u))
    }
    fun titre(u: String, t: String) { base.writableDatabase.execSQL("UPDATE histo SET titre = ? WHERE url = ?", arrayOf<Any>(t, u)) }
    private fun lire(q: String, vararg a: String): List<Visite> = base.readableDatabase.rawQuery(q, a).use { c -> ArrayList<Visite>().also { while (c.moveToNext()) it.add(Visite(c.getString(0), c.getString(1), c.getLong(2))) } }
    private fun comme(t: String) = "%" + t.replace("\\", "\\\\").replace("%", "\\%").replace("_", "\\_") + "%"
    fun histo(t: String = "", n: Int = 1000) = if (t.isBlank()) lire("SELECT url, titre, vu FROM histo ORDER BY vu DESC LIMIT $n") else lire("SELECT url, titre, vu FROM histo WHERE url LIKE ? ESCAPE '\\' OR titre LIKE ? ESCAPE '\\' ORDER BY fois DESC, vu DESC LIMIT $n", comme(t), comme(t))
    fun souvent(n: Int) = lire("SELECT url, titre, vu FROM histo WHERE fois > 1 AND url NOT LIKE '%foxcyan.fr/auth/%' ORDER BY fois DESC, vu DESC LIMIT $n")
    fun depuis(t: Long, n: Int) = lire("SELECT url, titre, vu FROM histo WHERE vu > ? ORDER BY vu LIMIT $n", t.toString())
    fun oublie(u: String) { base.writableDatabase.delete("histo", "url = ?", arrayOf(u)) }
    fun videHisto(jusque: Long = Long.MAX_VALUE) { base.writableDatabase.delete("histo", "vu <= ?", arrayOf(jusque.toString())) }

    /* téléchargements */
    class Fichier(val id: Long, val nom: String, val uri: String, val type: String, val taille: Long, val quand: Long)
    fun telech(nom: String, uri: String, type: String, taille: Long, page: String) { base.writableDatabase.insert("telech", null, ContentValues().apply { put("nom", nom); put("uri", uri); put("type", type); put("taille", taille); put("vu", System.currentTimeMillis()); put("page", page) }) }
    fun telechs(): List<Fichier> = base.readableDatabase.rawQuery("SELECT id, nom, uri, type, taille, vu FROM telech ORDER BY id DESC LIMIT 500", null).use { c -> ArrayList<Fichier>().also { while (c.moveToNext()) it.add(Fichier(c.getLong(0), c.getString(1), c.getString(2), c.getString(3), c.getLong(4), c.getLong(5))) } }
    fun oublieTelech(id: Long) { base.writableDatabase.delete("telech", "id = ?", arrayOf(id.toString())) }
}

/** Favoris au format commun à tous les MySurf : { t: { id: [genre, dossier, titre, adresse] }, c: { dossier: [ids] } }.
    Ce qui change ici est noté, puis rejoué sur la liste commune : rien de ce qui a été fait ailleurs n'est perdu. */
object Favoris {
    const val TEL = "mobile______"
    val racines = listOf("toolbar_____" to "Barre de favoris", "menu________" to "Menu des favoris", TEL to "Téléphone", "unfiled_____" to "Autres favoris")
    private var j = JSONObject()
    private val t get() = j.getJSONObject("t")
    private val c get() = j.getJSONObject("c")
    private val file get() = j.getJSONArray("file")
    fun debut() { j = Donnees.lis("favoris.json"); for (k in listOf("t", "c")) if (!j.has(k)) j.put(k, JSONObject()); if (!j.has("file")) j.put("file", JSONArray()) }
    private fun garde() { val s = j.toString(); fond { Donnees.ecris("favoris.json", s) } }
    class Fav(val id: String, val dossier: Boolean, val titre: String, val url: String)
    fun dans(p: String): List<Fav> { val l = c.optJSONArray(p) ?: return emptyList(); return (0 until l.length()).mapNotNull { k -> val i = l.optString(k); val x = t.optJSONArray(i) ?: return@mapNotNull null; if (x.optInt(0) == 2) null else Fav(i, x.optInt(0) == 0, x.optString(2), x.optString(3)) } }
    fun tous(): List<Fav> = t.keys().asSequence().mapNotNull { i -> val x = t.optJSONArray(i); if (x == null || x.optInt(0) != 1) null else Fav(i, false, x.optString(2), x.optString(3)) }.toList()
    fun de(u: String) = tous().find { it.url == u }
    fun dossiers(): List<Pair<String, String>> = racines + t.keys().asSequence().mapNotNull { i -> val x = t.optJSONArray(i); if (x?.optInt(0) == 0) i to x.optString(2) else null }.toList()
    private fun id(): String { val a = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"; return (1..12).map { a[(Math.random() * a.length).toInt()] }.joinToString("") }
    fun ajoute(u: String, titre: String, p: String = TEL) = agis(JSONObject().put("a", "+").put("i", id()).put("p", p).put("n", titre.take(1000)).put("u", u))
    fun dossier(titre: String, p: String) = agis(JSONObject().put("a", "+").put("i", id()).put("p", p).put("n", titre).put("u", ""))
    fun retire(i: String) = agis(JSONObject().put("a", "-").put("i", i))
    fun change(i: String, titre: String, u: String, p: String?) = agis(JSONObject().put("a", "=").put("i", i).put("n", titre).put("u", u).also { if (p != null) it.put("p", p) })
    fun parent(i: String) = t.optJSONArray(i)?.optString(1) ?: TEL
    private fun agis(o: JSONObject) { synchronized(this) { joue(j, o); file.put(o) }; garde(); Compte.bientot() }
    private fun sans(l: JSONArray?, i: String) = JSONArray().also { n -> if (l != null) for (k in 0 until l.length()) if (l.optString(k) != i) n.put(l.optString(k)) }
    internal fun joue(s: JSONObject, o: JSONObject) {
        val t = s.getJSONObject("t"); val c = s.getJSONObject("c"); val i = o.getString("i")
        when (o.getString("a")) {
            "+" -> { if (t.has(i)) return; var p = o.getString("p"); if (racines.none { it.first == p } && t.optJSONArray(p)?.optInt(0, 1) != 0) p = TEL; val u = o.optString("u"); if (u != "") for (k in t.keys()) { val x = t.optJSONArray(k); if (x?.optString(3) == u && x.optString(1) == p) return }
                t.put(i, JSONArray().put(if (u == "") 0 else 1).put(p).put(o.optString("n")).put(u)); if (u == "") c.put(i, JSONArray()); c.put(p, sans(c.optJSONArray(p), i).put(i)) }
            "-" -> { val x = t.optJSONArray(i) ?: return; c.optJSONArray(i)?.let { l -> for (k in 0 until l.length()) joue(s, JSONObject().put("a", "-").put("i", l.optString(k))) }; c.remove(i); t.remove(i); val p = x.optString(1); c.put(p, sans(c.optJSONArray(p), i)) }
            "=" -> { val x = t.optJSONArray(i) ?: return; x.put(2, o.optString("n")); if (x.optInt(0) == 1 && o.optString("u") != "") x.put(3, o.optString("u")); val p = o.optString("p"); if (p != "" && p != x.optString(1) && p != i && (racines.any { it.first == p } || t.optJSONArray(p)?.optInt(0, 1) == 0)) { val v = x.optString(1); c.put(v, sans(c.optJSONArray(v), i)); x.put(1, p); c.put(p, sans(c.optJSONArray(p), i).put(i)) } }
        }
    }
    fun compteNeuf() { synchronized(this) { // premier lien : les favoris d'ici rejoignent ceux du compte
        val f = JSONArray(); fun va(p: String) { val l = c.optJSONArray(p) ?: return; for (k in 0 until l.length()) { val i = l.optString(k); val x = t.optJSONArray(i) ?: continue; f.put(JSONObject().put("a", "+").put("i", i).put("p", p).put("n", x.optString(2)).put("u", x.optString(3))); va(i) } }; racines.forEach { va(it.first) }; j.put("file", f).put("v", 0); j.remove("srv") }; garde() }
    fun oublie() { synchronized(this) { j = JSONObject().put("t", JSONObject()).put("c", JSONObject()).put("file", JSONArray()) }; garde() }
    fun synchro() {
        for (n in 0 until 4) {
            val v = j.optInt("v", 0); val r = Compte.api("onglets&cle=favoris&v=" + (if (j.has("srv")) v else -1)); val sv = r.optInt("v")
            r.optJSONObject("d")?.let { d -> j.put("srv", JSONObject().put("t", d.optJSONObject("t") ?: JSONObject()).put("c", d.optJSONObject("c") ?: JSONObject())) }
            if (!j.has("srv")) j.put("srv", JSONObject().put("t", JSONObject()).put("c", JSONObject()))
            val neuf: JSONObject; val pris: Int
            synchronized(this) { neuf = JSONObject(j.getJSONObject("srv").toString()); racines.forEach { if (!neuf.getJSONObject("c").has(it.first)) neuf.getJSONObject("c").put(it.first, JSONArray()) }; pris = file.length(); for (k in 0 until pris) joue(neuf, file.getJSONObject(k)) }
            var nv = sv
            if (pris > 0) try { nv = Compte.api("garder", JSONObject().put("cle", "favoris").put("d", neuf).put("v", sv)).optInt("v") } catch (e: Compte.Refus) { if (e.s == 409) { j.remove("srv"); continue }; throw e }
            synchronized(this) { val reste = JSONArray(); for (k in pris until file.length()) reste.put(file.get(k)); val vue = JSONObject(neuf.toString()); for (k in 0 until reste.length()) joue(vue, reste.getJSONObject(k)); j = JSONObject().put("t", vue.getJSONObject("t")).put("c", vue.getJSONObject("c")).put("srv", neuf).put("v", nv).put("file", reste) }
            garde(); return
        }
    }
}
