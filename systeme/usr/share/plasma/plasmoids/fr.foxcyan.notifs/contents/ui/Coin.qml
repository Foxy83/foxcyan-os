// Le coin droit de la barre : langue, heure et cloche, puis le bord qui montre le bureau.
import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami

Item {
    id: coin
    property int neuves: 0
    property bool silence: false
    property bool ouvert: false
    property bool anime: true
    property real travaux: -1 // avancement des copies, de 0 à 1
    signal bascule()
    signal tait()
    signal clavier()
    readonly property string police: Kirigami.Theme.defaultFont.family
    implicitWidth: rang.implicitWidth; implicitHeight: 50
    property date la: new Date()
    Timer { id: tic; running: true; repeat: true; triggeredOnStart: true; interval: 1000; onTriggered: { const d = new Date(); coin.la = d; interval = 60050 - d.getTime() % 60000 } }
    component Ligne: Text { color: "#eefcff"; font.family: coin.police; font.pixelSize: 12; textFormat: Text.PlainText }
    component Fond: Rectangle { property bool sur: false; property bool actif: false; anchors.fill: parent; anchors.topMargin: 5; anchors.bottomMargin: 5; radius: 6; color: actif ? "#2400e5ff" : sur ? "#14ffffff" : "transparent"; border.width: 1; border.color: actif || sur ? "#12ffffff" : "transparent"; Behavior on color { ColorAnimation { duration: 120 } } }
    onNeuvesChanged: { if (neuves > avant && anime && !silence) sonne.restart(); avant = neuves }
    property int avant: 0

    Row {
        id: rang
        height: parent.height
        MouseArea {
            id: langue
            width: textes.implicitWidth + 20; height: parent.height; hoverEnabled: true
            Accessible.role: Accessible.Button; Accessible.name: "Langue et clavier"
            readonly property string pays: Qt.locale().name.slice(0, 2)
            onClicked: coin.clavier()
            Fond { sur: langue.containsMouse }
            Column { id: textes; anchors.centerIn: parent
                Ligne { anchors.horizontalCenter: parent.horizontalCenter; text: ({ fr: "FRA", en: "ENG", es: "ESP", de: "DEU", it: "ITA", pt: "POR", nl: "NLD" })[langue.pays] || langue.pays.toUpperCase() }
                Ligne { anchors.horizontalCenter: parent.horizontalCenter; text: lecteur.item && lecteur.item.court || Qt.locale().name.slice(3, 5) }
            }
            Loader { id: lecteur; anchors.fill: parent; active: true; source: "Langue.qml"; onLoaded: { item.acceptedButtons = Qt.binding(() => item.plusieurs ? Qt.LeftButton : Qt.NoButton) } }
        }
        MouseArea {
            id: heure
            width: dedans.implicitWidth + 22; height: parent.height; hoverEnabled: true; acceptedButtons: Qt.LeftButton | Qt.MiddleButton; activeFocusOnTab: true
            Accessible.role: Accessible.Button; Accessible.name: "Notifications et calendrier"
            onClicked: e => e.button === Qt.MiddleButton ? coin.tait() : coin.bascule()
            Keys.onReturnPressed: coin.bascule(); Keys.onSpacePressed: coin.bascule()
            Fond { sur: heure.containsMouse; actif: coin.ouvert }
            Row {
                id: dedans
                anchors.centerIn: parent; spacing: 11; scale: heure.pressed ? .96 : 1; Behavior on scale { NumberAnimation { duration: 110 } }
                Column { anchors.verticalCenter: parent.verticalCenter
                    Ligne { anchors.right: parent.right; text: Qt.formatTime(coin.la, "HH:mm") }
                    Ligne { anchors.right: parent.right; text: Qt.formatDate(coin.la, "dd/MM/yyyy") }
                }
                Item {
                    width: 22; height: 22; anchors.verticalCenter: parent.verticalCenter
                    Kirigami.Icon { id: cloche; width: 19; height: 19; x: 0; y: 2; source: "notifications-symbolic"; isMask: true; color: coin.neuves > 0 && !coin.silence ? "#00e5ff" : "#eefcff"; transformOrigin: Item.Top }
                    Text { visible: coin.silence; x: 13; y: -4; text: "z"; color: "#00e5ff"; font.family: coin.police; font.pixelSize: 13; font.bold: true }
                    Text { visible: coin.silence; x: 19; y: -8; text: "z"; color: "#00e5ff"; font.family: coin.police; font.pixelSize: 9; font.bold: true }
                    Rectangle { // combien de nouvelles
                        readonly property bool la: coin.neuves > 0 && !coin.ouvert && !coin.silence
                        x: 11; y: -4; width: Math.max(15, nombre.implicitWidth + 7); height: 15; radius: 7.5; color: "#00e5ff"; scale: la ? 1 : 0; visible: scale > .05; Behavior on scale { NumberAnimation { duration: 240; easing.type: Easing.OutBack } }
                        Text { id: nombre; anchors.centerIn: parent; text: coin.neuves > 99 ? "99+" : coin.neuves; color: "#021014"; font.family: coin.police; font.pixelSize: 10; font.bold: true }
                    }
                }
            }
            Rectangle { visible: coin.travaux >= 0; anchors.bottom: parent.bottom; anchors.bottomMargin: 6; anchors.horizontalCenter: parent.horizontalCenter; width: parent.width - 20; height: 2; radius: 1; color: "#33ffffff"; Rectangle { height: 2; radius: 1; color: "#00e5ff"; width: parent.width * Math.max(0, coin.travaux); Behavior on width { NumberAnimation { duration: 300 } } } }
        }
        Item { width: 10; height: parent.height
            Loader { id: bord; anchors.fill: parent; source: "Bureau.qml" }
            Rectangle { anchors.centerIn: parent; anchors.horizontalCenterOffset: 2; width: 1; height: 18; color: "#8ceefcff"; opacity: bord.item && bord.item.containsMouse ? 1 : 0; Behavior on opacity { NumberAnimation { duration: 120 } } }
        }
    }
    SequentialAnimation { id: sonne
        NumberAnimation { target: cloche; property: "rotation"; to: 20; duration: 90; easing.type: Easing.OutQuad }
        NumberAnimation { target: cloche; property: "rotation"; to: -17; duration: 150; easing.type: Easing.InOutQuad }
        NumberAnimation { target: cloche; property: "rotation"; to: 11; duration: 140; easing.type: Easing.InOutQuad }
        NumberAnimation { target: cloche; property: "rotation"; to: 0; duration: 160; easing.type: Easing.OutQuad }
    }
}
