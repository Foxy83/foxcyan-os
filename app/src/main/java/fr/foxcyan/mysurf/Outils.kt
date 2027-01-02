package fr.foxcyan.mysurf

import android.content.Context
import android.content.res.ColorStateList
import android.graphics.*
import android.graphics.drawable.*
import android.util.LruCache
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.*
import androidx.core.graphics.PathParser
import org.json.JSONArray
import org.mozilla.geckoview.GeckoWebExecutor
import java.io.File
import java.net.URI
import java.net.URLEncoder

object Theme {
    class T(val k: String, val n: String, val c: Int, val b0: Int, val b1: Int, val b2: Int)
    lateinit var tous: List<T>
    lateinit var t: T; private set
    val change = ArrayList<() -> Unit>()
    const val BLANC = 0xFFEEFCFF.toInt(); const val GRIS = 0xFFA3C0C8.toInt(); const val ROUGE = 0xFFFF3B5C.toInt(); const val CYAN = 0xFF00E5FF.toInt()
    fun debut(c: Context) { val a = JSONArray(c.assets.open("themes.json").use { it.readBytes().toString(Charsets.UTF_8) }); tous = (0 until a.length()).map { a.getJSONObject(it).run { fun x(k: String) = Color.parseColor(getString(k))
        T(getString("k"), getString("n"), x("c"), x("b0"), x("b1"), x("b2")) } }; t = tous.find { it.k == Donnees.s("theme", "cyan") } ?: tous[0] }
    fun recu(k: String, c: String) { val n = tous.find { it.k == k } ?: return; if (n === t) return; t = n; Donnees.pose("theme", n.k); change.toList().forEach { it() } }
    fun pose(n: T) { recu(n.k, ""); val d = Compte.d.optJSONObject("apparence")?.let { org.json.JSONObject(it.toString()) } ?: org.json.JSONObject(); Compte.change("apparence", d.put("theme", n.k).put("style", "neon").put("couleur", String.format("#%06x", n.c and 0xFFFFFF))) }
    fun voile(c: Int, a: Int) = (c and 0xFFFFFF) or (a shl 24)
}

/** Adresses et recherche. */
object Adresse {
    fun mysearch() = Compte.d.optJSONObject("accueil")?.optString("moteur") == "mysearch" || (Compte.d.optJSONObject("accueil") == null && Donnees.s("moteur", "google") == "mysearch")
    fun recherche(t: String) = (if (mysearch()) "https://search.foxcyan.fr/search?q=" else "https://www.google.com/search?q=") + URLEncoder.encode(t, "UTF-8")
    fun de(t0: String): String { val t = t0.trim(); if (Regex("^(https?|about|view-source|data|file):", RegexOption.IGNORE_CASE).containsMatchIn(t)) return t
        if (!t.contains(' ') && Regex("^(localhost|\\d{1,3}(\\.\\d{1,3}){3})(:\\d+)?(/|$)", RegexOption.IGNORE_CASE).containsMatchIn(t)) return "http://$t"
        if (!t.contains(' ') && Regex("^[^\\s/?#]+\\.[a-z]{2,}(:\\d+)?([/?#]|$)", RegexOption.IGNORE_CASE).containsMatchIn(t)) return "https://$t"; return recherche(t) }
    fun hote(u: String) = runCatching { URI(u).host?.removePrefix("www.") }.getOrNull() ?: Regex("^[a-z-]+://([^/?#]+)").find(u)?.groupValues?.get(1)?.removePrefix("www.") ?: u
    /** Le nom qui s'achète : foxcyan.fr pour ftp.foxcyan.fr, exemple.co.uk pour www.exemple.co.uk. */
    private val DOUBLES = setOf("co", "com", "org", "net", "gov", "gouv", "edu", "ac", "asso", "ne", "or", "go", "nom")
    fun domaine(h: String): String {
        if (h.startsWith("[") || Regex("^[\\d.]+$").matches(h)) return h; val p = h.split('.'); if (p.size < 3) return h
        return p.takeLast(if (p.last().length == 2 && p[p.size - 2] in DOUBLES) 3 else 2).joinToString(".")
    }
    /** L'adresse dans la barre : https en cyan, http en rouge, domaine en cyan, sous-domaine en blanc, le reste en gris. */
    fun morceaux(u: String): List<Pair<String, Int>>? {
        val m = Regex("^(https?)://(?:[^/?#@]*@)?(\\[[^\\]]+\\]|[^/?#:]+)(:\\d+)?(.*)$", RegexOption.IGNORE_CASE).find(u) ?: return null; val (s, h, port, reste) = m.destructured; val d = domaine(h)
        val long = s.length + h.length > 27 // adresse longue : le chemin laisse la place, la fin du domaine reste toujours visible
        return listOf(s to if (s.equals("https", true)) Theme.CYAN else Theme.ROUGE, "://" to Theme.GRIS, h.dropLast(d.length) to Theme.BLANC, d to Theme.CYAN, (if (long) "" else port + (if (reste == "/") "" else reste)) to Theme.GRIS).filter { it.first != "" }
    }
    fun longue(u: String) = morceaux(u)?.let { l -> l.sumOf { it.first.length } > 30 && l.last().second == Theme.CYAN } ?: false
    fun couleurs(u: String): CharSequence { val l = morceaux(u) ?: return hote(u).ifBlank { u }; return android.text.SpannableStringBuilder().apply { for ((t, c) in l) append(t, android.text.style.ForegroundColorSpan(c), android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE) } }
    fun court(u: String) = u.removePrefix("https://").removePrefix("http://").removePrefix("www.").removeSuffix("/")
    fun requete(u: String): String? { val m = Regex("^https://(www\\.google\\.[a-z.]+|search\\.foxcyan\\.fr)/search\\?(.*)").find(u) ?: return null; val q = m.groupValues[2].substringBefore('#').split('&').find { it.startsWith("q=") } ?: return null; return runCatching { java.net.URLDecoder.decode(q.drop(2), "UTF-8") }.getOrNull() }
}

object Images {
    fun decode(b: ByteArray, max: Int): Bitmap? { val o = BitmapFactory.Options().apply { inJustDecodeBounds = true }; BitmapFactory.decodeByteArray(b, 0, b.size, o); if (o.outWidth <= 0) return null; var s = 1; while (o.outWidth / (s * 2) >= max && o.outHeight / (s * 2) >= max) s *= 2; return BitmapFactory.decodeByteArray(b, 0, b.size, BitmapFactory.Options().apply { inSampleSize = s }) }
    fun rond(b: Bitmap): Drawable = object : Drawable() { val p = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG).apply { shader = BitmapShader(b, Shader.TileMode.CLAMP, Shader.TileMode.CLAMP) }
        override fun draw(c: Canvas) { val r = bounds; val s = maxOf(r.width() / b.width.toFloat(), r.height() / b.height.toFloat()); val m = Matrix().apply { setScale(s, s); postTranslate(r.exactCenterX() - b.width * s / 2, r.exactCenterY() - b.height * s / 2) }; p.shader.setLocalMatrix(m); c.drawCircle(r.exactCenterX(), r.exactCenterY(), minOf(r.width(), r.height()) / 2f, p) }
        override fun setAlpha(a: Int) {} ; override fun setColorFilter(f: ColorFilter?) {} ; @Deprecated("") override fun getOpacity() = PixelFormat.TRANSLUCENT }
}

/** Icônes des sites : lues sur la page, gardées par site sur le téléphone. */
object Icones {
    private val m = LruCache<String, Bitmap>(200)
    private val vues = HashSet<String>()
    val change = ArrayList<(String) -> Unit>()
    private fun f(h: String) = File(File(Donnees.cache, "icones"), Integer.toHexString(h.hashCode()) + ".png")
    fun de(u: String): Bitmap? { val h = Adresse.hote(u); m.get(h)?.let { return it }; val x = f(h); if (!x.exists()) return null; return BitmapFactory.decodeFile(x.path)?.also { m.put(h, it) } }
    fun prend(o: Onglet, u: String, h0: String) { val h = h0.removePrefix("www."); if (!u.startsWith("http") || Adresse.hote(o.url) != h || !vues.add(h + u + o.prive)) return
        fond { val r = Compte.appel(u, null, emptyMap(), if (o.prive) GeckoWebExecutor.FETCH_FLAGS_PRIVATE else GeckoWebExecutor.FETCH_FLAGS_ANONYMOUS); val b = r.body?.use { s -> val t = java.io.ByteArrayOutputStream(); val x = ByteArray(8192); while (t.size() < 800000) { val n = s.read(x); if (n < 0) break; t.write(x, 0, n) }; t.toByteArray() }; if (r.statusCode != 200 || b == null) return@fond
            val i = Images.decode(b, 128) ?: return@fond; ui { m.put(h, i); change.toList().forEach { it(h) } }; if (!o.prive) f(h).outputStream().use { i.compress(Bitmap.CompressFormat.PNG, 90, it) } } }
    fun vide() { m.evictAll(); vues.clear(); File(Donnees.cache, "icones").listFiles()?.forEach { it.delete() } }
}

/** Dessins en tracés, à la couleur voulue. */
object P {
    const val ACCUEIL = "M12 3.200 3 10.800V21h6v-6h6v6h6V10.800z"; const val PLUS = "M11 5h2v6h6v2h-6v6h-2v-6H5v-2h6z"; const val MENU = "M12 8a2 2 0 1 0 0-4 2 2 0 0 0 0 4zm0 2a2 2 0 1 0 0 4 2 2 0 0 0 0-4zm0 6a2 2 0 1 0 0 4 2 2 0 0 0 0-4z"
    const val LOUPE = "M15.500 14h-.8l-.3-.3A6.500 6.500 0 1 0 14 15.500l.3.300v.8l5 5 1.500-1.500zm-6 0a4.500 4.500 0 1 1 0-9 4.500 4.500 0 0 1 0 9z"; const val FERME = "M19 6.400 17.600 5 12 10.600 6.400 5 5 6.400 10.600 12 5 17.600 6.400 19l5.600-5.600 5.600 5.600 1.400-1.400-5.600-5.600z"; const val RETOUR = "M20 11H7.800l5.600-5.600L12 4l-8 8 8 8 1.400-1.400L7.800 13H20z"; const val AVANT = "M4 13h12.200l-5.600 5.600L12 20l8-8-8-8-1.400 1.400 5.600 5.600H4z"
    const val ETOILE = "M12 17.300l6.200 3.700-1.600-7L22 9.200l-7.200-.6L12 2 9.200 8.600 2 9.200 7.500 14l-1.700 7z"; const val ETOILE_VIDE = "M22 9.200l-7.200-.6L12 2 9.200 8.600 2 9.200 7.500 14l-1.700 7 6.200-3.700 6.200 3.700-1.600-7zM12 15.400l-3.800 2.300 1-4.300-3.300-2.900 4.400-.4L12 6.100l1.700 4 4.400.4-3.300 2.900 1 4.300z"
    const val BAS = "M19 9h-4V3H9v6H5l7 7zM5 18v2h14v-2z"; const val INFO = "M11 17h2v-6h-2zm1-15a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 18a8 8 0 1 1 0-16 8 8 0 0 1 0 16zM11 9h2V7h-2z"; const val RECHARGE = "M17.700 6.300A8 8 0 1 0 19.700 14h-2.100A6 6 0 1 1 12 6c1.700 0 3.100.7 4.200 1.800L13 11h7V4z"
    const val HISTO = "M13 3a9 9 0 0 0-9 9H1l3.900 3.900L9 12H6a7 7 0 1 1 2.100 4.900l-1.400 1.400A9 9 0 1 0 13 3zm-1 5v5l4.300 2.500.7-1.200-3.500-2.100V8z"; const val PARTAGE = "M18 16.100c-.8 0-1.400.3-2 .8l-7.100-4.200a3 3 0 0 0 0-1.400L16 7.200A3 3 0 1 0 15 5l.1.700L8 9.800a3 3 0 1 0 0 4.400l7.100 4.200-.1.600a3 3 0 1 0 3-2.900z"; const val ORDI = "M20 18a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2H0v2h24v-2zM4 6h16v10H4z"
    const val REGLAGE = "M19.400 13a7.500 7.500 0 0 0 0-2l2.100-1.600-2-3.500-2.500 1a7.300 7.300 0 0 0-1.700-1L15 3.300h-4l-.4 2.600a7.300 7.300 0 0 0-1.700 1l-2.500-1-2 3.500L6.600 11a7.500 7.500 0 0 0 0 2l-2.100 1.600 2 3.500 2.500-1c.5.400 1.100.7 1.700 1l.4 2.600h4l.4-2.600c.6-.3 1.200-.6 1.700-1l2.500 1 2-3.500zM13 15.500a3.500 3.500 0 1 1 0-7 3.500 3.500 0 0 1 0 7z"
    const val PRIVE = "M12 12a4.500 4.500 0 1 0 0-9 4.500 4.500 0 0 0 0 9zm0 2c-4.500 0-8.500 2.300-9 6.500V21h7l1-3h2l1 3h7v-.5c-.5-4.200-4.500-6.500-9-6.500z"; const val MASQUE = "M3 7c3-1 6-.6 9 1 3-1.600 6-2 9-1 .6 5-1.200 10-5.200 10-1.900 0-2.600-1.700-3.800-1.700S10.100 17 8.200 17C4.200 17 2.400 12 3 7zm4.700 2.600c-1.300 0-2.400.7-2.700 1.700.8.9 1.800 1.200 2.900 1.100 1-.1 1.800-.6 2.300-1.400-.4-.9-1.400-1.400-2.500-1.400zm8.600 0c-1.100 0-2.100.5-2.500 1.400.5.8 1.300 1.300 2.300 1.400 1.100.1 2.100-.2 2.900-1.100-.3-1-1.400-1.700-2.700-1.700z"
    const val CADENAS = "M18 8h-1V6A5 5 0 0 0 7 6v2H6a2 2 0 0 0-2 2v10c0 1.100.9 2 2 2h12a2 2 0 0 0 2-2V10a2 2 0 0 0-2-2zM9 6a3 3 0 0 1 6 0v2H9zm9 14H6V10h12zm-6-3a2 2 0 1 0 0-4 2 2 0 0 0 0 4z"; const val ALERTE = "M1 21h22L12 2zm12-3h-2v-2h2zm0-4h-2v-4h2z"; const val BOUCLIER = "M12 1 3 5v6c0 5.500 3.800 10.700 9 12 5.200-1.300 9-6.500 9-12V5zm-2 16-4-4 1.400-1.400L10 14.200l6.600-6.600L18 9z"; const val BOUCLIER_NON = "M12 1 3 5v6c0 5.500 3.800 10.700 9 12 5.200-1.300 9-6.500 9-12V5zm0 2.200 7 3.100V11c0 4.500-3 8.700-7 9.900-4-1.200-7-5.400-7-9.900V6.300z"
    const val MICRO = "M12 14a3 3 0 0 0 3-3V5a3 3 0 0 0-6 0v6a3 3 0 0 0 3 3zm5.300-3a5.300 5.300 0 0 1-10.600 0H5c0 3.400 2.700 6.200 6 6.700V21h2v-3.300c3.300-.5 6-3.300 6-6.700z"; const val COPIE = "M16 1H4a2 2 0 0 0-2 2v14h2V3h12zm3 4H8a2 2 0 0 0-2 2v14c0 1.100.9 2 2 2h11a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2zm0 16H8V7h11z"; const val CRAYON = "M3 17.200V21h3.800L17.800 9.900l-3.700-3.700zM20.700 7a1 1 0 0 0 0-1.400l-2.300-2.300a1 1 0 0 0-1.400 0l-1.800 1.800 3.700 3.700z"; const val POUBELLE = "M6 19a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V7H6zM19 4h-3.500l-1-1h-5l-1 1H5v2h14z"; const val DOSSIER = "M10 4H4a2 2 0 0 0-2 2v12c0 1.100.9 2 2 2h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-8z"
    const val HAUT = "M7.400 15.400 12 10.800l4.600 4.600L18 14l-6-6-6 6z"; const val DESSOUS = "M7.400 8.600 12 13.200l4.600-4.600L18 10l-6 6-6-6z"; const val REMPLIT = "M7 7h8.600L5 17.600 6.400 19 17 8.400V17h2V5H7z"; const val COMPTE = "M12 12a4.500 4.500 0 1 0 0-9 4.500 4.500 0 0 0 0 9zm0 2c-4.500 0-8.500 2.300-9 6.500V21h18v-.5c-.5-4.200-4.500-6.500-9-6.500z"; const val COCHE = "M9 16.200 4.800 12l-1.400 1.400L9 19 21 7l-1.400-1.400z"; const val NUAGE = "M19.400 10A7.500 7.500 0 0 0 5.400 8 6 6 0 0 0 6 20h13a5 5 0 0 0 .4-10zM14 13v4h-4v-4H7l5-5 5 5z"; const val COFFRE = "M4 3h16a2 2 0 0 1 2 2v13a2 2 0 0 1-2 2h-1v2h-3v-2H8v2H5v-2H4a2 2 0 0 1-2-2V5c0-1.100.9-2 2-2zm8 4a4.500 4.500 0 1 0 0 9 4.500 4.500 0 0 0 0-9zm0 2.500a2 2 0 1 1 0 4 2 2 0 0 1 0-4z"
    const val JEU = "M7 6h10a5 5 0 0 1 4.900 6l-1 4.800a2.700 2.700 0 0 1-4.700 1.200L14 15h-4l-2.200 3a2.700 2.700 0 0 1-4.700-1.200L2.100 12A5 5 0 0 1 7 6zm0 3v1.500H5.500V12H7v1.500h1.500V12H10v-1.500H8.500V9zm8.500 4.500a1.200 1.200 0 1 0 0-2.400 1.200 1.200 0 0 0 0 2.400zm2-3a1.200 1.200 0 1 0 0-2.400 1.200 1.200 0 0 0 0 2.400z"; const val MONDE = "M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm6.900 6h-2.900a15.600 15.600 0 0 0-1.400-3.600A8 8 0 0 1 18.900 8zM12 4c.8 1.200 1.500 2.500 1.900 4h-3.800c.4-1.500 1.100-2.800 1.900-4zM4.300 14a8 8 0 0 1 0-4h3.400a16.500 16.500 0 0 0 0 4zm.8 2h2.900c.3 1.300.8 2.500 1.400 3.600A8 8 0 0 1 5.100 16zm2.900-8H5.100a8 8 0 0 1 4.300-3.600A15.600 15.600 0 0 0 8 8zm4 12c-.8-1.200-1.500-2.500-1.900-4h3.800a14 14 0 0 1-1.900 4zm2.300-6H9.700a14.700 14.700 0 0 1 0-4h4.600a14.700 14.700 0 0 1 0 4zm.3 5.600c.6-1.100 1.100-2.300 1.400-3.600h2.900a8 8 0 0 1-4.300 3.600zm1.800-5.600a16.500 16.500 0 0 0 0-4h3.300a8 8 0 0 1 0 4z"; const val TRAD = "M12.900 15.100l-2.600-2.500A17.500 17.500 0 0 0 14 6h3V4h-7V2H8v2H1v2h11.200A15.700 15.700 0 0 1 9 11.400 15.600 15.600 0 0 1 6.700 8h-2c.7 1.600 1.700 3.200 3 4.600l-5.100 5L4 19l5-5 3.100 3.100zM18.500 10h-2L12 22h2l1.100-3h4.800l1.100 3h2zm-2.600 7 1.600-4.300 1.600 4.300z"; const val PLACE = "M16 9V4h1V2H7v2h1v5a3 3 0 0 1-3 3v2h6v7l1 1 1-1v-7h6v-2a3 3 0 0 1-3-3z"
    fun d(p: String, c: Int, dp: Float = 24f): Drawable { val t = PathParser.createPathFromPathData(p).apply { fillType = Path.FillType.EVEN_ODD }; val px = (dp * dens).toInt(); return object : Drawable() { val q = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = c }
        override fun draw(k: Canvas) { k.save(); k.translate(bounds.left.toFloat(), bounds.top.toFloat()); k.scale(bounds.width() / 24f, bounds.height() / 24f); k.drawPath(t, q); k.restore() }
        override fun getIntrinsicWidth() = px; override fun getIntrinsicHeight() = px; override fun setAlpha(a: Int) { q.alpha = a }; override fun setColorFilter(f: ColorFilter?) { q.colorFilter = f }; @Deprecated("") override fun getOpacity() = PixelFormat.TRANSLUCENT } }
}
val dens get() = Appli.moi.resources.displayMetrics.density
val Int.dp get() = (this * dens + .5f).toInt()

/* ---- petites briques d'interface ---- */
fun boite(c: Int, r: Int = 14, bord: Int = 0, ep: Int = 1): Drawable = GradientDrawable().apply { setColor(c); cornerRadius = r.dp.toFloat(); if (bord != 0) setStroke(maxOf(1, ep.dp), bord) }
fun onde(d: Drawable?, r: Int = 14): Drawable = RippleDrawable(ColorStateList.valueOf(Theme.voile(Theme.t.c, 60)), d, boite(-1, r))
fun Context.txt(t: String, sp: Float = 16f, c: Int = Theme.BLANC, gras: Boolean = false, lignes: Int = 0) = TextView(this).apply { text = t; textSize = sp; setTextColor(c); if (gras) typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL); if (lignes > 0) { maxLines = lignes; ellipsize = android.text.TextUtils.TruncateAt.END } }
fun Context.col(vararg v: View, g: Int = Gravity.NO_GRAVITY) = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; gravity = g; v.forEach { addView(it) } }
fun Context.rang(vararg v: View) = LinearLayout(this).apply { gravity = Gravity.CENTER_VERTICAL; v.forEach { addView(it) } }
fun <V : View> V.lp(w: Int = -1, h: Int = -2, poids: Float = 0f, g: Int = 0, d: Int = 0, b: Int = 0, dr: Int = 0, f: Int = 0): V { layoutParams = LinearLayout.LayoutParams(w, h, poids).apply { setMargins(g, d, dr, b); if (f != 0) gravity = f }; return this }
fun <V : View> V.marge(h: Int, v: Int): V { setPadding(h, v, h, v); return this }
fun Context.icone(p: String, dit: String, c: Int = Theme.BLANC, t: Int = 44, dp: Float = 24f, f: (View) -> Unit) = ImageView(this).apply { setImageDrawable(P.d(p, c, dp)); scaleType = ImageView.ScaleType.CENTER; contentDescription = dit; if (android.os.Build.VERSION.SDK_INT >= 26) tooltipText = dit; background = onde(null, 99); layoutParams = LinearLayout.LayoutParams(t.dp, 48.dp); setOnClickListener(f) }
fun Context.bouton(t: String, plein: Boolean = true, f: (View) -> Unit) = txt(t, 15f, if (plein) 0xFF01171C.toInt() else Theme.BLANC, true).apply { gravity = Gravity.CENTER; marge(20.dp, 12.dp); minHeight = 48.dp; background = onde(if (plein) boite(Theme.t.c, 99) else boite(Theme.t.b2, 99, Theme.voile(Theme.t.c, 90)), 99); isFocusable = true; setOnClickListener(f) }
fun Context.interr(on: Boolean, f: (Boolean) -> Unit) = Switch(this).apply { isChecked = on; val e = arrayOf(intArrayOf(android.R.attr.state_checked), intArrayOf()); thumbTintList = ColorStateList(e, intArrayOf(Theme.t.c, Theme.GRIS)); trackTintList = ColorStateList(e, intArrayOf(Theme.voile(Theme.t.c, 130), 0xFF38525A.toInt())); setOnCheckedChangeListener { _, v -> f(v) } }
fun Context.vignetteSite(u: String, titre: String, t: Int = 24): ImageView = ImageView(this).apply { layoutParams = LinearLayout.LayoutParams(t.dp, t.dp); poseSite(u, titre) }
fun ImageView.poseSite(u: String, titre: String) { val b = Icones.de(u); if (b != null) { setImageBitmap(b); scaleType = ImageView.ScaleType.FIT_CENTER } else setImageDrawable(Lettre((Adresse.hote(u).ifBlank { titre }).firstOrNull()?.uppercaseChar()?.toString() ?: "?")) }
class Lettre(private val l: String) : Drawable() { private val p = Paint(Paint.ANTI_ALIAS_FLAG).apply { textAlign = Paint.Align.CENTER; typeface = Typeface.DEFAULT_BOLD }
    override fun draw(c: Canvas) { val r = bounds; p.color = Theme.t.b2; c.drawCircle(r.exactCenterX(), r.exactCenterY(), r.width() / 2f, p); p.color = Theme.t.c; p.textSize = r.width() * .55f; c.drawText(l, r.exactCenterX(), r.exactCenterY() - (p.ascent() + p.descent()) / 2, p) }
    override fun setAlpha(a: Int) {} ; override fun setColorFilter(f: ColorFilter?) {} ; @Deprecated("") override fun getOpacity() = PixelFormat.TRANSLUCENT }
fun taille(o: Long) = when { o < 0 -> ""; o < 1024 -> "$o o"; o < 1048576 -> "${o / 1024} Ko"; o < 1073741824 -> String.format("%.1f Mo", o / 1048576.0); else -> String.format("%.2f Go", o / 1073741824.0) }
fun ViewGroup.vide() = removeAllViews()

/** La houle de MySurf, tout en bas de la page d'accueil. */
class Houle(c: Context) : View(c) {
    private val p = Paint(Paint.ANTI_ALIAS_FLAG); private val q = Path(); private var t0 = 0L
    private val bouge = android.provider.Settings.Global.getFloat(c.contentResolver, android.provider.Settings.Global.ANIMATOR_DURATION_SCALE, 1f) > 0f
    override fun onDraw(c: Canvas) {
        val w = width.toFloat(); val h = height.toFloat(); if (t0 == 0L) t0 = android.os.SystemClock.uptimeMillis(); val t = if (bouge) (android.os.SystemClock.uptimeMillis() - t0) / 1000f else 0f
        for (i in 0..3) { q.rewind(); val y0 = h * (.34f + i * .16f); val a = h * (.10f - i * .012f); q.moveTo(0f, h); var x = 0f; while (x <= w + 12) { q.lineTo(x, y0 + (Math.sin(x / w * (3.2 + i * .9) + t * (.35 + i * .13) + i * 1.7) * a + Math.sin(x / w * 7.1 + t * .22 * (i + 1)) * a * .35).toFloat()); x += 12f }; q.lineTo(w, h); q.close(); p.color = Theme.voile(Theme.t.c, 16 + i * 10); c.drawPath(q, p) }
        if (bouge && isShown) postInvalidateDelayed(33)
    }
}
