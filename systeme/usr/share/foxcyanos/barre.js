// Barre des tâches de FoxcyanOS : menu et applis au centre, heure à droite.
function barre(panel) {
    panel.location = "bottom"; panel.lengthMode = "fill"; panel.floating = false; panel.height = 48;
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("fr.foxcyan.demarrer");
    const t = panel.addWidget("org.kde.plasma.icontasks"); t.currentConfigGroup = ["General"];
    t.writeConfig("launchers", ["applications:mysurf.desktop", "applications:fr.foxcyan.fichiers.desktop", "applications:steam.desktop", "applications:io.github.kolunmi.Bazaar.desktop", "applications:fr.foxcyan.parametres.desktop"]); t.writeConfig("fill", false); t.reloadConfig();
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("org.kde.plasma.systemtray"); panel.addWidget("org.kde.plasma.digitalclock"); panel.addWidget("org.kde.plasma.showdesktop");
}
