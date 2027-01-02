import QtQuick
import org.kde.notification

Notification { componentName: "plasma_workspace"; eventId: "notification"; title: "Concentration terminée"; text: "Fais une pause, tes notifications reviennent."; iconName: "chronometer"; Component.onCompleted: sendEvent() }
