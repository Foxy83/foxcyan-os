// Menu Démarrer de FoxcyanOS : recherche, applis épinglées, toutes les applis, compte et arrêt.
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls as QQC
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore
import org.kde.kirigami as Kirigami
import org.kde.coreaddons as KCoreAddons
import org.kde.plasma.private.kicker as Kicker
import org.kde.plasma.private.sessions as Sessions

PlasmoidItem {
    id: root
    readonly property color cyan: "#00e5ff"
    readonly property color texte: "#eefcff"
    readonly property color doux: "#96b6bf"
    property bool toutes: false
    Plasmoid.icon: "foxcyanos-demarrer"
    toolTipMainText: "Démarrer"
    toolTipSubText: ""
    preferredRepresentation: compactRepresentation
    activationTogglesExpanded: true
    hideOnWindowDeactivate: true
    onExpandedChanged: () => { if (!root.expanded) root.toutes = false }

    Kicker.RootModel {
        id: racine
        autoPopulate: false
        appletInterface: root
        flat: true
        sorted: true
        showSeparators: false
        showTopLevelItems: true
        showAllApps: true
        showAllAppsCategorized: false
        showRecentApps: false
        showRecentDocs: false
        showPowerSession: false
        showFavoritesPlaceholder: true
        Component.onCompleted: {
            refresh()
        }
    }
    // applis épinglées : la liste appartient à ce menu, dans l'ordre où elles ont été épinglées
    readonly property var applis: racine.count > 1 ? racine.modelForRow(1) : null
    ListModel { id: epingles }
    Instantiator {
        id: annuaire
        model: root.applis
        delegate: QtObject { required property int index; required property var model; readonly property string ident: model.favoriteId || ""; readonly property string nom: model.display || ""; readonly property var image: model.decoration }
        onObjectAdded: range.restart()
        onObjectRemoved: range.restart()
    }
    Timer { id: range; interval: 60; onTriggered: root.epingle() }
    function cle(ident) { return String(ident).replace(/^applications:/, "") }
    function epingle() {
        const par = {}
        for (let i = 0; i < annuaire.count; ++i) { const o = annuaire.objectAt(i); if (o && o.ident) par[cle(o.ident)] = i }
        epingles.clear()
        for (const k of Plasmoid.configuration.epingles) if (par[k] !== undefined) epingles.append({ rang: par[k], ident: k })
    }
    function bascule(ident) {
        const k = cle(ident), l = Array.from(Plasmoid.configuration.epingles), i = l.indexOf(k)
        if (i >= 0) l.splice(i, 1); else l.push(k)
        Plasmoid.configuration.epingles = l
        epingle()
    }
    Kicker.RunnerModel { id: trouve; appletInterface: root; favoritesModel: racine.favoritesModel; mergeResults: true }
    KCoreAddons.KUser { id: moi }
    Sessions.SessionManagement { id: session }

    compactRepresentation: MouseArea {
        id: bouton
        hoverEnabled: true
        activeFocusOnTab: true
        Accessible.role: Accessible.Button
        Accessible.name: "Démarrer"
        Layout.minimumWidth: height
        Layout.preferredWidth: height
        property bool etait: false
        onPressed: etait = root.expanded
        onClicked: root.expanded = !etait
        Rectangle { anchors.fill: parent; anchors.margins: 4; radius: 11; color: root.expanded ? "#3300e5ff" : "#1f9ff4ff"; opacity: root.expanded || bouton.containsMouse ? 1 : 0; Behavior on opacity { NumberAnimation { duration: 160 } } Behavior on color { ColorAnimation { duration: 160 } } }
        Kirigami.Icon { anchors.centerIn: parent; width: Math.round(Math.min(parent.width, parent.height) * 0.62); height: width; source: "foxcyanos-demarrer"; scale: bouton.pressed ? 0.84 : bouton.containsMouse ? 1.12 : 1; rotation: root.expanded ? 90 : 0; Behavior on scale { NumberAnimation { duration: 220; easing.type: Easing.OutBack } } Behavior on rotation { NumberAnimation { duration: 340; easing.type: Easing.OutCubic } } }
    }

    component Tuile: QQC.ItemDelegate {
        id: tu
        property string nom
        property var image
        property string ident: ""
        signal lance()
        padding: 6
        onClicked: lance()
        Keys.onReturnPressed: lance()
        Keys.onEnterPressed: lance()
        background: Rectangle { radius: 8; color: tu.down ? "#2600e5ff" : (tu.hovered || tu.activeFocus) ? "#1600e5ff" : "transparent"; border.width: tu.activeFocus ? 1 : 0; border.color: root.cyan }
        contentItem: ColumnLayout {
            spacing: 6
            Kirigami.Icon { Layout.alignment: Qt.AlignHCenter; implicitWidth: 36; implicitHeight: 36; source: tu.image }
            QQC.Label { Layout.fillWidth: true; text: tu.nom; textFormat: Text.PlainText; color: root.texte; horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignTop; elide: Text.ElideRight; wrapMode: Text.Wrap; maximumLineCount: 2; font.pointSize: 9 }
        }
        TapHandler { acceptedButtons: Qt.RightButton; enabled: tu.ident !== ""; onTapped: { menu.ident = tu.ident; menu.popup(tu) } }
    }
    component Ligne: QQC.ItemDelegate {
        id: li
        property string nom
        property string detail: ""
        property var image
        property string ident: ""
        property bool choisi: false
        signal lance()
        height: 44
        onClicked: lance()
        Keys.onReturnPressed: lance()
        Keys.onEnterPressed: lance()
        background: Rectangle { radius: 8; color: li.down ? "#2600e5ff" : (li.hovered || li.choisi || li.activeFocus) ? "#1600e5ff" : "transparent" }
        contentItem: RowLayout {
            spacing: 12
            Kirigami.Icon { implicitWidth: 26; implicitHeight: 26; source: li.image }
            QQC.Label { text: li.nom; textFormat: Text.PlainText; color: root.texte; elide: Text.ElideRight; Layout.fillWidth: true }
            QQC.Label { visible: text !== ""; text: li.detail; textFormat: Text.PlainText; color: root.doux; elide: Text.ElideRight; Layout.maximumWidth: 220; font.pointSize: 9 }
        }
        TapHandler { acceptedButtons: Qt.RightButton; enabled: li.ident !== ""; onTapped: { menu.ident = li.ident; menu.popup(li) } }
    }
    component Bouton: QQC.AbstractButton {
        id: bo
        property string image: ""
        implicitHeight: 32
        implicitWidth: ligneBo.implicitWidth + 20
        background: Rectangle { radius: 8; color: bo.down ? "#3300e5ff" : (bo.hovered || bo.activeFocus) ? "#2200e5ff" : "#0f00e5ff" }
        contentItem: Item { RowLayout { id: ligneBo; anchors.centerIn: parent; spacing: 6; QQC.Label { visible: bo.text !== ""; text: bo.text; color: root.texte } Kirigami.Icon { visible: bo.image !== ""; implicitWidth: 18; implicitHeight: 18; source: bo.image; color: root.texte } } }
    }

    QQC.Menu {
        id: menu
        property string ident: ""
        readonly property bool la: visible && Array.from(Plasmoid.configuration.epingles).includes(root.cle(ident))
        QQC.MenuItem { text: menu.la ? "Détacher du menu Démarrer" : "Épingler au menu Démarrer"; onTriggered: root.bascule(menu.ident) }
    }

    fullRepresentation: Item {
        id: plein
        Layout.preferredWidth: 640
        Layout.preferredHeight: 700
        Layout.minimumWidth: 560
        Layout.minimumHeight: 480
        Layout.maximumWidth: 720
        Layout.maximumHeight: 820
        readonly property bool cherche: champ.text.trim() !== ""
        Connections { target: root; function onExpandedChanged() { if (root.expanded) { champ.text = ""; champ.forceActiveFocus(); entree.restart() } } }
        Component.onCompleted: champ.forceActiveFocus()
        ParallelAnimation { id: entree
            NumberAnimation { target: corps; property: "opacity"; from: 0; to: 1; duration: 160 }
            NumberAnimation { target: corps; property: "anchors.topMargin"; from: 36; to: 12; duration: 220; easing.type: Easing.OutCubic }
        }
        Rectangle { anchors.fill: parent; radius: 12; gradient: Gradient { GradientStop { position: 0; color: "#f2082028" } GradientStop { position: 1; color: "#f203090c" } } }

        ColumnLayout {
            id: corps
            anchors { fill: parent; margins: 20; topMargin: 12 }
            spacing: 14
            QQC.TextField {
                id: champ
                Layout.fillWidth: true
                implicitHeight: 40
                leftPadding: 42
                placeholderText: "Rechercher des applis, des réglages et des fichiers"
                placeholderTextColor: root.doux
                color: root.texte
                background: Rectangle { radius: 20; color: "#99030c10"; border.color: champ.activeFocus ? root.cyan : "#0e4a57"; Kirigami.Icon { source: "search"; color: root.cyan; width: 18; height: 18; anchors { left: parent.left; leftMargin: 14; verticalCenter: parent.verticalCenter } } }
                onTextChanged: { trouve.query = text; resultats.currentIndex = 0 }
                Keys.onDownPressed: plein.cherche ? resultats.incrementCurrentIndex() : nextItemInFocusChain().forceActiveFocus()
                Keys.onUpPressed: if (plein.cherche) resultats.decrementCurrentIndex()
                Keys.onEscapePressed: text !== "" ? text = "" : root.expanded = false
                onAccepted: if (plein.cherche && resultats.currentItem) resultats.currentItem.lance()
            }
            RowLayout {
                visible: !plein.cherche
                QQC.Label { text: root.toutes ? "Toutes les applis" : "Épinglées"; color: root.texte; font.bold: true; font.pointSize: 11; Layout.fillWidth: true }
                Bouton { text: root.toutes ? "Épinglées" : "Toutes les applis"; onClicked: root.toutes = !root.toutes }
            }
            GridView {
                id: grille
                visible: !plein.cherche && !root.toutes
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                cellWidth: Math.floor(width / 6)
                cellHeight: 92
                model: epingles
                boundsBehavior: Flickable.StopAtBounds
                QQC.ScrollBar.vertical: QQC.ScrollBar {}
                delegate: Tuile { required property var model; readonly property var appli: annuaire.objectAt(model.rang); width: grille.cellWidth - 4; height: grille.cellHeight - 4; nom: appli ? appli.nom : ""; image: appli ? appli.image : ""; ident: model.ident; onLance: { root.applis.trigger(model.rang, "", null); root.expanded = false } }
            }
            ListView {
                id: liste
                visible: !plein.cherche && root.toutes
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                model: root.applis
                boundsBehavior: Flickable.StopAtBounds
                QQC.ScrollBar.vertical: QQC.ScrollBar {}
                section.property: "display"
                section.criteria: ViewSection.FirstCharacter
                section.delegate: QQC.Label { required property string section; text: section.toUpperCase(); color: root.cyan; font.bold: true; leftPadding: 12; topPadding: 8; bottomPadding: 4 }
                delegate: Ligne { required property int index; required property var model; width: liste.width - 12; nom: model.display || ""; image: model.decoration; ident: model.favoriteId || ""; onLance: { liste.model.trigger(index, "", null); root.expanded = false } }
            }
            ListView {
                id: resultats
                visible: plein.cherche
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                model: plein.cherche && trouve.count > 0 ? trouve.modelForRow(0) : null
                highlightMoveDuration: 80
                boundsBehavior: Flickable.StopAtBounds
                QQC.ScrollBar.vertical: QQC.ScrollBar {}
                delegate: Ligne { required property int index; required property var model; width: resultats.width - 12; choisi: ListView.isCurrentItem; nom: model.display || ""; detail: model.description || ""; image: model.decoration; ident: model.favoriteId || ""; onLance: { resultats.model.trigger(index, "", null); root.expanded = false } }
                QQC.Label { anchors.centerIn: parent; visible: resultats.count === 0; text: "Rien trouvé."; color: root.doux }
            }
            Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: "#0e3a45" }
            RowLayout {
                spacing: 6
                QQC.AbstractButton {
                    id: compte
                    implicitHeight: 40
                    implicitWidth: rc.implicitWidth + 16
                    Accessible.name: "Mon compte"
                    onClicked: { root.expanded = false; Qt.openUrlExternally("https://account.foxcyan.fr/") }
                    background: Rectangle { radius: 8; color: (compte.hovered || compte.activeFocus) ? "#1600e5ff" : "transparent" }
                    contentItem: Item { RowLayout { id: rc; anchors.centerIn: parent; spacing: 10; Kirigami.Icon { implicitWidth: 28; implicitHeight: 28; roundToIconSize: false; source: moi.faceIconUrl.toString() || "user-identity" } QQC.Label { text: moi.fullName || moi.loginName; textFormat: Text.PlainText; color: root.texte } } }
                }
                Item { Layout.fillWidth: true }
                Bouton { image: "system-lock-screen"; Accessible.name: "Verrouiller"; QQC.ToolTip.visible: hovered; QQC.ToolTip.text: "Verrouiller"; onClicked: { root.expanded = false; session.lock() } }
                Bouton { id: arret; image: "system-shutdown"; Accessible.name: "Marche/Arrêt"; QQC.ToolTip.visible: hovered && !options.visible; QQC.ToolTip.text: "Marche/Arrêt"; onClicked: options.popup(arret, 0, -options.implicitHeight - 6)
                    QQC.Menu { id: options
                        // la page « Démarrage et dépannage », lancée comme une appli du menu
                        function demarrage() { for (let i = 0; i < annuaire.count; ++i) { const o = annuaire.objectAt(i); if (o && root.cle(o.ident) === "fr.foxcyan.os.demarrage.desktop") { root.applis.trigger(i, "", null); return } } }
                        QQC.MenuItem { text: "Mettre en veille"; enabled: session.canSuspend; onTriggered: session.suspend() }
                        QQC.MenuItem { text: "Arrêter"; onTriggered: session.requestShutdown() }
                        QQC.MenuItem { text: "Redémarrer"; onTriggered: session.requestReboot() }
                        QQC.MenuItem { text: "Options de démarrage"; onTriggered: { root.expanded = false; options.demarrage() } }
                        QQC.MenuSeparator {}
                        QQC.MenuItem { text: "Fermer la session"; onTriggered: session.requestLogout() }
                    }
                }
            }
        }
    }
}
