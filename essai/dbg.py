p='/usr/share/plasma/plasmoids/fr.foxcyan.notifs/contents/ui/main.qml'; s=open(p).read()
s=s.replace("    Loader { active: root.principal; sourceComponent: Surgit","""    NM.Notifications { id: brut; showExpired: true; showDismissed: true; showAddedDuringInhibition: true; urgencies: 7 }
    Timer { interval: 2000; running: true; repeat: true; property string av; onTriggered: { const x = "FXN brut=" + brut.count + " hist=" + histoire.count + " surg=" + surgies.count + " urg=" + brut.urgencies + "/" + histoire.urgencies + "/" + surgies.urgencies + " sil=" + root.silence + " srv=" + NM.Server.valid + " own=" + (NM.Server.currentOwner ? NM.Server.currentOwner.name + "," + NM.Server.currentOwner.status : "?") + " noir=" + histoire.blacklistedDesktopEntries + "|" + histoire.blacklistedNotifyRcNames + " ecran=" + Plasmoid.containment.screen; if (x !== av) { av = x; console.warn(x) } } }
    Loader { active: root.principal; sourceComponent: Surgit""",1)
assert "FXN" in s; open(p,'w').write(s)
