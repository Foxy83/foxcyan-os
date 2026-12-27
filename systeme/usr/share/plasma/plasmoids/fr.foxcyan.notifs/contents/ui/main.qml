// Centre de notifications de FoxcyanOS : cloche animée, notifications qui surgissent, et volet avec l'historique.
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls as QQC
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore
import org.kde.kirigami as Kirigami
import org.kde.kcmutils as KCMUtils
import org.kde.notificationmanager as NM

PlasmoidItem {
    id: root
    readonly property bool anime: Kirigami.Units.longDuration > 1
    readonly property bool principal: Plasmoid.containment.screen <= 0
    readonly property int neuves: histoire.unreadNotificationsCount
    property bool silence: false
    readonly property var choix: reglages
    property int minute: 0
    Plasmoid.icon: silence ? "notifications-disabled-symbolic" : "notifications-symbolic"
    Plasmoid.status: PlasmaCore.Types.ActiveStatus
    toolTipMainText: silence ? "Ne pas déranger" : "Notifications"
    toolTipSubText: neuves > 0 ? neuves + (neuves > 1 ? " nouvelles" : " nouvelle") : "Rien de nouveau"
    preferredRepresentation: compactRepresentation
    activationTogglesExpanded: true
    hideOnWindowDeactivate: true
    onExpandedChanged: () => {
        if (!root.expanded) { histoire.lastRead = undefined; return }
        // vues dans le centre : elles ne reviennent pas à l'écran en le fermant, et leurs boutons restent utilisables
        for (let i = surgies.count - 1; i >= 0; --i) { const x = surgies.index(i, 0); if (surgies.data(x, NM.Notifications.TypeRole) !== NM.Notifications.JobType) surgies.setData(x, true, NM.Notifications.DismissedRole) }
    }

    NM.Settings { id: reglages; onNotificationsInhibitedUntilChanged: root.regarde(); onNotificationsInhibitedByApplicationChanged: root.regarde(); onFullscreenFocusedChanged: root.regarde(); onScreensMirroredChanged: root.regarde() }
    function regarde() {
        const t = reglages.notificationsInhibitedUntil.getTime()
        silence = (!isNaN(t) && Date.now() < t) || reglages.notificationsInhibitedByApplication || (reglages.inhibitNotificationsWhenFullscreen && reglages.fullscreenFocused) || (reglages.inhibitNotificationsWhenScreensMirrored && reglages.screensMirrored)
        if (NM.Server.inhibited !== silence) NM.Server.inhibited = silence
    }
    function tait(jusque) { // date, ou rien pour rétablir
        reglages.notificationsInhibitedUntil = jusque
        if (!jusque) { reglages.revokeApplicationInhibitions(); reglages.fullscreenFocused = false; reglages.screensMirrored = false }
        reglages.save(); regarde()
    }
    Timer { interval: 30000; repeat: true; running: true; onTriggered: { root.minute++; root.regarde() } }
    Component.onCompleted: { regarde(); place() }

    NM.Notifications {
        id: surgies
        limit: 6
        showExpired: false; showDismissed: false; showAddedDuringInhibition: false
        blacklistedDesktopEntries: reglages.popupBlacklistedApplications
        blacklistedNotifyRcNames: reglages.popupBlacklistedServices
        whitelistedDesktopEntries: root.silence ? reglages.doNotDisturbPopupWhitelistedApplications : []
        whitelistedNotifyRcNames: root.silence ? reglages.doNotDisturbPopupWhitelistedServices : []
        showJobs: reglages.jobsInNotifications
        sortMode: NM.Notifications.SortByTypeAndUrgency
        sortOrder: Qt.AscendingOrder
        groupMode: NM.Notifications.GroupDisabled
        urgencies: (!root.silence || reglages.criticalPopupsInDoNotDisturbMode ? NM.Notifications.CriticalUrgency : 0) | (root.silence ? 0 : NM.Notifications.NormalUrgency) | (!root.silence && reglages.lowPriorityPopups ? NM.Notifications.LowUrgency : 0)
    }
    NM.Notifications {
        id: histoire
        showExpired: true; showDismissed: true
        showJobs: reglages.jobsInNotifications
        sortMode: NM.Notifications.SortByDate
        sortOrder: Qt.DescendingOrder
        groupMode: NM.Notifications.GroupDisabled
        blacklistedDesktopEntries: Array.from(reglages.historyBlacklistedApplications || []).filter(x => x !== "@other") // les petites applis comptent aussi
        blacklistedNotifyRcNames: reglages.historyBlacklistedServices
        urgencies: NM.Notifications.CriticalUrgency | NM.Notifications.NormalUrgency | (reglages.lowPriorityHistory ? NM.Notifications.LowUrgency : 0)
    }
    // une fenêtre à part : déclarée dans la barre, elle attendrait que celle-ci « s'ouvre » pour s'afficher
    Component { id: surgitType; Surgit { modele: surgies; reglages: root.choix; cache: root.expanded; onLien: u => Qt.openUrlExternally(u) } }
    property var surgit: null
    function place() { if (principal && !surgit) surgit = surgitType.createObject(null); else if (!principal && surgit) { surgit.destroy(); surgit = null } }
    onPrincipalChanged: place()
    Component.onDestruction: if (surgit) surgit.destroy()

    compactRepresentation: MouseArea {
        id: cloche
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.MiddleButton
        activeFocusOnTab: true
        Accessible.role: Accessible.Button
        Accessible.name: "Notifications"
        Layout.minimumWidth: Math.round(height * 0.86)
        Layout.preferredWidth: Math.round(height * 0.86)
        property bool etait: false
        onPressed: etait = root.expanded
        onClicked: e => { if (e.button === Qt.MiddleButton) root.tait(root.silence ? undefined : new Date(Date.now() + 366 * 864e5)); else root.expanded = !etait }
        Rectangle { anchors.fill: parent; anchors.margins: 4; radius: 9; color: root.expanded ? "#2600e5ff" : cloche.containsMouse ? "#1600e5ff" : "transparent"; Behavior on color { ColorAnimation { duration: 140 } } }
        Kirigami.Icon {
            id: dessin
            anchors.centerIn: parent; width: Math.round(Math.min(parent.width, parent.height) * 0.54); height: width
            source: root.silence ? "notifications-disabled-symbolic" : "notifications-symbolic"; isMask: true
            color: root.neuves > 0 && !root.silence ? "#00e5ff" : "#eefcff"
            transformOrigin: Item.Top
            scale: cloche.pressed ? 0.85 : 1; Behavior on scale { NumberAnimation { duration: 130; easing.type: Easing.OutCubic } }
        }
        SequentialAnimation { id: sonne
            NumberAnimation { target: dessin; property: "rotation"; to: 20; duration: 90; easing.type: Easing.OutQuad }
            NumberAnimation { target: dessin; property: "rotation"; to: -17; duration: 150; easing.type: Easing.InOutQuad }
            NumberAnimation { target: dessin; property: "rotation"; to: 11; duration: 140; easing.type: Easing.InOutQuad }
            NumberAnimation { target: dessin; property: "rotation"; to: -6; duration: 130; easing.type: Easing.InOutQuad }
            NumberAnimation { target: dessin; property: "rotation"; to: 0; duration: 140; easing.type: Easing.OutQuad }
        }
        Connections { target: root; property int avant: 0; function onNeuvesChanged() { if (root.neuves > avant && root.anime && !root.silence) { sonne.restart(); gonfle.restart() } avant = root.neuves } }
        Rectangle {
            id: pastille
            visible: scale > 0.05
            scale: root.neuves > 0 && !root.expanded ? 1 : 0; Behavior on scale { NumberAnimation { duration: 260; easing.type: Easing.OutBack } }
            x: dessin.x + dessin.width * 0.55; y: dessin.y - 5
            width: Math.max(16, nombre.implicitWidth + 8); height: 16; radius: 8; color: "#00e5ff"
            Text { id: nombre; anchors.centerIn: parent; text: root.neuves > 99 ? "99+" : root.neuves; color: "#021014"; font.pixelSize: 10; font.bold: true }
            Rectangle { id: onde; anchors.centerIn: parent; width: parent.width; height: 16; radius: 8; color: "transparent"; border.width: 2; border.color: "#00e5ff"; opacity: 0
                ParallelAnimation { id: gonfle; NumberAnimation { target: onde; property: "scale"; from: 1; to: 2.4; duration: 620; easing.type: Easing.OutCubic } NumberAnimation { target: onde; property: "opacity"; from: 0.9; to: 0; duration: 620 } } }
        }
        Rectangle { // avancement des tâches en cours
            visible: histoire.activeJobsCount > 0; anchors.bottom: parent.bottom; anchors.bottomMargin: 5; anchors.horizontalCenter: parent.horizontalCenter; width: parent.width * 0.6; height: 3; radius: 2; color: "#33ffffff"
            Rectangle { height: 3; radius: 2; color: "#00e5ff"; width: parent.width * histoire.jobsPercentage / 100; Behavior on width { NumberAnimation { duration: 300 } } }
        }
    }

    fullRepresentation: Item {
        id: volet
        Layout.preferredWidth: 420; Layout.minimumWidth: 380; Layout.maximumWidth: 480
        Layout.preferredHeight: 640; Layout.minimumHeight: 420; Layout.maximumHeight: 820
        Connections { target: root; function onExpandedChanged() { if (root.expanded) { liste.positionViewAtBeginning(); entree.restart() } } }
        Component.onCompleted: entree.start()
        ParallelAnimation { id: entree
            NumberAnimation { target: dedans; property: "opacity"; from: 0; to: 1; duration: 200 }
            NumberAnimation { target: glisse; property: "y"; from: root.anime ? 46 : 0; to: 0; duration: 320; easing.type: Easing.OutCubic }
        }
        ColumnLayout {
            id: dedans
            anchors.fill: parent; anchors.margins: 10; spacing: 10
            transform: Translate { id: glisse }
            RowLayout {
                Layout.fillWidth: true
                Text { Layout.fillWidth: true; text: "Notifications"; color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pointSize: Kirigami.Theme.defaultFont.pointSize * 1.4; font.weight: Font.DemiBold }
                Bouton { image: "configure-symbolic"; bulle: "Réglages des notifications"; onClicked: { root.expanded = false; KCMUtils.KCMLauncher.openSystemSettings("kcm_notifications") } }
                Bouton { text: "Tout effacer"; visible: liste.count > 0; onClicked: vide.start() }
            }
            Rectangle {
                Layout.fillWidth: true; implicitHeight: tait.implicitHeight + 24; radius: 13; border.width: 1; border.color: root.silence ? "#8800e5ff" : "#3300e5ff"
                gradient: Gradient { orientation: Gradient.Horizontal; GradientStop { position: 0; color: root.silence ? "#5500788a" : "#66103542" } GradientStop { position: 1; color: "#66061419" } }
                Behavior on implicitHeight { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
                clip: true
                ColumnLayout {
                    id: tait
                    x: 14; y: 12; width: parent.width - 28; spacing: 9
                    RowLayout { Layout.fillWidth: true; spacing: 10
                        Kirigami.Icon { implicitWidth: 20; implicitHeight: 20; source: "notifications-disabled-symbolic"; isMask: true; color: root.silence ? "#00e5ff" : "#96b6bf" }
                        ColumnLayout { Layout.fillWidth: true; spacing: 0
                            Text { Layout.fillWidth: true; text: "Ne pas déranger"; color: "#eefcff"; font: Kirigami.Theme.defaultFont }
                            Text { Layout.fillWidth: true; elide: Text.ElideRight; visible: root.silence; color: "#96b6bf"; font: Kirigami.Theme.smallFont; text: { root.minute; const t = reglages.notificationsInhibitedUntil; const r = t.getTime() - Date.now(); return isNaN(r) || r < 0 ? "Demandé par une application ou le plein écran" : r > 30 * 864e5 ? "Jusqu’à ce que tu l’éteignes" : "Jusqu’à " + Qt.formatDateTime(t, r > 864e5 ? "dddd HH:mm" : "HH:mm") } }
                        }
                        Rectangle { // interrupteur
                            implicitWidth: 44; implicitHeight: 24; radius: 12; color: root.silence ? "#00e5ff" : "#1d3f4a"; activeFocusOnTab: true; Accessible.role: Accessible.CheckBox; Accessible.name: "Ne pas déranger"; Accessible.checked: root.silence
                            Behavior on color { ColorAnimation { duration: 160 } }
                            Rectangle { width: 18; height: 18; radius: 9; y: 3; x: root.silence ? 23 : 3; color: root.silence ? "#021014" : "#c3dde3"; Behavior on x { NumberAnimation { duration: 220; easing.type: Easing.OutBack } } }
                            function change() { root.tait(root.silence ? undefined : new Date(Date.now() + 366 * 864e5)) }
                            TapHandler { onTapped: parent.change() }
                            Keys.onSpacePressed: change()
                        }
                    }
                    Flow { Layout.fillWidth: true; spacing: 7
                        Bouton { plein: true; text: "1 heure"; onClicked: root.tait(new Date(Date.now() + 36e5)) }
                        Bouton { plein: true; text: "4 heures"; onClicked: root.tait(new Date(Date.now() + 4 * 36e5)) }
                        Bouton { plein: true; text: "Jusqu’à demain 8 h"; onClicked: { const d = new Date(); d.setDate(d.getDate() + 1); d.setHours(8, 0, 0, 0); root.tait(d) } }
                    }
                }
            }
            ListView {
                id: liste
                Layout.fillWidth: true; Layout.fillHeight: true
                clip: true; spacing: 9; model: histoire; cacheBuffer: 1200
                boundsBehavior: Flickable.DragAndOvershootBounds
                QQC.ScrollBar.vertical: QQC.ScrollBar { policy: liste.contentHeight > liste.height ? QQC.ScrollBar.AsNeeded : QQC.ScrollBar.AlwaysOff }
                populate: Transition { id: arrive; enabled: root.anime; SequentialAnimation { PropertyAction { property: "opacity"; value: 0 } PauseAnimation { duration: Math.min(8, arrive.ViewTransition.index) * 35 } ParallelAnimation { NumberAnimation { property: "opacity"; to: 1; duration: 200 } NumberAnimation { property: "x"; from: 60; to: 0; duration: 300; easing.type: Easing.OutCubic } } } }
                add: Transition { enabled: root.anime; NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 220 } NumberAnimation { property: "scale"; from: 0.9; to: 1; duration: 280; easing.type: Easing.OutBack } }
                remove: Transition { enabled: root.anime; NumberAnimation { property: "opacity"; to: 0; duration: 180 } NumberAnimation { property: "x"; to: 420; duration: 240; easing.type: Easing.InCubic } }
                displaced: Transition { enabled: root.anime; NumberAnimation { property: "y"; duration: 280; easing.type: Easing.OutCubic } NumberAnimation { properties: "opacity,scale"; to: 1; duration: 120 } NumberAnimation { property: "x"; to: 0; duration: 160 } }
                delegate: Carte {
                    required property int index
                    required property var model
                    width: ListView.view.width
                    m: model
                    age: root.minute
                    readonly property real part: vide.running ? Math.max(0, Math.min(1, vide.v * 1.6 - Math.min(8, index) * 0.075)) : 0
                    transform: Translate { x: part * 460 }
                    function fin() { return model.resident ? NM.Notifications.None : NM.Notifications.Close }
                    onFerme: histoire.close(histoire.index(index, 0))
                    onOuvre: { histoire.invokeDefaultAction(histoire.index(index, 0), fin()); root.expanded = false }
                    onAgit: nom => histoire.invokeAction(histoire.index(index, 0), nom, fin())
                    onRepondu: t => histoire.reply(histoire.index(index, 0), t, fin())
                    onPause: histoire.suspendJob(histoire.index(index, 0))
                    onReprend: histoire.resumeJob(histoire.index(index, 0))
                    onArrete: histoire.killJob(histoire.index(index, 0))
                    onLien: u => { Qt.openUrlExternally(u); root.expanded = false }
                }
                ColumnLayout {
                    anchors.centerIn: parent; spacing: 10; opacity: liste.count === 0 ? 1 : 0; visible: opacity > 0
                    Behavior on opacity { NumberAnimation { duration: 260 } }
                    Kirigami.Icon { Layout.alignment: Qt.AlignHCenter; implicitWidth: 56; implicitHeight: 56; source: "notifications-symbolic"; isMask: true; color: "#2f6f7d" }
                    Text { Layout.alignment: Qt.AlignHCenter; text: "Rien de nouveau"; color: "#96b6bf"; font: Kirigami.Theme.defaultFont }
                }
            }
        }
        // tout effacer : les cartes partent l'une après l'autre
        SequentialAnimation { id: vide; property real v: 0
            NumberAnimation { target: vide; property: "v"; from: 0; to: 1; duration: root.anime ? 430 : 1; easing.type: Easing.InCubic }
            ScriptAction { script: { for (let i = histoire.count - 1; i >= 0; --i) { const x = histoire.index(i, 0); if (histoire.data(x, NM.Notifications.ClosableRole)) histoire.close(x) } histoire.clear(NM.Notifications.ClearExpired) } }
        }
    }
}
