// Une notification ou une tâche en cours. Sert à l'écran et dans le centre.
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls as QQC
import org.kde.kirigami as Kirigami
import org.kde.notificationmanager as NM

Item {
    id: c
    property var m // ligne du modèle
    property bool ecran: false // vrai pour celles qui surgissent
    property bool plat: false // vrai dans le volet : l'appli est déjà nommée au-dessus
    property bool deplie: false
    property int autres: 0 // combien d'autres de la même appli
    property bool replie: false
    signal toutes()
    property real reste: 1 // temps restant, de 1 à 0
    property int age: 0 // change chaque minute pour rafraîchir l'heure
    readonly property bool tache: m.type === NM.Notifications.JobType
    readonly property bool encours: tache && m.jobState !== NM.Notifications.JobStateStopped
    readonly property bool grave: !tache && m.urgency === NM.Notifications.CriticalUrgency
    readonly property bool survole: vu.hovered || champ.activeFocus
    property bool repond: false
    signal ferme()
    signal ouvre()
    signal agit(string nom)
    signal repondu(string texte)
    signal pause()
    signal reprend()
    signal arrete()
    signal lien(string url)
    implicitHeight: fond.height
    function depuis(t) {
        age
        if (!t) return ""
        const s = Math.max(0, (Date.now() - t.getTime()) / 1000)
        if (isNaN(s) || s < 60) return "à l’instant"
        if (s < 3600) return "il y a " + Math.floor(s / 60) + " min"
        const h = new Date(); h.setHours(0, 0, 0, 0)
        return t >= h ? Qt.formatTime(t, "HH:mm") : t >= new Date(h - 864e5) ? "hier, " + Qt.formatTime(t, "HH:mm") : Qt.formatDateTime(t, "d MMM, HH:mm")
    }
    HoverHandler { id: vu }

    Rectangle {
        id: fond
        width: parent.width
        height: corps.implicitHeight + 24
        Behavior on height { enabled: Kirigami.Units.longDuration > 1; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
        radius: c.plat ? 5 : 13
        clip: true
        gradient: Gradient { GradientStop { position: 0; color: c.plat ? (c.survole ? "#2400e5ff" : "#1400e5ff") : c.survole ? "#fa123d4a" : c.ecran ? "#f70d303c" : "#cc0d303c" } GradientStop { position: 1; color: c.plat ? (c.survole ? "#2400e5ff" : "#1400e5ff") : c.ecran ? "#f7051015" : "#cc06161c" } }
        border.width: 1; border.color: c.grave ? "#ffc966" : c.plat ? "#1400e5ff" : c.survole ? "#8800e5ff" : "#4400e5ff"
        Behavior on border.color { ColorAnimation { duration: 150 } }
        // glisser sur le côté pour ranger
        x: 0
        opacity: 1 - Math.min(0.8, Math.abs(x) / width)
        Behavior on x { enabled: !tire.active; NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
        DragHandler { id: tire; yAxis.enabled: false; enabled: c.m.closable !== false; onActiveChanged: if (!active) { if (Math.abs(fond.x) > fond.width * 0.3) { fond.x = fond.x > 0 ? fond.width + 60 : -fond.width - 60; part.start() } else fond.x = 0 } }
        Timer { id: part; interval: 190; onTriggered: c.ferme() }
        TapHandler { enabled: !!c.m.hasDefaultAction; onTapped: c.ouvre() }
        TapHandler { acceptedButtons: Qt.MiddleButton; onTapped: c.ferme() }

        Rectangle { width: 3; radius: 2; x: 5; y: 14; height: parent.height - 28; visible: !c.plat || c.grave; color: c.grave ? "#ffc966" : "#00e5ff"; opacity: c.ecran || c.grave ? 0.9 : 0.35 }

        ColumnLayout {
            id: corps
            x: c.plat ? 12 : 18; y: 12; width: parent.width - (c.plat ? 24 : 30); spacing: 6
            RowLayout { // dans le volet : l'heure, et une flèche s'il y a plus à lire
                visible: c.plat; Layout.fillWidth: true; spacing: 5; Layout.preferredHeight: 20
                Text { text: c.depuis(isNaN(c.m.updated) ? c.m.created : c.m.updated); color: "#a9c6cd"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 11 }
                Kirigami.Icon { visible: texte.truncated || c.deplie; implicitWidth: 14; implicitHeight: 14; source: "arrow-down-symbolic"; isMask: true; color: "#a9c6cd"; rotation: c.deplie ? 180 : 0; Behavior on rotation { NumberAnimation { duration: 160 } } }
                Item { Layout.fillWidth: true; Layout.fillHeight: true; }
                Bouton { visible: c.survole && c.m.closable !== false; implicitWidth: 24; implicitHeight: 20; image: "window-close-symbolic"; bulle: "Fermer"; onClicked: c.ferme() }
                TapHandler { onTapped: if (texte.truncated || c.deplie) c.deplie = !c.deplie }
            }
            RowLayout {
                visible: !c.plat
                Layout.fillWidth: true; spacing: 8
                Kirigami.Icon { implicitWidth: 18; implicitHeight: 18; source: c.m.applicationIconName || "notifications"; visible: valid }
                Text { Layout.fillWidth: true; text: (c.m.applicationName || "") + (c.m.originName ? " · " + c.m.originName : ""); textFormat: Text.PlainText; elide: Text.ElideRight; color: "#96b6bf"; font: Kirigami.Theme.smallFont }
                Text { text: c.depuis(isNaN(c.m.updated) ? c.m.created : c.m.updated); color: "#96b6bf"; font: Kirigami.Theme.smallFont; visible: !croix.visible }
                Bouton { id: croix; visible: c.survole && c.m.closable !== false; implicitWidth: 24; implicitHeight: 20; image: "window-close-symbolic"; bulle: "Fermer"; onClicked: c.ferme() }
            }
            RowLayout {
                Layout.fillWidth: true; spacing: 12
                ColumnLayout {
                    Layout.fillWidth: true; Layout.alignment: Qt.AlignTop; spacing: 3
                    Text { Layout.fillWidth: true; visible: text !== ""; text: c.m.summary || ""; textFormat: Text.PlainText; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight; color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pointSize: Kirigami.Theme.defaultFont.pointSize; font.weight: Font.DemiBold }
                    Text { Layout.fillWidth: true; id: texte; visible: text !== ""; text: c.m.body || ""; textFormat: Text.StyledText; wrapMode: Text.Wrap; maximumLineCount: c.plat ? (c.deplie ? 14 : 1) : c.survole ? 12 : 4; elide: Text.ElideRight; color: "#c9e4ea"; linkColor: "#00e5ff"; font: Kirigami.Theme.defaultFont; onLinkActivated: l => c.lien(l) }
                }
                Kirigami.Icon { Layout.alignment: Qt.AlignTop; implicitWidth: c.plat ? 38 : 48; implicitHeight: implicitWidth; source: c.m.image || c.m.iconName || ""; visible: !c.tache && valid && source != "" && source !== c.m.applicationIconName; smooth: true }
            }
            // tâche en cours : copie, téléchargement
            ColumnLayout {
                visible: c.tache; Layout.fillWidth: true; spacing: 6
                Rectangle {
                    Layout.fillWidth: true; implicitHeight: 6; radius: 3; color: "#33000000"; visible: c.encours
                    Rectangle { height: parent.height; radius: 3; width: parent.width * Math.max(0.02, (c.m.percentage || 0) / 100); Behavior on width { NumberAnimation { duration: 260; easing.type: Easing.OutCubic } } gradient: Gradient { orientation: Gradient.Horizontal; GradientStop { position: 0; color: "#0097a7" } GradientStop { position: 1; color: "#00e5ff" } } }
                }
                RowLayout { visible: c.encours; Layout.fillWidth: true
                    Text { Layout.fillWidth: true; text: (c.m.percentage || 0) + " %" + (c.m.jobState === NM.Notifications.JobStateSuspended ? ", en pause" : ""); color: "#96b6bf"; font: Kirigami.Theme.smallFont }
                    Bouton { visible: !!c.m.suspendable; image: c.m.jobState === NM.Notifications.JobStateSuspended ? "media-playback-start-symbolic" : "media-playback-pause-symbolic"; bulle: c.m.jobState === NM.Notifications.JobStateSuspended ? "Reprendre" : "Mettre en pause"; onClicked: c.m.jobState === NM.Notifications.JobStateSuspended ? c.reprend() : c.pause() }
                    Bouton { visible: !!c.m.killable; image: "media-playback-stop-symbolic"; bulle: "Arrêter"; onClicked: c.arrete() }
                }
            }
            Flow {
                Layout.fillWidth: true; spacing: 7; visible: !c.repond && !c.m.expired && (actions.count > 0 || rep.visible)
                Bouton { id: rep; plein: true; visible: !!c.m.hasReplyAction; text: c.m.replyActionLabel || "Répondre"; onClicked: { c.repond = true; champ.forceActiveFocus() } }
                Repeater { id: actions; model: c.m.actionNames || []; delegate: Bouton { required property int index; required property string modelData; plein: true; text: (c.m.actionLabels || [])[index] || modelData; onClicked: c.agit(modelData) } }
            }
            Bouton { visible: c.autres > 0 || c.replie; plein: true; implicitHeight: 26; text: c.replie ? "Voir moins" : "+" + c.autres + (c.autres > 1 ? " notifications" : " notification"); onClicked: c.toutes() }
            RowLayout {
                visible: c.repond; Layout.fillWidth: true
                QQC.TextField { id: champ; Layout.fillWidth: true; placeholderText: c.m.replyPlaceholderText || "Ta réponse"; onAccepted: if (text.trim()) c.repondu(text); Keys.onEscapePressed: { c.repond = false; focus = false } }
                Bouton { plein: true; image: "document-send-symbolic"; bulle: "Envoyer"; enabled: champ.text.trim() !== ""; onClicked: c.repondu(champ.text) }
            }
        }
        Rectangle { visible: c.ecran && c.reste < 1; anchors.bottom: parent.bottom; anchors.bottomMargin: 1; x: 12; height: 2; radius: 1; width: (parent.width - 24) * c.reste; color: "#00e5ff"; opacity: 0.7 }
    }
}
