const allPanels = panels();
for (let i = 0; i < allPanels.length; ++i) {
    const widgets = allPanels[i].widgets();
    for (let j = 0; j < widgets.length; ++j) {
        const w = widgets[j];
        w.currentConfigGroup = ["General"];
        if (w.type === "org.kde.plasma.kickoff" && !w.readConfig("icon", "")) {
            w.writeConfig("icon", "foxcyanos");
            w.reloadConfig();
        }
        if (w.type === "org.kde.plasma.icontasks" && !String(w.readConfig("launchers", "")).trim()) {
            w.writeConfig("launchers", ["applications:mysurf.desktop", "applications:steam.desktop", "preferred://filemanager", "applications:io.github.kolunmi.Bazaar.desktop", "applications:fr.foxcyan.os.maj.desktop"]);
            w.reloadConfig();
        }
    }
}
