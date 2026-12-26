// une seule fois, au passage à FoxcyanOS 0.4 : l'ancienne barre d'origine prend la nouvelle forme. Une barre arrangée à la main n'est pas touchée.
for (const p of panels()) {
    const l = p.widgets(), k = l.find(w => w.type === "org.kde.plasma.kickoff"); if (!k) continue;
    k.currentConfigGroup = ["General"]; if (k.readConfig("icon", "") !== "foxcyanos") continue;
    for (const w of l) w.remove();
    barre(p);
}
