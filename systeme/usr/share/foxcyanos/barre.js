// Barre des tâches de FoxcyanOS : menu et applis au centre, notifications et heure à droite.
function barre(panel) {
    panel.location = "bottom"; panel.lengthMode = "fill"; panel.floating = false; panel.height = 50;
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("fr.foxcyan.demarrer");
    panel.addWidget("fr.foxcyan.barre");
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("org.kde.plasma.systemtray");
    const c = panel.addWidget("fr.foxcyan.notifs"); // langue, heure, cloche et le bord qui montre le bureau
    try { c.globalShortcut = "Meta+N" } catch (e) {}
}
