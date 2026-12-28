package fr.foxcyan.mysurf

import android.app.Application
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.util.Log
import org.json.JSONObject
import org.mozilla.geckoview.*
import java.util.concurrent.Executors

/** MySurf pour Android : le moteur Gecko, l'interface Foxcyan, et le Foxcyan ID qui relie le tout. */
class Appli : Application() {
    override fun onCreate() {
        super.onCreate()
        val p = if (Build.VERSION.SDK_INT >= 28) getProcessName() else runCatching { java.io.File("/proc/self/cmdline").readText().trim('\u0000') }.getOrDefault(packageName)
        if (p == packageName) { moi = this; Donnees.debut(this); Theme.debut(this) } // les autres processus appartiennent au moteur
    }
    companion object { lateinit var moi: Appli }
}

/** Vrai seulement dans la version qui passe les essais automatiques. */
const val ESSAI = false
val principal = Handler(Looper.getMainLooper())
private val fil = Executors.newSingleThreadExecutor()
private val annexe = Executors.newFixedThreadPool(3)
fun ui(f: () -> Unit) { if (Looper.myLooper() == Looper.getMainLooper()) f() else principal.post(f) }
/** Compte, coffre et synchronisation : une tâche à la fois, dans l'ordre. */
fun serie(f: () -> Unit) { fil.execute { try { f() } catch (e: Throwable) { Log.w("MySurf", e) } } }
fun fond(f: () -> Unit) { annexe.execute { try { f() } catch (e: Throwable) { Log.w("MySurf", e) } } }

object Moteur {
    lateinit var r: GeckoRuntime
    val web by lazy { GeckoWebExecutor(r) }
    var pont: WebExtension? = null
    private var pret = false
    /** Demande aux sites leur version sombre, quel que soit le réglage d'Android. */
    fun sombre(on: Boolean) { r.settings.preferredColorScheme = if (on) GeckoRuntimeSettings.COLOR_SCHEME_DARK else GeckoRuntimeSettings.COLOR_SCHEME_LIGHT; GeckoPreferenceController.setGeckoPref("layout.css.prefers-color-scheme.content-override", if (on) 0 else 1, GeckoPreferenceController.PREF_BRANCH_USER).accept({ if (ESSAI) Log.i("MySurf", "SOMBRE posé") }, { Log.w("MySurf", it) }) }
    fun debut(a: Appli) {
        if (pret) return; pret = true
        val b = ContentBlocking.Settings.Builder().antiTracking(ContentBlocking.AntiTracking.DEFAULT or ContentBlocking.AntiTracking.CRYPTOMINING or ContentBlocking.AntiTracking.FINGERPRINTING)
            .cookieBehavior(ContentBlocking.CookieBehavior.ACCEPT_FIRST_PARTY_AND_ISOLATE_OTHERS).enhancedTrackingProtectionLevel(ContentBlocking.EtpLevel.DEFAULT).safeBrowsing(ContentBlocking.SafeBrowsing.NONE)
            .queryParameterStrippingEnabled(true).queryParameterStrippingPrivateBrowsingEnabled(true).build()
        val s = GeckoRuntimeSettings.Builder().contentBlocking(b).preferredColorScheme(if (Donnees.b("sombre", true)) GeckoRuntimeSettings.COLOR_SCHEME_DARK else GeckoRuntimeSettings.COLOR_SCHEME_LIGHT)
            .automaticFontSizeAdjustment(false).fontSizeFactor(Donnees.i("texte", 100) / 100f).globalPrivacyControlEnabled(true).loginAutofillEnabled(true).remoteDebuggingEnabled(false).consoleOutput(false).aboutConfigEnabled(false)
            .webManifest(true).forceUserScalableEnabled(true).allowInsecureConnections(if (Donnees.b("https", false)) GeckoRuntimeSettings.HTTPS_ONLY else GeckoRuntimeSettings.ALLOW_ALL).translationsOfferPopup(false).locales(arrayOf("fr-FR", "fr", "en-US")).build()
        r = GeckoRuntime.create(a, s)
        if (ESSAI) Log.i("MySurf", "SOMBRE " + s.preferredColorScheme + " " + (a.resources.configuration.uiMode and 48))
        r.setAutocompleteStorageDelegate(Coffre); sombre(Donnees.b("sombre", true))
        r.webExtensionController.ensureBuiltIn("resource://android/assets/mysurf/", "pont@mysurf.foxcyan.fr").accept({ x -> ui { pont = x; x?.setMessageDelegate(Pont, "mysurf"); if (x != null) r.webExtensionController.setAllowedInPrivateBrowsing(x, true); Onglets.liste.forEach { it.brancheIcone() } } }, { Log.w("MySurf", it) })
        r.webExtensionController.ensureBuiltIn("resource://android/assets/blocage/", "blocage@mysurf.foxcyan.fr").accept({ x -> ui { if (x != null) { x.setMessageDelegate(Blocage, "mysurf"); r.webExtensionController.setAllowedInPrivateBrowsing(x, true) } } }, { Log.w("MySurf", it) })
    }
}

/** Messages des pages de l'application (le jeu) et des sites (leur icône). */
object Pont : WebExtension.MessageDelegate {
    override fun onMessage(nom: String, m: Any, qui: WebExtension.MessageSender): GeckoResult<Any>? {
        val j = m as? JSONObject ?: return null; if (ESSAI) Log.i("MySurf", "PONT " + j.toString().take(200))
        if (j.optString("a") == "icone") { Onglets.liste.find { it.session != null && it.session === qui.session }?.let { Icones.prend(it, j.optString("u"), j.optString("h")) }; return null }
        if (qui.environmentType != WebExtension.MessageSender.ENV_TYPE_EXTENSION) return null
        val g = GeckoResult<Any>()
        serie {
            val o = JSONObject()
            try {
                o.put("r", when (j.optString("a")) {
                    "scores" -> Compte.api("score")
                    "score" -> Compte.api("score", JSONObject().put("s", j.optInt("d")))
                    "lire" -> JSONObject().put("compte", Compte.moi?.let { JSONObject().put("nom", it.optString("nom")) } ?: JSONObject.NULL)
                    "social" -> { val u = j.optString("d"); if (u.startsWith("https://social.foxcyan.fr/")) ui { Onglets.ouvre(u) }; JSONObject() }
                    "connexion" -> { ui { Compte.connexion() }; JSONObject() }
                    else -> throw Exception("Demande inconnue.")
                }).put("ok", true)
            } catch (e: Exception) { o.put("ok", false).put("m", e.message ?: "Erreur") }
            ui { g.complete(o.toString()) }
        }
        return g
    }
}

/** MyBlock : la fiche du site et les réglages de l'application parlent à l'extension intégrée. */
object Blocage : WebExtension.MessageDelegate, WebExtension.PortDelegate {
    private var port: WebExtension.Port? = null
    private var n = 0
    private val attente = HashMap<Int, (JSONObject) -> Unit>()
    override fun onConnect(p: WebExtension.Port) { port = p; p.setDelegate(this); Compte.d.optJSONObject("blocage")?.let { exceptions(it) } }
    override fun onDisconnect(p: WebExtension.Port) { if (port === p) port = null }
    override fun onPortMessage(m: Any, p: WebExtension.Port) {
        val j = m as? JSONObject ?: return
        if (j.optString("a") == "reponse") attente.remove(j.optInt("i"))?.invoke(j.optJSONObject("r") ?: JSONObject())
        else if (j.optString("a") == "blocage") j.optJSONObject("d")?.let { Compte.change("blocage", it) }
    }
    fun exceptions(d: JSONObject) { port?.postMessage(JSONObject().put("a", "exceptions").put("d", d)) }
    fun demande(m: JSONObject, r: (JSONObject) -> Unit) { val p = port ?: return r(JSONObject()); val i = ++n; attente[i] = r; p.postMessage(JSONObject().put("a", "demande").put("i", i).put("m", m)) }
}
