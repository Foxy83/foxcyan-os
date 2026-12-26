// Barre d'applications de FoxcyanOS : épinglées et ouvertes, avec une vague au survol, une pastille qui glisse vers la fenêtre active et des aperçus en direct.
pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Layouts
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore
import org.kde.plasma.extras as PlasmaExtras
import org.kde.kirigami as Kirigami
import org.kde.taskmanager as TaskManager
import org.kde.plasma.private.kicker as Kicker

PlasmoidItem {
    id: root
    readonly property bool debout: Plasmoid.formFactor === PlasmaCore.Types.Vertical
    readonly property bool anime: Kirigami.Units.longDuration > 1
    readonly property int bord: Math.max(24, debout ? width : height)
    readonly property int pas: Math.round(bord * 0.98)
    readonly property color cyan: "#00e5ff"
    readonly property color texte: "#eefcff"
    readonly property color doux: "#96b6bf"
    readonly property var atm: TaskManager.AbstractTasksModel
    property int deplace: -1 // icône tenue à la souris
    preferredRepresentation: fullRepresentation
    Plasmoid.constraintHints: Plasmoid.CanFillArea
    Plasmoid.status: taches.anyTaskDemandsAttention ? PlasmaCore.Types.NeedsAttentionStatus : PlasmaCore.Types.ActiveStatus

    TaskManager.VirtualDesktopInfo { id: bureaux }
    TaskManager.ActivityInfo { id: activites }
    TaskManager.TasksModel {
        id: taches
        screenGeometry: Plasmoid.containment.screenGeometry
        virtualDesktop: bureaux.currentDesktop
        activity: activites.currentActivity
        filterByVirtualDesktop: true
        filterByActivity: true
        hideActivatedLaunchers: true
        launchInPlace: true
        separateLaunchers: false
        sortMode: TaskManager.TasksModel.SortManual
        groupMode: TaskManager.TasksModel.GroupApplications
        groupInline: false
        groupingWindowTasksThreshold: -1
        onLauncherListChanged: Plasmoid.configuration.launchers = launcherList
        Component.onCompleted: launcherList = Plasmoid.configuration.launchers
    }
    Connections { target: Plasmoid.configuration; function onLaunchersChanged() { taches.launcherList = Plasmoid.configuration.launchers } }

    // actions propres à chaque appli (nouvelle fenêtre privée…) : lues dans la liste des applis
    Loader { id: annuaire; active: false; sourceComponent: Item {
        property alias applis: lapplis
        Kicker.RootModel { id: racine; autoPopulate: false; appletInterface: root; flat: true; sorted: true; showSeparators: false; showTopLevelItems: true; showAllApps: true; showAllAppsCategorized: false; showRecentApps: false; showRecentDocs: false; showPowerSession: false; Component.onCompleted: refresh() }
        Instantiator { id: lapplis; model: racine.count > 0 ? racine.modelForRow(racine.count > 1 ? 1 : 0) : null
            delegate: QtObject { required property int index; required property var model; readonly property string ident: String(model.favoriteId || "").replace(/^applications:/, ""); readonly property var actions: model.actionList } }
    } }
    Timer { interval: 8000; running: true; onTriggered: annuaire.active = true }
    function actionsDe(ident) {
        if (!annuaire.item || !ident) return []
        const l = annuaire.item.applis
        for (let i = 0; i < l.count; ++i) { const o = l.objectAt(i); if (o && o.ident === ident) return Array.from(o.actions || []).filter(a => a.actionId === "_kicker_jumpListAction").map(a => ({ texte: a.text, icone: a.icon, faire: () => l.model.trigger(o.index, a.actionId, a.actionArgument) })) }
        return []
    }

    // fenêtres d'une icône : [{ index, titre, ident, reduite, active }]
    function fenetres(i) {
        const p = taches.makeModelIndex(i), r = []
        const lit = x => ({ index: x, titre: String(taches.data(x, Qt.DisplayRole) || ""), ident: String((taches.data(x, atm.WinIdList) || [""])[0] || ""), reduite: !!taches.data(x, atm.IsMinimized), active: !!taches.data(x, atm.IsActive) })
        if (taches.data(p, atm.IsLauncher) || taches.data(p, atm.IsStartup)) return r
        if (taches.data(p, atm.IsGroupParent)) { for (let j = 0; j < taches.rowCount(p); ++j) r.push(lit(taches.makePersistentModelIndex(i, j))) }
        else r.push(lit(taches.makePersistentModelIndex(i)))
        return r
    }
    function appuie(i) {
        const p = taches.makeModelIndex(i)
        if (taches.data(p, atm.IsGroupParent)) {
            const l = fenetres(i), a = l.findIndex(f => f.active)
            taches.requestActivate(a >= 0 ? l[(a + 1) % l.length].index : (l.find(f => !f.reduite) || l[0]).index)
        } else if (taches.data(p, atm.IsMinimized) || !taches.data(p, atm.IsActive)) taches.requestActivate(p)
        else taches.requestToggleMinimized(p)
    }
    function menu(cell) {
        const i = cell.index, p = taches.makePersistentModelIndex(i), url = taches.data(p, atm.LauncherUrlWithoutIcon), ouvert = !taches.data(p, atm.IsLauncher) && !taches.data(p, atm.IsStartup)
        const m = menuType.createObject(cell, { visualParent: cell })
        const met = (texte, icone, faire, on) => { const e = entree.createObject(m, { text: texte, icon: icone || "" }); if (on !== undefined) { e.checkable = true; e.checked = on } e.clicked.connect(faire); m.addMenuItem(e) }
        const trait = () => m.addMenuItem(entree.createObject(m, { separator: true }))
        const l = actionsDe(cell.ident); l.forEach(a => met(a.texte, a.icone, a.faire)); if (l.length) trait()
        if (taches.data(p, atm.CanLaunchNewInstance) || !ouvert) met(ouvert ? "Nouvelle fenêtre" : "Ouvrir", "window-new", () => taches.requestNewInstance(p))
        if (String(url) !== "") { const la = taches.launcherPosition(url) !== -1; met(la ? "Détacher de la barre" : "Épingler à la barre", la ? "window-unpin" : "window-pin", () => la ? taches.requestRemoveLauncher(url) : taches.requestAddLauncher(url)) }
        if (ouvert) {
            trait()
            const n = taches.data(p, atm.IsGroupParent) ? taches.rowCount(taches.makeModelIndex(i)) : 1
            if (n === 1) {
                met("Réduire", "window-minimize", () => taches.requestToggleMinimized(p), !!taches.data(p, atm.IsMinimized))
                met("Agrandir", "window-maximize", () => taches.requestToggleMaximized(p), !!taches.data(p, atm.IsMaximized))
                met("Toujours au-dessus", "window-keep-above", () => taches.requestToggleKeepAbove(p), !!taches.data(p, atm.IsKeepAbove))
                trait()
            }
            met(n > 1 ? "Fermer les " + n + " fenêtres" : "Fermer", "window-close", () => taches.requestClose(p))
        }
        bulle.hideImmediately(); m.openRelative()
    }
    Component { id: menuType; PlasmaExtras.Menu { id: mn; placement: Plasmoid.location === PlasmaCore.Types.TopEdge ? PlasmaExtras.Menu.BottomPosedLeftAlignedPopup : Plasmoid.location === PlasmaCore.Types.LeftEdge ? PlasmaExtras.Menu.RightPosedTopAlignedPopup : Plasmoid.location === PlasmaCore.Types.RightEdge ? PlasmaExtras.Menu.LeftPosedTopAlignedPopup : PlasmaExtras.Menu.TopPosedLeftAlignedPopup; onStatusChanged: if (status === PlasmaExtras.Menu.Closed) mn.destroy(1000) } }
    Component { id: entree; PlasmaExtras.MenuItem {} }

    fullRepresentation: Item {
        id: plein
        readonly property real long: Math.max(1, liste.count) * root.pas
        Layout.fillHeight: !root.debout
        Layout.fillWidth: root.debout
        Layout.minimumWidth: root.debout ? 0 : Math.min(long, root.pas * 4)
        Layout.minimumHeight: root.debout ? Math.min(long, root.pas * 4) : 0
        Layout.preferredWidth: root.debout ? -1 : lisse
        Layout.preferredHeight: root.debout ? lisse : -1
        property real lisse: long
        Behavior on lisse { enabled: root.anime; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
        // la souris, pour la vague
        property real souris: -1000
        property real force: survol.hovered && root.deplace < 0 ? 1 : 0
        Behavior on force { enabled: root.anime; NumberAnimation { duration: 180; easing.type: Easing.OutCubic } }
        HoverHandler { id: survol; onPointChanged: if (hovered) plein.souris = (root.debout ? point.position.y : point.position.x) + (root.debout ? liste.contentY : liste.contentX) }

        DropArea {
            anchors.fill: parent
            property int vise: -1
            function sous(e) { return Math.min(liste.count - 1, Math.max(0, Math.floor(((root.debout ? e.y : e.x) + (root.debout ? liste.contentY : liste.contentX)) / root.pas))) }
            onEntered: e => { if (!e.hasUrls) e.accepted = false }
            onPositionChanged: e => { const i = sous(e); if (i !== vise) { vise = i; ouvre.restart() } }
            onExited: { vise = -1; ouvre.stop() }
            onDropped: e => {
                const i = vise; vise = -1; ouvre.stop()
                if (e.urls.every(u => /\.desktop$/.test(String(u)))) e.urls.forEach(u => taches.requestAddLauncher(u))
                else if (i >= 0) taches.requestOpenUrls(taches.makeModelIndex(i), e.urls)
            }
            Timer { id: ouvre; interval: 500; onTriggered: { const p = taches.makeModelIndex(parent.vise); if (parent.vise >= 0 && !taches.data(p, root.atm.IsLauncher) && !taches.data(p, root.atm.IsGroupParent)) taches.requestActivate(p) } }
        }

        Item {
            anchors.fill: liste
            // pastille de la fenêtre active : elle glisse d'une icône à l'autre
            Rectangle {
                id: pastille
                readonly property int ici: liste.actif
                readonly property real but: Math.max(0, ici) * root.pas + 3 - (root.debout ? liste.contentY : liste.contentX)
                x: root.debout ? 3 : but; y: root.debout ? but : 4
                width: root.debout ? root.bord - 6 : root.pas - 6; height: root.debout ? root.pas - 6 : root.bord - 8
                radius: 11; opacity: ici >= 0 ? 1 : 0; scale: ici >= 0 ? 1 : 0.7
                gradient: Gradient { GradientStop { position: 0; color: "#4d00e5ff" } GradientStop { position: 1; color: "#1400e5ff" } }
                border.width: 1; border.color: "#5500e5ff"
                Behavior on x { enabled: root.anime && pastille.opacity > 0.05; SpringAnimation { spring: 4.2; damping: 0.42; epsilon: 0.3 } }
                Behavior on y { enabled: root.anime && pastille.opacity > 0.05 && root.debout; SpringAnimation { spring: 4.2; damping: 0.42; epsilon: 0.3 } }
                Behavior on opacity { NumberAnimation { duration: 160 } }
                Behavior on scale { NumberAnimation { duration: 220; easing.type: Easing.OutBack } }
            }
            // halo du survol : il suit la souris
            Rectangle {
                readonly property real but: Math.floor(Math.max(0, plein.souris) / root.pas) * root.pas + 3 - (root.debout ? liste.contentY : liste.contentX)
                x: root.debout ? 3 : but; y: root.debout ? but : 4
                width: pastille.width; height: pastille.height; radius: 11; color: "#1f9ff4ff"; opacity: plein.force
                visible: plein.souris >= 0 && plein.souris < plein.long
                Behavior on x { enabled: root.anime && plein.force > 0.1; NumberAnimation { duration: 170; easing.type: Easing.OutCubic } }
                Behavior on y { enabled: root.anime && plein.force > 0.1 && root.debout; NumberAnimation { duration: 170; easing.type: Easing.OutCubic } }
            }
        }

        ListView {
            id: liste
            property int actif: -1
            anchors.fill: parent
            orientation: root.debout ? ListView.Vertical : ListView.Horizontal
            interactive: contentWidth > width + 2 && !root.debout || contentHeight > height + 2 && root.debout
            clip: interactive
            model: taches
            cacheBuffer: 4000
            boundsBehavior: Flickable.StopAtBounds
            add: Transition { enabled: root.anime; NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 200 } NumberAnimation { property: "scale"; from: 0.5; to: 1; duration: 320; easing.type: Easing.OutBack } }
            remove: Transition { enabled: root.anime; NumberAnimation { property: "opacity"; to: 0; duration: 140 } NumberAnimation { property: "scale"; to: 0.5; duration: 160; easing.type: Easing.InCubic } }
            displaced: Transition { enabled: root.anime; NumberAnimation { properties: "x,y"; duration: 260; easing.type: Easing.OutCubic } NumberAnimation { properties: "opacity,scale"; to: 1; duration: 120 } }
            move: Transition { enabled: root.anime; NumberAnimation { properties: "x,y"; duration: 260; easing.type: Easing.OutCubic } }

            delegate: Item {
                id: cell
                required property int index
                required property var model
                readonly property bool lance: !!model.IsStartup
                readonly property bool ouvert: !model.IsLauncher && !lance
                readonly property bool actif: ouvert && !!model.IsActive
                readonly property bool appel: !!model.IsDemandingAttention
                readonly property bool reduite: ouvert && !!model.IsMinimized
                readonly property int nb: model.IsGroupParent ? (model.ChildCount || 2) : ouvert ? 1 : 0
                readonly property string ident: String(model.AppId || "").replace(/^applications:/, "").replace(/(\.desktop)?$/, ".desktop")
                readonly property real loin: Math.abs(plein.souris - (index + 0.5) * root.pas) / (root.pas * 1.9)
                readonly property real vague: loin < 1 ? Math.pow(Math.cos(loin * Math.PI / 2), 2) * plein.force : 0
                width: root.debout ? root.bord : root.pas
                height: root.debout ? root.pas : root.bord
                z: main.active ? 5 : 1
                Accessible.role: Accessible.Button
                Accessible.name: model.IsGroupParent ? (model.AppName || model.display || "") : (model.display || model.AppName || "")
                Accessible.onPressAction: root.appuie(index)
                onActifChanged: suit()
                onIndexChanged: { if (actif) liste.actif = index; place.restart() }
                Component.onCompleted: { suit(); place.restart() }
                Component.onDestruction: if (liste.actif === index && actif) liste.actif = -1
                function suit() { if (actif) liste.actif = index; else if (liste.actif === index) liste.actif = -1 }
                // là où la fenêtre se range quand on la réduit
                Timer { id: place; interval: 450; onTriggered: if (cell.ouvert) { const a = cell.mapToGlobal(0, 0); taches.requestPublishDelegateGeometry(taches.makeModelIndex(cell.index), Qt.rect(a.x, a.y, cell.width, cell.height), cell) } }
                onOuvertChanged: place.restart()

                PlasmaCore.ToolTipArea {
                    id: zone
                    anchors.fill: parent
                    active: root.deplace < 0
                    interactive: cell.ouvert
                    location: Plasmoid.location
                    mainItem: apercu
                    onAboutToShow: { apercu.nom = cell.model.IsGroupParent || !cell.ouvert ? String(cell.model.AppName || cell.model.display || "") : String(cell.model.AppName || ""); apercu.image = cell.model.decoration; apercu.rang = cell.index; apercu.liste = root.fenetres(cell.index) }
                    Connections { target: bulle; function onHideImmediately() { zone.hideImmediately() } }

                    Item {
                        id: porte
                        anchors.fill: parent
                        transform: Translate { x: root.debout ? 0 : main.active ? main.ecart : 0; y: root.debout ? (main.active ? main.ecart : 0) : 0 }
                        // lumière sous l'icône
                        Rectangle {
                            anchors.centerIn: icone; width: icone.width * 1.25; height: width; radius: width / 2; opacity: cell.vague * 0.32 + (cell.appel ? 0.25 : 0)
                            visible: opacity > 0.01
                            gradient: Gradient { GradientStop { position: 0; color: "#0000e5ff" } GradientStop { position: 1; color: "#8800e5ff" } }
                        }
                        Kirigami.Icon {
                            id: icone
                            readonly property int cote: Math.round(root.bord * 0.7)
                            anchors.centerIn: parent
                            anchors.verticalCenterOffset: root.debout ? 0 : -1 - cell.vague * root.bord * 0.075 + saut.y0
                            width: cote; height: cote
                            source: cell.model.decoration
                            animated: false
                            smooth: true
                            opacity: cell.reduite ? 0.62 : 1
                            scale: (doigt.pressed ? 0.84 : 1) * (1 + cell.vague * 0.17)
                            Behavior on scale { enabled: root.anime; NumberAnimation { duration: 130; easing.type: Easing.OutCubic } }
                            Behavior on opacity { NumberAnimation { duration: 200 } }
                        }
                        // rebond pendant l'ouverture, frémissement quand une fenêtre appelle
                        QtObject { id: saut; property real y0: 0 }
                        SequentialAnimation {
                            running: root.anime && cell.lance; loops: Animation.Infinite; alwaysRunToEnd: true
                            NumberAnimation { target: saut; property: "y0"; to: -root.bord * 0.16; duration: 240; easing.type: Easing.OutQuad }
                            NumberAnimation { target: saut; property: "y0"; to: 0; duration: 300; easing.type: Easing.OutBounce }
                            PauseAnimation { duration: 140 }
                        }
                        SequentialAnimation on rotation {
                            running: root.anime && cell.appel; loops: 6; alwaysRunToEnd: true
                            NumberAnimation { to: 7; duration: 90 } NumberAnimation { to: -7; duration: 140 } NumberAnimation { to: 0; duration: 90 } PauseAnimation { duration: 900 }
                        }
                        // trait lumineux : ouvert, plusieurs fenêtres, actif
                        Rectangle {
                            readonly property real taille: cell.actif ? 20 : cell.nb > 1 ? 12 : cell.nb ? 6 : 0
                            anchors.horizontalCenter: root.debout ? undefined : parent.horizontalCenter
                            anchors.verticalCenter: root.debout ? parent.verticalCenter : undefined
                            anchors.bottom: root.debout ? undefined : parent.bottom
                            anchors.bottomMargin: 2
                            x: root.debout ? 1 : 0
                            width: root.debout ? 3 : long0; height: root.debout ? long0 : 3; radius: 2
                            property real long0: taille
                            Behavior on long0 { enabled: root.anime; NumberAnimation { duration: 260; easing.type: Easing.OutBack } }
                            color: cell.appel ? "#ffc966" : cell.actif ? root.cyan : "#7fb9c6"
                            Behavior on color { ColorAnimation { duration: 180 } }
                        }
                        Rectangle { // nombre de fenêtres
                            visible: cell.nb > 1; anchors.right: icone.right; anchors.top: icone.top; anchors.rightMargin: -5; anchors.topMargin: -2
                            width: Math.max(15, nbt.implicitWidth + 7); height: 15; radius: 8; color: "#0b2f3a"; border.width: 1; border.color: "#8800e5ff"
                            Text { id: nbt; anchors.centerIn: parent; text: cell.nb; color: root.texte; font.pixelSize: 10; font.bold: true }
                        }
                    }
                    TapHandler { id: doigt; acceptedButtons: Qt.LeftButton; gesturePolicy: TapHandler.WithinBounds; onTapped: { zone.hideImmediately(); if (point.modifiers & Qt.ShiftModifier) taches.requestNewInstance(taches.makeModelIndex(cell.index)); else root.appuie(cell.index) } }
                    TapHandler { acceptedButtons: Qt.MiddleButton; onTapped: taches.requestNewInstance(taches.makeModelIndex(cell.index)) }
                    TapHandler { acceptedButtons: Qt.RightButton; onTapped: root.menu(cell) }
                    TapHandler { acceptedDevices: PointerDevice.TouchScreen | PointerDevice.Stylus; onLongPressed: root.menu(cell) }
                    DragHandler {
                        id: main
                        target: null
                        acceptedButtons: Qt.LeftButton
                        xAxis.enabled: !root.debout; yAxis.enabled: root.debout
                        property int depart: 0
                        readonly property real ecart: (root.debout ? activeTranslation.y : activeTranslation.x) + (depart - cell.index) * root.pas
                        onActiveChanged: { if (active) { depart = cell.index; root.deplace = cell.index; zone.hideImmediately() } else { root.deplace = -1; taches.syncLaunchers(); place.restart() } }
                        onEcartChanged: if (active && Math.abs(ecart) > root.pas * 0.6) { const v = cell.index + (ecart > 0 ? 1 : -1); if (v >= 0 && v < liste.count) taches.move(cell.index, v) }
                    }
                }
            }
        }
    }

    QtObject { id: bulle; signal hideImmediately() }
    Connections { target: taches; function onDataChanged() { if (apercu.visible && apercu.liste.length) relit.restart() } function onCountChanged() { if (apercu.visible) bulle.hideImmediately() } }
    Timer { id: relit; interval: 120; onTriggered: if (apercu.visible) apercu.liste = root.fenetres(apercu.rang) }

    // aperçu en direct des fenêtres
    Item {
        id: apercu
        property string nom: ""
        property var image
        property int rang: -1
        property var liste: []
        visible: false
        implicitWidth: liste.length ? cartes.implicitWidth + 16 : seul.implicitWidth + 24
        implicitHeight: liste.length ? cartes.implicitHeight + 16 : seul.implicitHeight + 14
        Layout.minimumWidth: implicitWidth; Layout.minimumHeight: implicitHeight
        Layout.maximumWidth: implicitWidth; Layout.maximumHeight: implicitHeight
        Text { id: seul; visible: !apercu.liste.length; anchors.centerIn: parent; text: apercu.nom; textFormat: Text.PlainText; color: root.texte; font: Kirigami.Theme.defaultFont }
        Row {
            id: cartes
            visible: apercu.liste.length > 0
            anchors.centerIn: parent
            spacing: 6
            Repeater {
                model: apercu.liste.slice(0, 6)
                delegate: Rectangle {
                    id: carte
                    required property var modelData
                    required property int index
                    readonly property int large: apercu.liste.length > 4 ? 176 : 224
                    width: large; height: large * 0.62 + 34; radius: 9
                    color: vu.hovered ? "#2600e5ff" : modelData.active ? "#1600e5ff" : "transparent"
                    Behavior on color { ColorAnimation { duration: 120 } }
                    opacity: 0; scale: 0.94
                    Component.onCompleted: { opacity = 1; scale = 1 }
                    Behavior on opacity { NumberAnimation { duration: 170 } }
                    Behavior on scale { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
                    HoverHandler { id: vu }
                    TapHandler { onTapped: { taches.requestActivate(carte.modelData.index); bulle.hideImmediately() } }
                    TapHandler { acceptedButtons: Qt.MiddleButton; onTapped: taches.requestClose(carte.modelData.index) }
                    Kirigami.Icon { id: ic; x: 8; y: 8; width: 18; height: 18; source: apercu.image }
                    Text { anchors.left: ic.right; anchors.leftMargin: 8; anchors.right: ferme.left; anchors.verticalCenter: ic.verticalCenter; text: carte.modelData.titre || apercu.nom; textFormat: Text.PlainText; elide: Text.ElideRight; color: root.texte; font: Kirigami.Theme.smallFont }
                    Rectangle {
                        id: ferme; anchors.right: parent.right; anchors.rightMargin: 5; anchors.verticalCenter: ic.verticalCenter; width: 24; height: 24; radius: 7; color: fv.hovered ? root.cyan : "transparent"; opacity: vu.hovered ? 1 : 0
                        Behavior on opacity { NumberAnimation { duration: 120 } }
                        HoverHandler { id: fv }
                        Kirigami.Icon { anchors.centerIn: parent; width: 14; height: 14; source: "window-close-symbolic"; isMask: true; color: fv.hovered ? "#021014" : root.texte }
                        TapHandler { onTapped: taches.requestClose(carte.modelData.index) }
                    }
                    Rectangle {
                        anchors.fill: parent; anchors.topMargin: 34; anchors.margins: 7; radius: 6; color: "#66000a0e"; clip: true
                        Kirigami.Icon { anchors.centerIn: parent; width: 48; height: 48; source: apercu.image; opacity: vue.item && vue.item.pret ? 0 : carte.modelData.reduite ? 0.5 : 0.9 }
                        Loader { id: vue; anchors.fill: parent; active: apercu.visible && !carte.modelData.reduite && /[a-z-]/i.test(carte.modelData.ident); source: "Vue.qml"; onLoaded: item.fenetre = carte.modelData.ident }
                    }
                }
            }
        }
    }
}
