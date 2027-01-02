// MyDrop : une roue par écran pendant le geste, une pile de cartes, et la fenêtre des réglages.
import QtQuick
import QtQuick.Window

Item {
    id: tout
    property var prise: null // la roue qui a reçu la souris
    property bool geste: false

    Instantiator {
        model: Qt.application.screens
        delegate: Roue {
            required property var modelData
            screen: modelData
            largeurEcran: modelData.width; hauteurEcran: modelData.height
            actif: tout.geste && (tout.prise === null || tout.prise === this)
            onEntre: tout.prise = this
            onFini: { if (tout.prise === this) tout.prise = null; tout.geste = false }
        }
        onObjectAdded: (i, o) => roues[i] = o
        property var roues: ({})
        id: ecrans
    }
    // Ctrl et glisser sans fichier (une sélection de texte, par exemple) : la roue n'apparaît jamais
    Timer { id: rien; interval: 1600; onTriggered: if (!tout.prise) tout.geste = false }
    Connections {
        target: drop
        function onGlisse() { tout.prise = null; tout.geste = true; rien.restart() }
        function onLache() { if (tout.prise) tout.prise.lache(); else tout.geste = false }
        function onTourne() { if (tout.prise) tout.prise.tourne() }
        function onMilieu(f) { const r = ecrans.roues[0]; if (!r || !f.length) return; tout.prise = r; tout.geste = true; r.auMilieu(f) }
        function onMontre() { fen.active = true; fen.item.show(); fen.item.raise(); fen.item.requestActivate() }
        function onCarte(c) { pile.object.ajoute(c) }
        function onMaj(i, c) { pile.object.change(i, c) }
    }
    // par un Instantiator : rangée dans un Item sans fenêtre, elle attendrait pour toujours avant de s'afficher
    Instantiator { id: pile; model: 1; delegate: Pile {} }
    Loader { id: fen; active: false; source: "Fenetre.qml" }
    Connections { target: fen.item; function onVisibleChanged() { if (!fen.item.visible) menage.restart() } }
    Timer { id: menage; interval: 400; onTriggered: if (fen.item && !fen.item.visible) fen.active = false }
}
