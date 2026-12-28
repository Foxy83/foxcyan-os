package fr.foxcyan.mybuild;

import android.Manifest;
import android.app.Activity;
import android.app.DownloadManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.view.*;
import android.webkit.*;
import android.widget.*;
import java.io.*;
import java.util.*;
import org.json.*;

/** L'application Android d'un site. Le site est rangé dans assets/www, ou lu en ligne à l'adresse de la fiche assets/mybuild.json. */
public class MainActivity extends Activity {
    static final String HOTE = "application.mybuild.invalid", BASE = "https://" + HOTE + "/";
    private WebView vue;
    private FrameLayout tout;
    private View attente, erreur, video;
    private WebChromeClient.CustomViewCallback finVideo;
    private ValueCallback<Uri[]> choix;
    private PermissionRequest demande;
    private String[] accordes;
    private GeolocationPermissions.Callback position;
    private String origine, depart = BASE, hote = HOTE;
    private boolean dedans, plein, rate;
    private int fond = 0xff02070a;

    static String genre(String n) {
        String e = n.substring(n.lastIndexOf('.') + 1).toLowerCase(Locale.ROOT);
        switch (e) {
            case "html": case "htm": return "text/html";
            case "js": case "mjs": return "text/javascript";
            case "css": return "text/css";
            case "json": case "map": return "application/json";
            case "svg": return "image/svg+xml";
            case "wasm": return "application/wasm";
            case "webmanifest": return "application/manifest+json";
            case "woff2": return "font/woff2";
            case "woff": return "font/woff";
            case "ttf": return "font/ttf";
            case "txt": case "md": return "text/plain";
            case "xml": return "text/xml";
        }
        String t = MimeTypeMap.getSingleton().getMimeTypeFromExtension(e);
        return t == null ? "application/octet-stream" : t;
    }

    private InputStream ouvre(String n) {
        try { return getAssets().open("www/" + n, 2); } catch (IOException e) { return null; }
    }

    private WebResourceResponse repond(Uri u) {
        String n = u.getPath() == null ? "" : u.getPath();
        while (n.startsWith("/")) n = n.substring(1);
        if (n.isEmpty() || n.endsWith("/")) n += "index.html";
        InputStream f = n.contains("..") ? null : ouvre(n);
        if (f == null && !n.substring(n.lastIndexOf('/') + 1).contains(".")) {
            if ((f = ouvre(n + ".html")) != null) n += ".html";
            else if ((f = ouvre(n + "/index.html")) != null) n += "/index.html";
            else { f = ouvre("index.html"); n = "index.html"; }
        }
        Map<String, String> h = new HashMap<>();
        h.put("Cache-Control", "no-cache");
        if (f == null) return new WebResourceResponse("text/plain", "utf-8", 404, "Introuvable", h, new ByteArrayInputStream(new byte[0]));
        String g = genre(n);
        return new WebResourceResponse(g, g.startsWith("text/") || g.contains("json") || g.contains("svg") ? "utf-8" : null, 200, "OK", h, f);
    }

    private static String nu(String h) { return h == null ? "" : h.startsWith("www.") ? h.substring(4) : h; }
    private boolean chezNous(Uri u) {
        String h = nu(u.getHost()), n = nu(hote);
        return h.equals(n) || h.endsWith("." + n);
    }
    private void dehors(Uri u) {
        String c = u.getScheme();
        try {
            if ("intent".equals(c)) {
                Intent i = Intent.parseUri(u.toString(), Intent.URI_INTENT_SCHEME);
                i.addCategory(Intent.CATEGORY_BROWSABLE); i.setComponent(null); i.setSelector(null);
                startActivity(i);
            } else if (!"file".equals(c) && !"content".equals(c) && !"javascript".equals(c)) startActivity(new Intent(Intent.ACTION_VIEW, u).addCategory(Intent.CATEGORY_BROWSABLE));
        } catch (Exception e) { Toast.makeText(this, "Aucune application ne sait ouvrir ce lien", Toast.LENGTH_SHORT).show(); }
    }
    private int dp(int v) { return Math.round(v * getResources().getDisplayMetrics().density); }
    private boolean clair() { return (Color.red(fond) * 299 + Color.green(fond) * 587 + Color.blue(fond) * 114) / 1000 > 150; }
    private Bitmap icone() { try { return BitmapFactory.decodeStream(getAssets().open("icone.png")); } catch (IOException e) { return null; } }

    private LinearLayout ecran(String titre, String texte) {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL); l.setGravity(Gravity.CENTER); l.setBackgroundColor(fond); l.setPadding(dp(32), dp(32), dp(32), dp(32)); l.setClickable(true);
        ImageView i = new ImageView(this); i.setImageBitmap(icone()); l.addView(i, new LinearLayout.LayoutParams(dp(96), dp(96)));
        TextView t = new TextView(this); t.setText(titre); t.setTextColor(clair() ? 0xff101820 : 0xffffffff); t.setTextSize(22); t.setGravity(Gravity.CENTER); t.setPadding(0, dp(22), 0, dp(10)); t.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL)); l.addView(t);
        if (texte != null) { TextView x = new TextView(this); x.setText(texte); x.setTextColor(clair() ? 0xaa101820 : 0xb0ffffff); x.setTextSize(16); x.setGravity(Gravity.CENTER); l.addView(x); }
        return l;
    }
    private void horsLigne() {
        rate = true;
        if (erreur == null) {
            LinearLayout l = ecran("Pas de connexion", "Vérifie le Wi-Fi ou les données mobiles, puis réessaie.");
            Button b = new Button(this); b.setText("Réessayer"); b.setAllCaps(false); b.setTextSize(16);
            GradientDrawable g = new GradientDrawable(); g.setCornerRadius(dp(24)); g.setColor(clair() ? 0xff101820 : 0xffffffff); b.setBackground(g); b.setTextColor(clair() ? 0xffffffff : 0xff101820); b.setPadding(dp(28), 0, dp(28), 0);
            LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(-2, dp(48)); p.topMargin = dp(26); l.addView(b, p);
            b.setOnClickListener(v -> { rate = false; vue.reload(); });
            erreur = l; tout.addView(l, new FrameLayout.LayoutParams(-1, -1));
        }
        erreur.setVisibility(View.VISIBLE); cacheAttente();
    }
    private void cacheAttente() {
        if (attente == null) return;
        final View a = attente; attente = null;
        a.animate().alpha(0).setDuration(260).withEndAction(() -> tout.removeView(a)).start();
    }
    private void barres() {
        if (!plein) return;
        if (Build.VERSION.SDK_INT >= 30) { WindowInsetsController c = getWindow().getInsetsController(); if (c != null) { c.hide(WindowInsets.Type.systemBars()); c.setSystemBarsBehavior(WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE); } }
        else getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY | View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_LAYOUT_STABLE | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
    }
    private boolean declaree(String p) {
        try { String[] l = getPackageManager().getPackageInfo(getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions; return l != null && Arrays.asList(l).contains(p); } catch (Exception e) { return false; }
    }

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        String titre = "";
        try {
            Scanner s = new Scanner(getAssets().open("mybuild.json"), "UTF-8").useDelimiter("\\A");
            JSONObject o = new JSONObject(s.next()); s.close();
            titre = o.optString("titre"); dedans = o.optBoolean("dedans"); plein = o.optBoolean("plein");
            try { fond = Color.parseColor(o.optString("fond")); } catch (Exception e) { }
            String u = o.optString("url");
            if (!u.isEmpty()) { depart = u; hote = Uri.parse(u).getHost(); }
        } catch (Exception e) { }
        final Window f = getWindow();
        f.getDecorView().setBackgroundColor(fond); f.setStatusBarColor(fond); f.setNavigationBarColor(fond);
        if (Build.VERSION.SDK_INT >= 26 && clair()) f.getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR);
        tout = new FrameLayout(this); tout.setBackgroundColor(fond);
        vue = new WebView(this); vue.setBackgroundColor(fond);
        tout.addView(vue, new FrameLayout.LayoutParams(-1, -1));
        if (Build.VERSION.SDK_INT >= 30) tout.setOnApplyWindowInsetsListener((v, i) -> { Insets s = i.getInsets((plein ? 0 : WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout()) | WindowInsets.Type.ime()); v.setPadding(s.left, s.top, s.right, s.bottom); return WindowInsets.CONSUMED; });
        else tout.setFitsSystemWindows(!plein);
        attente = ecran(titre, null); tout.addView(attente, new FrameLayout.LayoutParams(-1, -1));
        setContentView(tout); barres();

        WebSettings s = vue.getSettings();
        s.setJavaScriptEnabled(true); s.setDomStorageEnabled(true); s.setAllowFileAccess(false); s.setAllowContentAccess(false);
        s.setMediaPlaybackRequiresUserGesture(false); s.setGeolocationEnabled(declaree(Manifest.permission.ACCESS_FINE_LOCATION));
        s.setSupportMultipleWindows(true); s.setJavaScriptCanOpenWindowsAutomatically(true); s.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        s.setSupportZoom(true); s.setBuiltInZoomControls(true); s.setDisplayZoomControls(false); s.setUseWideViewPort(true); s.setLoadWithOverviewMode(true);
        CookieManager.getInstance().setAcceptThirdPartyCookies(vue, true);
        vue.setWebViewClient(new WebViewClient() {
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) { return HOTE.equals(r.getUrl().getHost()) ? repond(r.getUrl()) : null; }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                Uri u = r.getUrl(); String c = u.getScheme(); boolean web = "https".equals(c) || "http".equals(c);
                if (!r.isForMainFrame() && web) return false;
                /* un site qui renvoie de lui-même vers une page de connexion reste ici ; un lien touché vers un autre site s'ouvre dehors */
                if (web && (chezNous(u) || dedans || (Build.VERSION.SDK_INT >= 24 && r.isRedirect()) || !r.hasGesture())) return false;
                dehors(u); return true;
            }
            @Override public void onPageStarted(WebView v, String u, Bitmap i) { rate = false; }
            @Override public void onPageCommitVisible(WebView v, String u) { if (!rate && erreur != null) erreur.setVisibility(View.GONE); cacheAttente(); }
            @Override public void onPageFinished(WebView v, String u) { cacheAttente(); CookieManager.getInstance().flush(); }
            @Override public void onReceivedError(WebView v, WebResourceRequest r, WebResourceError e) { if (r.isForMainFrame() && e.getErrorCode() != ERROR_UNSUPPORTED_SCHEME) horsLigne(); }
            @Override public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) { recreate(); return true; }
        });
        vue.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> c, FileChooserParams p) {
                if (choix != null) choix.onReceiveValue(null);
                choix = c;
                try { Intent i = p.createIntent(); if (p.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true); startActivityForResult(i, 1); } catch (Exception e) { choix = null; return false; }
                return true;
            }
            @Override public boolean onCreateWindow(WebView v, boolean dialogue, boolean geste, android.os.Message m) {
                final WebView t = new WebView(MainActivity.this); // sert seulement à connaître l'adresse demandée
                t.setWebViewClient(new WebViewClient() { @Override public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest r) { Uri u = r.getUrl(); if (chezNous(u) || dedans) vue.loadUrl(u.toString()); else dehors(u); vue.post(t::destroy); return true; } });
                ((WebView.WebViewTransport) m.obj).setWebView(t); m.sendToTarget(); return true;
            }
            @Override public void onShowCustomView(View v, CustomViewCallback c) { if (video != null) { c.onCustomViewHidden(); return; } video = v; finVideo = c; v.setBackgroundColor(Color.BLACK); ((FrameLayout) f.getDecorView()).addView(v, new FrameLayout.LayoutParams(-1, -1)); f.getDecorView().setSystemUiVisibility(5894); setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_SENSOR); }
            @Override public void onHideCustomView() { if (video == null) return; ((FrameLayout) f.getDecorView()).removeView(video); video = null; f.getDecorView().setSystemUiVisibility(0); setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED); barres(); if (finVideo != null) finVideo.onCustomViewHidden(); }
            @Override public void onPermissionRequest(PermissionRequest r) { runOnUiThread(() -> {
                if (!chezNous(r.getOrigin())) { r.deny(); return; }
                List<String> web = new ArrayList<>(), manque = new ArrayList<>();
                for (String x : r.getResources()) { String p = PermissionRequest.RESOURCE_VIDEO_CAPTURE.equals(x) ? Manifest.permission.CAMERA : PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(x) ? Manifest.permission.RECORD_AUDIO : null; if (PermissionRequest.RESOURCE_PROTECTED_MEDIA_ID.equals(x)) web.add(x); else if (p != null && declaree(p)) { web.add(x); if (checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) manque.add(p); } }
                if (web.isEmpty()) { r.deny(); return; }
                accordes = web.toArray(new String[0]);
                if (manque.isEmpty()) r.grant(accordes); else { demande = r; requestPermissions(manque.toArray(new String[0]), 2); }
            }); }
            @Override public void onGeolocationPermissionsShowPrompt(String o, GeolocationPermissions.Callback c) {
                if (!declaree(Manifest.permission.ACCESS_FINE_LOCATION) || !chezNous(Uri.parse(o))) { c.invoke(o, false, false); return; }
                if (checkSelfPermission(Manifest.permission.ACCESS_COARSE_LOCATION) == PackageManager.PERMISSION_GRANTED) { c.invoke(o, true, false); return; }
                origine = o; position = c; requestPermissions(new String[] { Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION }, 3);
            }
        });
        vue.setDownloadListener((u, agent, dispo, type, n) -> {
            if (!URLUtil.isNetworkUrl(u) || HOTE.equals(Uri.parse(u).getHost())) { Toast.makeText(this, "Ce fichier ne peut pas être enregistré depuis l’application", Toast.LENGTH_LONG).show(); return; }
            try {
                String nom = URLUtil.guessFileName(u, dispo, type); DownloadManager.Request r = new DownloadManager.Request(Uri.parse(u));
                String c = CookieManager.getInstance().getCookie(u); if (c != null) r.addRequestHeader("Cookie", c);
                r.addRequestHeader("User-Agent", agent); r.setMimeType(type); r.setTitle(nom); r.setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
                if (Build.VERSION.SDK_INT >= 29) r.setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, nom); else r.setDestinationInExternalFilesDir(this, Environment.DIRECTORY_DOWNLOADS, nom);
                ((DownloadManager) getSystemService(Context.DOWNLOAD_SERVICE)).enqueue(r); Toast.makeText(this, "Téléchargement de " + nom, Toast.LENGTH_SHORT).show();
            } catch (Exception e) { dehors(Uri.parse(u)); }
        });
        if (b == null || vue.restoreState(b) == null) vue.loadUrl(depart);
    }
    @Override public void onRequestPermissionsResult(int q, String[] p, int[] r) {
        boolean ok = r.length > 0; for (int x : r) if (q == 2) ok &= x == PackageManager.PERMISSION_GRANTED;
        if (q == 2 && demande != null) { if (ok) demande.grant(accordes); else demande.deny(); demande = null; }
        if (q == 3 && position != null) { boolean un = false; for (int x : r) un |= x == PackageManager.PERMISSION_GRANTED; position.invoke(origine, un, false); position = null; }
    }
    @Override protected void onActivityResult(int q, int r, Intent d) {
        if (q != 1 || choix == null) return;
        Uri[] l = WebChromeClient.FileChooserParams.parseResult(r, d);
        if (r == RESULT_OK && d != null && d.getClipData() != null) { l = new Uri[d.getClipData().getItemCount()]; for (int i = 0; i < l.length; i++) l[i] = d.getClipData().getItemAt(i).getUri(); }
        choix.onReceiveValue(l); choix = null;
    }
    @Override public void onWindowFocusChanged(boolean oui) { super.onWindowFocusChanged(oui); if (oui && video == null) barres(); }
    @Override protected void onSaveInstanceState(Bundle b) { super.onSaveInstanceState(b); vue.saveState(b); }
    @Override protected void onPause() { super.onPause(); vue.onPause(); CookieManager.getInstance().flush(); }
    @Override protected void onResume() { super.onResume(); vue.onResume(); }
    @Override public void onBackPressed() { if (video != null) vue.getWebChromeClient().onHideCustomView(); else if (vue.canGoBack()) vue.goBack(); else super.onBackPressed(); }
}
