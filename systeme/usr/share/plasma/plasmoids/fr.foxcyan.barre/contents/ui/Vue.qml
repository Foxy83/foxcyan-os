import QtQuick
import org.kde.pipewire as PipeWire
import org.kde.taskmanager as TaskManager

PipeWire.PipeWireSourceItem {
    id: vue
    property string fenetre: ""
    readonly property bool pret: ready
    nodeId: demande.nodeId
    opacity: ready ? 1 : 0
    Behavior on opacity { NumberAnimation { duration: 180 } }
    TaskManager.ScreencastingRequest { id: demande; uuid: vue.fenetre }
}
