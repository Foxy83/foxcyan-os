// Mises à jour dans la zone des applis en arrière-plan : état en un coup d'œil, avancement, et une notification par nouvelle version.
import QtQuick
import QtQuick.Layouts
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore
import org.kde.plasma.plasma5support as P5
import org.kde.kirigami as Kirigami

PlasmoidItem {
    id: root
    property var e: ({})
    property var vu: 0
    readonly property bool gel: e.gel !== undefined && e.gel !== null
    readonly property bool travail: !!e.avance
    readonly property bool prete: !!e.prete || !!e.retour
    readonly property bool neuve: !!e.neuf && !gel && !prete && !travail
    readonly property bool anime: Kirigami.Units.longDuration > 1
    function numero(i) { return i ? String(i.version || "").replace(/\.\d{8}(\.\d+)?$/, "") : "" }
    readonly property bool entretien: !!e.neuf && !!e.ici && numero(e.neuf) === numero(e.ici)
    readonly property string mot: travail ? "Mise à jour en cours, " + (e.avance.v || 0) + " %" : prete ? "Prête, au prochain redémarrage" : gel ? "Mises à jour gelées" : neuve ? (entretien ? "Mise à jour d’entretien disponible" : "FoxcyanOS " + numero(e.neuf) + " est disponible") : "FoxcyanOS est à jour"
    Plasmoid.icon: "foxcyanos-maj"
    Plasmoid.status: PlasmaCore.Types.ActiveStatus
    toolTipMainText: "Mises à jour"
    toolTipSubText: mot
    preferredRepresentation: compactRepresentation
    activationTogglesExpanded: true

    P5.DataSource {
        id: lit
        engine: "executable"
        onNewData: (source, data) => {
            disconnectSource(source)
            if (source.startsWith("notify-send")) { if (String(data.stdout).trim() === "voir") root.lance("foxcyanos-maj"); return }
            if (!source.startsWith("cat ")) return
            try { const n = JSON.parse(data.stdout); root.vu = Date.now(); if (JSON.stringify(n) !== JSON.stringify(root.e)) root.e = n } catch (x) {}
        }
    }
    function lance(c) { lit.connectSource(c) }
    Timer { interval: root.travail || root.expanded ? 1500 : 30000; repeat: true; running: true; triggeredOnStart: true; onTriggered: root.lance("cat /run/foxcyanos/maj.json") }

    // une seule annonce par version, même après un redémarrage
    onEChanged: Qt.callLater(previens) // après le recalcul de « neuve » et « mot »
    function previens() {
        const cle = prete ? "" : neuve ? String(e.neuf.empreinte) : ""
        if (cle && cle !== Plasmoid.configuration.annoncee) { Plasmoid.configuration.annoncee = cle; annonce(mot, (e.neuf.titre && !entretien ? e.neuf.titre + ". " : "") + "Rien ne s’installe sans toi.") }
    }
    property bool avant: false
    onPreteChanged: { if (prete && avant) annonce("C’est prêt", "Redémarre quand tu veux pour changer de version.") }
    onTravailChanged: if (travail) avant = true
    // le texte vient de la fiche de la version : protégé avant d'arriver au terminal
    function q(t) { return "'" + String(t).replace(/[\u0000-\u001f]/g, " ").replace(/'/g, "'\\''") + "'" }
    function annonce(titre, texte) { lance("notify-send -a 'Mises à jour' -i foxcyanos-maj -A voir='Voir la version' -- " + q(titre) + " " + q(texte)) }

    compactRepresentation: MouseArea {
        id: z
        hoverEnabled: true
        property bool etait: false
        onPressed: etait = root.expanded
        onClicked: root.expanded = !etait
        Kirigami.Icon { id: ic; anchors.centerIn: parent; width: Math.min(parent.width, parent.height); height: width; source: "foxcyanos-maj-symbolic"; isMask: true; color: root.neuve || root.prete || root.travail ? "#00e5ff" : root.gel ? "#7fa3ab" : "#eefcff"; scale: z.pressed ? 0.85 : z.containsMouse ? 1.1 : 1; Behavior on scale { NumberAnimation { duration: 160; easing.type: Easing.OutBack } } Behavior on color { ColorAnimation { duration: 250 } }
            RotationAnimation on rotation { running: root.travail && root.anime; from: 0; to: 360; duration: 1500; loops: Animation.Infinite; onRunningChanged: if (!running) ic.rotation = 0 } }
        Rectangle { visible: root.neuve || root.prete; anchors.right: ic.right; anchors.top: ic.top; anchors.margins: -2; width: 8; height: 8; radius: 4; color: root.prete ? "#7df6ff" : "#00e5ff"; border.width: 1; border.color: "#04141a"
            SequentialAnimation on scale { running: root.neuve && root.anime; loops: 4; NumberAnimation { to: 1.6; duration: 350; easing.type: Easing.OutQuad } NumberAnimation { to: 1; duration: 450; easing.type: Easing.InQuad } PauseAnimation { duration: 900 } } }
        Rectangle { visible: root.gel; anchors.centerIn: ic; width: ic.width * 1.15; height: 2; radius: 1; rotation: 45; color: "#ffcf7a" }
    }

    component Bouton: Rectangle {
        id: b
        property string texte
        property bool vif: false
        signal choisi()
        implicitHeight: 34; implicitWidth: tb.implicitWidth + 30; radius: 17
        color: vif ? (hb.hovered ? "#7df6ff" : "#00e5ff") : hb.hovered ? "#3300e5ff" : "#1a00e5ff"; border.width: vif ? 0 : 1; border.color: "#6600e5ff"
        scale: tp.pressed ? 0.95 : 1; Behavior on scale { NumberAnimation { duration: 110 } } Behavior on color { ColorAnimation { duration: 130 } }
        Text { id: tb; anchors.centerIn: parent; text: b.texte; color: b.vif ? "#021014" : "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pointSize: Kirigami.Theme.defaultFont.pointSize; font.weight: Font.DemiBold }
        HoverHandler { id: hb } TapHandler { id: tp; onTapped: b.choisi() }
        Accessible.role: Accessible.Button; Accessible.name: texte; Accessible.onPressAction: choisi()
    }
    fullRepresentation: Item {
        Layout.preferredWidth: 360; Layout.preferredHeight: 300; Layout.minimumWidth: 300; Layout.minimumHeight: 240
        ColumnLayout {
            anchors.fill: parent; anchors.margins: 14; spacing: 10
            RowLayout { Layout.fillWidth: true; spacing: 12
                Kirigami.Icon { implicitWidth: 44; implicitHeight: 44; source: "foxcyanos-maj" }
                ColumnLayout { Layout.fillWidth: true; spacing: 1
                    Text { Layout.fillWidth: true; text: root.mot; wrapMode: Text.Wrap; color: "#eefcff"; font.family: Kirigami.Theme.defaultFont.family; font.pointSize: Kirigami.Theme.defaultFont.pointSize * 1.15; font.weight: Font.DemiBold }
                    Text { Layout.fillWidth: true; visible: !!root.e.ici; text: "Tu utilises FoxcyanOS " + root.numero(root.e.ici); color: "#96b6bf"; font: Kirigami.Theme.smallFont } } }
            Rectangle { Layout.fillWidth: true; implicitHeight: 6; radius: 3; color: "#44000000"; visible: root.travail
                Rectangle { height: 6; radius: 3; color: "#00e5ff"; width: parent.width * Math.max(0.03, (root.e.avance ? root.e.avance.v : 0) / 100); Behavior on width { NumberAnimation { duration: 400; easing.type: Easing.OutCubic } } } }
            Repeater { model: root.neuve && !root.entretien ? (root.e.neuf.points || []).slice(0, 4) : []
                delegate: RowLayout { required property string modelData; Layout.fillWidth: true; spacing: 9
                    Rectangle { Layout.alignment: Qt.AlignTop; Layout.topMargin: 7; implicitWidth: 5; implicitHeight: 5; radius: 3; color: "#00e5ff" }
                    Text { Layout.fillWidth: true; text: modelData; textFormat: Text.PlainText; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight; color: "#c9e4ea"; font: Kirigami.Theme.smallFont } } }
            Text { Layout.fillWidth: true; wrapMode: Text.Wrap; color: root.gel ? "#ffcf7a" : "#96b6bf"; font: Kirigami.Theme.smallFont; visible: !root.travail
                text: root.gel ? "Déconseillé : sans mise à jour, les failles de sécurité restent ouvertes." : "Aucune mise à jour ne s’installe toute seule." + (root.e.verifie ? " Vérifié à " + Qt.formatTime(new Date(root.e.verifie * 1000), "HH:mm") + "." : "") }
            Item { Layout.fillHeight: true }
            RowLayout { Layout.fillWidth: true; spacing: 8
                Bouton { vif: root.neuve; texte: root.neuve ? "Voir et installer" : "Ouvrir la page"; onChoisi: { root.expanded = false; root.lance("foxcyanos-maj") } }
                Item { Layout.fillWidth: true } }
        }
    }
}
