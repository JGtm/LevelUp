package replay3dmove

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestAdopter_DossierAvecTamponDeFormat(t *testing.T) {
	origine, cible := dossier3D(t), dossier3D(t)
	e := nouvelEssai(t)
	e.dep.LireFormat = func(dir string) (domain.Replay3DFormat, bool, error) {
		return domain.Replay3DFormat{Build: 7, Variant: 3}, dir == cible, nil
	}
	raison, err := Adopter(t.Context(), origine, cible, e.dep)
	if err != nil {
		t.Fatal(err)
	}
	if raison != "tampon de format 7/3" {
		t.Errorf("raison = %q", raison)
	}
	if len(e.reglage) != 1 || e.reglage[0] != cible {
		t.Errorf("réglage = %v", e.reglage)
	}
	// Rien n'est copié ni retiré : ni l'origine ni la cible ne changent.
	verifierOrigineIntacte(t, origine)
	verifierOrigineIntacte(t, cible)
	if existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("une adoption ne pose pas de marqueur")
	}
}

func TestAdopter_DossierReconnuParSonContenu(t *testing.T) {
	cible := filepath.Join(t.TempDir(), "ancien")
	if err := os.MkdirAll(filepath.Join(cible, "maps"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := nouvelEssai(t) // aucun tampon
	raison, err := Adopter(t.Context(), dossier3D(t), cible, e.dep)
	if err != nil || raison == "" {
		t.Fatalf("raison = %q, erreur = %v", raison, err)
	}
}

func TestAdopter_RefuseUnDossierQuelconque(t *testing.T) {
	cible := t.TempDir()
	poser(t, cible, "photos/vacances.jpg", "x")
	e := nouvelEssai(t)
	if _, err := Adopter(t.Context(), dossier3D(t), cible, e.dep); !errors.Is(err, ErrDossierInconnu) {
		t.Fatalf("erreur = %v, attendu ErrDossierInconnu", err)
	}
	if _, err := Adopter(t.Context(), dossier3D(t), filepath.Join(t.TempDir(), "absent"), e.dep); !errors.Is(err, ErrDossierInconnu) {
		t.Fatalf("dossier absent : %v, attendu ErrDossierInconnu", err)
	}
	if len(e.reglage) != 0 {
		t.Error("réglage posé sur un dossier refusé")
	}
}

func TestAdopter_TamponIllisibleCompteCommeAbsent(t *testing.T) {
	cible := t.TempDir()
	e := nouvelEssai(t)
	e.dep.LireFormat = func(string) (domain.Replay3DFormat, bool, error) {
		return domain.Replay3DFormat{}, false, errors.New("tampon illisible")
	}
	if _, err := Adopter(t.Context(), dossier3D(t), cible, e.dep); !errors.Is(err, ErrDossierInconnu) {
		t.Fatalf("erreur = %v, attendu ErrDossierInconnu", err)
	}
}

func TestAdopter_AccepteUneSceneOuverteSurLaCible(t *testing.T) {
	origine, cible := dossier3D(t), dossier3D(t)
	e := nouvelEssai(t)
	e.presenceFor = func(dir string) bool { return dir == cible }
	if _, err := Adopter(t.Context(), origine, cible, e.dep); err != nil {
		t.Fatalf("adoption refusée alors que seule la cible est ouverte par l'autre serveur : %v", err)
	}
	if len(e.reglage) != 1 || e.reglage[0] != cible {
		t.Errorf("réglage = %v", e.reglage)
	}
}

func TestAdopter_RefuseUneSceneOuverteSurLOrigineEtLeMemeDossier(t *testing.T) {
	origine, cible := dossier3D(t), dossier3D(t)
	e := nouvelEssai(t)
	e.presenceFor = func(dir string) bool { return dir == origine }
	if _, err := Adopter(t.Context(), origine, cible, e.dep); !errors.Is(err, ErrSceneOuverte) {
		t.Fatalf("scène ouverte à l'origine : %v, attendu ErrSceneOuverte", err)
	}
	e.presenceFor = nil
	if _, err := Adopter(t.Context(), origine, origine, e.dep); !errors.Is(err, ErrDejaIci) {
		t.Fatalf("même dossier : %v, attendu ErrDejaIci", err)
	}
	if len(e.reglage) != 0 {
		t.Error("réglage posé malgré un refus")
	}
}

func TestAdopter_RefuseLeDossierDEtat(t *testing.T) {
	etat := filepath.Join(t.TempDir(), "replay3d-state")
	poser(t, etat, "maps/x", "x")
	e := nouvelEssai(t)
	e.dep.DossierEtat = etat
	if _, err := Adopter(t.Context(), dossier3D(t), etat, e.dep); err == nil {
		t.Fatal("le dossier d'état ne s'adopte pas comme dossier 3D")
	}
}
