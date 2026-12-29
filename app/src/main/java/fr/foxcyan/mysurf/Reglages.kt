package fr.foxcyan.mysurf

import android.app.role.RoleManager
import android.content.Intent
import android.os.Build
import android.provider.Settings
import android.text.InputType
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import android.widget.*
import org.json.JSONObject
import org.mozilla.geckoview.GeckoRuntimeSettings
import org.mozilla.geckoview.StorageController
import java.text.SimpleDateFormat
import java.util.*

object ReglagesVue {
    private fun page(n: Navigateur, titre: String, fini: () -> Unit = {}, f: (LinearLayout) -> Unit) { val c = n.col().marge(0, 4.dp); f(c); n.pages.page(titre, ScrollView(n).apply { addView(c); clipToPadding = false; setPadding(0, 0, 0, 30.dp) }, fini = fini) }
    private fun LinearLayout.titre(n: Navigateur, t: String) = addView(n.txt(t, 14.5f, Theme.t.c, true).marge(20.dp, 0).lp(d = 20.dp, b = 6.dp))
    private fun LinearLayout.ligne(n: Navigateur, i: String, t: String, s: String? = null, f: () -> Unit) = addView(n.ligneIcone(i, t, null, s, Theme.t.c, f))
    private fun LinearLayout.coche(n: Navigateur, i: String, t: String, s: String?, on: Boolean, f: (Boolean) -> Unit) { val w = n.interr(on, f); addView(n.ligneIcone(i, t, w, s, Theme.t.c) { w.toggle() }) }

    fun tout(n: Navigateur): Unit = page(n, "Paramètres") { c ->
        val m = Compte.moi; c.addView(n.rang(ImageView(n).apply { val p = Compte.photo; if (p != null) setImageDrawable(Images.rond(p)) else setImageResource(R.drawable.logo) }.lp(52.dp, 52.dp, dr = 16.dp), n.col(n.txt(m?.optString("nom") ?: "Relie ton Foxcyan ID", 18f, Theme.BLANC, true, 1), n.txt(if (m != null) m.optString("mail") else "Favoris, historique, thème et mots de passe te suivent.", 14f, Theme.GRIS, lignes = 2)).lp(0, -2, 1f)).apply { background = onde(boite(Theme.t.b1, 20, Theme.voile(Theme.t.c, 70)), 20); marge(16.dp, 14.dp); setOnClickListener { compte(n) } }.lp(g = 14.dp, dr = 14.dp, d = 8.dp))
        c.titre(n, "Navigation"); if (Build.VERSION.SDK_INT >= 29) { val r = n.getSystemService(RoleManager::class.java); if (r.isRoleAvailable(RoleManager.ROLE_BROWSER) && !r.isRoleHeld(RoleManager.ROLE_BROWSER)) c.ligne(n, P.MONDE, "Choisir MySurf par défaut", "Les liens de tes applications s’ouvriront ici.") { n.startActivityForResult(r.createRequestRoleIntent(RoleManager.ROLE_BROWSER), 13) } } else c.ligne(n, P.MONDE, "Choisir MySurf par défaut") { n.startActivity(Intent(Settings.ACTION_MANAGE_DEFAULT_APPS_SETTINGS)) }
        c.ligne(n, P.LOUPE, "Moteur de recherche", if (Adresse.mysearch()) "MySearch" else "Google") { n.feuille("Moteur de recherche", null, listOf("google" to "Google", "mysearch" to "MySearch").map { (k, t) -> Navigateur.Choix(if (Adresse.mysearch() == (k == "mysearch")) P.COCHE else P.LOUPE, t) { Donnees.pose("moteur", k); Compte.d.optJSONObject("accueil")?.let { a -> Compte.change("accueil", JSONObject(a.toString()).put("moteur", k)) }; n.pages.recule(); tout(n) } }) }
        c.coche(n, P.REMPLIT, "Propositions pendant la saisie", "Ce que tu tapes part chez Google, sans cookie ni compte. Jamais en navigation privée.", Donnees.b("suggestions", true)) { Donnees.pose("suggestions", it) }
        c.coche(n, P.TRAD, "Proposer de traduire", "La traduction se fait dans le téléphone.", Donnees.b("traduire", true)) { Donnees.pose("traduire", it) }
        c.titre(n, "Apparence"); c.ligne(n, P.CRAYON, "Thème", Theme.t.n) { themes(n) }
        c.ligne(n, P.REMPLIT, "Taille du texte des sites", "${Donnees.i("texte", 100)} %") { n.feuille("Taille du texte des sites", null, listOf(85, 100, 115, 130, 150, 175).map { v -> Navigateur.Choix(if (v == Donnees.i("texte", 100)) P.COCHE else P.REMPLIT, "$v %") { Donnees.pose("texte", v); Moteur.r.settings.fontSizeFactor = v / 100f; n.pages.recule(); tout(n) } }) }
        c.coche(n, P.MASQUE, "Demander le thème sombre aux sites", "Ceux qui en ont un s’affichent en sombre.", Donnees.b("sombre", true)) { Donnees.pose("sombre", it); Moteur.sombre(it) }
        c.titre(n, "Page d’accueil"); listOf(Triple("acc.sites", "Sites visités", false), Triple("acc.applis", "Applis Foxcyan", true), Triple("acc.ordis", "Sur tes ordinateurs", true), Triple("acc.jeu", "Le renard et le berger", true)).forEach { (k, t, d) -> c.coche(n, P.ACCUEIL, t, null, Donnees.b(k, d)) { Donnees.pose(k, it); n.refaitAccueil() } }
        c.titre(n, "Vie privée"); c.ligne(n, P.BOUCLIER, "MyBlock", "Publicités et traqueurs") { blocage(n) }; c.coche(n, P.CADENAS, "Connexions chiffrées seulement", "MySurf refuse les sites sans HTTPS.", Donnees.b("https", false)) { Donnees.pose("https", it); Moteur.r.settings.allowInsecureConnections = if (it) GeckoRuntimeSettings.HTTPS_ONLY else GeckoRuntimeSettings.ALLOW_ALL }
        c.ligne(n, P.POUBELLE, "Effacer des données", "Historique, cookies, fichiers gardés") { efface(n) { } }
        c.titre(n, "Mots de passe"); c.ligne(n, P.COFFRE, "MyVault", etatCoffre()) { coffre(n) }
        c.titre(n, "MySurf"); c.coche(n, P.RECHARGE, "Prévenir des mises à jour", null, Donnees.b("maj", true)) { Donnees.pose("maj", it) }; c.ligne(n, P.INFO, "À propos et mises à jour", "Version ${BuildConfig.VERSION_NAME}") { apropos(n) }; c.ligne(n, P.PARTAGE, "Assistance") { n.pages.toutFerme(); Onglets.ouvre("https://surf.foxcyan.fr/aide/") }
    }
    private fun etatCoffre() = when (Coffre.etat) { "ouvert" -> "Ouvert, ${Coffre.nombre} mots de passe"; "verrou" -> "Verrouillé"; "nouveau" -> "Pas encore créé"; "erreur" -> "MyVault ne répond pas"; else -> "Relie d’abord ton Foxcyan ID" }

    private fun themes(n: Navigateur): Unit = page(n, "Thème") { c -> Theme.tous.forEach { t -> c.addView(n.rang(View(n).apply { background = boite(t.b1, 99, t.c, 4) }.lp(40.dp, 40.dp, dr = 16.dp), n.txt(t.n, 17f, Theme.BLANC, t === Theme.t).lp(0, -2, 1f), ImageView(n).apply { if (t === Theme.t) setImageDrawable(P.d(P.COCHE, Theme.t.c)) }).apply { marge(20.dp, 10.dp); minimumHeight = 62.dp; background = onde(null, 12); setOnClickListener { Theme.pose(t) } }.lp()) }; if (Compte.moi != null) c.addView(n.txt("Le thème change aussi dans MySurf sur tes ordinateurs.", 14.5f, Theme.GRIS).marge(20.dp, 14.dp)) }

    fun blocage(n: Navigateur): Unit = page(n, "MyBlock") { c ->
        fun lis() { Blocage.demande(JSONObject().put("a", "etat")) { r -> c.vide(); if (!r.has("actif")) { c.addView(n.txt("MyBlock démarre, reviens dans un instant.", 16f, Theme.GRIS).marge(20.dp, 20.dp)); return@demande }
            val fait = { m: JSONObject -> Blocage.demande(m) { lis() } }; c.addView(n.col(n.txt(String.format(Locale.FRANCE, "%,d", r.optInt("total")), 44f, Theme.t.c, true).apply { gravity = Gravity.CENTER }.lp(), n.txt("pubs et traqueurs arrêtés en tout", 15f, Theme.GRIS).apply { gravity = Gravity.CENTER }.lp()).marge(20.dp, 22.dp).lp())
            val k = r.optJSONObject("cats") ?: JSONObject(); c.coche(n, P.BOUCLIER, "Bloquer partout", "Éteint, aucun site n’est filtré.", r.optBoolean("actif")) { fait(JSONObject().put("a", "tout").put("on", it)) }
            c.titre(n, "Filtres"); listOf(Triple("ads", "Publicités et arnaques", P.FERME), Triple("trackers", "Traqueurs", P.INFO), Triple("annoyances", "Bandeaux de cookies", P.COCHE)).forEach { (x, t, i) -> c.coche(n, i, t, null, k.optBoolean(x, x != "annoyances")) { v -> fait(JSONObject().put("a", "cat").put("k", x).put("on", v)) } }
            c.ligne(n, P.RECHARGE, "Mettre à jour les listes", if (r.optLong("date") > 0) "Dernière fois le " + SimpleDateFormat("d MMMM", Locale.FRANCE).format(Date(r.optLong("date"))) else "Listes livrées avec MySurf") { n.dis("Mise à jour des listes…"); Blocage.demande(JSONObject().put("a", "maj")) { x -> n.dis(if (x.optBoolean("ok")) "Les listes sont à jour." else "Pas de réponse, réessaie plus tard."); lis() } }
            c.addView(n.txt("Les sites où tu éteins MyBlock suivent ton Foxcyan ID. Moteur libre de Ghostery, listes EasyList, Liste FR et uBlock filters.", 14f, Theme.GRIS).marge(20.dp, 16.dp)) } }
        lis()
    }

    fun compte(n: Navigateur) {
        val c = n.col().marge(0, 8.dp); fun lis() { c.vide(); val m = Compte.moi
            c.addView(ImageView(n).apply { val p = Compte.photo; if (m != null && p != null) setImageDrawable(Images.rond(p)) else setImageResource(R.drawable.logo) }.lp(96.dp, 96.dp, d = 18.dp, b = 14.dp, f = Gravity.CENTER_HORIZONTAL)); c.addView(n.txt(m?.optString("nom") ?: "Ton MySurf, sur tous tes écrans", 23f, Theme.BLANC, true).apply { gravity = Gravity.CENTER }.marge(24.dp, 0).lp())
            if (m == null) { c.addView(n.txt(if (Compte.etat == "expire") "Ta session est terminée : reconnecte-toi pour continuer la synchronisation." else "Avec ton Foxcyan ID, le téléphone reprend les favoris, l’historique, le thème et les mots de passe de ton ordinateur. Sans compte, tout reste ici.", 15.5f, Theme.GRIS).apply { gravity = Gravity.CENTER }.marge(28.dp, 10.dp).lp(b = 12.dp)); c.addView(n.col(n.bouton("Se connecter") { n.pages.toutFerme(); Compte.connexion() }.lp(), n.bouton("Créer un Foxcyan ID", false) { n.pages.toutFerme(); Compte.connexion(true) }.lp(d = 10.dp)).marge(24.dp, 0)); return }
            c.addView(n.txt("@" + m.optString("pseudo"), 15.5f, Theme.GRIS).apply { gravity = Gravity.CENTER }.lp(b = 10.dp)); val t = Compte.d.optLong("sync"); c.titre(n, "Synchronisation"); c.ligne(n, P.RECHARGE, if (Compte.etat == "horsligne") "Hors ligne" else "Synchroniser maintenant", if (t > 0) "Dernière fois : ${jour(t).lowercase()} à ${heure(t)}" else null) { n.dis("Synchronisation…"); Compte.synchro { n.dis(if (Compte.etat == "ok") "Tout est à jour." else "Le serveur Foxcyan ne répond pas."); lis() } }
            c.coche(n, P.HISTO, "Historique", "Le même sur tous tes MySurf. L’effacer ici l’efface partout.", Compte.histoActif) { Donnees.pose("histo", it); if (it) Compte.bientot() }; c.ligne(n, P.ORDI, "Sur tes ordinateurs", Compte.appareils.size.let { if (it > 1) "$it onglets ouverts" else "$it onglet ouvert" }) { ListesVue.appareils(n) }; c.ligne(n, P.COFFRE, "MyVault", etatCoffre()) { coffre(n) }
            c.titre(n, "Compte"); c.ligne(n, P.COMPTE, "Gérer mon Foxcyan ID") { n.pages.toutFerme(); Onglets.ouvre("https://account.foxcyan.fr/") }; c.addView(n.ligneIcone(P.FERME, "Se déconnecter", null, "Les favoris et les mots de passe quittent ce téléphone. Ils restent dans ton compte.", Theme.ROUGE) { n.feuille("Se déconnecter ?", null, listOf(Navigateur.Choix(P.FERME, "Se déconnecter", true) { Compte.deconnexion(); lis() })) }) }
        val maj = { lis() }; Compte.change.add(maj); Coffre.change.add(maj); n.pages.page("Foxcyan ID", ScrollView(n).apply { addView(c) }) { Compte.change.remove(maj); Coffre.change.remove(maj) }; lis()
    }

    fun coffre(n: Navigateur) {
        if (Coffre.etat == "absent" || Coffre.etat == "nouveau") { if (Compte.moi == null) return compte(n); n.pages.toutFerme(); return Onglets.ouvre("https://vault.foxcyan.fr/") }
        if (Coffre.etat == "erreur") { Compte.synchro(); return n.dis("MyVault ne répond pas. MySurf réessaie.") }
        if (Coffre.etat == "ouvert") { n.feuille("MyVault est ouvert", "${Coffre.nombre} mots de passe prêts à être remplis.", listOf(Navigateur.Choix(P.COFFRE, "Voir mes mots de passe") { n.pages.toutFerme(); Onglets.ouvre("https://vault.foxcyan.fr/") }, Navigateur.Choix(P.CADENAS, "Verrouiller") { Coffre.verrouille(); n.dis("MyVault est verrouillé.") })); return }
        val m = ListesVue.champ(n, "Mot de passe maître", "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD).apply { if (Build.VERSION.SDK_INT >= 26) importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO; imeOptions = 0x1000000 }; val k = ListesVue.champ(n, "Code de double authentification", "", InputType.TYPE_CLASS_NUMBER).apply { visibility = View.GONE }; val e = n.txt("", 14.5f, Theme.ROUGE).apply { visibility = View.GONE }; val g = CheckBox(n).apply { text = "Garder ouvert sur ce téléphone"; setTextColor(Theme.BLANC); textSize = 15.5f; isChecked = true; buttonTintList = android.content.res.ColorStateList.valueOf(Theme.t.c); minHeight = 48.dp }
        lateinit var d: android.app.Dialog; lateinit var b: TextView; val va = { b.isEnabled = false; b.text = "Ouverture…"; e.visibility = View.GONE; Coffre.deverrouille(m.text.toString(), k.text.toString().trim(), g.isChecked) { x, c -> b.isEnabled = true; b.text = "Déverrouiller"; if (x == null) { d.dismiss(); n.dis("MyVault est ouvert. Touche le champ du site pour le remplir.") } else { if (c == "need_totp" || c == "bad_totp") { k.visibility = View.VISIBLE; k.requestFocus() }; e.text = x; e.visibility = View.VISIBLE } } }
        b = n.bouton("Déverrouiller") { if (m.text.isNotEmpty()) va() }; d = n.feuille("Déverrouiller MyVault", "Ton mot de passe maître reste sur ce téléphone : le serveur ne le reçoit jamais.", emptyList(), n.col(m.lp(d = 8.dp), k.lp(d = 10.dp), e.lp(d = 8.dp), g.lp(d = 6.dp, b = 8.dp), b.lp()).marge(20.dp, 0)); d.window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE); m.requestFocus(); m.postDelayed({ n.clavier(true, m) }, 250)
    }

    fun efface(n: Navigateur, fini: () -> Unit) {
        val l = listOf("Historique" + if (Compte.moi != null && Compte.histoActif) " (sur tous tes MySurf)" else "", "Cookies et données des sites (tu seras déconnecté des sites)", "Images et fichiers gardés", "Onglets ouverts"); val k = l.mapIndexed { i, t -> CheckBox(n).apply { text = t; setTextColor(Theme.BLANC); textSize = 15.5f; isChecked = i == 0 || i == 2; minHeight = 48.dp; buttonTintList = android.content.res.ColorStateList.valueOf(Theme.t.c) } }
        lateinit var d: android.app.Dialog; d = n.feuille("Effacer des données", null, emptyList(), n.col(*k.toTypedArray(), n.bouton("Effacer") { d.dismiss(); if (k[0].isChecked) Compte.videHisto(); var f = 0L; if (k[1].isChecked) f = f or StorageController.ClearFlags.COOKIES or StorageController.ClearFlags.DOM_STORAGES or StorageController.ClearFlags.AUTH_SESSIONS or StorageController.ClearFlags.PERMISSIONS; if (k[2].isChecked) { f = f or StorageController.ClearFlags.ALL_CACHES; Icones.vide() }; if (f != 0L) Moteur.r.storageController.clearData(f); if (k[3].isChecked) { Onglets.liste.filter { !it.prive }.forEach { Onglets.ferme(it) } }; n.dis("C’est effacé."); principal.postDelayed(fini, 200) }.lp(d = 12.dp)).marge(20.dp, 0))
    }

    fun apropos(n: Navigateur): Unit = page(n, "À propos") { c ->
        c.addView(ImageView(n).apply { setImageResource(R.drawable.logo) }.lp(120.dp, 120.dp, d = 20.dp, b = 12.dp, f = Gravity.CENTER_HORIZONTAL)); c.addView(n.txt("MySurf ${BuildConfig.VERSION_NAME}", 24f, Theme.BLANC, true).apply { gravity = Gravity.CENTER }.lp()); val e = n.txt("Recherche d’une mise à jour…", 15.5f, Theme.GRIS).apply { gravity = Gravity.CENTER }; c.addView(e.marge(20.dp, 8.dp).lp()); val z = n.col().marge(24.dp, 4.dp); c.addView(z)
        Maj.cherche { j, ok -> z.vide(); if (j == null) e.text = if (ok) "Tu as la dernière version." else "Impossible de vérifier les mises à jour." else { e.text = "La version ${j.optString("version")} est disponible."; lateinit var b: TextView; b = n.bouton("Installer la mise à jour") { b.isEnabled = false; Maj.installe(n, { p -> b.text = "Téléchargement : $p %"; if (p >= 100) { b.text = "Installer la mise à jour"; b.isEnabled = true } }) { m -> b.isEnabled = true; b.text = "Réessayer"; n.dis(m) } }; z.addView(b.lp()) } }
        c.ligne(n, P.HISTO, "Nouveautés") { n.pages.toutFerme(); Onglets.ouvre("https://surf.foxcyan.fr/nouveautes/") }; c.addView(n.txt("MySurf est un navigateur Foxcyan, gratuit et sans pub. Il n’envoie aucune statistique.\n\nIl est construit sur GeckoView, un moteur libre distribué sous licence MPL 2.0. MyBlock utilise le moteur libre de Ghostery (MPL 2.0) et les listes EasyList, Liste FR et uBlock filters.", 14.5f, Theme.GRIS).marge(20.dp, 16.dp))
        c.ligne(n, P.MONDE, "Code source du moteur") { n.pages.toutFerme(); Onglets.ouvre("https://github.com/mozilla-firefox/firefox") }; c.ligne(n, P.INFO, "Licence MPL 2.0") { n.pages.toutFerme(); Onglets.ouvre("https://www.mozilla.org/MPL/2.0/") }
    }
}
