import QtQuick

Rectangle {
    id: k
    property var c: ({})
    signal part()
    readonly property bool fait: c.etat === "fait"
    readonly property bool va: c.etat === "va"
    property bool ecrit: false
    property string faute: ""
    readonly property bool survole: dessus.hovered || poignee.drag.active
    height: corps.height + 28; radius: 20; color: "#f2051a21"; border.width: 1; border.color: c.etat === "rate" ? "#88ff6f8f" : "#6600e5ff"
    gradient: Gradient { GradientStop { position: 0; color: "#f20a2a34" } GradientStop { position: 1; color: "#f2041217" } }
    HoverHandler { id: dessus }
    // une carte finie s'en va toute seule, sauf si on la regarde
    NumberAnimation { id: vie; target: trait; property: "v"; from: 1; to: 0; duration: k.c.etat === "rate" ? 9000 : 14000; running: (k.fait || k.c.etat === "rate") && !k.ecrit; paused: running && k.survole; onFinished: k.part() }
    onCChanged: if (c.saisie && !ecrit && c.etat === "nom") demande()
    function demande() { champ.text = c.nb > 1 ? "" : drop.base(c.chemin); faute = ""; ecrit = true; champ.forceActiveFocus(); champ.selectAll() }
    function valide() { const r = drop.renomme(c.id, c.liste, champ.text); if (r) faute = r; else { ecrit = false; faute = "" } }
    function laisse() { ecrit = false; faute = ""; if (c.etat === "nom") part() }

    Item {
        id: corps
        x: 14; y: 14; width: parent.width - 28; height: Math.max(64, droite.height)
        // la vignette se fait glisser vers Discord, MyServ, un dossier…
        Rectangle {
            id: vig
            width: 64; height: 64; radius: 14; color: "#04141a"; border.width: 1; border.color: poignee.containsMouse && k.fait ? "#00e5ff" : "#3300e5ff"; clip: true
            Image { id: img; anchors.fill: parent; anchors.margins: 4; source: k.c.vignette || ""; fillMode: Image.PreserveAspectFit; sourceSize: Qt.size(160, 160); asynchronous: true; cache: false; visible: status === Image.Ready }
            Text { anchors.centerIn: parent; visible: !img.visible && !k.va; text: k.c.etat === "rate" ? "!" : k.c.sorte || ""; color: k.c.etat === "rate" ? "#ff9db0" : "#00e5ff"; font.family: "Roboto"; font.weight: Font.Bold; font.pixelSize: k.c.etat === "rate" ? 30 : 15 }
            Canvas {
                id: tourne; anchors.centerIn: parent; width: 44; height: 44; visible: k.va; property real v: k.c.part === undefined ? -1 : k.c.part
                onVChanged: requestPaint(); onVisibleChanged: requestPaint()
                onPaint: { const g = getContext("2d"); g.reset(); g.lineWidth = 5; g.lineCap = "round"; g.strokeStyle = "#17404c"; g.beginPath(); g.arc(22, 22, 18, 0, 7); g.stroke(); g.strokeStyle = "#00e5ff"; g.beginPath(); g.arc(22, 22, 18, -Math.PI / 2, -Math.PI / 2 + 2 * Math.PI * (v < 0 ? .28 : Math.max(.03, v))); g.stroke() }
                RotationAnimator on rotation { from: 0; to: 360; duration: 900; loops: Animation.Infinite; running: k.va && tourne.v < 0; onRunningChanged: if (!running) tourne.rotation = 0 }
            }
            Item { id: fantome; anchors.fill: parent
                Drag.active: poignee.drag.active; Drag.dragType: Drag.Automatic; Drag.supportedActions: Qt.CopyAction; Drag.proposedAction: Qt.CopyAction
                Drag.mimeData: ({ "text/uri-list": (k.c.fichiers || []).join("\r\n") + "\r\n" }); Drag.hotSpot.x: 32; Drag.hotSpot.y: 32
                Drag.onDragFinished: a => { fantome.Drag.active = Qt.binding(() => poignee.drag.active) }
            }
            MouseArea { id: poignee; anchors.fill: parent; enabled: k.fait; hoverEnabled: true; cursorShape: Qt.OpenHandCursor; drag.target: leurre; onPressed: vig.grabToImage(r => fantome.Drag.imageSource = r.url); onClicked: drop.ouvre(k.c.chemin) }
            Item { id: leurre }
        }
        Column {
            id: droite
            x: 78; width: parent.width - 78; spacing: 5
            Item { width: parent.width; height: 21
                Text { visible: !k.ecrit; anchors.left: parent.left; anchors.right: croix.left; anchors.rightMargin: 6; text: k.c.titre || ""; elide: Text.ElideMiddle; color: "#ffffff"; font.family: "Roboto"; font.weight: Font.Bold; font.pixelSize: 15 }
                Text { visible: k.ecrit; text: k.c.nb > 1 ? "Un nom pour les " + k.c.nb : "Nouveau nom"; color: "#9fc3cb"; font.family: "Roboto"; font.pixelSize: 13 }
                Bouton { id: croix; anchors.right: parent.right; anchors.top: parent.top; anchors.topMargin: -4; rond: true; texte: "✕"; aide: k.va ? "Arrêter" : "Fermer"; onAppuie: { if (k.va) drop.arrete(k.c.id); k.part() } }
            }
            Rectangle { visible: k.ecrit; width: parent.width; height: 36; radius: 10; color: "#02090c"; border.width: 1; border.color: k.faute ? "#ff6f8f" : "#00e5ff"
                TextInput { id: champ; anchors.fill: parent; anchors.leftMargin: 11; anchors.rightMargin: 11; verticalAlignment: TextInput.AlignVCenter; clip: true; color: "#eafcff"; selectionColor: "#00e5ff"; selectedTextColor: "#00171c"; font.family: "Roboto"; font.pixelSize: 14; maximumLength: 150; onAccepted: k.valide(); Keys.onEscapePressed: k.laisse() } }
            Text { width: parent.width; visible: text !== ""; wrapMode: Text.WordWrap; color: k.faute || k.c.etat === "rate" ? "#ffb3c2" : "#9fc3cb"; font.family: "Roboto"; font.pixelSize: 13
                text: k.faute ? k.faute : poignee.containsMouse && k.fait ? "Fais-le glisser où tu veux : discussion, dossier…" : k.ecrit ? "" : k.va ? (k.c.dit || "Préparation") + (k.c.part > 0 ? " · " + Math.round(k.c.part * 100) + " %" : "") + (k.c.cible ? " → " + k.c.cible : "") : [k.c.poids, k.c.dit].filter(Boolean).join(" · ") }
            Row { visible: k.ecrit; spacing: 8; topPadding: 3
                Bouton { texte: "Renommer"; plein: true; onAppuie: k.valide() }
                Bouton { texte: k.c.etat === "nom" ? "Laisser" : "Annuler"; onAppuie: k.laisse() } }
            Row { visible: k.fait && !k.ecrit; spacing: 6; topPadding: 3
                Bouton { texte: "Dossier"; plein: true; onAppuie: drop.dossier(k.c.chemin) }
                Bouton { texte: "Renommer"; onAppuie: k.demande() }
                Bouton { texte: copie ? "Copié" : "Copier"; property bool copie: false; onAppuie: { drop.copie(k.c.fichiers); copie = true } } }
        }
    }
    Rectangle { id: trait; property real v: 1; x: 20; anchors.bottom: parent.bottom; anchors.bottomMargin: 1; height: 2; radius: 1; width: (parent.width - 40) * v; color: k.c.etat === "rate" ? "#ff6f8f" : "#00e5ff"; visible: vie.running; opacity: .8 }
}
