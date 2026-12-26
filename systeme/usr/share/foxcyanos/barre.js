// Barre des tâches de FoxcyanOS : menu et applis au centre, notifications et heure à droite.
function barre(panel) {
    panel.location = "bottom"; panel.lengthMode = "fill"; panel.floating = false; panel.height = 50;
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("fr.foxcyan.demarrer");
    panel.addWidget("fr.foxcyan.barre");
    panel.addWidget("org.kde.plasma.panelspacer");
    panel.addWidget("org.kde.plasma.systemtray"); panel.addWidget("org.kde.plasma.digitalclock"); panel.addWidget("fr.foxcyan.notifs"); panel.addWidget("org.kde.plasma.showdesktop");
}
