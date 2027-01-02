// une seule fois, au passage à FoxcyanOS 0.8 : l'heure et la cloche ne font plus qu'un. Le reste de la barre ne bouge pas.
for (const p of panels()) {
    const l = p.widgets(), c = l.find(w => w.type === "fr.foxcyan.notifs"); if (!c) continue;
    for (const w of l) if (w.type === "org.kde.plasma.digitalclock" || w.type === "org.kde.plasma.showdesktop") w.remove();
    try { c.globalShortcut = "Meta+N" } catch (e) {}
}
