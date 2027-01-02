#!/usr/bin/python3
"""Essai de MyDrop : à gauche des fichiers à glisser, à droite une cible qui dit ce qu'elle reçoit."""
import sys
from PyQt6.QtCore import QMimeData, Qt, QUrl
from PyQt6.QtGui import QDrag
from PyQt6.QtWidgets import QApplication, QHBoxLayout, QLabel, QWidget
class Z(QLabel):
    def __init__(s, t, f): super().__init__(t); s.f = f; s.setAcceptDrops(not f); s.setAlignment(Qt.AlignmentFlag.AlignTop); s.setStyleSheet("background:%s;color:white;padding:14px" % ("#3b2f63" if f else "#1d5a3a"))
    def mouseMoveEvent(s, e):
        if not s.f: return
        d = QDrag(s); m = QMimeData(); m.setUrls([QUrl.fromLocalFile(s.f)]); d.setMimeData(m); print("ESSAIM glisse fini", d.exec(Qt.DropAction.CopyAction), flush=True)
    def dragEnterEvent(s, e): e.acceptProposedAction()
    def dropEvent(s, e): print("ESSAIM reçu", [u.toString() for u in e.mimeData().urls()], flush=True); s.setText("Reçu : " + ", ".join(u.fileName() for u in e.mimeData().urls())); e.acceptProposedAction()
a = QApplication(sys.argv); w = QWidget(); h = QHBoxLayout(w); h.addWidget(Z("photo été.jpg", sys.argv[1] + "/photo été.jpg")); h.addWidget(Z("cible", "")); w.showMaximized(); a.exec()
