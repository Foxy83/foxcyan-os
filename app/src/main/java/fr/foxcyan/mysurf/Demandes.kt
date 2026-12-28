package fr.foxcyan.mysurf

import android.app.AlertDialog
import android.app.DatePickerDialog
import android.app.TimePickerDialog
import android.content.Intent
import android.net.Uri
import android.provider.MediaStore
import android.text.InputType
import android.view.View
import android.widget.*
import androidx.core.content.FileProvider
import org.mozilla.geckoview.*
import org.mozilla.geckoview.GeckoSession.PromptDelegate
import org.mozilla.geckoview.GeckoSession.PermissionDelegate
import java.io.File
import java.util.*

private typealias Rep = GeckoResult<PromptDelegate.PromptResponse>
/** Boîtes de dialogue, listes, dates, fichiers et mots de passe demandés par les pages. */
class Demandes(private val n: Navigateur, private val o: Onglet) : PromptDelegate {
    private fun boite(p: PromptDelegate.BasePrompt, titre: String?, message: String?, vue: View? = null, ok: String = "OK", non: String? = null, surNon: (() -> PromptDelegate.PromptResponse)? = null, surOk: () -> PromptDelegate.PromptResponse): Rep {
        val r = Rep(); var fini = false; val rend = { x: PromptDelegate.PromptResponse -> if (!fini) { fini = true; r.complete(x) } }; if (n.isFinishing) { r.complete(p.dismiss()); return r }
        AlertDialog.Builder(n).setTitle(titre?.takeIf { it.isNotBlank() } ?: Adresse.hote(o.url)).setMessage(message?.take(2000)).apply { if (vue != null) setView(FrameLayout(n).apply { setPadding(22.dp, 8.dp, 22.dp, 0); addView(vue) }) }.setPositiveButton(ok) { _, _ -> rend(surOk()) }.apply { if (non != null) setNegativeButton(non) { _, _ -> rend(surNon?.invoke() ?: p.dismiss()) } }.setOnDismissListener { rend(p.dismiss()) }.show(); return r
    }
    override fun onAlertPrompt(s: GeckoSession, p: PromptDelegate.AlertPrompt): Rep? = boite(p, p.title, p.message) { p.dismiss() }
    override fun onButtonPrompt(s: GeckoSession, p: PromptDelegate.ButtonPrompt): Rep? = boite(p, p.title, p.message, null, "OK", "Annuler", { p.confirm(PromptDelegate.ButtonPrompt.Type.NEGATIVE) }) { p.confirm(PromptDelegate.ButtonPrompt.Type.POSITIVE) }
    override fun onTextPrompt(s: GeckoSession, p: PromptDelegate.TextPrompt): Rep? { val e = ListesVue.champ(n, "", p.defaultValue ?: ""); return boite(p, p.title, p.message, e, "OK", "Annuler") { p.confirm(e.text.toString()) } }
    override fun onAuthPrompt(s: GeckoSession, p: PromptDelegate.AuthPrompt): Rep? { val u = ListesVue.champ(n, "Identifiant", p.authOptions.username ?: ""); val m = ListesVue.champ(n, "Mot de passe", p.authOptions.password ?: "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD); val seul = p.authOptions.flags and PromptDelegate.AuthPrompt.AuthOptions.Flags.ONLY_PASSWORD != 0; return boite(p, "Connexion demandée", p.message ?: Adresse.hote(p.authOptions.uri ?: ""), n.col().apply { if (!seul) addView(u.lp(b = 10.dp)); addView(m.lp()) }, "Se connecter", "Annuler") { if (seul) p.confirm(m.text.toString()) else p.confirm(u.text.toString(), m.text.toString()) } }
    override fun onBeforeUnloadPrompt(s: GeckoSession, p: PromptDelegate.BeforeUnloadPrompt): Rep? = boite(p, "Quitter cette page ?", "Ce que tu as écrit ne sera pas gardé.", null, "Quitter", "Rester", { p.confirm(AllowOrDeny.DENY) }) { p.confirm(AllowOrDeny.ALLOW) }
    override fun onRepostConfirmPrompt(s: GeckoSession, p: PromptDelegate.RepostConfirmPrompt): Rep? = boite(p, "Envoyer le formulaire à nouveau ?", "Recharger cette page renvoie ce que tu avais rempli.", null, "Renvoyer", "Annuler", { p.confirm(AllowOrDeny.DENY) }) { p.confirm(AllowOrDeny.ALLOW) }
    override fun onPopupPrompt(s: GeckoSession, p: PromptDelegate.PopupPrompt): Rep? { val u = p.targetUri; n.dis("Une fenêtre a été bloquée.", if (u != null) "Ouvrir" else null) { if (u != null) Onglets.neuf(o.prive, u, o) }; return Rep.fromValue(p.confirm(AllowOrDeny.DENY)) }
    override fun onSharePrompt(s: GeckoSession, p: PromptDelegate.SharePrompt): Rep? = try { n.partage(listOfNotNull(p.text, p.uri).filter { it.isNotBlank() }.joinToString("\n"), p.title ?: ""); Rep.fromValue(p.confirm(PromptDelegate.SharePrompt.Result.SUCCESS)) } catch (e: Exception) { Rep.fromValue(p.confirm(PromptDelegate.SharePrompt.Result.FAILURE)) }

    override fun onChoicePrompt(s: GeckoSession, p: PromptDelegate.ChoicePrompt): Rep? {
        val r = Rep(); val l = ArrayList<Pair<PromptDelegate.ChoicePrompt.Choice, Boolean>>(); fun va(a: Array<PromptDelegate.ChoicePrompt.Choice>) { for (x in a) { val g = x.items; if (g != null) { l.add(x to true); va(g) } else if (!x.separator) l.add(x to false) } }; va(p.choices)
        val plus = p.type == PromptDelegate.ChoicePrompt.Type.MULTIPLE; val pris = l.filter { !it.second && it.first.selected }.map { it.first }.toMutableSet(); lateinit var d: AlertDialog; val lv = ListView(n).apply { divider = null }
        lv.adapter = object : BaseAdapter() { override fun getCount() = l.size; override fun getItem(i: Int) = l[i]; override fun getItemId(i: Int) = i.toLong(); override fun isEnabled(i: Int) = !l[i].second && !l[i].first.disabled
            override fun getView(i: Int, v: View?, g: android.view.ViewGroup?): View { val (x, t) = l[i]; return n.rang(n.txt(x.label, if (t) 14f else 16.5f, if (t) Theme.t.c else if (x.disabled) Theme.voile(Theme.GRIS, 130) else Theme.BLANC, t).lp(0, -2, 1f), ImageView(n).apply { if (x in pris) setImageDrawable(P.d(P.COCHE, Theme.t.c)) }).apply { marge(24.dp, 12.dp); minimumHeight = 50.dp } } }
        lv.setOnItemClickListener { _, _, i, _ -> val x = l[i].first; if (plus) { if (!pris.remove(x)) pris.add(x); (lv.adapter as BaseAdapter).notifyDataSetChanged() } else { r.complete(p.confirm(x)); d.setOnDismissListener(null); d.dismiss() } }
        d = AlertDialog.Builder(n).setView(lv).apply { if (!p.title.isNullOrBlank()) setTitle(p.title); if (plus) setPositiveButton("OK") { x, _ -> (x as AlertDialog).setOnDismissListener(null); r.complete(p.confirm(pris.toTypedArray())) } }.create(); d.setOnDismissListener { r.complete(p.dismiss()) }; d.show(); val k = l.indexOfFirst { it.first in pris }; if (k > 3) lv.setSelection(k - 2); return r
    }
    override fun onColorPrompt(s: GeckoSession, p: PromptDelegate.ColorPrompt): Rep? {
        val c = IntArray(3); val v0 = runCatching { android.graphics.Color.parseColor(p.defaultValue) }.getOrDefault(Theme.t.c); c[0] = v0 shr 16 and 255; c[1] = v0 shr 8 and 255; c[2] = v0 and 255; val vu = View(n); val f = { vu.background = boite(android.graphics.Color.rgb(c[0], c[1], c[2]), 14) }; f()
        val v = n.col(vu.lp(-1, 60.dp, b = 12.dp)).apply { listOf("Rouge", "Vert", "Bleu").forEachIndexed { i, t -> addView(n.txt(t, 14f, Theme.GRIS)); addView(SeekBar(n).apply { max = 255; progress = c[i]; progressTintList = android.content.res.ColorStateList.valueOf(Theme.t.c); thumbTintList = progressTintList; setOnSeekBarChangeListener(object : SeekBar.OnSeekBarChangeListener { override fun onProgressChanged(b: SeekBar?, x: Int, u: Boolean) { c[i] = x; f() }; override fun onStartTrackingTouch(b: SeekBar?) {}; override fun onStopTrackingTouch(b: SeekBar?) {} }) }.lp(-1, 40.dp)) } }
        return boite(p, "Choisir une couleur", null, v, "OK", "Annuler") { p.confirm(String.format("#%02x%02x%02x", c[0], c[1], c[2])) }
    }
    override fun onDateTimePrompt(s: GeckoSession, p: PromptDelegate.DateTimePrompt): Rep? {
        val r = Rep(); val c = Calendar.getInstance(); val v = p.defaultValue ?: ""; Regex("(\\d{4})-(\\d{2})(?:-(\\d{2}))?").find(v)?.let { m -> c.set(m.groupValues[1].toInt(), m.groupValues[2].toInt() - 1, m.groupValues[3].toIntOrNull() ?: 1) }; Regex("(\\d{2}):(\\d{2})").find(v)?.let { m -> c.set(Calendar.HOUR_OF_DAY, m.groupValues[1].toInt()); c.set(Calendar.MINUTE, m.groupValues[2].toInt()) }
        var fini = false; val rend = { x: PromptDelegate.PromptResponse -> if (!fini) { fini = true; r.complete(x) } }; fun h(d: String) = TimePickerDialog(n, { _, a, b -> rend(p.confirm(d + String.format("%02d:%02d", a, b))) }, c.get(Calendar.HOUR_OF_DAY), c.get(Calendar.MINUTE), true).apply { setOnDismissListener { rend(p.dismiss()) } }.show()
        if (p.type == PromptDelegate.DateTimePrompt.Type.TIME) h("") else DatePickerDialog(n, { _, a, m, j -> val d = String.format("%04d-%02d-%02d", a, m + 1, j); when (p.type) { PromptDelegate.DateTimePrompt.Type.MONTH -> rend(p.confirm(d.take(7))); PromptDelegate.DateTimePrompt.Type.WEEK -> { val l = java.time.LocalDate.of(a, m + 1, j); rend(p.confirm(String.format("%04d-W%02d", l.get(java.time.temporal.IsoFields.WEEK_BASED_YEAR), l.get(java.time.temporal.IsoFields.WEEK_OF_WEEK_BASED_YEAR)))) }; PromptDelegate.DateTimePrompt.Type.DATETIME_LOCAL -> h(d + "T"); else -> rend(p.confirm(d)) } }, c.get(Calendar.YEAR), c.get(Calendar.MONTH), c.get(Calendar.DAY_OF_MONTH)).apply { setOnCancelListener { rend(p.dismiss()) } }.show(); return r
    }
    override fun onFilePrompt(s: GeckoSession, p: PromptDelegate.FilePrompt): Rep? {
        val r = Rep(); val types = (p.mimeTypes ?: emptyArray()).map { if (it.startsWith(".")) android.webkit.MimeTypeMap.getSingleton().getMimeTypeFromExtension(it.drop(1)) ?: "" else it }.filter { it.contains('/') }; val plus = p.type == PromptDelegate.FilePrompt.Type.MULTIPLE
        val i = Intent(Intent.ACTION_GET_CONTENT).addCategory(Intent.CATEGORY_OPENABLE).setType(if (types.size == 1) types[0] else "*/*").putExtra(Intent.EXTRA_ALLOW_MULTIPLE, plus).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION); if (types.size > 1) i.putExtra(Intent.EXTRA_MIME_TYPES, types.toTypedArray())
        val image = types.any { it.startsWith("image/") }; val lance = { photo: Uri? -> n.fichier?.invoke(0, null); n.fichier = { c, d -> val l = ArrayList<Uri>(); if (c == android.app.Activity.RESULT_OK) { d?.clipData?.let { x -> for (k in 0 until x.itemCount) l.add(x.getItemAt(k).uri) }; if (l.isEmpty()) d?.data?.let { l.add(it) }; if (l.isEmpty() && photo != null) l.add(photo) }; r.complete(if (l.isEmpty()) p.dismiss() else if (plus) p.confirm(n, l.toTypedArray()) else p.confirm(n, l[0])) }
            val ch = Intent.createChooser(i, "Choisir un fichier"); if (photo != null) ch.putExtra(Intent.EXTRA_INITIAL_INTENTS, arrayOf(Intent(MediaStore.ACTION_IMAGE_CAPTURE).putExtra(MediaStore.EXTRA_OUTPUT, photo).addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION).apply { clipData = android.content.ClipData.newRawUri("", photo) })); try { n.startActivityForResult(ch, 12) } catch (e: Exception) { n.fichier = null; r.complete(p.dismiss()) } }
        if (image) n.droits(arrayOf(android.Manifest.permission.CAMERA)) { ok -> lance(if (ok) FileProvider.getUriForFile(n, "fr.foxcyan.mysurf.fichiers", File(File(n.cacheDir, "partage").apply { mkdirs() }, "photo-${System.currentTimeMillis()}.jpg").apply { createNewFile() }) else null) } else lance(null); return r
    }

    /* mots de passe : MyVault */
    override fun onLoginSelect(s: GeckoSession, p: PromptDelegate.AutocompleteRequest<Autocomplete.LoginSelectOption>): Rep? {
        val r = Rep(); val h = Adresse.hote(o.url); val l = p.options.filter { Adresse.hote(it.value.origin) == h }.ifEmpty { p.options.toList() }; if (l.isEmpty()) return Rep.fromValue(p.dismiss())
        n.feuille("Remplir avec MyVault", h, l.distinctBy { it.value.username }.take(12).map { x -> Navigateur.Choix(P.COMPTE, x.value.username.ifBlank { "Sans identifiant" }) { r.complete(p.confirm(x)) } }) { r.complete(p.dismiss()) }; return r
    }
    override fun onLoginSave(s: GeckoSession, p: PromptDelegate.AutocompleteRequest<Autocomplete.LoginSaveOption>): Rep? {
        val x = p.options.firstOrNull() ?: return Rep.fromValue(p.dismiss()); if (o.prive || Coffre.etat != "ouvert" || Adresse.hote(x.value.origin).let { it == "vault.foxcyan.fr" || it == "account.foxcyan.fr" }) return Rep.fromValue(p.dismiss()); val r = Rep(); val c = Coffre.connu(x.value)
        n.feuille(if (c) "Mettre à jour le mot de passe ?" else "Garder ce mot de passe ?", x.value.username.ifBlank { "Sans identifiant" } + " sur " + Adresse.hote(x.value.origin), listOf(Navigateur.Choix(P.COFFRE, if (c) "Mettre à jour dans MyVault" else "Garder dans MyVault") { r.complete(p.confirm(x)) }, Navigateur.Choix(P.FERME, "Pas maintenant") { r.complete(p.dismiss()) })) { r.complete(p.dismiss()) }; return r
    }
}

/** Position, caméra, micro, notifications : toujours demandé, site par site. */
class Autorisations(private val n: Navigateur, private val o: Onglet) : PermissionDelegate {
    override fun onAndroidPermissionsRequest(s: GeckoSession, l: Array<String>?, c: PermissionDelegate.Callback) { if (l == null) return c.reject(); n.droits(l) { if (it) c.grant() else c.reject() } }
    override fun onContentPermissionRequest(s: GeckoSession, p: PermissionDelegate.ContentPermission): GeckoResult<Int>? {
        val A = PermissionDelegate.ContentPermission.VALUE_ALLOW; val D = PermissionDelegate.ContentPermission.VALUE_DENY; val h = Adresse.hote(p.uri)
        val (i, t) = when (p.permission) { PermissionDelegate.PERMISSION_GEOLOCATION -> P.PLACE to "connaître ta position"; PermissionDelegate.PERMISSION_DESKTOP_NOTIFICATION -> P.INFO to "t’envoyer des notifications"; PermissionDelegate.PERMISSION_MEDIA_KEY_SYSTEM_ACCESS -> P.CADENAS to "lire une vidéo protégée"; PermissionDelegate.PERMISSION_STORAGE_ACCESS -> P.INFO to "utiliser les cookies de ${Adresse.hote(p.thirdPartyOrigin ?: "")}"; PermissionDelegate.PERMISSION_LOCAL_NETWORK_ACCESS, PermissionDelegate.PERMISSION_LOCAL_DEVICE_ACCESS -> P.ORDI to "accéder aux appareils de ton réseau"; PermissionDelegate.PERMISSION_AUTOPLAY_INAUDIBLE, PermissionDelegate.PERMISSION_PERSISTENT_STORAGE -> return GeckoResult.fromValue(A); PermissionDelegate.PERMISSION_AUTOPLAY_AUDIBLE -> return GeckoResult.fromValue(if (h.endsWith("foxcyan.fr")) A else D); else -> return GeckoResult.fromValue(D) }
        if (Onglets.actif !== o) return GeckoResult.fromValue(PermissionDelegate.ContentPermission.VALUE_PROMPT); val r = GeckoResult<Int>(); n.feuille("$h veut $t", null, listOf(Navigateur.Choix(i, "Autoriser") { if (p.permission == PermissionDelegate.PERMISSION_DESKTOP_NOTIFICATION && android.os.Build.VERSION.SDK_INT >= 33) n.droits(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS)) { r.complete(if (it) A else D) } else r.complete(A) }, Navigateur.Choix(P.FERME, "Refuser") { r.complete(D) })) { r.complete(PermissionDelegate.ContentPermission.VALUE_PROMPT) }; return r
    }
    override fun onMediaPermissionRequest(s: GeckoSession, u: String, v: Array<PermissionDelegate.MediaSource>?, a: Array<PermissionDelegate.MediaSource>?, c: PermissionDelegate.MediaCallback) {
        val vi = v?.toList().orEmpty(); val au = a?.toList().orEmpty(); val quoi = if (vi.isNotEmpty() && au.isNotEmpty()) "ta caméra et ton micro" else if (vi.isNotEmpty()) "ta caméra" else "ton micro"; if (vi.isEmpty() && au.isEmpty() || Onglets.actif !== o) return c.reject()
        val va = { x: PermissionDelegate.MediaSource? -> n.droits(listOfNotNull(if (x != null) android.Manifest.permission.CAMERA else null, if (au.isNotEmpty()) android.Manifest.permission.RECORD_AUDIO else null).toTypedArray()) { if (it) c.grant(x, au.firstOrNull()) else c.reject() } }
        val l = if (vi.size > 1) vi.map { x -> Navigateur.Choix(P.COCHE, (x.name ?: "").let { m -> if (m.contains("front", true)) "Autoriser la caméra avant" else if (m.contains("back", true)) "Autoriser la caméra arrière" else "Autoriser : $m" }) { va(x) } } else listOf(Navigateur.Choix(P.COCHE, "Autoriser") { va(vi.firstOrNull()) }); n.feuille("${Adresse.hote(u)} veut utiliser $quoi", null, l + Navigateur.Choix(P.FERME, "Refuser") { c.reject() }) { c.reject() }
    }
}
