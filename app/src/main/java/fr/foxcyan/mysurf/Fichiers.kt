package fr.foxcyan.mysurf

import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import android.webkit.MimeTypeMap
import android.webkit.URLUtil
import androidx.core.content.FileProvider
import org.json.JSONObject
import org.mozilla.geckoview.WebResponse
import java.io.File
import java.io.InputStream
import java.io.OutputStream
import java.security.MessageDigest

object Fichiers {
    class Enlev(val nom: String, val total: Long) { var fait = 0L; @Volatile var stop = false }
    val encours = ArrayList<Enlev>()
    val change = ArrayList<() -> Unit>()
    private fun dit() = ui { change.toList().forEach { it() } }
    fun nom(r: WebResponse): String { val h = r.headers.entries.associate { it.key.lowercase() to it.value }; return URLUtil.guessFileName(r.uri, h["content-disposition"], h["content-type"]?.substringBefore(';')).replace(Regex("[\\\\/:*?\"<>|\\u0000-\\u001f]"), "_").take(150) }
    fun taille(r: WebResponse) = r.headers.entries.find { it.key.equals("content-length", true) }?.value?.toLongOrNull() ?: -1L
    private fun sortie(c: Context, nom: String, type: String): Pair<Uri, OutputStream> {
        if (Build.VERSION.SDK_INT >= 29) { val v = ContentValues().apply { put(MediaStore.Downloads.DISPLAY_NAME, nom); put(MediaStore.Downloads.MIME_TYPE, type); put(MediaStore.Downloads.IS_PENDING, 1) }; val u = c.contentResolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v)!!; return u to c.contentResolver.openOutputStream(u)!! }
        val d = Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS).apply { mkdirs() }; var f = File(d, nom); var i = 1; while (f.exists()) f = File(d, nom.substringBeforeLast('.') + " (${i++})" + if (nom.contains('.')) "." + nom.substringAfterLast('.') else ""); return FileProvider.getUriForFile(c, "fr.foxcyan.mysurf.fichiers", f) to f.outputStream()
    }
    /** Range le fichier dans Téléchargements, ou directement dans MyCloud. */
    fun garde(c: Context, r: WebResponse, nom: String, cloud: Boolean, page: String, prive: Boolean, fini: (String, Uri?, String) -> Unit) {
        val e = Enlev(nom, taille(r)); encours.add(e); dit(); val type = MimeTypeMap.getSingleton().getMimeTypeFromExtension(nom.substringAfterLast('.', "").lowercase()) ?: r.headers.entries.find { it.key.equals("content-type", true) }?.value?.substringBefore(';') ?: "application/octet-stream"
        r.setReadTimeoutMillis(120000)
        fond {
            var u: Uri? = null
            try {
                val flux = r.body ?: throw Exception("Fichier vide.")
                if (cloud) { flux.use { s -> Compte.versCloud(nom, s) { e.fait = it; dit() } }; ui { fini("« $nom » est dans MyCloud.", Uri.parse("https://cloud.foxcyan.fr/"), "cloud") } }
                else { val (x, o) = sortie(c, nom, type); u = x; var der = 0L; o.use { s -> flux.use { f -> val b = ByteArray(65536); while (true) { if (e.stop) throw Exception("Téléchargement annulé."); val n = f.read(b); if (n < 0) break; s.write(b, 0, n); e.fait += n; if (e.fait - der > 400000) { der = e.fait; dit() } } } }
                    if (Build.VERSION.SDK_INT >= 29) c.contentResolver.update(x, ContentValues().apply { put(MediaStore.Downloads.IS_PENDING, 0) }, null, null)
                    if (!prive) Donnees.telech(nom, x.toString(), type, e.fait, page); ui { fini("« $nom » est téléchargé.", x, type) } }
            } catch (x: Throwable) { u?.let { runCatching { c.contentResolver.delete(it, null, null) } }; ui { fini(if (e.stop) "Téléchargement annulé." else "« $nom » n’a pas pu être téléchargé : ${x.message ?: "erreur"}", null, "") } }
            ui { encours.remove(e); dit() }
        }
    }
    fun ouvre(c: Context, u: Uri, type: String): Boolean = try { c.startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(u, type).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)); true } catch (e: Exception) { false }
}

/** Mises à jour : le téléphone vérifie que le fichier vient bien de Foxcyan (même signature que l'application installée). */
object Maj {
    var prete: JSONObject? = null; private set
    private fun plus(a: String, b: String): Boolean { val x = a.split('.').map { it.toIntOrNull() ?: 0 }; val y = b.split('.').map { it.toIntOrNull() ?: 0 }; for (i in 0 until maxOf(x.size, y.size)) { val d = (x.getOrElse(i) { 0 }) - (y.getOrElse(i) { 0 }); if (d != 0) return d > 0 }; return false }
    fun cherche(fini: (JSONObject?, Boolean) -> Unit) = fond {
        try { val j = JSONObject(Compte.texte(Compte.appel(Compte.SURF + "maj.json", null, emptyMap(), org.mozilla.geckoview.GeckoWebExecutor.FETCH_FLAGS_ANONYMOUS))).optJSONObject("android"); prete = j?.takeIf { plus(it.optString("version"), BuildConfig.VERSION_NAME) }; ui { fini(prete, true) } } catch (e: Throwable) { ui { fini(null, false) } }
    }
    fun installe(c: Context, avance: (Int) -> Unit, rate: (String) -> Unit) = fond {
        try {
            val j = prete!!; val x = (if (Build.SUPPORTED_64_BIT_ABIS.isNotEmpty()) j.optJSONObject("arm64") else j.optJSONObject("arm"))!!; val u = x.getString("url"); if (!u.startsWith("https://surf.foxcyan.fr/")) throw Exception("Adresse refusée.")
            val d = File(c.cacheDir, "maj").apply { mkdirs(); listFiles()?.forEach { it.delete() } }; val f = File(d, "MySurf.apk"); val h = MessageDigest.getInstance("SHA-256"); val t = x.optLong("taille"); var n = 0L; var p = -1
            Compte.appel(u, null, emptyMap(), org.mozilla.geckoview.GeckoWebExecutor.FETCH_FLAGS_ANONYMOUS).also { it.setReadTimeoutMillis(120000) }.body!!.use { s: InputStream -> f.outputStream().use { o -> val b = ByteArray(65536); while (true) { val k = s.read(b); if (k < 0) break; o.write(b, 0, k); h.update(b, 0, k); n += k; val q = if (t > 0) (n * 100 / t).toInt() else 0; if (q != p) { p = q; ui { avance(q) } } } } }
            if (h.digest().joinToString("") { "%02x".format(it) } != x.getString("sha256")) { f.delete(); throw Exception("Le fichier reçu est abîmé.") }
            ui { try { c.startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(FileProvider.getUriForFile(c, "fr.foxcyan.mysurf.fichiers", f), "application/vnd.android.package-archive").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (e: Exception) { rate("Android ne peut pas ouvrir la mise à jour.") } }
        } catch (e: Throwable) { ui { rate(e.message ?: "Mise à jour impossible.") } }
    }
}
