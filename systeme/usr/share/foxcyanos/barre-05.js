// une seule fois, au passage à FoxcyanOS 0.5 : la nouvelle barre animée remplace celle d'origine et garde les applis épinglées.
// Une barre arrangée à la main garde ses éléments : seul le centre de notifications s'y ajoute, car il remplace l'ancien.
let cloche = panels().some(p => p.widgets().some(w => w.type === "fr.foxcyan.notifs"));
for (const p of panels()) {
    const l = p.widgets(), types = l.map(w => w.type), t = l.find(w => w.type === "org.kde.plasma.icontasks");
    const origine = ["org.kde.plasma.panelspacer", "fr.foxcyan.demarrer", "org.kde.plasma.icontasks", "org.kde.plasma.panelspacer", "org.kde.plasma.systemtray", "org.kde.plasma.digitalclock", "org.kde.plasma.showdesktop"];
    if (types.slice().sort().join() === origine.slice().sort().join()) {
        t.currentConfigGroup = ["General"]; const garde = t.readConfig("launchers", []);
        for (const w of l) w.remove();
        barre(p); cloche = true;
        const b = p.widgets().find(w => w.type === "fr.foxcyan.barre"); if (b && garde && garde.length) { b.currentConfigGroup = ["General"]; b.writeConfig("launchers", garde); b.reloadConfig(); }
    } else if (!cloche && types.includes("org.kde.plasma.systemtray")) { p.addWidget("fr.foxcyan.notifs"); cloche = true; }
}
if (theme === "default" || theme === "") theme = "foxcyan";
