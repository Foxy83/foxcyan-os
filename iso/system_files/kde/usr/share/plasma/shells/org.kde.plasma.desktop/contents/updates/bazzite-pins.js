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
            w.writeConfig("launchers", ["applications:liveinst.desktop", "applications:mysurf.desktop", "preferred://filemanager"]);
            w.reloadConfig();
        }
    }
}
