// Langue et clavier. À part : si la bibliothèque du bureau change de nom, l'heure reste affichée.
import QtQuick
import org.kde.plasma.workspace.components as W

W.KeyboardLayoutSwitcher {
    readonly property string court: (layoutNames && (layoutNames.displayName || layoutNames.shortName) || "").toUpperCase()
    readonly property bool plusieurs: hasMultipleKeyboardLayouts
}
