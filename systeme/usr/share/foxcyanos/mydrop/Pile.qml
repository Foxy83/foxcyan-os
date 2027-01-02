// Les cartes en bas à gauche : ce qui se convertit, puis le fichier obtenu, à renommer, à ouvrir ou à refaire glisser ailleurs.
import QtQuick
import QtQuick.Window
import org.kde.layershell as LayerShell

Window {
    id: f
    property int clavier: 0
    property var lignes: [] // les données de chaque carte, par numéro
    color: "transparent"
    flags: Qt.FramelessWindowHint
    x: 0; y: Screen.height - height // sans effet quand le bureau la place lui-même
    width: 404
    height: liste.contentHeight > 10 ? Math.min(Screen.height * .8, liste.contentHeight + 28) : 150 // une liste sans hauteur ne crée pas ses cartes
    visible: modele.count > 0
    LayerShell.Window.scope: "notification"
    LayerShell.Window.layer: LayerShell.Window.LayerTop
    LayerShell.Window.anchors: LayerShell.Window.AnchorBottom | LayerShell.Window.AnchorLeft
    LayerShell.Window.exclusionZone: 0
    LayerShell.Window.keyboardInteractivity: clavier > 0 ? LayerShell.Window.KeyboardInteractivityExclusive : LayerShell.Window.KeyboardInteractivityOnDemand

    function ajoute(c) { modele.append({ num: c.id, j: JSON.stringify(c) }); while (modele.count > 5) { const v = modele.get(0); if (JSON.parse(v.j).etat === "va") break; modele.remove(0) } }
    function change(i, c) { for (let k = 0; k < modele.count; k++) if (modele.get(k).num === i) { modele.setProperty(k, "j", JSON.stringify(Object.assign(JSON.parse(modele.get(k).j), c))); return } }
    function ote(i) { for (let k = 0; k < modele.count; k++) if (modele.get(k).num === i) { modele.remove(k); return } }
    ListModel { id: modele }
    ListView {
        id: liste
        anchors.fill: parent; anchors.margins: 14
        verticalLayoutDirection: ListView.BottomToTop; spacing: 10; interactive: false; model: modele; cacheBuffer: 2000
        add: Transition { NumberAnimation { property: "x"; from: -420; to: 0; duration: 340; easing.type: Easing.OutBack; easing.overshoot: .8 } NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 200 } }
        remove: Transition { NumberAnimation { property: "x"; to: -420; duration: 220; easing.type: Easing.InCubic } NumberAnimation { property: "opacity"; to: 0; duration: 200 } }
        displaced: Transition { NumberAnimation { property: "y"; duration: 260; easing.type: Easing.OutCubic } NumberAnimation { property: "x"; to: 0; duration: 160 } NumberAnimation { property: "opacity"; to: 1; duration: 120 } }
        delegate: Carte {
            id: k
            required property string j
            required property int num
            width: ListView.view.width
            c: JSON.parse(j)
            onPart: f.ote(num)
            onEcritChanged: f.clavier += ecrit ? 1 : -1
            Component.onDestruction: if (ecrit) f.clavier -= 1
        }
    }
}
