// La roue : transparente et invisible au début, elle se pose là où la souris apporte le fichier.
import QtQuick
import QtQuick.Window
import QtQuick.Shapes
import org.kde.layershell as LayerShell

Window {
    id: f
    signal entre()
    signal fini()
    property bool actif: false
    property int largeurEcran: 1920
    property int hauteurEcran: 1080
    property bool ouverte: false
    property bool clic: false // ouverte sans glisser : on choisit au clic
    property var fichiers: []
    property var info: ({ n: 0, quoi: "", faces: [[]] })
    property int face: 0
    property bool partie: false // la souris a quitté le centre au moins une fois
    property int vise: -1
    property int lance: -1
    property real cx: 0
    property real cy: 0
    readonly property var parts: info.faces && info.faces[face] ? info.faces[face] : []
    readonly property real r0: 58
    readonly property real r1: 74
    readonly property real r2: 178
    readonly property var formats: ["text/html", "text/x-moz-url", "application/x-moz-file-promise-url", "application/x-moz-file-promise-dest-filename"]

    visible: actif || ferme.running
    color: "transparent"
    flags: Qt.FramelessWindowHint | (clic ? 0 : Qt.WindowDoesNotAcceptFocus)
    width: largeurEcran; height: hauteurEcran
    LayerShell.Window.scope: "mydrop"
    LayerShell.Window.layer: LayerShell.Window.LayerOverlay
    LayerShell.Window.anchors: LayerShell.Window.AnchorTop | LayerShell.Window.AnchorBottom | LayerShell.Window.AnchorLeft | LayerShell.Window.AnchorRight
    LayerShell.Window.exclusionZone: -1
    LayerShell.Window.keyboardInteractivity: clic ? LayerShell.Window.KeyboardInteractivityExclusive : LayerShell.Window.KeyboardInteractivityNone

    onActifChanged: if (actif) { ferme.stop(); ouverte = false; clic = false; lance = -1; vise = -1; face = 0; drop.zone(f, 0, 0, 0) } else if (ouverte) { ouverte = false; ferme.restart() }
    Timer { id: ferme; interval: 210; onTriggered: f.clic = false }
    Timer { id: apres; interval: 260; onTriggered: f.fini() }
    Timer { id: lacheT; interval: 160; onTriggered: if (f.lance < 0) f.fini() } // le dépôt arrive juste après le clic relâché

    function bornes(v, max) { const m = r2 + 26; return max < 2 * m ? max / 2 : Math.max(m, Math.min(max - m, v)) }
    function ouvre(x, y) { cx = bornes(x, width); cy = bornes(y, height); ouverte = true; face = 0; partie = false; entree.restart() }
    function auMilieu(l) { clic = true; fichiers = l; info = drop.regarde(l.map(x => "file://" + encodeURI(x).replace(/#/g, "%23").replace(/\?/g, "%3F")), {}); ouvre(width / 2, height / 2) }
    function lache() { if (!clic) lacheT.restart() }
    function tourne() { if (ouverte && lance < 0 && info.faces.length > 1) { vise = -1; face = (face + 1) % info.faces.length; pivote.restart() } }
    function cherche(x, y) {
        const dx = x - cx, dy = y - cy, d = Math.hypot(dx, dy), n = parts.length
        if (!n || d < r0 + 4 || d > r2 + 22) return -1
        const a = (Math.atan2(dy, dx) * 180 / Math.PI + 90 + 180 / n + 720) % 360
        return Math.floor(a / (360 / n)) % n
    }
    function bouge(x, y) { if (lance >= 0) return; vise = cherche(x, y); if (vise >= 0) partie = true; if (vise < 0 && partie && Math.hypot(x - cx, y - cy) < r0) { if (!coeur.running) coeur.restart() } else coeur.stop() }
    Timer { id: coeur; interval: 750; onTriggered: f.tourne() } // rester au centre tourne la roue, sans clavier ni molette
    function textes(d, tout) {
        const t = {}
        for (const k of d.formats) if (formats.indexOf(k) >= 0 || (tout && k === "image/png") || (tout && !d.formats.includes("image/png") && k.startsWith("image/"))) t[k] = d.getDataAsArrayBuffer(k); else if (k.startsWith("image/")) t[k] = ""
        if (!d.hasUrls && d.hasText) t["text/plain"] = d.text
        return t
    }
    function part(i) { lance = i; coeur.stop(); apres.restart(); return parts[i].cle }

    DropArea {
        anchors.fill: parent
        onEntered: e => {
            if (f.ouverte) { e.accept(Qt.CopyAction); return }
            const i = drop.regarde(e.urls, f.textes(e, false))
            if (!i.n) { e.accepted = false; f.fini(); return }
            f.info = i; e.accept(Qt.CopyAction); f.entre(); f.ouvre(e.x, e.y)
            drop.zone(f, f.cx, f.cy, f.r2 + 24)
        }
        onPositionChanged: e => { f.bouge(e.x, e.y); e.accepted = true }
        onExited: if (f.lance < 0) { f.vise = -1; coeur.stop() }
        onDropped: e => {
            const i = f.cherche(e.x, e.y)
            if (i < 0) { e.accepted = false; f.fini(); return }
            const t = f.textes(e, true), u = e.urls; e.accept(Qt.CopyAction); drop.depose(f.part(i), u, t)
        }
    }
    MouseArea {
        anchors.fill: parent; enabled: f.clic; hoverEnabled: true
        onPositionChanged: e => { if (f.lance < 0) f.vise = f.cherche(e.x, e.y) }
        onWheel: f.tourne()
        onClicked: e => { if (f.lance >= 0) return; const i = f.cherche(e.x, e.y); if (i >= 0) { const l = f.fichiers; drop.prend(f.part(i), l) } else if (Math.hypot(e.x - f.cx, e.y - f.cy) < f.r0) f.tourne(); else f.fini() }
    }
    Item { focus: f.clic; Keys.onEscapePressed: f.fini(); Keys.onTabPressed: f.tourne() }
    Rectangle { anchors.fill: parent; color: "#02080b"; opacity: f.clic && f.ouverte ? .55 : 0; Behavior on opacity { NumberAnimation { duration: 160 } } }

    Item {
        id: roue
        x: f.cx; y: f.cy
        opacity: f.ouverte ? 1 : 0
        scale: f.ouverte ? 1 : .82
        visible: opacity > 0
        Behavior on opacity { NumberAnimation { duration: 150 } }
        Behavior on scale { enabled: !entree.running; NumberAnimation { duration: 190; easing.type: Easing.OutCubic } }
        NumberAnimation { id: entree; target: roue; property: "scale"; from: .62; to: 1; duration: 260; easing.type: Easing.OutBack; easing.overshoot: 1.3 }
        transform: Rotation { id: rot; axis { x: 0; y: 1; z: 0 } }
        NumberAnimation { id: pivote; target: rot; property: "angle"; from: -88; to: 0; duration: 280; easing.type: Easing.OutCubic }

        // halo et anneau qui tourne
        Shape {
            ShapePath { strokeWidth: -1; fillGradient: RadialGradient { centerX: 0; centerY: 0; focalX: 0; focalY: 0; centerRadius: f.r2 + 46; GradientStop { position: 0; color: "#cc02080b" } GradientStop { position: .78; color: "#b002080b" } GradientStop { position: .84; color: "#5000e5ff" } GradientStop { position: 1; color: "#0000e5ff" } }
                PathAngleArc { centerX: 0; centerY: 0; radiusX: f.r2 + 46; radiusY: f.r2 + 46; startAngle: 0; sweepAngle: 360 } }
        }
        Shape {
            id: anneau; preferredRendererType: Shape.CurveRenderer
            RotationAnimator on rotation { from: 0; to: 360; duration: f.lance >= 0 ? 700 : 3600; loops: Animation.Infinite; running: roue.visible }
            transformOrigin: Item.TopLeft
            ShapePath { strokeWidth: 5; strokeColor: "#00e5ff"; fillColor: "transparent"; capStyle: ShapePath.RoundCap; PathAngleArc { centerX: 0; centerY: 0; radiusX: f.r0 + 7; radiusY: f.r0 + 7; startAngle: 0; sweepAngle: 150 } }
            ShapePath { strokeWidth: 5; strokeColor: "#7df6ff"; fillColor: "transparent"; capStyle: ShapePath.RoundCap; PathAngleArc { centerX: 0; centerY: 0; radiusX: f.r0 + 7; radiusY: f.r0 + 7; startAngle: 190; sweepAngle: 70 } }
        }
        Repeater {
            model: f.parts
            Item {
                id: p
                required property int index
                required property var modelData
                readonly property int n: f.parts.length
                readonly property real pas: 360 / n
                readonly property real mil: index * pas - 90
                readonly property bool ici: f.vise === index || f.lance === index
                property real pousse: ici ? 9 : 0
                Behavior on pousse { NumberAnimation { duration: 130; easing.type: Easing.OutCubic } }
                opacity: f.lance >= 0 && f.lance !== index ? .25 : 1
                Behavior on opacity { NumberAnimation { duration: 140 } }
                x: Math.cos(mil * Math.PI / 180) * pousse; y: Math.sin(mil * Math.PI / 180) * pousse
                Shape {
                    preferredRendererType: Shape.CurveRenderer
                    ShapePath {
                        id: sp
                        // les parts sont arrondies par leur contour, épais et de la même couleur
                        readonly property real e: 9
                        readonly property real a1: (p.mil - p.pas / 2) * Math.PI / 180
                        readonly property real a2: (p.mil + p.pas / 2) * Math.PI / 180
                        readonly property real di: Math.asin((e + 3) / (f.r1 + e))
                        readonly property real de: Math.asin((e + 3) / (f.r2 - e))
                        strokeWidth: 2 * e; joinStyle: ShapePath.RoundJoin
                        strokeColor: p.ici ? "#00e5ff" : "#06202a"; fillColor: strokeColor
                        Behavior on strokeColor { ColorAnimation { duration: 110 } }
                        startX: Math.cos(a1 + di) * (f.r1 + e); startY: Math.sin(a1 + di) * (f.r1 + e)
                        PathLine { x: Math.cos(sp.a1 + sp.de) * (f.r2 - sp.e); y: Math.sin(sp.a1 + sp.de) * (f.r2 - sp.e) }
                        PathArc { x: Math.cos(sp.a2 - sp.de) * (f.r2 - sp.e); y: Math.sin(sp.a2 - sp.de) * (f.r2 - sp.e); radiusX: f.r2 - sp.e; radiusY: f.r2 - sp.e; useLargeArc: p.pas > 180 }
                        PathLine { x: Math.cos(sp.a2 - sp.di) * (f.r1 + sp.e); y: Math.sin(sp.a2 - sp.di) * (f.r1 + sp.e) }
                        PathArc { x: Math.cos(sp.a1 + sp.di) * (f.r1 + sp.e); y: Math.sin(sp.a1 + sp.di) * (f.r1 + sp.e); radiusX: f.r1 + sp.e; radiusY: f.r1 + sp.e; direction: PathArc.Counterclockwise; useLargeArc: p.pas > 180 }
                    }
                }
                Column {
                    readonly property real rm: (f.r1 + f.r2) / 2 + 3
                    x: Math.cos(p.mil * Math.PI / 180) * rm - width / 2; y: Math.sin(p.mil * Math.PI / 180) * rm - height / 2
                    width: p.n > 7 ? 82 : 96; spacing: 1
                    Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: p.modelData.nom; color: p.ici ? "#00171c" : "#eafcff"; font.family: "Roboto"; font.weight: Font.Bold; font.pixelSize: text.length > 7 ? 13.5 : 16; fontSizeMode: Text.HorizontalFit; minimumPixelSize: 10 }
                    Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; visible: text !== ""; text: p.modelData.sous; color: p.ici ? "#06343d" : "#8fb9c2"; font.family: "Roboto"; font.pixelSize: 11; fontSizeMode: Text.HorizontalFit; minimumPixelSize: 9 }
                }
            }
        }
        Rectangle {
            anchors.centerIn: parent; width: 2 * f.r0; height: width; radius: f.r0; color: "#04141a"; border.width: 1; border.color: "#5500e5ff"
            Column {
                anchors.centerIn: parent; spacing: 3; width: 98
                Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: f.info.quoi || ""; color: "#ffffff"; font.family: "Roboto"; font.weight: Font.Bold; font.pixelSize: 16; fontSizeMode: Text.HorizontalFit; minimumPixelSize: 10 }
                Text { width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.WordWrap; lineHeight: 1.05; color: f.vise >= 0 ? "#00e5ff" : "#9fc3cb"; font.family: "Roboto"; font.pixelSize: 12
                    text: f.lance >= 0 ? "C’est parti" : f.vise >= 0 && f.parts[f.vise] ? (f.clic ? "→ " : "Lâche → ") + f.parts[f.vise].nom : f.info.faces.length > 1 ? "Molette ou Tab :\nautres choix" : f.clic ? "Choisis" : "Dépose dessus" }
                Row { anchors.horizontalCenter: parent.horizontalCenter; spacing: 5; visible: f.info.faces.length > 1; topPadding: 2
                    Repeater { model: f.info.faces.length; Rectangle { required property int index; width: index === f.face ? 14 : 5; height: 5; radius: 3; color: index === f.face ? "#00e5ff" : "#335e6a"; Behavior on width { NumberAnimation { duration: 160 } } } } }
            }
        }
    }
}
