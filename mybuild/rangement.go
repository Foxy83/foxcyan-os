package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Choix : où vont les fichiers fabriqués. Rien ne part en ligne tant que la personne n'a pas coché.
type Choix struct {
	Dossier string `json:"dossier"` // vide : Téléchargements/MyBuild
	Cloud   bool   `json:"cloud"`
	Git     bool   `json:"git"`
	Public  bool   `json:"public"`
}

var verrouChoix sync.Mutex

func choix() (c Choix) {
	verrouChoix.Lock()
	defer verrouChoix.Unlock()
	if b, err := os.ReadFile(filepath.Join(reglages(), "choix.json")); err == nil {
		json.Unmarshal(b, &c)
	}
	return
}
func gardeChoix(c Choix) {
	verrouChoix.Lock()
	defer verrouChoix.Unlock()
	b, _ := json.Marshal(c)
	os.MkdirAll(reglages(), 0o700)
	os.WriteFile(filepath.Join(reglages(), "choix.json"), b, 0o600)
}

func dossierSortie() string {
	if d := choix().Dossier; filepath.IsAbs(d) {
		return d
	}
	return filepath.Join(telechargements(), "MyBuild")
}

// changeDossier demande un dossier, et vérifie qu'on peut y écrire.
func changeDossier() error {
	d, err := choisitDossier("Où ranger ce que tu fabriques ?")
	if err != nil || d == "" {
		return err
	}
	f, err := os.CreateTemp(d, ".mybuild-*")
	if err != nil {
		return errors.New("MyBuild n’a pas le droit d’écrire dans ce dossier. Choisis-en un autre.")
	}
	f.Close()
	os.Remove(f.Name())
	c := choix()
	c.Dossier = d
	gardeChoix(c)
	return nil
}

// versGit range l'appli dans un dépôt MyGit : sa fiche, son icône, et une version avec les fichiers.
func (t *Travail) versGit(ctx context.Context) error {
	t.etape("Création du dépôt MyGit " + t.Git)
	var o struct{ Depot, Url string }
	if err := mygit("projet", map[string]any{"nom": t.Git, "public": t.gitPublic, "fiche": t.fiche, "icone": t.icone}, &o); err != nil {
		return err
	}
	for _, x := range t.Fichiers {
		if x.Cible == "linux" && filepath.Ext(x.Nom) == "" {
			continue
		}
		t.etape("Envoi de " + x.Nom + " sur MyGit")
		f, err := os.Open(filepath.Join(t.Sortie, x.Nom))
		if err != nil {
			return err
		}
		r, err := demande(ctx, "PUT", "joint&depot="+url.QueryEscape(o.Depot)+"&version="+url.QueryEscape(t.fiche.Version)+"&nom="+url.QueryEscape(x.Nom), &suivi{f, t, 0, x.Taille}, x.Taille)
		f.Close()
		if err != nil {
			return err
		}
		io.Copy(io.Discard, io.LimitReader(r.Body, 1<<16))
		r.Body.Close()
	}
	t.mu.Lock()
	t.LienGit = o.Url
	t.mu.Unlock()
	t.dis("✓ Sur MyGit : " + strings.TrimPrefix(o.Url, "https://"))
	return nil
}
