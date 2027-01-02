// Le calendrier et le minuteur de concentration, sous les notifications.
import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami

Item {
    id: cal
    property date la: new Date()
    property bool deplie: true
    property int minutes: 30
    property real reste: 0 // secondes de concentration restantes
    signal plie()
    signal regle(int minutes)
    signal commence()
    signal arrete()
    readonly property string police: Kirigami.Theme.defaultFont.family
    readonly property var fr: Qt.locale("fr_FR")
    property int annee: la.getFullYear()
    property int mois: la.getMonth()
    readonly property var jours: { const d = new Date(annee, mois, 1), t = (d.getDay() + 6) % 7, l = []; for (let i = 0; i < 42; i++) l.push(new Date(annee, mois, 1 - t + i)); return l }
    function revient() { annee = la.getFullYear(); mois = la.getMonth() }
    function va(n) { const d = new Date(annee, mois + n, 1); sens = n > 0 ? 1 : -1; annee = d.getFullYear(); mois = d.getMonth(); bouge.restart() }
    property int sens: 1
    implicitHeight: tete.height + (deplie ? corps.implicitHeight : 0) + pied.height
    Behavior on implicitHeight { NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
    clip: true
    component T: Text { color: "#eefcff"; font.family: cal.police; font.pixelSize: 13; textFormat: Text.PlainText }

    Item { id: tete; width: parent.width; height: 50
        T { x: 16; anchors.verticalCenter: parent.verticalCenter; font.pixelSize: 14; text: cal.fr.toString(cal.la, "dddd d MMMM") }
        Bouton { anchors.right: parent.right; anchors.rightMargin: 14; anchors.verticalCenter: parent.verticalCenter; implicitWidth: 26; implicitHeight: 26; plein: true; image: cal.deplie ? "arrow-down-symbolic" : "arrow-up-symbolic"; bulle: cal.deplie ? "Replier" : "Déplier"; onClicked: cal.plie() }
    }
    Rectangle { visible: cal.deplie; y: tete.height; width: parent.width; height: 1; color: "#1400e5ff" }
    ColumnLayout {
        id: corps
        y: tete.height + 1; width: parent.width; spacing: 0; opacity: cal.deplie ? 1 : 0; visible: opacity > 0; Behavior on opacity { NumberAnimation { duration: 160 } }
        RowLayout {
            Layout.fillWidth: true; Layout.leftMargin: 16; Layout.rightMargin: 14; Layout.topMargin: 12; Layout.bottomMargin: 6; spacing: 10
            T { Layout.fillWidth: true; font.weight: Font.DemiBold; font.pixelSize: 14; text: cal.fr.toString(new Date(cal.annee, cal.mois, 1), "MMMM yyyy"); TapHandler { onTapped: cal.revient() } }
            Bouton { implicitWidth: 30; implicitHeight: 28; image: "arrow-up-symbolic"; bulle: "Mois d’avant"; onClicked: cal.va(-1) }
            Bouton { implicitWidth: 30; implicitHeight: 28; image: "arrow-down-symbolic"; bulle: "Mois d’après"; onClicked: cal.va(1) }
        }
        Grid {
            id: grille
            Layout.leftMargin: 8; Layout.bottomMargin: 8; columns: 7
            readonly property real pas: (cal.width - 16) / 7
            transform: Translate { id: glisse }
            Repeater { model: ["lu", "ma", "me", "je", "ve", "sa", "di"]; delegate: Item { required property string modelData; width: grille.pas; height: 34; T { anchors.centerIn: parent; text: modelData; font.pixelSize: 12; font.weight: Font.DemiBold } } }
            Repeater {
                model: 42
                delegate: Item {
                    id: jour
                    required property int index
                    readonly property date d: cal.jours[index]
                    readonly property bool auj: d.toDateString() === cal.la.toDateString()
                    width: grille.pas; height: 40
                    Rectangle { anchors.centerIn: parent; width: 36; height: 36; radius: 18; color: jour.auj ? "#00e5ff" : dessus.hovered ? "#1affffff" : "transparent" }
                    T { anchors.centerIn: parent; text: jour.d.getDate(); color: jour.auj ? "#021014" : jour.d.getMonth() === cal.mois ? "#eefcff" : "#6f8b93"; font.weight: jour.auj ? Font.Bold : Font.Normal }
                    HoverHandler { id: dessus }
                }
            }
            WheelHandler { onWheel: e => { if (!bouge.running) cal.va(e.angleDelta.y > 0 ? -1 : 1) } }
        }
        ParallelAnimation { id: bouge
            NumberAnimation { target: glisse; property: "y"; from: 26 * cal.sens; to: 0; duration: 220; easing.type: Easing.OutCubic }
            NumberAnimation { target: grille; property: "opacity"; from: .2; to: 1; duration: 220 } }
    }
    Item { id: pied; anchors.bottom: parent.bottom; width: parent.width; height: 50
        Rectangle { width: parent.width; height: 1; color: "#1400e5ff" }
        RowLayout {
            anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 14; spacing: 7
            Bouton { visible: cal.reste <= 0; implicitWidth: 26; implicitHeight: 26; plein: true; image: "list-remove-symbolic"; bulle: "Moins"; enabled: cal.minutes > 5; opacity: enabled ? 1 : .4; onClicked: cal.regle(Math.max(5, cal.minutes - (cal.minutes > 60 ? 15 : 5))) }
            T { visible: cal.reste <= 0; textFormat: Text.StyledText; text: "<b>" + cal.minutes + "</b> minutes"; font.pixelSize: 14 }
            Bouton { visible: cal.reste <= 0; implicitWidth: 26; implicitHeight: 26; plein: true; image: "list-add-symbolic"; bulle: "Plus"; enabled: cal.minutes < 240; onClicked: cal.regle(Math.min(240, cal.minutes + (cal.minutes >= 60 ? 15 : 5))) }
            T { visible: cal.reste > 0; text: Math.floor(cal.reste / 60) + ":" + String(Math.floor(cal.reste % 60)).padStart(2, "0"); color: "#00e5ff"; font.pixelSize: 18; font.weight: Font.Bold }
            T { visible: cal.reste > 0; text: "de concentration"; color: "#a9c6cd" }
            Item { Layout.fillWidth: true }
            Bouton { implicitHeight: 28; plein: true; image: cal.reste > 0 ? "media-playback-stop-symbolic" : "media-playback-start-symbolic"; text: cal.reste > 0 ? "Arrêter" : "Concentration"; onClicked: cal.reste > 0 ? cal.arrete() : cal.commence() }
        }
    }
}
