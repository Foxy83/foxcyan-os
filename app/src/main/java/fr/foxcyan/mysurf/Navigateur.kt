package fr.foxcyan.mysurf

import android.app.Activity
import android.app.Dialog
import android.app.PendingIntent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Rect
import android.graphics.drawable.ColorDrawable
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.speech.RecognizerIntent
import android.text.Editable
import android.text.InputType
import android.text.TextWatcher
import android.view.*
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputMethodManager
import android.widget.*
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import org.json.JSONArray
import org.json.JSONObject
import org.mozilla.geckoview.*

/** La fenêtre de MySurf : barre d'adresse, page, page d'accueil, menu. */
class Navigateur : Activity() {
    companion object { var moi: Navigateur? = null }
    lateinit var racine: FrameLayout
    private lateinit var barre: LinearLayout; private lateinit var pilule: LinearLayout; private lateinit var adresse: TextView; private lateinit var etatSite: ImageView; private lateinit var nombre: TextView; private lateinit var ligne: ProgressBar
    private lateinit var zone: FrameLayout; private lateinit var tire: Tire; lateinit var vue: Vue; private lateinit var home: ScrollView; private lateinit var erreur: LinearLayout
    private lateinit var saisie: LinearLayout; private lateinit var champ: EditText; private lateinit var suggestions: LinearLayout
    lateinit var pages: Pages
    private var cherche: View? = null
    private var plein = false
    private var bloques = 0
    private var marges = Rect()
    private val majListe = { principal.removeCallbacks(redit); principal.post(redit); Unit }
    private val redit = Runnable { if (::barre.isInitialized) { dessine(); if (Onglets.actif?.accueil == true) accueil() } }
    private val majTheme = { construit(); montre() }

    /** Gecko, avec le geste « tirer pour recharger » seulement quand la page est tout en haut. */
    inner class Vue(c: Context) : GeckoView(c) {
        var bas = true
        override fun onTouchEvent(e: MotionEvent): Boolean {
            if (e.actionMasked != MotionEvent.ACTION_DOWN) return super.onTouchEvent(e)
            bas = true; onTouchEventForDetailResult(e).accept({ d -> ui { bas = d == null || d.handledResult() == PanZoomController.INPUT_RESULT_HANDLED_CONTENT || (d.scrollableDirections() and PanZoomController.SCROLLABLE_FLAG_TOP) != 0 || (Onglets.actif?.defile ?: 0) > 0 } }, { }); return true
        }
    }
    inner class Tire(c: Context) : SwipeRefreshLayout(c) { override fun canChildScrollUp() = vue.bas || plein }

    override fun onCreate(s: Bundle?) {
        super.onCreate(s); moi = this
        if (Onglets.liste.isEmpty()) { Moteur.debut(Appli.moi); Favoris.debut(); Compte.debut(); Onglets.debut() }
        Onglets.liste.forEach { o -> o.session?.let { branche(o, it) } }
        Moteur.r.webNotificationDelegate = Notifs(applicationContext)
        construit(); Onglets.change.add(majListe); Compte.change.add(majListe); Coffre.change.add(majListe); Theme.change.add(majTheme)
        Icones.change.add(iconeNeuve); Coffre.demande = { if (System.currentTimeMillis() - refus > 600000) { refus = System.currentTimeMillis(); dis("Déverrouille MyVault pour remplir tes mots de passe.", "Déverrouiller") { ReglagesVue.coffre(this) } } }
        if (s == null) recoit(intent); montre(); Compte.synchro()
        if (Donnees.b("maj", true)) principal.postDelayed({ Maj.cherche { j, _ -> if (j != null) dis("MySurf ${j.optString("version")} est prêt.", "Mettre à jour") { ReglagesVue.apropos(this) } } }, 9000)
    }
    private var refus = 0L
    private val iconeNeuve = { _: String -> majListe() }
    override fun onDestroy() { Onglets.change.remove(majListe); Compte.change.remove(majListe); Coffre.change.remove(majListe); Theme.change.remove(majTheme); Icones.change.remove(iconeNeuve); if (moi === this) moi = null; vue.releaseSession(); super.onDestroy() }
    override fun onNewIntent(i: Intent) { super.onNewIntent(i); recoit(i) }
    override fun onStart() { super.onStart(); Onglets.actif?.session?.setActive(true) }
    override fun onStop() { super.onStop(); photo(Onglets.actif); Onglets.actif?.session?.flushSessionState(); Onglets.garde(); Compte.bientot(400) }
    private fun recoit(i: Intent?) {
        i ?: return
        if (i.hasExtra("notif")) { @Suppress("DEPRECATION") runCatching { i.getParcelableExtra<WebNotification>("notif")?.click() }; return }
        if (ESSAI && i.hasExtra("essai")) { fond { android.util.Log.i("MySurf", "COOKIES " + Compte.texte(Compte.appel("https://httpbin.org/cookies")).replace("\n", " ")) }; return }
        val u = when (i.action) { Intent.ACTION_VIEW -> i.dataString; Intent.ACTION_SEND -> i.getStringExtra(Intent.EXTRA_TEXT)?.let { Regex("https?://\\S+").find(it)?.value ?: Adresse.de(it) }; Intent.ACTION_WEB_SEARCH -> i.getStringExtra("query")?.let { Adresse.de(it) }; else -> null } ?: return
        if (!Regex("^https?://", RegexOption.IGNORE_CASE).containsMatchIn(u)) return
        pages.toutFerme(); fermeSaisie(); val a = Onglets.actif; if (a != null && a.accueil && a.url == "" && !a.prive) { a.charge(u); Onglets.va(a) } else Onglets.neuf(false, u).externe()
    }
    private val externes = HashSet<String>()
    private fun Onglet.externe() { externes.add(id) }

    /* ---- construction ---- */
    private fun construit() {
        if (::vue.isInitialized) { vue.releaseSession(); pages.toutFerme() }
        WindowCompat.setDecorFitsSystemWindows(window, false); WindowInsetsControllerCompat(window, window.decorView).run { isAppearanceLightStatusBars = false; isAppearanceLightNavigationBars = false }
        if (Build.VERSION.SDK_INT >= 29) window.isNavigationBarContrastEnforced = false
        racine = FrameLayout(this)
        etatSite = icone(P.CADENAS, "Informations sur le site", Theme.GRIS, 40, 18f) { InfoSite.montre(this) }
        adresse = txt("", 16f, Theme.BLANC).apply { isSingleLine = true; ellipsize = android.text.TextUtils.TruncateAt.END; gravity = Gravity.CENTER_VERTICAL; setOnClickListener { ouvreSaisie() }; setOnLongClickListener { copie(Onglets.actif?.url ?: ""); true } }.lp(0, -1, 1f)
        pilule = rang(etatSite, adresse).apply { background = boite(Theme.t.b2, 99); setPadding(4.dp, 0, 14.dp, 0) }.lp(0, 42.dp, 1f, g = 2.dp, dr = 2.dp)
        nombre = txt("1", 13f, Theme.BLANC, true).apply { gravity = Gravity.CENTER; background = boite(0, 5, Theme.BLANC, 2) }; val nb = FrameLayout(this).apply { addView(nombre, FrameLayout.LayoutParams(-2, 22.dp, Gravity.CENTER)); nombre.minWidth = 22.dp; nombre.setPadding(3.dp, 0, 3.dp, 0); background = onde(null, 99); contentDescription = "Onglets ouverts"; setOnClickListener { ouvreOnglets() }; setOnLongClickListener { menuOnglets(it); true } }.lp(44.dp, 48.dp)
        barre = rang(icone(P.ACCUEIL, "Page d’accueil", t = 44) { versAccueil() }, pilule, nb, icone(P.MENU, "Menu", t = 40) { MenuVue.montre(this, it) }).apply { setPadding(4.dp, 4.dp, 4.dp, 4.dp); setBackgroundColor(Theme.t.b0) }.lp(-1, 56.dp)
        geste(pilule); geste(adresse)
        ligne = ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal).apply { progressTintList = android.content.res.ColorStateList.valueOf(Theme.t.c); progressBackgroundTintList = android.content.res.ColorStateList.valueOf(0); max = 100; visibility = View.INVISIBLE }.lp(-1, 3.dp)
        vue = Vue(this).apply { coverUntilFirstPaint(Theme.t.b0); setBackgroundColor(Theme.t.b0); setAutofillEnabled(true); setActivityContextDelegate { this@Navigateur } }
        tire = Tire(this).apply { setColorSchemeColors(Theme.t.c); setProgressBackgroundColorSchemeColor(Theme.t.b2); addView(vue, -1, -1); setOnRefreshListener { recharge(); principal.postDelayed({ isRefreshing = false }, 900) } }
        home = ScrollView(this).apply { isFillViewport = true; setBackgroundColor(Theme.t.b0); overScrollMode = View.OVER_SCROLL_NEVER }
        erreur = col(g = Gravity.CENTER).apply { setBackgroundColor(Theme.t.b0); visibility = View.GONE; marge(28.dp, 20.dp); isClickable = true }
        zone = FrameLayout(this).apply { addView(tire, -1, -1); addView(home, -1, -1); addView(erreur, -1, -1) }.lp(-1, 0, 1f)
        racine.addView(col(barre, ligne, zone), FrameLayout.LayoutParams(-1, -1))
        construitSaisie(); pages = Pages(this).also { racine.addView(it, -1, -1) }
        racine.setBackgroundColor(Theme.t.b0); setContentView(racine)
        ViewCompat.setOnApplyWindowInsetsListener(racine) { v, i -> val b = i.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout()); val k = i.getInsets(WindowInsetsCompat.Type.ime()); if (plein) v.setPadding(0, 0, 0, k.bottom) else v.setPadding(b.left, b.top, b.right, maxOf(b.bottom, k.bottom)); WindowInsetsCompat.CONSUMED }
        ViewCompat.requestApplyInsets(racine)
    }
    private fun geste(v: View) { var x0 = 0f; var y0 = 0f; v.setOnTouchListener { w, e -> when (e.actionMasked) { MotionEvent.ACTION_DOWN -> { x0 = e.rawX; y0 = e.rawY; false }
        MotionEvent.ACTION_UP -> { val d = e.rawX - x0; val y = e.rawY - y0; if (Math.abs(d) > 70.dp && Math.abs(d) > Math.abs(y) * 1.6) { val o = Onglets.actif; val l = Onglets.liste.filter { it.prive == o?.prive }; l.getOrNull(l.indexOf(o) + if (d < 0) 1 else -1)?.let { Onglets.va(it) }; e.action = MotionEvent.ACTION_CANCEL; w.onTouchEvent(e); true } else if (y > 40.dp && Math.abs(y) > Math.abs(d)) { ouvreOnglets(); e.action = MotionEvent.ACTION_CANCEL; w.onTouchEvent(e); true } else false } else -> false } } }

    /* ---- affichage ---- */
    fun montre() {
        if (!::pages.isInitialized) return
        val o = Onglets.actif ?: return; fermeCherche(); o.erreur.let { if (it == 0) erreur.visibility = View.GONE else montreErreur(o) }
        if (o.accueil) { home.visibility = View.VISIBLE; tire.visibility = View.INVISIBLE; o.session?.setActive(false); accueil() }
        else { home.visibility = View.GONE; tire.visibility = View.VISIBLE; val s = o.session(); if (vue.session !== s) { vue.session?.let { a -> vue.releaseSession(); a.setActive(false) }; vue.coverUntilFirstPaint(Theme.t.b0); vue.setSession(s) }; s.setActive(true); Onglets.liste.forEach { x -> x.session?.takeIf { it.isOpen }?.let { Moteur.r.webExtensionController.setTabActive(it, x === o) } } }
        if (o.prive && !ESSAI) window.addFlags(WindowManager.LayoutParams.FLAG_SECURE) else window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        bloques = 0; dessine(); compte()
    }
    fun dessine() {
        val o = Onglets.actif ?: return; val b = if (o.prive) 0xFF0A0A12.toInt() else Theme.t.b0; barre.setBackgroundColor(b); (pilule.background as? android.graphics.drawable.GradientDrawable)?.setColor(if (o.prive) 0xFF22222E.toInt() else Theme.t.b2)
        val l = Onglets.liste.count { it.prive == o.prive }; nombre.text = if (l > 99) ":D" else l.toString()
        if (o.accueil) { adresse.text = if (o.prive) "Recherche privée ou adresse" else "Rechercher ou saisir une adresse"; adresse.setTextColor(Theme.GRIS); etatSite.setImageDrawable(P.d(if (o.prive) P.MASQUE else P.LOUPE, Theme.GRIS, 20f)); ligne.visibility = View.INVISIBLE }
        else { adresse.text = if (o.url.startsWith("moz-extension:")) o.nom else Adresse.requete(o.url) ?: Adresse.couleurs(o.url); adresse.ellipsize = if (Adresse.longue(o.url)) android.text.TextUtils.TruncateAt.START else android.text.TextUtils.TruncateAt.END; adresse.setTextColor(Theme.BLANC); etatSite.setImageDrawable(when { o.erreur != 0 -> P.d(P.INFO, Theme.GRIS, 18f); !o.sur -> P.d(P.ALERTE, Theme.ROUGE, 18f); else -> P.d(P.BOUCLIER, if (bloques > 0) Theme.t.c else Theme.GRIS, 18f) }); ligne.progress = o.progres; ligne.visibility = if (o.progres in 1..99) View.VISIBLE else View.INVISIBLE }
    }
    fun compte() { val o = Onglets.actif ?: return; if (o.accueil) return; Blocage.demande(JSONObject().put("a", "etat")) { r -> if (Onglets.actif === o) { bloques = r.optInt("n"); dessine() } } }
    fun photo(o: Onglet?) { if (!::vue.isInitialized || o == null || o.accueil || o.session == null || vue.session !== o.session || o.erreur != 0) return; runCatching { vue.capturePixels().accept({ b -> if (b != null) range(o, b) }, { }) } }
    private fun range(o: Onglet, b: Bitmap) { fond { val l = 400; val h = 520; val k = l.toFloat() / b.width; val r = Bitmap.createBitmap(l, h, Bitmap.Config.RGB_565); Canvas(r).apply { drawColor(Theme.t.b1); scale(k, k); drawBitmap(b, 0f, 0f, android.graphics.Paint(android.graphics.Paint.FILTER_BITMAP_FLAG)) }; o.vignette = r; if (!o.prive) o.fichier.outputStream().use { r.compress(Bitmap.CompressFormat.JPEG, 78, it) } } }
    fun versAccueil() { val o = Onglets.actif ?: return; if (o.accueil) { home.smoothScrollTo(0, 0); return }; photo(o); o.accueil = true; montre(); Onglets.dit() }
    fun recharge() { val o = Onglets.actif ?: return; if (o.accueil) return; if (o.erreur != 0) { o.charge(o.erreurUrl.ifBlank { o.url }); montre() } else o.session?.reload() }
    private fun montreErreur(o: Onglet) {
        erreur.vide(); erreur.visibility = View.VISIBLE; val reseau = o.erreur == 1
        erreur.addView(ImageView(this).apply { setImageResource(R.drawable.logo) }.lp(110.dp, 110.dp, b = 20.dp, f = Gravity.CENTER_HORIZONTAL)); erreur.addView(txt(when (o.erreur) { 1 -> "Pas d’Internet"; 2 -> "Site introuvable"; 3 -> "Connexion non sûre"; else -> "La page ne répond pas" }, 24f, Theme.BLANC, true).apply { gravity = Gravity.CENTER }.lp())
        erreur.addView(txt(when (o.erreur) { 1 -> "Vérifie ton Wi-Fi ou tes données mobiles."; 2 -> "« ${Adresse.hote(o.erreurUrl)} » n’existe pas, ou l’adresse contient une faute."; 3 -> "Le certificat de « ${Adresse.hote(o.erreurUrl)} » n’est pas valable. Quelqu’un pourrait lire ce que tu y écris : MySurf a arrêté le chargement."; else -> "« ${Adresse.hote(o.erreurUrl)} » met trop de temps, ou est en panne." }, 16f, Theme.GRIS).apply { gravity = Gravity.CENTER }.lp(d = 8.dp, b = 24.dp))
        erreur.addView(bouton("Réessayer") { recharge() }.lp(-2, -2, f = Gravity.CENTER_HORIZONTAL)); if (reseau || o.erreur == 4) erreur.addView(bouton("Jouer en attendant", false) { jeu() }.lp(-2, -2, d = 12.dp, f = Gravity.CENTER_HORIZONTAL))
    }
    fun jeu() { val b = Moteur.pont?.metaData?.baseUrl ?: return dis("MySurf démarre, réessaie dans un instant."); Onglets.ouvre(b + "jeu.html") }

    /* ---- page d'accueil ---- */
    fun refaitAccueil() { if (Onglets.actif?.accueil == true) accueil() }
    private fun accueil() {
        val o = Onglets.actif ?: return; val y = home.scrollY; home.vide(); val f = FrameLayout(this)
        if (o.prive) { f.addView(col(ImageView(this).apply { setImageDrawable(P.d(P.MASQUE, Theme.BLANC, 72f)) }.lp(-2, -2, d = 60.dp, b = 18.dp, f = Gravity.CENTER_HORIZONTAL), txt("Navigation privée", 26f, Theme.BLANC, true).apply { gravity = Gravity.CENTER }.lp(), txt("Ici, MySurf n’enregistre ni l’historique, ni les cookies, ni ce que tu écris. Tout disparaît quand tu fermes tes onglets privés.\n\nLes sites, ton fournisseur d’accès ou ton travail peuvent encore voir ta visite. Tes téléchargements et tes favoris restent.", 16f, Theme.GRIS).lp(d = 14.dp)).marge(26.dp, 20.dp)); f.setBackgroundColor(0xFF0A0A12.toInt()); home.addView(f, -1, -1); return }
        f.addView(Houle(this), FrameLayout.LayoutParams(-1, 230.dp, Gravity.BOTTOM)); val c = col().marge(16.dp, 0); f.addView(c, FrameLayout.LayoutParams(-1, -2).apply { gravity = Gravity.TOP })
        c.addView(ImageView(this).apply { setImageResource(R.drawable.logo); contentDescription = "MySurf" }.lp(104.dp, 104.dp, d = 26.dp, f = Gravity.CENTER_HORIZONTAL))
        c.addView(txt("", 34f, Theme.BLANC, true).apply { text = android.text.SpannableString("MySurf").apply { setSpan(android.text.style.ForegroundColorSpan(Theme.t.c), 2, 6, 0) }; typeface = android.graphics.Typeface.create("sans-serif-black", 0); letterSpacing = -.03f }.lp(-2, -2, b = 18.dp, f = Gravity.CENTER_HORIZONTAL))
        c.addView(rang(ImageView(this).apply { setImageDrawable(P.d(P.LOUPE, Theme.t.c, 22f)) }.lp(-2, -2, dr = 12.dp), txt("Rechercher ou saisir une adresse", 16f, Theme.GRIS, lignes = 1).lp(0, -2, 1f), icone(P.MICRO, "Recherche vocale", Theme.BLANC, 44, 22f) { voix() }).apply { background = onde(boite(Theme.t.b1, 99, Theme.voile(Theme.t.c, 110)), 99); setPadding(18.dp, 4.dp, 6.dp, 4.dp); setOnClickListener { ouvreSaisie() } }.lp(-1, 56.dp))
        if (Compte.moi == null && !Donnees.b("sansCompte", false)) c.addView(col(txt("Retrouve ton MySurf", 18f, Theme.BLANC, true), txt("Favoris, historique, thème et mots de passe : relie ton Foxcyan ID, tout arrive de ton ordinateur.", 15f, Theme.GRIS).lp(d = 4.dp, b = 14.dp), rang(bouton("Se connecter") { Compte.connexion() }, bouton("Plus tard", false) { Donnees.pose("sansCompte", true); accueil() }.lp(-2, -2, g = 10.dp))).apply { background = boite(Theme.t.b1, 20); marge(18.dp, 16.dp) }.lp(d = 18.dp))
        if (Donnees.b("acc.sites", false)) {
            val vus = LinkedHashMap<String, String>(); val a = Compte.d.optJSONObject("accueil"); val prend = { l: JSONArray? -> if (l != null) for (i in 0 until l.length()) l.optJSONArray(i)?.let { x -> if (x.optString(1).startsWith("http")) vus.putIfAbsent(x.optString(1), x.optString(0)) } }
            prend(a?.optJSONObject("haut")?.optJSONArray("liens")); a?.optJSONArray("esp")?.let { e -> for (i in 0 until e.length()) prend(e.optJSONObject(i)?.optJSONArray("liens")) }; val hotes = vus.keys.map { Adresse.hote(it) }.toHashSet(); if (vus.size < 8) for (v in Donnees.souvent(40)) { if (vus.size >= 8) break; if (hotes.add(Adresse.hote(v.url))) vus[v.url] = v.titre.ifBlank { Adresse.hote(v.url) } }
            if (vus.isNotEmpty()) c.addView(grille(vus.entries.take(8).map { (u, t) -> tuile(vignetteSite(u, t, 28), t.ifBlank { Adresse.hote(u) }, { Onglets.ouvre(u) }, { menuLien(u, t, null) }) }).lp(d = 20.dp))
        }
        if (Donnees.b("acc.applis", true)) { c.addView(rang(txt("Applis Foxcyan", 17f, Theme.BLANC, true).lp(0, -2, 1f), txt("Tout voir", 15f, Theme.t.c, true).apply { background = onde(null, 99); marge(12.dp, 10.dp); setOnClickListener { Onglets.ouvre("https://dashboard.foxcyan.fr/") } }).lp(d = 14.dp))
        c.addView(grille(APPLIS.map { (i, n, u) -> tuile(ImageView(this).apply { setImageBitmap(assets.open("applis/$i.webp").use { android.graphics.BitmapFactory.decodeStream(it) }); layoutParams = LinearLayout.LayoutParams(50.dp, 50.dp) }, n, { Onglets.ouvre(u) }, { menuLien(u, n, null) }, false) })) }
        val l = Compte.appareils.filter { it.first !in Onglets.liste.map { x -> x.url } }; if (l.isNotEmpty() && Donnees.b("acc.ordis", true)) { c.addView(rang(txt("Sur tes ordinateurs", 17f, Theme.BLANC, true).lp(0, -2, 1f), txt("Tout voir", 15f, Theme.t.c, true).apply { background = onde(null, 99); marge(12.dp, 10.dp); setOnClickListener { ListesVue.appareils(this@Navigateur) } }).lp(d = 14.dp)); c.addView(col().apply { background = boite(Theme.t.b1, 20); l.takeLast(3).reversed().forEach { x -> addView(ligneSite(x.first, x.second, Adresse.court(x.first)) { Onglets.ouvre(x.first) }) } }) }
        if (Donnees.b("acc.jeu", true)) c.addView(rang(ImageView(this).apply { setImageDrawable(P.d(P.JEU, Theme.t.c, 30f)) }.lp(-2, -2, dr = 14.dp), col(txt("Le renard et le berger", 16f, Theme.BLANC, true), txt("Le jeu de MySurf, même sans Internet", 14f, Theme.GRIS)).lp(0, -2, 1f)).apply { background = onde(boite(Theme.voile(Theme.t.b1, 235), 20), 20); marge(18.dp, 14.dp); setOnClickListener { jeu() } }.lp(d = 18.dp, b = 40.dp))
        f.minimumHeight = home.height; home.addView(f, -1, -2); home.post { home.scrollTo(0, y) }
    }
    private fun grille(l: List<View>) = col().apply { l.chunked(4).forEach { r -> addView(LinearLayout(this@Navigateur).apply { r.forEach { addView(it) }; repeat(4 - r.size) { addView(View(this@Navigateur).lp(0, 1, 1f)) } }) } }
    private fun tuile(i: View, n: String, f: () -> Unit, long: () -> Unit, rond: Boolean = true): View { val b = FrameLayout(this).apply { if (rond) background = boite(Theme.t.b1, 99); addView(i, FrameLayout.LayoutParams(i.layoutParams.width, i.layoutParams.height, Gravity.CENTER)) }
        return col(b.lp(54.dp, 54.dp, f = Gravity.CENTER_HORIZONTAL), txt(n, 13f, Theme.BLANC, lignes = 1).apply { gravity = Gravity.CENTER }.lp(d = 6.dp)).apply { marge(4.dp, 10.dp); background = onde(null, 16); setOnClickListener { f() }; setOnLongClickListener { long(); true } }.lp(0, -2, 1f) }
    fun ligneSite(u: String, t: String, s: String, bout: View? = null, f: () -> Unit): View = rang(vignetteSite(u, t, 26).lp(26.dp, 26.dp, dr = 16.dp), col(txt(t, 16f, Theme.BLANC, lignes = 1), txt(s, 13.5f, Theme.GRIS, lignes = 1)).lp(0, -2, 1f)).apply { if (bout != null) addView(bout); setPadding(18.dp, 9.dp, if (bout == null) 18.dp else 6.dp, 9.dp); minimumHeight = 60.dp; background = onde(null, 12); setOnClickListener { f() } }.lp()

    /* ---- barre d'adresse ouverte ---- */
    private fun construitSaisie() {
        champ = EditText(this).apply { background = null; textSize = 17f; setTextColor(Theme.BLANC); setHintTextColor(Theme.GRIS); isSingleLine = true; imeOptions = EditorInfo.IME_ACTION_GO or EditorInfo.IME_FLAG_NO_EXTRACT_UI; inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI; setSelectAllOnFocus(true); highlightColor = Theme.voile(Theme.t.c, 90); if (Build.VERSION.SDK_INT >= 29) textCursorDrawable?.mutate()?.let { it.setTint(Theme.t.c); setTextCursorDrawable(it) }; if (Build.VERSION.SDK_INT >= 26) importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO
            setOnEditorActionListener { _, _, e -> if (e == null || e.action == KeyEvent.ACTION_DOWN) va(text.toString()); true }; addTextChangedListener(object : TextWatcher { override fun afterTextChanged(s: Editable?) { propose() }; override fun beforeTextChanged(s: CharSequence?, a: Int, b: Int, c: Int) {}; override fun onTextChanged(s: CharSequence?, a: Int, b: Int, c: Int) {} }) }.lp(0, -1, 1f)
        suggestions = col(); saisie = col(rang(icone(P.RETOUR, "Fermer") { fermeSaisie() }, champ, icone(P.FERME, "Effacer", Theme.GRIS) { champ.setText("") }, icone(P.MICRO, "Recherche vocale") { voix() }).apply { background = boite(Theme.t.b2, 99, Theme.voile(Theme.t.c, 140)); setPadding(2.dp, 0, 4.dp, 0) }.lp(-1, 48.dp, g = 8.dp, dr = 8.dp, d = 4.dp, b = 4.dp), ScrollView(this).apply { addView(suggestions); isFillViewport = true }.lp(-1, 0, 1f)).apply { setBackgroundColor(Theme.t.b0); visibility = View.GONE; isClickable = true }
        racine.addView(saisie, -1, -1)
    }
    fun ouvreSaisie(t: String? = null) { val o = Onglets.actif ?: return; saisie.visibility = View.VISIBLE; champ.hint = if (Adresse.mysearch()) "Rechercher avec MySearch ou une adresse" else "Rechercher sur Google ou une adresse"; champ.setText(t ?: if (o.accueil) "" else Adresse.requete(o.url) ?: o.url); champ.requestFocus(); if (t != null) champ.setSelection(champ.length()) else champ.selectAll(); champ.post { clavier(true, champ) }; propose() }
    fun fermeSaisie() { if (saisie.visibility != View.VISIBLE) return; clavier(false, champ); champ.clearFocus(); saisie.visibility = View.GONE }
    fun clavier(on: Boolean, v: View) { val m = getSystemService(Context.INPUT_METHOD_SERVICE) as InputMethodManager; if (on) m.showSoftInput(v, 0) else m.hideSoftInputFromWindow(v.windowToken, 0) }
    fun va(t: String) { if (t.isBlank()) return; fermeSaisie(); val u = Adresse.de(t); val o = Onglets.actif ?: return; o.charge(u); montre(); Onglets.dit() }
    private var numero = 0
    private fun propose() {
        val t = champ.text.toString().trim(); val o = Onglets.actif ?: return; val n = ++numero; suggestions.vide(); val page = !o.accueil && (t == o.url || t == Adresse.requete(o.url) || t == "")
        if (page) suggestions.addView(ligneSite(o.url, o.nom, Adresse.court(o.url), rang(icone(P.PARTAGE, "Partager") { partage(o.url, o.titre) }, icone(P.COPIE, "Copier l’adresse") { copie(o.url); fermeSaisie() }, icone(P.CRAYON, "Modifier") { champ.setText(o.url); champ.setSelection(champ.length()) })) { fermeSaisie() })
        val presse = (getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager); if ((page || t == "") && presse.hasPrimaryClip() && presse.primaryClipDescription?.hasMimeType("text/*") == true) suggestions.addView(ligneIcone(P.COPIE, "Ouvrir ce que tu as copié", null) { presse.primaryClip?.getItemAt(0)?.coerceToText(this)?.toString()?.take(2000)?.let { va(it) } })
        if (page || t == "") { if (!o.prive) Donnees.histo("", 6).forEach { v -> suggestions.addView(ligneSite(v.url, v.titre.ifBlank { Adresse.court(v.url) }, Adresse.court(v.url)) { va(v.url) }) }; return }
        val vus = HashSet<String>(); suggestions.addView(ligneIcone(if (Adresse.de(t) == Adresse.recherche(t)) P.LOUPE else P.MONDE, t, null) { va(t) })
        Onglets.liste.filter { it !== o && it.prive == o.prive && !it.accueil && (it.titre.contains(t, true) || it.url.contains(t, true)) }.take(2).forEach { x -> vus.add(x.url); suggestions.addView(ligneSite(x.url, x.nom, "Aller à l’onglet ouvert") { fermeSaisie(); Onglets.va(x) }) }
        (Favoris.tous().filter { it.titre.contains(t, true) || it.url.contains(t, true) }.take(3).map { Visite(it.url, it.titre, 0) } + Donnees.histo(t, 8)).filter { vus.add(it.url) }.take(6).forEach { v -> suggestions.addView(ligneSite(v.url, v.titre.ifBlank { Adresse.court(v.url) }, Adresse.court(v.url)) { va(v.url) }) }
        if (o.prive || !Donnees.b("suggestions", true) || Adresse.mysearch() || t.length < 2 || Regex("^https?:").containsMatchIn(t)) return
        principal.postDelayed({ if (n == numero) fond { val j = JSONArray(Compte.texte(Compte.appel("https://suggestqueries.google.com/complete/search?client=firefox&hl=fr&q=" + java.net.URLEncoder.encode(t, "UTF-8"), null, emptyMap(), GeckoWebExecutor.FETCH_FLAGS_ANONYMOUS))).optJSONArray(1) ?: return@fond
            ui { if (n == numero && saisie.visibility == View.VISIBLE) for (i in 0 until minOf(6, j.length())) { val x = j.optString(i); if (!x.equals(t, true)) suggestions.addView(ligneIcone(P.LOUPE, x, icone(P.REMPLIT, "Reprendre cette recherche", Theme.GRIS) { champ.setText("$x "); champ.setSelection(champ.length()) }) { va(Adresse.recherche(x)) }) } } } }, 160)
    }
    fun ligneIcone(p: String, t: String, bout: View?, sous: String? = null, c: Int = Theme.GRIS, f: () -> Unit): View = rang(ImageView(this).apply { setImageDrawable(P.d(p, c, 24f)) }.lp(26.dp, 26.dp, dr = 16.dp), col(txt(t, 16f, Theme.BLANC, lignes = 2)).apply { if (sous != null) addView(txt(sous, 13.5f, Theme.GRIS, lignes = 3)) }.lp(0, -2, 1f)).apply { if (bout != null) addView(bout); setPadding(18.dp, 8.dp, if (bout == null) 18.dp else 6.dp, 8.dp); minimumHeight = 56.dp; background = onde(null, 12); setOnClickListener { f() } }.lp()
    private fun voix() { try { startActivityForResult(Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_WEB_SEARCH).putExtra(RecognizerIntent.EXTRA_PROMPT, "Que cherches-tu ?"), 11) } catch (e: Exception) { dis("La recherche vocale n’est pas disponible sur ce téléphone.") } }

    /* ---- recherche dans la page ---- */
    fun chercheDansPage() {
        fermeCherche(); val s = Onglets.actif?.session ?: return; val info = txt("", 14f, Theme.GRIS); val e = EditText(this).apply { hint = "Rechercher sur la page"; background = null; setTextColor(Theme.BLANC); setHintTextColor(Theme.GRIS); textSize = 16f; isSingleLine = true; imeOptions = EditorInfo.IME_ACTION_SEARCH }.lp(0, -1, 1f)
        s.finder.displayFlags = GeckoSession.FINDER_DISPLAY_HIGHLIGHT_ALL; val f = { q: String?, d: Int -> s.finder.find(q, d).accept({ r -> ui { info.text = if (r == null || e.text.isEmpty()) "" else if (!r.found) "0" else if (r.total > 0) "${r.current}/${r.total}" else "" } }, { }); Unit }
        e.addTextChangedListener(object : TextWatcher { override fun afterTextChanged(x: Editable?) { if (x.isNullOrEmpty()) { s.finder.clear(); info.text = "" } else f(x.toString(), 0) }; override fun beforeTextChanged(x: CharSequence?, a: Int, b: Int, c: Int) {}; override fun onTextChanged(x: CharSequence?, a: Int, b: Int, c: Int) {} }); e.setOnEditorActionListener { _, _, _ -> f(null, 0); clavier(false, e); true }
        val v = rang(e, info, icone(P.HAUT, "Précédent") { f(null, GeckoSession.FINDER_FIND_BACKWARDS) }, icone(P.DESSOUS, "Suivant") { f(null, 0) }, icone(P.FERME, "Fermer") { fermeCherche() }).apply { setBackgroundColor(Theme.t.b1); setPadding(18.dp, 4.dp, 4.dp, 4.dp) }; cherche = v; racine.addView(v, FrameLayout.LayoutParams(-1, 56.dp)); e.requestFocus(); e.post { clavier(true, e) }
    }
    private fun fermeCherche() { cherche?.let { clavier(false, it); racine.removeView(it); cherche = null; runCatching { Onglets.actif?.session?.takeIf { s -> s.isOpen }?.finder?.clear() } } }

    /* ---- onglets ---- */
    fun ouvreOnglets() { fermeSaisie(); photo(Onglets.actif); principal.postDelayed({ if (!isFinishing) ListesVue.onglets(this) }, 130) }
    private fun menuOnglets(v: View) = feuille(null, null, listOf(Choix(P.PLUS, "Nouvel onglet") { Onglets.neuf(false) }, Choix(P.MASQUE, "Nouvel onglet privé") { Onglets.neuf(true) }, Choix(P.FERME, "Fermer cet onglet") { Onglets.actif?.let { Onglets.ferme(it) } }) + if (Onglets.dernierFerme) listOf(Choix(P.HISTO, "Rouvrir l’onglet fermé") { Onglets.rouvre() }) else emptyList())

    /* ---- messages, feuilles, partage ---- */
    private var msg: View? = null
    fun dis(t: String, action: String? = null, f: (() -> Unit)? = null) { msg?.let { racine.removeView(it) }; val v = rang(txt(t, 15f, Theme.BLANC).lp(0, -2, 1f)).apply { background = boite(0xFF0F2A34.toInt(), 16, Theme.voile(Theme.t.c, 100)); setPadding(18.dp, 6.dp, 8.dp, 6.dp); minimumHeight = 52.dp; elevation = 8f; accessibilityLiveRegion = View.ACCESSIBILITY_LIVE_REGION_POLITE }
        if (action != null) v.addView(txt(action, 15f, Theme.t.c, true).apply { marge(14.dp, 12.dp); background = onde(null, 99); setOnClickListener { racine.removeView(v); f?.invoke() } }) else v.setPadding(18.dp, 6.dp, 18.dp, 6.dp); msg = v; racine.addView(v, FrameLayout.LayoutParams(-1, -2, Gravity.BOTTOM).apply { setMargins(12.dp, 0, 12.dp, 14.dp) }); principal.postDelayed({ if (msg === v) { racine.removeView(v); msg = null } }, if (action == null) 3800 else 8000) }
    class Choix(val i: String, val t: String, val rouge: Boolean = false, val f: () -> Unit)
    fun feuille(titre: String?, sous: String?, l: List<Choix>, tete: View? = null, annule: (() -> Unit)? = null): Dialog {
        val d = Dialog(this, android.R.style.Theme_Material_NoActionBar); val c = col().apply { background = android.graphics.drawable.GradientDrawable().apply { setColor(Theme.t.b1); cornerRadii = floatArrayOf(26.dp.toFloat(), 26.dp.toFloat(), 26.dp.toFloat(), 26.dp.toFloat(), 0f, 0f, 0f, 0f) }; setPadding(0, 10.dp, 0, 14.dp); isClickable = true }
        c.addView(View(this).apply { background = boite(Theme.voile(Theme.GRIS, 110), 9) }.lp(36.dp, 4.dp, b = 8.dp, f = Gravity.CENTER_HORIZONTAL)); if (titre != null) c.addView(txt(titre, 18f, Theme.BLANC, true, 2).lp(g = 20.dp, dr = 20.dp, d = 4.dp)); if (sous != null) c.addView(txt(sous, 14.5f, Theme.GRIS, lignes = 6).lp(g = 20.dp, dr = 20.dp, d = 2.dp, b = 6.dp)); if (tete != null) c.addView(tete)
        l.forEach { x -> c.addView(ligneIcone(x.i, x.t, null, c = if (x.rouge) Theme.ROUGE else Theme.t.c) { d.setOnCancelListener(null); d.dismiss(); x.f() }) }
        val haut = FrameLayout(this).apply { addView(ScrollView(context).apply { addView(c) }, FrameLayout.LayoutParams(minOf(resources.displayMetrics.widthPixels, 560.dp), -2, Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL)); setOnClickListener { d.cancel() } }
        ViewCompat.setOnApplyWindowInsetsListener(haut) { v, i -> val b = i.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.ime()); v.setPadding(0, b.top, 0, 0); c.setPadding(0, 10.dp, 0, 14.dp + b.bottom); i }
        d.setContentView(haut); d.window!!.run { setBackgroundDrawable(ColorDrawable(0x99000000.toInt())); setLayout(-1, -1); WindowCompat.setDecorFitsSystemWindows(this, false); setWindowAnimations(android.R.style.Animation_InputMethod); setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE) }; d.setOnCancelListener { annule?.invoke() }; d.show(); return d
    }
    fun copie(t: String) { if (t == "") return; (getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText("MySurf", t)); if (Build.VERSION.SDK_INT < 33) dis("Copié.") }
    fun partage(u: String, t: String) { startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, u).putExtra(Intent.EXTRA_SUBJECT, t), "Partager")) }
    fun etoile() { val o = Onglets.actif ?: return; if (o.accueil) return; val f = Favoris.de(o.url); if (f != null) return ListesVue.edite(this, f); Favoris.ajoute(o.url, o.nom); dis("Ajouté aux favoris.", "Modifier") { Favoris.de(o.url)?.let { ListesVue.edite(this, it) } } }
    fun raccourci() { val o = Onglets.actif ?: return; if (o.accueil || Build.VERSION.SDK_INT < 26) return; val m = getSystemService(android.content.pm.ShortcutManager::class.java); if (!m.isRequestPinShortcutSupported) return dis("Ton écran d’accueil n’accepte pas les raccourcis."); val b = Icones.de(o.url); val i = Bitmap.createBitmap(216, 216, Bitmap.Config.ARGB_8888); Canvas(i).apply { drawColor(Theme.t.b1); if (b != null) drawBitmap(b, null, Rect(60, 60, 156, 156), android.graphics.Paint(android.graphics.Paint.FILTER_BITMAP_FLAG)) else Lettre(Adresse.hote(o.url).take(1).uppercase()).apply { setBounds(54, 54, 162, 162) }.draw(this) }
        m.requestPinShortcut(android.content.pm.ShortcutInfo.Builder(this, "s" + o.url.hashCode()).setShortLabel(o.nom.take(24)).setIcon(android.graphics.drawable.Icon.createWithAdaptiveBitmap(i)).setIntent(Intent(Intent.ACTION_VIEW, Uri.parse(o.url), this, Navigateur::class.java)).build(), null) }
    fun menuLien(u: String, t: String?, image: String?) {
        val prive = Onglets.actif?.prive == true; val l = ArrayList<Choix>()
        if (u != "") { l += Choix(P.PLUS, "Ouvrir dans un nouvel onglet") { Onglets.neuf(prive, u, Onglets.actif, true); dis("Onglet ouvert.", "Voir") { Onglets.liste.lastOrNull { it.url == u }?.let { Onglets.va(it) } } }; if (!prive) l += Choix(P.MASQUE, "Ouvrir en navigation privée") { Onglets.neuf(true, u) }; if (Compte.moi != null && !prive) l += Choix(P.ORDI, "Envoyer sur mes ordinateurs") { Compte.envoieOnglet(u, t ?: u) { dis(it) } }; l += Choix(P.COPIE, "Copier l’adresse du lien") { copie(u) }; l += Choix(P.BAS, "Télécharger le lien") { telecharge(u) }; l += Choix(P.PARTAGE, "Partager le lien") { partage(u, t ?: "") } }
        if (image != null) { l += Choix(P.PLUS, "Ouvrir l’image dans un nouvel onglet") { Onglets.neuf(prive, image, Onglets.actif) }; l += Choix(P.BAS, "Télécharger l’image") { telecharge(image) }; l += Choix(P.COPIE, "Copier l’adresse de l’image") { copie(image) } }
        feuille(t?.takeIf { it.isNotBlank() } ?: "", Adresse.court(if (u != "") u else image ?: "").take(300), l)
    }
    private fun telecharge(u: String) { val o = Onglets.actif; fond { val r = Compte.appel(u, null, if (o != null && o.url.startsWith("http")) mapOf("Referer" to o.url) else emptyMap(), if (o?.prive == true) GeckoWebExecutor.FETCH_FLAGS_PRIVATE else 0); ui { enleve(r, o) } } }
    fun enleve(r: WebResponse, o: Onglet?) {
        val n = Fichiers.nom(r); val t = Fichiers.taille(r); val f = { cloud: Boolean -> val va = { Fichiers.garde(this, r, n, cloud, o?.url ?: "", o?.prive == true) { m, u, ty -> if (u == null) dis(m) else dis(m, "Ouvrir") { if (ty == "cloud") Onglets.ouvre("https://cloud.foxcyan.fr/") else if (!Fichiers.ouvre(this, u, ty)) dis("Aucune application ne sait ouvrir ce fichier.") } }; dis("Téléchargement de « $n »…", "Voir") { ListesVue.telechargements(this) } }; if (Build.VERSION.SDK_INT < 29 && !cloud) droits(arrayOf(android.Manifest.permission.WRITE_EXTERNAL_STORAGE)) { if (it) va() else dis("MySurf a besoin de l’accès aux fichiers pour télécharger.") } else va() }
        val l = arrayListOf(Choix(P.BAS, "Télécharger sur le téléphone") { f(false) }); if (Compte.moi != null && o?.prive != true) l += Choix(P.NUAGE, "Ranger dans MyCloud") { f(true) }; feuille(n, listOf(taille(t), Adresse.hote(r.uri)).filter { it != "" }.joinToString(" · "), l, null) { fond { r.body?.close() } }
    }

    /* ---- autorisations Android et fichiers choisis ---- */
    private val retours = HashMap<Int, (Boolean) -> Unit>(); private var code = 100
    fun droits(l: Array<String>, f: (Boolean) -> Unit) { val m = l.filter { checkSelfPermission(it) != PackageManager.PERMISSION_GRANTED }; if (m.isEmpty()) return f(true); val c = ++code; retours[c] = f; requestPermissions(m.toTypedArray(), c) }
    override fun onRequestPermissionsResult(c: Int, p: Array<out String>, g: IntArray) { retours.remove(c)?.invoke(g.isNotEmpty() && g.any { it == PackageManager.PERMISSION_GRANTED }) }
    var fichier: ((Int, Intent?) -> Unit)? = null
    override fun onActivityResult(c: Int, r: Int, i: Intent?) { super.onActivityResult(c, r, i); if (c == 11 && r == RESULT_OK) i?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull()?.let { va(it) }; if (c == 12) { val f = fichier; fichier = null; f?.invoke(r, i) } }

    /* ---- retour ---- */
    @Deprecated("") override fun onBackPressed() {
        val o = Onglets.actif; if (plein) { o?.session?.exitFullScreen(); return }; if (pages.recule()) return; if (saisie.visibility == View.VISIBLE) return fermeSaisie(); if (cherche != null) return fermeCherche(); if (o == null) return finish()
        if (o.accueil && o.url != "") { o.accueil = false; return montre() }; if (o.erreur != 0) { o.erreur = 0; if (!o.recule) { o.accueil = true }; return montre() }
        if (!o.accueil && o.recule) { o.session?.goBack(); return }; if (externes.remove(o.id)) { Onglets.ferme(o); moveTaskToBack(true); return }; if (o.parent != null && Onglets.liste.any { it.id == o.parent }) return Onglets.ferme(o); if (!o.accueil) return versAccueil(); moveTaskToBack(true)
    }
    override fun onKeyDown(k: Int, e: KeyEvent): Boolean { if (e.isCtrlPressed) when (k) { KeyEvent.KEYCODE_T -> { Onglets.neuf(e.isShiftPressed); ouvreSaisie(); return true }; KeyEvent.KEYCODE_L -> { ouvreSaisie(); return true }; KeyEvent.KEYCODE_W -> { Onglets.actif?.let { Onglets.ferme(it) }; return true }; KeyEvent.KEYCODE_R -> { recharge(); return true }; KeyEvent.KEYCODE_F -> { chercheDansPage(); return true } }; return super.onKeyDown(k, e) }

    fun pleinEcran(on: Boolean) { plein = on; barre.visibility = if (on) View.GONE else View.VISIBLE; ligne.visibility = View.GONE; WindowInsetsControllerCompat(window, racine).run { if (on) { systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE; hide(WindowInsetsCompat.Type.systemBars()) } else show(WindowInsetsCompat.Type.systemBars()) }; if (on) window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON) else window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON); ViewCompat.requestApplyInsets(racine) }

    /* ---- ce que Gecko raconte sur chaque onglet ---- */
    fun branche(o: Onglet, s: GeckoSession) {
        val la = { Onglets.actif === o }
        s.setSelectionActionDelegate(BasicSelectionActionDelegate(this)); s.promptDelegate = Demandes(this, o); s.permissionDelegate = Autorisations(this, o)
        s.contentDelegate = object : GeckoSession.ContentDelegate {
            override fun onTitleChange(g: GeckoSession, t: String?) { o.titre = t ?: ""; if (!o.prive && o.url.startsWith("http") && o.titre != "") { val u = o.url; val x = o.titre; fond { Donnees.titre(u, x) } }; Onglets.dit() }
            override fun onCloseRequest(g: GeckoSession) { Onglets.ferme(o) }
            override fun onFullScreen(g: GeckoSession, p: Boolean) { if (la()) pleinEcran(p) }
            override fun onContextMenu(g: GeckoSession, x: Int, y: Int, e: GeckoSession.ContentDelegate.ContextElement) { val i = if (e.type == GeckoSession.ContentDelegate.ContextElement.TYPE_IMAGE) e.srcUri else null; val u = e.linkUri ?: ""; if (u == "" && i == null) return; vue.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS); menuLien(u, e.linkText ?: e.title ?: e.altText, i) }
            override fun onExternalResponse(g: GeckoSession, r: WebResponse) { ui { enleve(r, o); if (o.url == "" || o.url == "about:blank") o.accueil = true } }
            override fun onCrash(g: GeckoSession) = tombe(); override fun onKill(g: GeckoSession) = tombe()
            private fun tombe() { o.session = null; o.progres = 100; if (la()) { vue.releaseSession(); montre() } }
        }
        s.navigationDelegate = object : GeckoSession.NavigationDelegate {
            override fun onLocationChange(g: GeckoSession, u: String?, p: List<GeckoSession.PermissionDelegate.ContentPermission>, geste: Boolean) {
                val n = u ?: return; if (n == "about:blank" && o.url != "") return; if (n != o.url) { o.titre = ""; o.langue = null; o.traduit = false }; o.url = n; o.erreur = 0; if (la()) { erreur.visibility = View.GONE; bloques = 0 }; Onglets.dit()
                if (n.startsWith(Compte.SURF + "connecte")) Compte.retour { if (Compte.moi != null) { Onglets.ferme(o); dis("Bonjour ${Compte.moi?.optString("nom")}, MySurf est relié à ton Foxcyan ID."); if (Coffre.etat == "verrou") ReglagesVue.coffre(this@Navigateur) } }
            }
            override fun onCanGoBack(g: GeckoSession, b: Boolean) { o.recule = b }
            override fun onCanGoForward(g: GeckoSession, b: Boolean) { o.avance = b }
            override fun onLoadRequest(g: GeckoSession, r: GeckoSession.NavigationDelegate.LoadRequest): GeckoResult<AllowOrDeny>? {
                val u = r.uri; if (u.startsWith("moz-extension:") && u.endsWith("/index.html")) { ui { versAccueil() }; return GeckoResult.deny() }
                if (Regex("^(https?|about|data|blob|moz-extension|resource|view-source|javascript|file|wss?):", RegexOption.IGNORE_CASE).containsMatchIn(u)) return GeckoResult.allow()
                ui { if (la()) dehors(u, r.hasUserGesture) }; return GeckoResult.deny()
            }
            override fun onNewSession(g: GeckoSession, u: String): GeckoResult<GeckoSession>? { val n = Onglet(java.util.UUID.randomUUID().toString().take(8), u, "", o.prive); n.accueil = false; n.parent = o.id; val x = n.neuve(); n.session = x; Onglets.liste.add(Onglets.liste.indexOf(o) + 1, n); principal.postDelayed({ if (n in Onglets.liste) { n.brancheIcone(); Onglets.va(n) } }, 150); return GeckoResult.fromValue(x) }
            override fun onLoadError(g: GeckoSession, u: String?, e: WebRequestError): GeckoResult<String>? { ui { o.erreurUrl = u ?: o.url; o.erreur = when { e.code == WebRequestError.ERROR_OFFLINE || !enLigne() -> 1; e.code == WebRequestError.ERROR_UNKNOWN_HOST || e.code == WebRequestError.ERROR_MALFORMED_URI -> 2; e.category == WebRequestError.ERROR_CATEGORY_SECURITY -> 3; else -> 4 }; o.progres = 100; if (la()) { montreErreur(o); dessine() } }; return null }
        }
        s.progressDelegate = object : GeckoSession.ProgressDelegate {
            override fun onPageStart(g: GeckoSession, u: String) { o.progres = 5; if (la()) dessine() }
            override fun onProgressChange(g: GeckoSession, p: Int) { o.progres = p; if (la()) dessine() }
            override fun onPageStop(g: GeckoSession, ok: Boolean) { o.progres = 100; if (la()) { dessine(); compte(); principal.postDelayed({ if (la() && !o.accueil && o.progres == 100) { photo(o); compte() } }, 900) } }
            override fun onSecurityChange(g: GeckoSession, i: GeckoSession.ProgressDelegate.SecurityInformation) { o.sur = i.isSecure || !o.url.startsWith("http:"); if (la()) dessine() }
            override fun onSessionStateChange(g: GeckoSession, e: GeckoSession.SessionState) { o.etat = e.toString(); Onglets.garde() }
        }
        s.scrollDelegate = object : GeckoSession.ScrollDelegate { override fun onScrollChanged(g: GeckoSession, x: Int, y: Int) { o.defile = y } }
        s.historyDelegate = object : GeckoSession.HistoryDelegate { override fun onVisited(g: GeckoSession, u: String, d: String?, f: Int): GeckoResult<Boolean>? { if (o.prive || f and GeckoSession.HistoryDelegate.VISIT_TOP_LEVEL == 0 || f and (GeckoSession.HistoryDelegate.VISIT_REDIRECT_SOURCE or GeckoSession.HistoryDelegate.VISIT_UNRECOVERABLE_ERROR) != 0 || !u.startsWith("http") || u.length > 2000 || "/auth/" in u && "foxcyan.fr" in u) return GeckoResult.fromValue(false); fond { Donnees.visite(u) }; Compte.bientot(15000); return GeckoResult.fromValue(true) } }
        s.translationsSessionDelegate = object : TranslationsController.SessionTranslation.Delegate {
            override fun onTranslationStateChange(g: GeckoSession, e: TranslationsController.SessionTranslation.TranslationState?) { val d = e?.detectedLanguages; if (d?.isDocLangTagSupported == true) o.langue = d.docLangTag; o.traduit = e?.requestedTranslationPair != null && e.error == null }
            override fun onOfferTranslate(g: GeckoSession) { if (la() && Donnees.b("traduire", true)) dis("Cette page est dans une autre langue.", "Traduire") { traduis() } }
        }
    }
    fun traduis() { val o = Onglets.actif ?: return; val s = o.session?.sessionTranslation ?: return; if (o.traduit) { s.restoreOriginalPage(); o.traduit = false; return }; val l = o.langue ?: return dis("MySurf ne reconnaît pas la langue de cette page."); if (l.startsWith("fr")) return dis("Cette page est déjà en français."); dis("Traduction en cours. La première fois, MySurf télécharge la langue."); s.translate(l, "fr", TranslationsController.SessionTranslation.TranslationOptions.Builder().downloadModel(true).build()).accept({ }, { ui { dis("La traduction n’a pas marché sur cette page.") } }) }
    fun enLigne(): Boolean { val m = getSystemService(android.net.ConnectivityManager::class.java); return m.getNetworkCapabilities(m.activeNetwork ?: return false)?.hasCapability(android.net.NetworkCapabilities.NET_CAPABILITY_INTERNET) == true }
    private fun dehors(u: String, geste: Boolean) {
        val i = try { if (u.startsWith("intent:")) Intent.parseUri(u, Intent.URI_INTENT_SCHEME).apply { addCategory(Intent.CATEGORY_BROWSABLE); component = null; selector = null } else Intent(Intent.ACTION_VIEW, Uri.parse(u)).addCategory(Intent.CATEGORY_BROWSABLE) } catch (e: Exception) { return }
        i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK); val secours = i.getStringExtra("browser_fallback_url")?.takeIf { it.startsWith("https://") || it.startsWith("http://") }; val part = { try { startActivity(i) } catch (e: Exception) { if (secours != null) Onglets.actif?.charge(secours) else dis("Aucune application ne sait ouvrir ce lien.") } }
        if (geste) feuille("Ouvrir une autre application ?", "${Adresse.hote(Onglets.actif?.url ?: "")} veut quitter MySurf.", listOf(Choix(P.PARTAGE, "Ouvrir l’application") { part() }) + if (secours != null) listOf(Choix(P.MONDE, "Rester dans MySurf") { Onglets.actif?.charge(secours) }) else emptyList())
    }
}
val APPLIS = listOf(Triple("mail", "MyMail", "https://mail.foxcyan.fr/"), Triple("drive", "MyCloud", "https://cloud.foxcyan.fr/"), Triple("docs", "MyDoc", "https://doc.foxcyan.fr/"), Triple("social", "MySocial", "https://social.foxcyan.fr/"), Triple("music", "MyMusic", "https://music.foxcyan.fr/"), Triple("tube", "MyTube", "https://tube.foxcyan.fr/"), Triple("ia", "MyIA", "https://ia.foxcyan.fr/"), Triple("vault", "MyVault", "https://vault.foxcyan.fr/"), Triple("maps", "MyMaps", "https://maps.foxcyan.fr/"), Triple("calendar", "MyCalendar", "https://calendar.foxcyan.fr/"), Triple("citrus", "Citrus", "https://citrus.foxcyan.fr/"), Triple("powerup", "PowerUp", "https://powerup.foxcyan.fr/"))

/** Notifications des sites que tu as autorisés. */
class Notifs(private val c: Context) : WebNotificationDelegate {
    private val m = c.getSystemService(android.app.NotificationManager::class.java)
    override fun onShowNotification(n: WebNotification) {
        m.createNotificationChannel(android.app.NotificationChannel("sites", "Notifications des sites", android.app.NotificationManager.IMPORTANCE_DEFAULT)); val p = PendingIntent.getActivity(c, n.tag.hashCode(), Intent(c, Navigateur::class.java).putExtra("notif", n).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP), PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        m.notify(n.tag, 1, android.app.Notification.Builder(c, "sites").setSmallIcon(R.drawable.icone_avant).setContentTitle(n.title).setContentText(n.text).setSubText(Adresse.hote(n.source ?: n.origin ?: "")).setContentIntent(p).setAutoCancel(true).build()); n.show()
    }
    override fun onCloseNotification(n: WebNotification) { m.cancel(n.tag, 1) }
}
