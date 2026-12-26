#!/bin/bash
# Dans l'image FoxcyanOS : ouvre un vrai bureau Plasma sans écran, avec les fichiers de ce dépôt, et le photographie.
V=/code/vues; rpm -q plasma-workspace plasma-desktop kwin qt6-qtbase kf6-kirigami; which spectacle ffmpeg qdbus-qt6 grim wtype
Q=/usr/lib64/qt6/qml/org/kde; ls $Q $Q/plasma $Q/plasma/private $Q/taskmanager $Q/notificationmanager $Q/pipewire /usr/share/plasma/plasmoids /usr/share/plasma/desktoptheme /usr/lib64/qt6/plugins/plasma/applets
mkdir -p $V/api; for m in taskmanager notificationmanager pipewire kwindowsystem plasma/core plasma/components plasma/extras plasma/private/volume plasma/volume plasma/private/brightnesscontrolplugin plasma/private/battery plasma/networkmanagement plasma/private/mpris plasma/plasma5support bluezqt plasma/private/bluetooth; do [ -d $Q/$m ] && mkdir -p $V/api/$m && cp $Q/$m/{qmldir,*.qmltypes} $V/api/$m/ 2>/dev/null; done
