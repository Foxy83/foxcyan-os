package fr.foxcyan.mysurf

import android.content.Intent
import android.graphics.Bitmap
import android.graphics.Outline
import android.os.Build
import android.text.InputType
import android.view.*
import android.widget.*
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import org.json.JSONObject
import org.mozilla.geckoview.*
import java.text.SimpleDateFormat
import java.util.*

/** Les pages plein écran posées sur le navigateur. */
class Pages(private val n: Navigateur) : FrameLayout(n) {
    private val pile = ArrayList<Pair<View, () -> Unit>>()
    init { visibility = View.GONE }
    fun ouvre(v: View, fini: () -> Unit = {}) { v.isClickable = true; pile.add(v to fini); addView(v, -1, -1); visibility = View.VISIBLE; v.alpha = 0f; v.translationY = 24.dp.toFloat(); v.animate().alpha(1f).translationY(0f).setDuration(150).start() }
    fun recule(): Boolean { val (v, f) = pile.removeLastOrNull() ?: return false; n.clavier(false, this); removeView(v); f(); if (pile.isEmpty()) visibility = View.GONE; return true }
    fun toutFerme() { while (recule()) Unit }
    val ouverte get() = pile.isNotEmpty()
    /** Une page avec son titre, ses boutons et son contenu. */
    fun page(titre: String, contenu: View, boutons: List<View> = emptyList(), fini: () -> Unit = {}) = ouvre(n.col(n.rang(n.icone(P.RETOUR, "Retour", t = 48) { recule() }, n.txt(titre, 20f, Theme.BLANC, true, 1).lp(0, -2, 1f, g = 6.dp)).apply { boutons.forEach { addView(it) }; setPadding(4.dp, 4.dp, 4.dp, 4.dp) }.lp(-1, 56.dp), contenu.lp(-1, 0, 1f)).apply { setBackgroundColor(Theme.t.b0) }, fini)
}

class Liste<T>(var l: List<T>, private val vue: (T) -> View) : RecyclerView.Adapter<Liste.H>() { class H(val f: FrameLayout) : RecyclerView.ViewHolder(f)
    override fun getItemCount() = l.size; override fun onCreateViewHolder(p: ViewGroup, t: Int) = H(FrameLayout(p.context).apply { layoutParams = RecyclerView.LayoutParams(-1, -2) }); override fun onBindViewHolder(h: H, i: Int) { h.f.vide(); h.f.addView(vue(l[i]), -1, -2) }
    fun pose(n: List<T>) { l = n; notifyDataSetChanged() } }
private fun recycle(n: Navigateur, a: RecyclerView.Adapter<*>, colonnes: Int = 1) = RecyclerView(n).apply { layoutManager = if (colonnes == 1) LinearLayoutManager(n) else GridLayoutManager(n, colonnes); adapter = a; clipToPadding = false; setPadding(0, 0, 0, 24.dp) }
private fun rien(n: Navigateur, i: String, t: String, s: String) = n.col(ImageView(n).apply { setImageDrawable(P.d(i, Theme.voile(Theme.t.c, 200), 64f)) }.lp(64.dp, 64.dp, b = 14.dp, f = Gravity.CENTER_HORIZONTAL), n.txt(t, 19f, Theme.BLANC, true).apply { gravity = Gravity.CENTER }.lp(), n.txt(s, 15f, Theme.GRIS).apply { gravity = Gravity.CENTER }.lp(d = 6.dp), g = Gravity.CENTER).marge(36.dp, 30.dp)
fun jour(t: Long): String { val c = Calendar.getInstance(); val a = c.get(Calendar.YEAR) * 1000 + c.get(Calendar.DAY_OF_YEAR); c.timeInMillis = t; val b = c.get(Calendar.YEAR) * 1000 + c.get(Calendar.DAY_OF_YEAR); return if (a == b) "Aujourd’hui" else if (a - b == 1) "Hier" else SimpleDateFormat("EEEE d MMMM", Locale.FRANCE).format(Date(t)).replaceFirstChar { it.uppercase() } }
fun heure(t: Long): String = SimpleDateFormat("HH:mm", Locale.FRANCE).format(Date(t))

object ListesVue {
    /* ---- la grille d'onglets ---- */
    fun onglets(n: Navigateur) {
        if (n.pages.ouverte) return; var prive = Onglets.actif?.prive == true; lateinit var a: Liste<Onglet>; lateinit var rec: RecyclerView; val corps = FrameLayout(n)
        val hN = n.txt("", 15f, Theme.BLANC, true).apply { gravity = Gravity.CENTER; contentDescription = "Onglets" }; val hP = ImageView(n).apply { scaleType = ImageView.ScaleType.CENTER; contentDescription = "Onglets privés" }
        fun dessine() { val l = Onglets.liste.filter { it.prive == prive }; a.pose(l); hN.text = Onglets.liste.count { !it.prive }.toString(); hN.background = onde(if (!prive) boite(Theme.t.b2, 99, Theme.t.c) else null, 99); hP.background = onde(if (prive) boite(0xFF22222E.toInt(), 99, Theme.BLANC) else null, 99); hP.setImageDrawable(P.d(P.MASQUE, Theme.BLANC, 24f)); corps.vide(); corps.addView(if (l.isEmpty()) if (prive) rien(n, P.MASQUE, "Aucun onglet privé", "Ce que tu y fais ne reste pas dans ce téléphone.") else rien(n, P.PLUS, "Aucun onglet ouvert", "Appuie sur + pour en ouvrir un.") else rec, -1, -1) }
        a = Liste(emptyList()) { o -> carte(n, o, { n.pages.recule(); Onglets.va(o) }) { val d = o === Onglets.actif; Onglets.ferme(o); dessine(); if (Onglets.liste.none { it.prive == prive } && prive) { prive = false; dessine() } else if (d) n.montre() } }
        val large = n.resources.displayMetrics.widthPixels / dens; rec = recycle(n, a, maxOf(2, (large / 210).toInt())).apply { setPadding(8.dp, 6.dp, 8.dp, 24.dp) }
        hN.setOnClickListener { prive = false; dessine() }; hP.setOnClickListener { prive = true; dessine() }
        val barre = n.rang(n.icone(P.PLUS, "Nouvel onglet", Theme.t.c, 52, 28f) { n.pages.recule(); Onglets.neuf(prive) }, View(n).lp(0, 1, 1f), hN.lp(56.dp, 40.dp, dr = 6.dp), hP.lp(56.dp, 40.dp), View(n).lp(0, 1, 1f), n.icone(P.MENU, "Plus", t = 48) {
            n.feuille(null, null, listOf(Navigateur.Choix(P.PLUS, "Nouvel onglet") { n.pages.recule(); Onglets.neuf(false) }, Navigateur.Choix(P.MASQUE, "Nouvel onglet privé") { n.pages.recule(); Onglets.neuf(true) }) + (if (Onglets.dernierFerme) listOf(Navigateur.Choix(P.HISTO, "Rouvrir l’onglet fermé") { n.pages.recule(); Onglets.rouvre() }) else emptyList()) + listOf(Navigateur.Choix(P.ORDI, "Onglets de tes ordinateurs") { appareils(n) }, Navigateur.Choix(P.FERME, if (prive) "Fermer tous les onglets privés" else "Fermer tous les onglets", true) { val l = Onglets.liste.filter { it.prive == prive }; l.forEach { Onglets.ferme(it) }; prive = false; dessine() }))
        }).apply { setPadding(6.dp, 4.dp, 6.dp, 4.dp) }.lp(-1, 60.dp)
        dessine(); n.pages.ouvre(n.col(barre, corps.lp(-1, 0, 1f)).apply { setBackgroundColor(Theme.t.b0) }); val i = a.l.indexOf(Onglets.actif); if (i > 1) rec.scrollToPosition(i)
    }
    private fun carte(n: Navigateur, o: Onglet, f: () -> Unit, ferme: () -> Unit): View {
        val la = o === Onglets.actif; val img = ImageView(n).apply { scaleType = ImageView.ScaleType.CENTER; setImageDrawable(P.d(if (o.prive) P.MASQUE else P.MONDE, Theme.voile(Theme.t.c, 90), 44f)); setBackgroundColor(Theme.t.b0); outlineProvider = object : ViewOutlineProvider() { override fun getOutline(v: View, x: Outline) { x.setRoundRect(0, 0, v.width, v.height, 14.dp.toFloat()) } }; clipToOutline = true }
        if (o.accueil) img.setImageDrawable(n.getDrawable(R.drawable.logo)).also { img.scaleType = ImageView.ScaleType.CENTER_INSIDE; img.setPadding(34.dp, 34.dp, 34.dp, 34.dp) } else Onglets.vignette(o) { b: Bitmap? -> if (b != null) { img.scaleType = ImageView.ScaleType.MATRIX; img.setImageBitmap(b); val cale = { val s = img.width.toFloat() / b.width; img.imageMatrix = android.graphics.Matrix().apply { setScale(s, s) } }; img.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ -> cale() }; img.post { cale() } } }
        val t = n.rang((if (o.accueil) ImageView(n).apply { setImageResource(R.drawable.logo) } else n.vignetteSite(o.url, o.titre, 18)).lp(18.dp, 18.dp, g = 10.dp, dr = 8.dp), n.txt(o.nom, 13.5f, Theme.BLANC, true, 1).lp(0, -2, 1f), n.icone(P.FERME, "Fermer ${o.nom}", Theme.GRIS, 40, 18f) { ferme() }.lp(40.dp, 40.dp))
        val c = n.col(t.lp(-1, 40.dp), img.lp(-1, 190.dp)).apply { background = onde(boite(if (o.prive) 0xFF1A1A24.toInt() else Theme.t.b1, 18, if (la) Theme.t.c else Theme.voile(Theme.t.c, 30), 2), 18); setPadding(4.dp, 2.dp, 4.dp, 4.dp); contentDescription = o.nom; setOnClickListener { f() } }
        glisse(c, ferme); return FrameLayout(n).apply { setPadding(6.dp, 6.dp, 6.dp, 6.dp); addView(c, -1, -2) }
    }
    private fun glisse(v: View, f: () -> Unit) { var x0 = 0f; var y0 = 0f; var tire = false; v.setOnTouchListener { w, e -> when (e.actionMasked) { MotionEvent.ACTION_DOWN -> { x0 = e.rawX; y0 = e.rawY; tire = false; false }
        MotionEvent.ACTION_MOVE -> { val d = e.rawX - x0; if (!tire && Math.abs(d) > 14.dp && Math.abs(d) > Math.abs(e.rawY - y0) * 1.5) { tire = true; w.parent.requestDisallowInterceptTouchEvent(true); w.isPressed = false; val c = MotionEvent.obtain(e); c.action = MotionEvent.ACTION_CANCEL; w.onTouchEvent(c); c.recycle() }; if (tire) { w.translationX = d; w.alpha = 1 - minOf(.8f, Math.abs(d) / w.width) }; tire }
        MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> { if (tire) { if (Math.abs(e.rawX - x0) > w.width * .4f && e.actionMasked == MotionEvent.ACTION_UP) f() else w.animate().translationX(0f).alpha(1f).setDuration(150).start(); true } else false } else -> false } } }

    /* ---- historique ---- */
    fun historique(n: Navigateur) {
        val corps = FrameLayout(n); val q = EditText(n).apply { hint = "Rechercher dans l’historique"; setHintTextColor(Theme.GRIS); setTextColor(Theme.BLANC); textSize = 16f; isSingleLine = true; background = boite(Theme.t.b2, 99); setPadding(20.dp, 0, 20.dp, 0) }; lateinit var a: Liste<Any>; lateinit var rec: RecyclerView
        fun lis() { val t = q.text.toString(); fond { val l = Donnees.histo(t, 1500); ui { val o = ArrayList<Any>(); var j = ""; l.forEach { if (t == "") { val k = jour(it.quand); if (k != j) { j = k; o.add(k) } }; o.add(it) }; a.pose(o); corps.vide(); corps.addView(if (o.isEmpty()) rien(n, P.HISTO, if (t == "") "Rien ici pour l’instant" else "Aucune page trouvée", if (t == "") "Les pages que tu visites s’affichent ici, celles de tes ordinateurs aussi." else "Essaie un autre mot.") else rec, -1, -1) } } }
        a = Liste(emptyList()) { x -> if (x is Visite) n.ligneSite(x.url, x.titre.ifBlank { Adresse.court(x.url) }, heure(x.quand) + " · " + Adresse.hote(x.url), n.icone(P.FERME, "Retirer de l’historique", Theme.GRIS, 48, 18f) { Compte.oublieVisite(x.url); a.pose(a.l.filter { it !== x }) }) { n.pages.toutFerme(); Onglets.ouvre(x.url) }.apply { setOnLongClickListener { n.menuLien(x.url, x.titre, null); true } } else n.txt(x as String, 14.5f, Theme.t.c, true).marge(20.dp, 14.dp) }
        rec = recycle(n, a); q.addTextChangedListener(apres { lis() }); n.pages.page("Historique", n.col(q.lp(-1, 46.dp, g = 14.dp, dr = 14.dp, d = 4.dp, b = 6.dp), corps.lp(-1, 0, 1f)), listOf(n.icone(P.POUBELLE, "Effacer des données", t = 48) { ReglagesVue.efface(n) { lis() } })); lis()
    }
    fun apres(f: () -> Unit) = object : android.text.TextWatcher { override fun afterTextChanged(s: android.text.Editable?) = f(); override fun beforeTextChanged(s: CharSequence?, a: Int, b: Int, c: Int) {}; override fun onTextChanged(s: CharSequence?, a: Int, b: Int, c: Int) {} }

    /* ---- favoris ---- */
    fun favoris(n: Navigateur, dossier: String? = null, nom: String = "Favoris") {
        lateinit var a: Liste<Any>; val corps = FrameLayout(n); lateinit var rec: RecyclerView
        fun lis() { val l: List<Any> = if (dossier == null) Favoris.racines.filter { it.first == Favoris.TEL || Favoris.dans(it.first).isNotEmpty() } else Favoris.dans(dossier); a.pose(l); corps.vide(); corps.addView(if (l.isEmpty()) rien(n, P.ETOILE, "Ce dossier est vide", "Appuie sur l’étoile du menu pour garder une page.") else rec, -1, -1) }
        a = Liste(emptyList()) { x -> when (x) { is Pair<*, *> -> n.ligneIcone(P.DOSSIER, x.second as String, null, Favoris.dans(x.first as String).size.let { if (it > 1) "$it favoris" else "$it favori" }, Theme.t.c) { favoris(n, x.first as String, x.second as String) }
            is Favoris.Fav -> { val plus = n.icone(P.MENU, "Options", Theme.GRIS, 48, 22f) { n.feuille(x.titre.ifBlank { x.url }, if (x.dossier) null else Adresse.court(x.url), (if (x.dossier) emptyList() else listOf(Navigateur.Choix(P.PLUS, "Ouvrir dans un nouvel onglet") { n.pages.toutFerme(); Onglets.neuf(false, x.url) }, Navigateur.Choix(P.MASQUE, "Ouvrir en navigation privée") { n.pages.toutFerme(); Onglets.neuf(true, x.url) })) + listOf(Navigateur.Choix(P.CRAYON, "Modifier") { edite(n, x) { lis() } }, Navigateur.Choix(P.POUBELLE, "Supprimer", true) { val va = { Favoris.retire(x.id); lis() }; if (x.dossier && Favoris.dans(x.id).isNotEmpty()) n.feuille("Supprimer « ${x.titre} » ?", "Tout ce qu’il contient sera supprimé, sur tes ordinateurs aussi.", listOf(Navigateur.Choix(P.POUBELLE, "Supprimer le dossier", true) { va() })) else va() })) }
                if (x.dossier) n.ligneIcone(P.DOSSIER, x.titre.ifBlank { "Dossier" }, plus, null, Theme.t.c) { favoris(n, x.id, x.titre) } else n.ligneSite(x.url, x.titre.ifBlank { Adresse.court(x.url) }, Adresse.court(x.url), plus) { n.pages.toutFerme(); Onglets.ouvre(x.url) } }
            else -> View(n) } }
        rec = recycle(n, a); val maj = { lis() }; Compte.change.add(maj); n.pages.page(nom, corps, if (dossier == null) emptyList() else listOf(n.icone(P.PLUS, "Nouveau dossier", t = 48) { demande(n, "Nouveau dossier", "Nom", "") { if (it.isNotBlank()) { Favoris.dossier(it, dossier); lis() } } })) { Compte.change.remove(maj) }; lis()
    }
    fun demande(n: Navigateur, titre: String, indice: String, v: String, f: (String) -> Unit) { val e = champ(n, indice, v); lateinit var d: android.app.Dialog; d = n.feuille(titre, null, emptyList(), n.col(e.lp(d = 10.dp, b = 14.dp), n.bouton("OK") { d.setOnCancelListener(null); d.dismiss(); f(e.text.toString().trim()) }.lp()).marge(20.dp, 0)); e.requestFocus(); e.postDelayed({ n.clavier(true, e) }, 200) }
    fun champ(n: Navigateur, indice: String, v: String, type: Int = InputType.TYPE_CLASS_TEXT) = EditText(n).apply { hint = indice; setText(v); inputType = type; setTextColor(Theme.BLANC); setHintTextColor(Theme.GRIS); textSize = 16f; background = boite(Theme.t.b0, 14, Theme.voile(Theme.t.c, 90)); marge(16.dp, 12.dp); minHeight = 50.dp; setSelectAllOnFocus(true) }
    fun edite(n: Navigateur, x: Favoris.Fav, fini: () -> Unit = {}) {
        val t = champ(n, "Nom", x.titre); val u = champ(n, "Adresse", x.url, InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI); val l = Favoris.dossiers().filter { it.first != x.id }; val p = Favoris.parent(x.id)
        val s = Spinner(n).apply { adapter = object : ArrayAdapter<String>(n, android.R.layout.simple_spinner_dropdown_item, l.map { it.second }) { override fun getView(i: Int, v: View?, g: ViewGroup) = n.txt(getItem(i)!!, 16f, Theme.BLANC).marge(16.dp, 14.dp) }; setSelection(maxOf(0, l.indexOfFirst { it.first == p })); background = boite(Theme.t.b0, 14, Theme.voile(Theme.t.c, 90)); setPopupBackgroundDrawable(boite(Theme.t.b2, 14)) }
        lateinit var d: android.app.Dialog; val c = n.col(t.lp(d = 10.dp)).apply { if (!x.dossier) addView(u.lp(d = 10.dp)); addView(n.txt("Dossier", 14f, Theme.GRIS).lp(d = 14.dp, b = 6.dp)); addView(s.lp()); addView(n.rang(n.bouton("Enregistrer") { d.dismiss(); val a = u.text.toString().trim(); Favoris.change(x.id, t.text.toString().trim(), if (x.dossier) "" else if (a == x.url) a else Adresse.de(a), l.getOrNull(s.selectedItemPosition)?.first); fini() }.lp(0, -2, 1f), n.bouton("Supprimer", false) { d.dismiss(); Favoris.retire(x.id); n.dis("Retiré des favoris."); fini() }.lp(0, -2, 1f, g = 10.dp)).lp(d = 18.dp)) }.marge(20.dp, 0); d = n.feuille(if (x.dossier) "Modifier le dossier" else "Modifier le favori", null, emptyList(), c)
    }

    /* ---- onglets des ordinateurs, téléchargements ---- */
    fun appareils(n: Navigateur) {
        val corps = FrameLayout(n); val a = Liste(emptyList<Triple<String, String, String>>()) { x -> n.ligneSite(x.first, x.second, (if (x.third != "") x.third + " · " else "") + Adresse.court(x.first)) { n.pages.toutFerme(); Onglets.ouvre(x.first) }.apply { setOnLongClickListener { n.menuLien(x.first, x.second, null); true } } }; val rec = recycle(n, a)
        val lis = { a.pose(Compte.appareils.reversed()); corps.vide(); corps.addView(if (Compte.moi == null) n.col(rien(n, P.ORDI, "Tes ordinateurs, ici aussi", "Relie ton Foxcyan ID pour retrouver les onglets ouverts dans MySurf sur ton PC."), n.bouton("Se connecter") { n.pages.toutFerme(); Compte.connexion() }.lp(-2, -2, f = Gravity.CENTER_HORIZONTAL), g = Gravity.CENTER) else if (a.l.isEmpty()) rien(n, P.ORDI, "Aucun onglet ouvert", "Les pages ouvertes dans MySurf sur ton PC arrivent ici.") else rec, -1, -1) }
        Compte.change.add(lis); n.pages.page("Sur tes ordinateurs", corps, listOf(n.icone(P.RECHARGE, "Actualiser", t = 48) { Compte.synchro { n.dis("À jour.") } })) { Compte.change.remove(lis) }; lis()
    }
    fun telechargements(n: Navigateur) {
        val corps = n.col(); fun lis() { corps.vide(); Fichiers.encours.toList().forEach { e -> corps.addView(n.ligneIcone(P.BAS, e.nom, n.icone(P.FERME, "Annuler", Theme.GRIS, 48, 18f) { e.stop = true }, taille(e.fait) + if (e.total > 0) " sur ${taille(e.total)}" else "", Theme.t.c) { }); corps.addView(ProgressBar(n, null, android.R.attr.progressBarStyleHorizontal).apply { max = 100; isIndeterminate = e.total <= 0; progress = if (e.total > 0) (e.fait * 100 / e.total).toInt() else 0; progressTintList = android.content.res.ColorStateList.valueOf(Theme.t.c) }.lp(-1, 6.dp, g = 60.dp, dr = 20.dp)) }
            val l = Donnees.telechs(); l.forEach { x -> val u = android.net.Uri.parse(x.uri); corps.addView(n.ligneIcone(P.BAS, x.nom, n.icone(P.MENU, "Options", Theme.GRIS, 48, 22f) { n.feuille(x.nom, null, listOf(Navigateur.Choix(P.PARTAGE, "Partager") { runCatching { n.startActivity(Intent.createChooser(Intent(Intent.ACTION_SEND).setType(x.type).putExtra(Intent.EXTRA_STREAM, u).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION), "Partager")) } }) + (if (Compte.moi != null) listOf(Navigateur.Choix(P.NUAGE, "Copier dans MyCloud") { n.dis("Envoi vers MyCloud…"); fond { try { n.contentResolver.openInputStream(u)!!.use { Compte.versCloud(x.nom, it) { } }; ui { n.dis("« ${x.nom} » est dans MyCloud.") } } catch (e: Throwable) { ui { n.dis(e.message ?: "Envoi impossible.") } } } }) else emptyList()) + listOf(Navigateur.Choix(P.FERME, "Retirer de la liste") { Donnees.oublieTelech(x.id); lis() }, Navigateur.Choix(P.POUBELLE, "Supprimer le fichier", true) { runCatching { n.contentResolver.delete(u, null, null) }; Donnees.oublieTelech(x.id); lis() })) }, taille(x.taille) + " · " + jour(x.quand)) { if (!Fichiers.ouvre(n, u, x.type)) n.dis("Aucune application ne sait ouvrir ce fichier.") }) }
            if (corps.childCount == 0) corps.addView(rien(n, P.BAS, "Aucun téléchargement", "Tes fichiers arrivent dans le dossier Téléchargements du téléphone, ou dans MyCloud.").lp(d = 60.dp)) }
        val maj = { lis() }; Fichiers.change.add(maj); n.pages.page("Téléchargements", ScrollView(n).apply { addView(corps) }) { Fichiers.change.remove(maj) }; lis()
    }
}

/** Le menu à trois points. */
object MenuVue {
    fun montre(n: Navigateur, ancre: View) {
        val o = Onglets.actif ?: return; val web = !o.accueil; val c = n.col().marge(0, 8.dp); lateinit var p: PopupWindow; val f = { g: () -> Unit -> { _: View -> p.dismiss(); g() } }
        fun ic(i: String, d: String, on: Boolean, co: Int = Theme.BLANC, g: () -> Unit) = n.icone(i, d, if (on) co else Theme.voile(Theme.GRIS, 90), 44, 23f, f(g)).apply { isEnabled = on }.lp(0, 48.dp, 1f)
        val fav = web && Favoris.de(o.url) != null
        c.addView(n.rang(ic(P.AVANT, "Avancer", web && o.avance || !web && o.url != "") { if (o.accueil) { o.accueil = false; n.montre() } else o.session?.goForward() }, ic(if (fav) P.ETOILE else P.ETOILE_VIDE, if (fav) "Modifier le favori" else "Ajouter aux favoris", web, if (fav) Theme.t.c else Theme.BLANC) { n.etoile() }, ic(P.BAS, "Garder la page en PDF", web) { pdf(n, o) }, ic(P.INFO, "Informations sur le site", web) { InfoSite.montre(n) }, ic(P.RECHARGE, "Recharger", web) { n.recharge() }).marge(6.dp, 0))
        fun trait() = c.addView(View(n).apply { setBackgroundColor(Theme.voile(Theme.t.c, 40)) }.lp(-1, 1, d = 5.dp, b = 5.dp))
        fun l(i: String, t: String, bout: View? = null, g: () -> Unit) = c.addView(n.rang(ImageView(n).apply { setImageDrawable(P.d(i, Theme.t.c, 22f)) }.lp(22.dp, 22.dp, dr = 18.dp), n.txt(t, 16f, Theme.BLANC, lignes = 1).lp(0, -2, 1f)).apply { if (bout != null) addView(bout); setPadding(20.dp, 0, 16.dp, 0); minimumHeight = 48.dp; background = onde(null, 0); setOnClickListener(f(g)) }.lp())
        trait(); l(P.PLUS, "Nouvel onglet") { Onglets.neuf(false) }; l(P.MASQUE, "Nouvel onglet privé") { Onglets.neuf(true) }; trait()
        l(P.HISTO, "Historique") { ListesVue.historique(n) }; l(P.BAS, "Téléchargements") { ListesVue.telechargements(n) }; l(P.ETOILE, "Favoris") { ListesVue.favoris(n) }; l(P.ORDI, "Sur tes ordinateurs") { ListesVue.appareils(n) }
        if (web) { trait(); l(P.PARTAGE, "Partager") { n.partage(o.url, o.titre) }; if (Compte.moi != null && !o.prive) l(P.ORDI, "Envoyer sur mes ordinateurs") { Compte.envoieOnglet(o.url, o.nom) { n.dis(it) } }; l(P.LOUPE, "Rechercher sur la page") { n.chercheDansPage() }; l(P.TRAD, if (o.traduit) "Revoir la page d’origine" else "Traduire en français") { n.traduis() }; l(P.PLACE, "Ajouter à l’écran d’accueil") { n.raccourci() }
            l(P.ORDI, "Version ordinateur", n.interr(o.ordi) { v -> p.dismiss(); ordi(o, v) }) { ordi(o, !o.ordi) } }
        trait(); l(P.BOUCLIER, "MyBlock") { ReglagesVue.blocage(n) }; l(P.COMPTE, Compte.moi?.optString("nom") ?: "Foxcyan ID") { ReglagesVue.compte(n) }; l(P.REGLAGE, "Paramètres") { ReglagesVue.tout(n) }
        val s = ScrollView(n).apply { addView(c); background = boite(Theme.t.b1, 20, Theme.voile(Theme.t.c, 70)); clipToOutline = true }; p = PopupWindow(s, 296.dp, -2, true).apply { elevation = 16f; animationStyle = android.R.style.Animation_Dialog; isOutsideTouchable = true }
        val h = n.racine.height - n.racine.paddingBottom - n.racine.paddingTop - 12.dp; s.measure(View.MeasureSpec.makeMeasureSpec(296.dp, View.MeasureSpec.EXACTLY), 0); if (s.measuredHeight > h) p.height = h; p.showAtLocation(n.racine, Gravity.TOP or Gravity.END, 6.dp, n.racine.paddingTop + 6.dp)
    }
    private fun ordi(o: Onglet, v: Boolean) { o.ordi = v; o.session?.let { it.settings.userAgentMode = if (v) GeckoSessionSettings.USER_AGENT_MODE_DESKTOP else GeckoSessionSettings.USER_AGENT_MODE_MOBILE; it.settings.viewportMode = if (v) GeckoSessionSettings.VIEWPORT_MODE_DESKTOP else GeckoSessionSettings.VIEWPORT_MODE_MOBILE; it.reload() }; Onglets.garde() }
    private fun pdf(n: Navigateur, o: Onglet) { val s = o.session ?: return; s.saveAsPdf().accept({ i -> if (i != null) ui { val nom = o.nom.replace(Regex("[\\\\/:*?\"<>|]"), " ").trim().take(80).ifBlank { "page" } + ".pdf"; n.enleve(WebResponse.Builder(o.url).statusCode(200).header("content-type", "application/pdf").header("content-disposition", "attachment; filename=\"" + nom.replace(Regex("[^\\x20-\\x7e]"), "_") + "\"").body(i).build(), o) } }, { ui { n.dis("Cette page ne peut pas être gardée en PDF.") } }) }
}

/** La fiche du site : connexion, MyBlock, données. */
object InfoSite {
    fun montre(n: Navigateur) {
        val o = Onglets.actif ?: return; if (o.accueil) return n.ouvreSaisie(); val c = n.col(); val h = Adresse.hote(o.url); val b = n.col(); c.addView(n.ligneIcone(if (o.sur) P.CADENAS else P.ALERTE, if (o.sur) "La connexion est sûre" else "La connexion n’est pas sûre", null, if (o.sur) "Ce que tu écris ici est chiffré jusqu’au site." else "N’écris ni mot de passe, ni numéro de carte sur ce site.", if (o.sur) Theme.t.c else Theme.ROUGE) { }); c.addView(b)
        fun lis() { Blocage.demande(JSONObject().put("a", "etat")) { r -> b.vide(); if (r.optBoolean("foxcyan")) b.addView(n.ligneIcone(P.BOUCLIER, "Aucune publicité ici", null, "C’est un site Foxcyan.", Theme.t.c) { }) else if (r.optString("h") != "") { val s = r.optBoolean("site"); val a = r.optBoolean("actif"); val change = { v: Boolean -> Blocage.demande(JSONObject().put("a", "site").put("h", r.optString("h")).put("on", v)) { o.session?.reload(); lis() } }
            b.addView(n.ligneIcone(if (a && s) P.BOUCLIER else P.BOUCLIER_NON, "Bloquer sur ce site", n.interr(a && s) { change(it) }.apply { isEnabled = a }, r.optInt("n").let { if (!a) "MyBlock est éteint partout." else if (it > 1) "$it pubs et traqueurs arrêtés sur cette page" else "$it pub ou traqueur arrêté sur cette page" }, Theme.t.c) { if (a) change(!s) }) } } }
        lis(); n.feuille(h, null, listOf(Navigateur.Choix(P.COPIE, "Copier l’adresse") { n.copie(o.url) }, Navigateur.Choix(P.POUBELLE, "Effacer les données de ce site", true) { Moteur.r.storageController.clearDataFromBaseDomain(h.split('.').takeLast(if (Regex("\\.(co|com|gouv|org|net)\\.[a-z]{2}$").containsMatchIn(h)) 3 else 2).joinToString("."), StorageController.ClearFlags.SITE_DATA or StorageController.ClearFlags.ALL_CACHES).accept({ ui { o.session?.reload(); n.dis("Les données de $h sont effacées.") } }, { }) }), c)
    }
}
