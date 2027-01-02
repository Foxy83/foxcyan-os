// Le bord droit de la barre : un clic montre le bureau.
import QtQuick
import org.kde.kwindowsystem

MouseArea { hoverEnabled: true; onClicked: KWindowSystem.showingDesktop = !KWindowSystem.showingDesktop }
