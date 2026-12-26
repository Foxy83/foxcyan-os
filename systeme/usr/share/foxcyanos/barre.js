// Barre des tâches de FoxcyanOS : menu et applis au centre, notifications et heure à droite.
function barre(panel) {
    panel.location = "bottom"; panel.lengthMode = "fill"; panel.floating = false; panel.height = 50;
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("fr.foxcyan.demarrer");
    panel.addWidget("fr.foxcyan.barre");
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("org.kde.plasma.systemtray");
    const h = panel.addWidget("org.kde.plasma.digitalclock"); h.currentConfigGroup = ["Appearance"]; h.writeConfig("autoFontAndSize", false); h.writeConfig("fontFamily", "Noto Sans"); h.writeConfig("fontSize", 10); h.reloadConfig();
    panel.addWidget("fr.foxcyan.notifs"); panel.addWidget("org.kde.plasma.showdesktop");
}
