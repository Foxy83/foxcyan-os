// Les notifications qui surgissent en bas à droite.
import QtQuick
import QtQuick.Window
import org.kde.kirigami as Kirigami
import org.kde.layershell as LayerShell
import org.kde.notificationmanager as NM

Window {
    id: f
    property var modele
    property var reglages
    property var ecranVoulu
    signal lien(string url)
    property bool cache: false // centre ouvert : tout y est déjà
    property bool ecrit: false // une réponse est en train d'être tapée
    readonly property bool anime: Kirigami.Units.longDuration > 1
    color: "transparent"
    transientParent: null
    flags: Qt.FramelessWindowHint | Qt.WindowDoesNotAcceptFocus
    width: 400
    height: Math.max(70, Math.min(Screen.height * 0.8, hauteur))
    property real hauteur: 160
    readonly property real voulue: liste.contentHeight + 28
    onVoulueChanged: if (voulue > hauteur) { rentre.stop(); hauteur = voulue } else rentre.restart()
    Timer { id: rentre; interval: 420; onTriggered: f.hauteur = Math.max(70, f.voulue) } // jamais à zéro : une liste sans hauteur ne crée pas ses cartes, et la première notification ne se voyait pas
    // on compte nous-mêmes, une fois le modèle rangé : son « count » prévient trop tôt, et la première notification restait cachée jusqu'à la suivante
    property int nb: 0
    function compte() { nb = modele ? modele.rowCount() : 0 }
    onModeleChanged: compte()
    Connections { target: f.modele; function onRowsInserted() { Qt.callLater(f.compte) } function onRowsRemoved() { Qt.callLater(f.compte) } function onModelReset() { Qt.callLater(f.compte) } function onCountChanged() { Qt.callLater(f.compte) } }
    visible: !cache && (nb > 0 || rentre.running)
    LayerShell.Window.scope: "notification"
    LayerShell.Window.layer: LayerShell.Window.LayerOverlay
    LayerShell.Window.anchors: LayerShell.Window.AnchorBottom | LayerShell.Window.AnchorRight
    LayerShell.Window.exclusionZone: 0
    LayerShell.Window.keyboardInteractivity: ecrit ? LayerShell.Window.KeyboardInteractivityOnDemand : LayerShell.Window.KeyboardInteractivityNone

    ListView {
        id: liste
        anchors.fill: parent; anchors.margins: 14
        verticalLayoutDirection: ListView.BottomToTop
        spacing: 10; interactive: false; model: f.modele; cacheBuffer: 2000
        add: Transition { enabled: f.anime; NumberAnimation { property: "x"; from: 420; to: 0; duration: 380; easing.type: Easing.OutBack; easing.overshoot: 0.9 } NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 220 } }
        remove: Transition { enabled: f.anime; NumberAnimation { property: "x"; to: 420; duration: 260; easing.type: Easing.InCubic } NumberAnimation { property: "opacity"; to: 0; duration: 240 } }
        displaced: Transition { enabled: f.anime; NumberAnimation { property: "y"; duration: 300; easing.type: Easing.OutCubic } NumberAnimation { properties: "opacity"; to: 1; duration: 120 } NumberAnimation { property: "x"; to: 0; duration: 200 } }
        delegate: Carte {
            id: k
            required property int index
            required property var model
            width: ListView.view.width
            m: model
            ecran: true
            readonly property int duree: model.type === NM.Notifications.JobType ? (encours ? 0 : 6000) : model.urgency === NM.Notifications.CriticalUrgency ? 0 : model.timeout > 0 ? model.timeout : model.timeout === 0 ? 0 : f.reglages.popupTimeout
            reste: duree > 0 ? compte.v : 1
            readonly property var ici: f.modele.index(index, 0)
            onFerme: f.modele.close(f.modele.index(index, 0))
            onOuvre: f.modele.invokeDefaultAction(f.modele.index(index, 0), fin())
            onAgit: nom => f.modele.invokeAction(f.modele.index(index, 0), nom, fin())
            onRepondu: t => f.modele.reply(f.modele.index(index, 0), t, fin())
            onPause: f.modele.suspendJob(f.modele.index(index, 0))
            onReprend: f.modele.resumeJob(f.modele.index(index, 0))
            onArrete: f.modele.killJob(f.modele.index(index, 0))
            onLien: u => f.lien(u)
            onSurvoleChanged: if (survole) model.read = true
            onRepondChanged: f.ecrit = repond
            Component.onDestruction: if (repond) f.ecrit = false
            function fin() { return model.resident ? NM.Notifications.None : NM.Notifications.Close }
            function expire() { if (model.resident || ((model.hasDefaultAction || (model.actionNames || []).length || model.hasReplyAction) && !model.transient)) model.expired = true; else f.modele.expire(f.modele.index(index, 0)) }
            Component.onCompleted: { f.modele.stopTimeout(f.modele.index(index, 0)); f.modele.playSoundHint(f.modele.index(index, 0)) }
            QtObject { id: compte; property real v: 1 }
            NumberAnimation { target: compte; property: "v"; from: 1; to: 0; duration: Math.max(1, k.duree); running: k.duree > 0; paused: running && k.survole; onFinished: k.expire() }
        }
    }
}
