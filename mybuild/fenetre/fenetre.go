// Package fenetre ouvre une vraie fenêtre du système autour d'une page : WebView2 sur Windows, WebKitGTK sur Linux.
// Aucun navigateur n'est lancé, il n'y a ni onglet ni barre d'adresse.
package fenetre

import "errors"

type Options struct {
	Titre, Id        string
	Icone            []byte // PNG
	Largeur, Hauteur int
	Donnees          string // dossier où la page garde ses réglages et ses connexions
	Plein            bool
	Domaine          string // site web : les liens vers d'autres sites s'ouvrent dans le navigateur
	Pret             func()
}

var ErrAbsent = errors.New("Le moteur d’affichage manque sur cet ordinateur.")

// Devant remet la fenêtre ouverte au premier plan ; vide tant qu'il n'y en a pas.
var Devant func()
