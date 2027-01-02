// Le volet à droite : les notifications rangées par application, puis le calendrier.
import QtQuick
import QtQuick.Window
import QtQuick.Layouts
import QtQuick.Controls as QQC
import org.kde.kirigami as Kirigami
import org.kde.layershell as LayerShell
import org.kde.notificationmanager as NM

Window {
    id: f
    property var histoire
    property bool silence: false
    property string raison: "" // pourquoi et jusqu'à quand
    property int minute: 0
    property bool anime: true
    property alias calendrier: cal
    property bool ouvert: false
    signal tait(bool oui)
    signal versReglages()
    signal lien(string url)
    signal efface()
    signal ferme()
    color: "transparent"; transientParent: null; flags: Qt.FramelessWindowHint
    width: Screen.width; height: Screen.height
    visible: ouvert || part.running
    LayerShell.Window.scope: "foxcyan-volet"
    LayerShell.Window.layer: LayerShell.Window.LayerTop
    LayerShell.Window.anchors: LayerShell.Window.AnchorTop | LayerShell.Window.AnchorBottom | LayerShell.Window.AnchorLeft | LayerShell.Window.AnchorRight
    LayerShell.Window.exclusionZone: 0
    LayerShell.Window.keyboardInteractivity: LayerShell.Window.KeyboardInteractivityOnDemand
    property bool eu: false
    onActiveChanged: if (active) eu = true; else if (eu && ouvert) ferme() // un clic ailleurs
    onOuvertChanged: if (ouvert) { eu = false; part.stop(); ouverts = ({}); range(); cal.revient(); defile.contentY = 0; arrive.restart(); requestActivate() } else { arrive.stop(); part.restart() }
    ParallelAnimation { id: arrive
        NumberAnimation { target: glisse; property: "x"; from: f.anime ? 400 : 0; to: 0; duration: 260; easing.type: Easing.OutCubic }
        NumberAnimation { target: colonne; property: "opacity"; from: 0; to: 1; duration: 160 } }
    ParallelAnimation { id: part
        NumberAnimation { target: glisse; property: "x"; to: f.anime ? 400 : 0; duration: 180; easing.type: Easing.InCubic }
        NumberAnimation { target: colonne; property: "opacity"; to: 0; duration: 180 } }

    // ---- les lignes du modèle, vivantes, rangées par application
    Instantiator { id: lignes; model: f.histoire; delegate: QtObject { required property var model; required property int index } onObjectAdded: bientot.restart(); onObjectRemoved: bientot.restart() }
    Timer { id: bientot; interval: 30; onTriggered: f.range() }
    property var groupes: []
    property var ouverts: ({})
    function range() {
        const g = [], par = {}, l = []
        for (let i = 0; i < lignes.count; i++) { const o = lignes.objectAt(i); if (o && o.model) l.push(o) }
        l.sort((a, b) => a.index - b.index)
        for (const o of l) { const k = String(o.model.desktopEntry || o.model.notifyRcName || o.model.applicationName || "?"); if (!(k in par)) { par[k] = g.length; g.push({ cle: k, l: [] }) } g[par[k]].l.push(o) }
        groupes = g
    }
    function deplie(k) { const o = Object.assign({}, ouverts); o[k] = !o[k]; ouverts = o }
    function fin(o) { return o.model.resident ? NM.Notifications.None : NM.Notifications.Close }
    function ix(o) { return histoire.index(o.index, 0) }

    MouseArea { anchors.fill: parent; acceptedButtons: Qt.AllButtons; onClicked: f.ferme() }
    Item { focus: true; Keys.onEscapePressed: f.ferme() }
    component Bloc: Rectangle { radius: 9; border.width: 1; border.color: "#3300e5ff"; gradient: Gradient { GradientStop { position: 0; color: "#f70a1f27" } GradientStop { position: 1; color: "#f704141a" } } MouseArea { anchors.fill: parent; acceptedButtons: Qt.AllButtons } }

    Column {
        id: colonne
        anchors.right: parent.right; anchors.bottom: parent.bottom; anchors.margins: 12; width: Math.min(366, parent.width - 24); spacing: 12
        transform: Translate { id: glisse }
        Bloc {
            id: notifs
            width: parent.width; clip: true
            readonly property real place: f.height - 24 - 12 - bas.height
            height: Math.min(place, tete.implicitHeight + 24 + Math.max(f.groupes.length ? 0 : 110, pile.implicitHeight))
            Behavior on height { enabled: f.anime && f.ouvert && !arrive.running; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
            ColumnLayout {
                id: tete
                x: 16; y: 10; width: parent.width - 30; spacing: 8
                RowLayout { Layout.fillWidth: true; spacing: 8
                    Text { Layout.fillWidth: true; text: "Notifications"; color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 14 }
                    Bouton { implicitWidth: 30; implicitHeight: 28; plein: true; allume: f.silence; image: "notifications-disabled-symbolic"; bulle: f.silence ? "Éteindre « Ne pas déranger »" : "Ne pas déranger"; onClicked: f.tait(!f.silence) }
                    Bouton { implicitHeight: 28; plein: true; text: "Effacer tout"; enabled: f.groupes.length > 0; opacity: enabled ? 1 : .45; onClicked: f.efface() }
                }
                ColumnLayout { visible: f.silence; Layout.fillWidth: true; Layout.topMargin: 4; spacing: 3
                    Text { Layout.fillWidth: true; wrapMode: Text.Wrap; text: "« Ne pas déranger » est activé"; color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 13; font.weight: Font.DemiBold }
                    Text { Layout.fillWidth: true; wrapMode: Text.Wrap; text: f.raison; color: "#a9c6cd"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 13 }
                    Text { Layout.topMargin: 5; Layout.bottomMargin: 6; text: "Paramètres de notification"; color: "#00e5ff"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 13; font.underline: true; HoverHandler { cursorShape: Qt.PointingHandCursor } TapHandler { onTapped: f.versReglages() } }
                }
            }
            Flickable {
                id: defile
                anchors.top: tete.bottom; anchors.topMargin: 6; anchors.bottom: parent.bottom; anchors.bottomMargin: 6; x: 5; width: parent.width - 10
                clip: true; contentHeight: pile.implicitHeight; boundsBehavior: Flickable.StopAtBounds
                QQC.ScrollBar.vertical: QQC.ScrollBar { policy: defile.contentHeight > defile.height + 1 ? QQC.ScrollBar.AsNeeded : QQC.ScrollBar.AlwaysOff; padding: 0; width: 4; background: null; contentItem: Rectangle { implicitWidth: 4; radius: 2; color: "#00e5ff"; opacity: defile.moving || parent.hovered || parent.pressed ? .8 : .3; Behavior on opacity { NumberAnimation { duration: 200 } } } }
                Column {
                    id: pile
                    width: parent.width - (defile.contentHeight > defile.height + 1 ? 7 : 0); spacing: 4
                    Repeater {
                        model: f.groupes.length
                        delegate: Column {
                            id: g
                            required property int index
                            readonly property var l: (f.groupes[index] || { l: [] }).l
                            readonly property string cle: (f.groupes[index] || { cle: "" }).cle
                            readonly property var un: l.length && l[0].model ? l[0].model : ({})
                            readonly property bool tout: !!f.ouverts[cle]
                            width: pile.width; spacing: 4; bottomPadding: 4
                            Item { width: parent.width; height: 32
                                HoverHandler { id: surTete }
                                Kirigami.Icon { id: ico; x: 11; width: 16; height: 16; anchors.verticalCenter: parent.verticalCenter; readonly property bool sans: !g.un.applicationIconName || g.un.applicationIconName === "preferences-desktop-notification"; source: sans ? "notifications-symbolic" : g.un.applicationIconName; isMask: sans; color: "#00e5ff" }
                                Text { anchors.left: ico.right; anchors.leftMargin: 8; anchors.right: parent.right; anchors.rightMargin: 40; anchors.verticalCenter: parent.verticalCenter; elide: Text.ElideRight; textFormat: Text.PlainText; text: (g.un.applicationName || "Système") + (g.un.originName ? " · " + g.un.originName : ""); color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 12 }
                                Bouton { anchors.right: parent.right; anchors.rightMargin: 8; anchors.verticalCenter: parent.verticalCenter; visible: surTete.hovered; implicitWidth: 26; implicitHeight: 24; image: "window-close-symbolic"; bulle: "Effacer celles de cette appli"; onClicked: { for (const o of g.l.slice().sort((a, b) => b.index - a.index)) if (o.model.closable !== false) f.histoire.close(f.ix(o)) } }
                            }
                            Repeater {
                                model: g.tout ? Math.min(40, g.l.length) : Math.min(1, g.l.length)
                                delegate: Carte {
                                    id: k
                                    required property int index
                                    readonly property var o: g.l[index] || null
                                    width: g.width; plat: true; m: o && o.model ? o.model : ({}); age: f.minute
                                    onFerme: f.histoire.close(f.ix(o))
                                    onOuvre: { f.histoire.invokeDefaultAction(f.ix(o), f.fin(o)); f.ferme() }
                                    onAgit: nom => f.histoire.invokeAction(f.ix(o), nom, f.fin(o))
                                    onRepondu: t => f.histoire.reply(f.ix(o), t, f.fin(o))
                                    onPause: f.histoire.suspendJob(f.ix(o))
                                    onReprend: f.histoire.resumeJob(f.ix(o))
                                    onArrete: f.histoire.killJob(f.ix(o))
                                    onLien: u => { f.lien(u); f.ferme() }
                                    autres: index === 0 && !g.tout ? g.l.length - 1 : 0
                                    replie: g.tout && g.l.length > 1 && index === Math.min(40, g.l.length) - 1
                                    onToutes: f.deplie(g.cle)
                                }
                            }
                        }
                    }
                }
            }
            Text { visible: !f.groupes.length; anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: parent.bottom; anchors.bottomMargin: 46; text: "Aucune nouvelle notification"; color: "#a9c6cd"; font.family: Kirigami.Theme.defaultFont.family; font.pixelSize: 13 }
        }
        Bloc { id: bas; width: parent.width; height: cal.implicitHeight; clip: true; Calendrier { id: cal; width: parent.width; height: implicitHeight } }
    }
}
