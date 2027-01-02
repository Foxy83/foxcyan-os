// La fenêtre de MyDrop : déposer un fichier à la main, régler le geste, et les raccourcis des outils.
import QtQuick
import QtQuick.Window

Window {
    id: f
    title: "MyDrop"
    width: 620; height: 660; minimumWidth: 420; minimumHeight: 480
    color: "#03141a"
    Rectangle { anchors.fill: parent; gradient: Gradient { GradientStop { position: 0; color: "#06242d" } GradientStop { position: .45; color: "#03141a" } GradientStop { position: 1; color: "#02090c" } } }
    component T: Text { color: "#eafcff"; font.family: "Roboto"; font.pixelSize: 15; wrapMode: Text.WordWrap }
    component Ligne: Rectangle {
        id: l
        property string nom
        property string dit
        default property alias reste: fin.data
        width: parent.width; height: Math.max(62, mots.height + 24); radius: 16; color: "#0d00e5ff"; border.width: 1; border.color: "#2600e5ff"
        Column { id: mots; anchors.verticalCenter: parent.verticalCenter; x: 18; width: parent.width - fin.width - 48; spacing: 2
            T { width: parent.width; text: l.nom; font.weight: Font.Bold }
            T { width: parent.width; text: l.dit; visible: text !== ""; color: "#9fc3cb"; font.pixelSize: 13 } }
        Row { id: fin; anchors.right: parent.right; anchors.rightMargin: 16; anchors.verticalCenter: parent.verticalCenter; spacing: 6 }
    }
    component Inter: Rectangle {
        id: i
        property bool oui
        property string nom
        signal bascule()
        width: 48; height: 28; radius: 14; color: oui ? "#00e5ff" : "#1d3f4a"; activeFocusOnTab: true
        Accessible.role: Accessible.CheckBox; Accessible.name: nom; Accessible.checked: oui
        Keys.onSpacePressed: bascule()
        border.width: activeFocus ? 2 : 0; border.color: "#ffffff"
        Behavior on color { ColorAnimation { duration: 140 } }
        Rectangle { width: 22; height: 22; radius: 11; y: 3; x: i.oui ? 23 : 3; color: i.oui ? "#00171c" : "#eafcff"; Behavior on x { NumberAnimation { duration: 140; easing.type: Easing.OutCubic } } }
        MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: i.bascule() }
    }
    component Touche: Rectangle { property alias t: tt.text; width: Math.max(30, tt.implicitWidth + 16); height: 28; radius: 8; color: "#0a2c36"; border.width: 1; border.color: "#4400e5ff"; T { id: tt; anchors.centerIn: parent; font.pixelSize: 13; font.weight: Font.Bold } }

    Flickable {
        anchors.fill: parent; contentHeight: c.height + 52; boundsBehavior: Flickable.StopAtBounds; clip: true
        Column {
            id: c
            x: 26; y: 26; width: parent.width - 52; spacing: 12
            T { text: "Glisse, convertis, c’est fait."; width: parent.width; font.pixelSize: 28; font.weight: Font.ExtraBold; font.letterSpacing: -.6 }
            T { width: parent.width; color: "#b9d6dc"; text: "Garde Ctrl enfoncé et fais glisser un fichier ou une image depuis n’importe quelle appli. La roue s’ouvre sous la souris : lâche sur ce que tu veux en faire." }
            Rectangle {
                id: depot
                width: parent.width; height: 140; radius: 20; color: zone.containsDrag ? "#3300e5ff" : "#0d00e5ff"; border.width: 2; border.color: zone.containsDrag ? "#00e5ff" : "#4400e5ff"
                Behavior on color { ColorAnimation { duration: 130 } }
                Column { anchors.centerIn: parent; spacing: 4
                    T { anchors.horizontalCenter: parent.horizontalCenter; text: zone.containsDrag ? "Lâche ici" : "Ou dépose-le ici"; font.pixelSize: 19; font.weight: Font.Bold }
                    T { anchors.horizontalCenter: parent.horizontalCenter; text: "Images, vidéos, sons, PDF, documents, archives"; color: "#9fc3cb"; font.pixelSize: 13 } }
                DropArea { id: zone; anchors.fill: parent; onEntered: e => e.accepted = e.hasUrls; onDropped: e => { const l = e.urls.map(u => decodeURIComponent(u.toString())).filter(u => u.startsWith("file://")).map(u => u.slice(7)); if (l.length) { e.accept(Qt.CopyAction); drop.milieu(l) } } }
            }
            Ligne { nom: "Ctrl et glisser"; dit: !drop.geste ? "Coupé. Il reste cette fenêtre." : drop.pret ? "Actif partout, sauf pendant un jeu ou une vidéo en plein écran" : "Le geste se prépare…"
                Inter { nom: "Ctrl et glisser"; oui: drop.geste; onBascule: drop.geste = !drop.geste } }
            Ligne { nom: "Garder le résultat à côté de l’original"; dit: drop.ou === "origine" ? "Ce qui vient d’Internet va dans Téléchargements" : "Tout va dans Téléchargements"
                Inter { nom: "À côté de l’original"; oui: drop.ou === "origine"; onBascule: drop.ou = drop.ou === "origine" ? "telechargements" : "origine" } }
            T { text: "Les autres raccourcis"; font.pixelSize: 19; font.weight: Font.Bold; topPadding: 12 }
            Ligne { nom: "Garder une fenêtre au-dessus"; dit: "Refais-le pour la relâcher"; Touche { t: "Windows" } Touche { t: "Ctrl" } Touche { t: "T" } }
            Ligne { nom: "Pipette"; dit: "Copie le code d’une couleur à l’écran"; Touche { t: "Windows" } Touche { t: "Maj" } Touche { t: "C" } }
            Ligne { nom: "Copier le texte d’une image"; dit: "Entoure la zone, le texte est copié"; Touche { t: "Windows" } Touche { t: "Maj" } Touche { t: "T" } }
            Ligne { nom: "Ranger les fenêtres en zones"; dit: "Dessine tes zones, puis garde Maj en déplaçant une fenêtre"; Touche { t: "Windows" } Touche { t: "T" } }
            T { width: parent.width; topPadding: 8; color: "#7f9ba3"; font.pixelSize: 12; text: "Tout se passe sur ce PC, rien n’est envoyé. Le moteur de conversion vient du logiciel libre Filee (licence MIT)." }
        }
    }
}
