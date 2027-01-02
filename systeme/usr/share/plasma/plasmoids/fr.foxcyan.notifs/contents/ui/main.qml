// Le coin droit de la barre de FoxcyanOS : langue, heure, cloche, notifications qui surgissent, et volet avec l'historique et le calendrier.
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
    activationTogglesExpanded: false // le volet est une fenêtre à part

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
    property var surgit: null
    function place() { if (principal && !surgit) surgit = surgitType.createObject(null); else if (!principal && surgit) { surgit.destroy(); surgit = null } }
    onPrincipalChanged: place()
    Component.onDestruction: { if (surgit) surgit.destroy(); if (volet) volet.destroy() }

    // ---- le volet
    property bool ouvert: false
    property var volet: null
    function bascule() { if (!volet) volet = voletType.createObject(null); ouvert = !ouvert }
    onOuvertChanged: {
        if (!ouvert) { histoire.lastRead = undefined; return }
        // vues dans le volet : elles ne reviennent pas à l'écran en le fermant, et leurs boutons restent utilisables
        for (let i = surgies.count - 1; i >= 0; --i) { const x = surgies.index(i, 0); if (surgies.data(x, NM.Notifications.TypeRole) !== NM.Notifications.JobType) surgies.setData(x, true, NM.Notifications.DismissedRole) }
    }
    // Windows + N : le bureau veut ouvrir sa propre bulle, on la referme tout de suite et le volet prend la suite
    property bool etait: false
    Plasmoid.onActivated: { etait = ouvert; suite.restart() }
    onExpandedChanged: if (expanded) referme.restart()
    Timer { id: referme; interval: 1; onTriggered: root.expanded = false }
    Timer { id: suite; interval: 90; onTriggered: { root.expanded = false; if (root.ouvert === root.etait) root.bascule() } }
    property real finFocus: 0
    property real reste: 0
    Timer { interval: 500; repeat: true; running: root.finFocus > 0; onTriggered: { root.reste = Math.max(0, (root.finFocus - Date.now()) / 1000); if (root.reste <= 0) { root.finFocus = 0; root.tait(); avis.active = false; avis.active = true } } }
    function pause() { finFocus = 0; reste = 0; tait() }
    Loader { id: avis; active: false; source: "Avis.qml" }
    Component { id: voletType; Volet {
        histoire: histoireBis.m; silence: root.silence; minute: root.minute; anime: root.anime; ouvert: root.ouvert
        raison: { root.minute; const t = reglages.notificationsInhibitedUntil, r = t.getTime() - Date.now(); return (isNaN(r) || r < 0 ? "Demandé par une application ou le plein écran." : r > 30 * 864e5 ? "Jusqu’à ce que tu l’éteignes." : "Jusqu’à " + Qt.formatDateTime(t, r > 864e5 ? "dddd HH:mm" : "HH:mm") + ".") + " Seules les notifications importantes s’affichent à l’écran." }
        calendrier.deplie: Plasmoid.configuration.calendrier; calendrier.minutes: Plasmoid.configuration.minutes; calendrier.reste: root.reste
        calendrier.onPlie: Plasmoid.configuration.calendrier = !Plasmoid.configuration.calendrier
        calendrier.onRegle: m => Plasmoid.configuration.minutes = m
        calendrier.onCommence: { root.finFocus = Date.now() + Plasmoid.configuration.minutes * 6e4; root.reste = Plasmoid.configuration.minutes * 60; root.tait(new Date(root.finFocus)) }
        calendrier.onArrete: root.pause()
        Timer { interval: 1000; repeat: true; running: root.ouvert; triggeredOnStart: true; onTriggered: if (new Date().toDateString() !== parent_la.toDateString()) parent_la = new Date() }
        property date parent_la: new Date()
        calendrier.la: parent_la
        onTait: oui => { root.finFocus = 0; root.reste = 0; root.tait(oui ? new Date(Date.now() + 366 * 864e5) : undefined) }
        onVersReglages: { root.ouvert = false; KCMUtils.KCMLauncher.openSystemSettings("kcm_notifications") }
        onLien: u => Qt.openUrlExternally(u)
        onFerme: root.ouvert = false
        onEfface: { for (let i = histoire_.count - 1; i >= 0; --i) { const x = histoire_.index(i, 0); if (histoire_.data(x, NM.Notifications.ClosableRole)) histoire_.close(x) } histoire_.clear(NM.Notifications.ClearExpired) }
        readonly property var histoire_: histoireBis.m
    } }
    QtObject { id: histoireBis; readonly property var m: histoire } // même nom que la propriété du volet : on passe par ici
    Component { id: surgitType; Surgit { modele: surgies; reglages: root.choix; cache: root.ouvert; onLien: u => Qt.openUrlExternally(u) } }

    // ---- la flèche des icônes cachées passe à gauche, comme sur les barres qu'on connaît
    function fleche() {
        let p = root; while (p && p.parent) p = p.parent
        const file = [p]; let n = 0
        while (file.length && n++ < 6000) { const x = file.shift(); if (!x) continue; if (String(x).startsWith("ExpanderArrow")) { if (x.parent && x.parent.LayoutMirroring) { x.parent.LayoutMirroring.enabled = true; return true } } for (const c of x.children || []) file.push(c) }
        return false
    }
    Timer { property int n: 0; interval: 1500; running: true; repeat: true; onTriggered: if (root.fleche() || ++n > 12) running = false }

    compactRepresentation: Coin {
        Layout.minimumWidth: implicitWidth; Layout.preferredWidth: implicitWidth; Layout.maximumWidth: implicitWidth
        neuves: root.neuves; silence: root.silence; ouvert: root.ouvert; anime: root.anime
        travaux: histoire.activeJobsCount > 0 ? histoire.jobsPercentage / 100 : -1
        onBascule: root.bascule()
        onTait: root.tait(root.silence ? undefined : new Date(Date.now() + 366 * 864e5))
        onClavier: KCMUtils.KCMLauncher.openSystemSettings("kcm_keyboard")
    }
    fullRepresentation: Item { Layout.minimumWidth: 1; Layout.minimumHeight: 1; Layout.preferredWidth: 1; Layout.preferredHeight: 1; Layout.maximumWidth: 1; Layout.maximumHeight: 1 } // sans elle, la barre n'affiche pas le coin
}
