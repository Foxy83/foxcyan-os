import QtQuick

Rectangle {
    id: root
    color: "#02080b"
    property int stage

    Image {
        id: renard
        anchors.centerIn: parent
        source: "images/foxcyan.png"
        sourceSize.height: Math.min(root.height, root.width) * 0.24
        opacity: 0
        SequentialAnimation on opacity {
            running: true
            NumberAnimation { to: 1; duration: 600; easing.type: Easing.OutCubic }
        }
    }
    Rectangle {
        anchors { horizontalCenter: parent.horizontalCenter; top: renard.bottom; topMargin: root.height * 0.06 }
        width: 220; height: 4; radius: 2; color: "#0c2a33"
        Rectangle {
            height: 4; radius: 2; color: "#00e5ff"
            width: parent.width * Math.min(1, root.stage / 6)
            Behavior on width { NumberAnimation { duration: 350; easing.type: Easing.OutCubic } }
        }
    }
}
