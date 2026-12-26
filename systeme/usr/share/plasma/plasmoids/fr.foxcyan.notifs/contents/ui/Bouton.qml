import QtQuick
import QtQuick.Controls as QQC
import org.kde.kirigami as Kirigami

QQC.AbstractButton {
    id: b
    property string image: ""
    property bool allume: false
    property bool plein: false // bouton d'action, avec un fond
    hoverEnabled: true
    implicitHeight: 32
    implicitWidth: Math.max(32, rang.implicitWidth + (text !== "" ? 22 : 14))
    Accessible.name: text !== "" ? text : bulle
    property string bulle: ""
    QQC.ToolTip.text: bulle; QQC.ToolTip.visible: bulle !== "" && hovered; QQC.ToolTip.delay: 700
    scale: down ? 0.93 : 1
    Behavior on scale { NumberAnimation { duration: 110; easing.type: Easing.OutCubic } }
    background: Rectangle { radius: 9; color: b.allume ? "#00e5ff" : b.down ? "#4400e5ff" : b.hovered || b.activeFocus ? "#2e00e5ff" : b.plein ? "#1a00e5ff" : "transparent"; Behavior on color { ColorAnimation { duration: 130 } } }
    contentItem: Item { Row { id: rang; anchors.centerIn: parent; spacing: 7
        Kirigami.Icon { visible: b.image !== ""; width: 17; height: 17; anchors.verticalCenter: parent.verticalCenter; source: b.image; isMask: true; color: b.allume ? "#021014" : "#eefcff" }
        Text { visible: b.text !== ""; anchors.verticalCenter: parent.verticalCenter; text: b.text; textFormat: Text.PlainText; color: b.allume ? "#021014" : "#eefcff"; font: Kirigami.Theme.defaultFont } } }
}
