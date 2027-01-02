// Outils Foxcyan : une fenêtre toujours au-dessus avec Windows + Ctrl + T, et MyDrop qui se tait pendant un jeu ou un film.
function affiche(icone, texte) { callDBus("org.kde.plasmashell", "/org/kde/osdService", "org.kde.osdService", "showText", icone, texte); }

registerShortcut("FoxcyanDessus", "Garder la fenêtre toujours au-dessus", "Meta+Ctrl+T", function () {
    var w = workspace.activeWindow;
    if (!w || !w.normalWindow) { return; }
    w.keepAbove = !w.keepAbove;
    affiche(w.keepAbove ? "window-keep-above" : "window-restore", w.keepAbove ? "Toujours au-dessus" : "Plus au-dessus");
});

var dernier = false;
function plein() {
    var w = workspace.activeWindow, p = !!(w && w.fullScreen && !w.desktopWindow);
    if (p !== dernier) { dernier = p; callDBus("fr.foxcyan.mydrop", "/", "fr.foxcyan.mydrop", "plein", p); }
}
function suit(w) { if (w) { w.fullScreenChanged.connect(plein); } }
workspace.windowList().forEach(suit);
workspace.windowAdded.connect(suit);
workspace.windowActivated.connect(plein);
plein();
