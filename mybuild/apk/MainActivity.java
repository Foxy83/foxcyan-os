package fr.foxcyan.mybuild;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.webkit.*;
import java.io.*;
import java.util.*;

/** L'application Android d'un site : il est rangé dans assets/www et ouvert dans une page plein écran. */
public class MainActivity extends Activity {
    static final String HOTE = "application.mybuild.invalid", BASE = "https://" + HOTE + "/";
    private WebView vue;
    private ValueCallback<Uri[]> choix;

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

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        vue = new WebView(this);
        vue.setBackgroundColor(Color.BLACK);
        vue.setFitsSystemWindows(true);
        WebSettings s = vue.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setMediaPlaybackRequiresUserGesture(false);
        vue.setWebViewClient(new WebViewClient() {
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
                return HOTE.equals(r.getUrl().getHost()) ? repond(r.getUrl()) : null;
            }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                Uri u = r.getUrl();
                if (HOTE.equals(u.getHost()) || !r.isForMainFrame()) return false;
                String c = u.getScheme();
                if ("https".equals(c) || "http".equals(c) || "mailto".equals(c) || "tel".equals(c))
                    try { startActivity(new Intent(Intent.ACTION_VIEW, u)); } catch (Exception e) { }
                return true;
            }
        });
        vue.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> c, FileChooserParams p) {
                if (choix != null) choix.onReceiveValue(null);
                choix = c;
                try { startActivityForResult(p.createIntent(), 1); } catch (Exception e) { choix = null; return false; }
                return true;
            }
        });
        setContentView(vue);
        if (b == null) vue.loadUrl(BASE); else vue.restoreState(b);
    }
    @Override protected void onActivityResult(int q, int r, Intent d) {
        if (q == 1 && choix != null) { choix.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(r, d)); choix = null; }
    }
    @Override protected void onSaveInstanceState(Bundle b) { super.onSaveInstanceState(b); vue.saveState(b); }
    @Override protected void onPause() { super.onPause(); vue.onPause(); }
    @Override protected void onResume() { super.onResume(); vue.onResume(); }
    @Override public void onBackPressed() { if (vue.canGoBack()) vue.goBack(); else super.onBackPressed(); }
}
