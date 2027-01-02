import QtQuick

Rectangle {
    id: b
    property string texte
    property string aide: ""
    property bool plein: false
    property bool rond: false
    signal appuie()
    width: rond ? 28 : t.implicitWidth + 24; height: rond ? 28 : 30; radius: height / 2
    color: plein ? (z.containsMouse ? "#7df6ff" : "#00e5ff") : z.containsMouse ? "#3300e5ff" : rond ? "transparent" : "#1400e5ff"
    border.width: plein || rond ? 0 : 1; border.color: "#6600e5ff"; scale: z.pressed ? .95 : 1
    activeFocusOnTab: true
    Accessible.role: Accessible.Button; Accessible.name: aide || texte; Accessible.onPressAction: appuie()
    Keys.onSpacePressed: appuie(); Keys.onReturnPressed: appuie()
    Behavior on color { ColorAnimation { duration: 130 } }
    Behavior on scale { NumberAnimation { duration: 90 } }
    Rectangle { anchors.fill: parent; anchors.margins: -3; radius: height / 2; color: "transparent"; border.width: 2; border.color: "#ffffff"; visible: b.activeFocus }
    Text { id: t; anchors.centerIn: parent; text: b.texte; color: b.plein ? "#00171c" : b.rond ? "#a9cbd2" : "#dffbff"; font.family: "Roboto"; font.weight: Font.DemiBold; font.pixelSize: 13 }
    MouseArea { id: z; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: b.appuie() }
}
