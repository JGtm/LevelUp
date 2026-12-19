package replay3dmove

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
)

// poser écrit un fichier (dossiers parents créés) et rend son chemin.
func poser(t *testing.T, racine, rel, contenu string) string {
	t.Helper()
	p := filepath.Join(racine, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// dossier3D construit un dossier des fichiers 3D de test : cartes, matchs, bibliothèques, un dossier vide, le dossier
// des verrous et les anciens fichiers de file et d'index.
func dossier3D(t *testing.T) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "replay3d")
	poser(t, d, "maps/a.glb", strings.Repeat("carte", 100))
	poser(t, d, "maps/a.bvh", "bvh")
	poser(t, d, "matches/m1/match.json", "{}")
	poser(t, d, "matches/m1/variant.glb", strings.Repeat("v", 50))
	poser(t, d, "weapons/w.bin", strings.Repeat("arme", 300))
	poser(t, d, "levelup-format.json", `{"build_format":7,"variant_revision":3}`)
	poser(t, d, ".verrous/presence-aa.lock", "")
	poser(t, d, "levelup-queue.json", "{}")
	poser(t, d, "levelup-index.json", "{}")
	if err := os.MkdirAll(filepath.Join(d, "variant-cache", "vide"), 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

// fichiersCopiables : ce qu'un déplacement doit retrouver à la cible.
var fichiersCopiables = []string{
	"maps/a.glb", "maps/a.bvh", "matches/m1/match.json", "matches/m1/variant.glb", "weapons/w.bin", "levelup-format.json",
}

type essai struct {
	dep         Dependances
	reglage     []string
	presenceFor func(dir string) bool
}

// nouvelEssai : une présence simulée (jamais tenue sauf `presenceFor`) et un réglage enregistré en mémoire.
func nouvelEssai(t *testing.T) *essai {
	t.Helper()
	e := &essai{}
	e.dep = Dependances{
		Presence: func(dir string) (bool, error) {
			if e.presenceFor != nil {
				return e.presenceFor(dir), nil
			}
			return false, nil
		},
		LireFormat: func(string) (domain.Replay3DFormat, bool, error) { return domain.Replay3DFormat{}, false, nil },
		Anciens:    []string{"levelup-queue.json", "levelup-index.json"},
		Enregistrer: func(dossier string) error {
			e.reglage = append(e.reglage, dossier)
			return nil
		},
	}
	return e
}

// sansRenommage simule deux volumes : le renommage direct échoue, la copie prend le relais.
func sansRenommage(t *testing.T) {
	t.Helper()
	avant := renommer
	renommer = func(string, string) error { return errors.New("cross-device") }
	t.Cleanup(func() { renommer = avant })
}

func existe(p string) bool { _, err := os.Lstat(p); return err == nil }

func contenu(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func verifierCible(t *testing.T, cible string) {
	t.Helper()
	for _, rel := range fichiersCopiables {
		if !existe(filepath.Join(cible, filepath.FromSlash(rel))) {
			t.Errorf("%s absent de la cible", rel)
		}
	}
	for _, rel := range []string{".verrous/presence-aa.lock", "levelup-queue.json", "levelup-index.json"} {
		if existe(filepath.Join(cible, rel)) {
			t.Errorf("%s ne doit pas être à la cible", rel)
		}
	}
	if !existe(filepath.Join(cible, "variant-cache", "vide")) {
		t.Error("le dossier vide n'a pas voyagé")
	}
}

// verifierSansMarqueur : un déplacement terminé ne laisse pas son marqueur.
func verifierSansMarqueur(t *testing.T, cible string) {
	t.Helper()
	if existe(filepath.Join(cible, marqueurDeplacement)) {
		t.Error("le marqueur de déplacement est resté à la cible")
	}
}

func verifierOrigineIntacte(t *testing.T, origine string) {
	t.Helper()
	for _, rel := range append([]string{"levelup-queue.json", ".verrous/presence-aa.lock"}, fichiersCopiables...) {
		if !existe(filepath.Join(origine, filepath.FromSlash(rel))) {
			t.Errorf("l'origine a perdu %s", rel)
		}
	}
}

func verifierOrigineRetiree(t *testing.T, origine string) {
	t.Helper()
	for _, rel := range fichiersCopiables {
		if existe(filepath.Join(origine, filepath.FromSlash(rel))) {
			t.Errorf("%s est resté à l'origine", rel)
		}
	}
	// Ce qui n'a pas voyagé (anciens fichiers de file et d'index) n'est pas supprimé ; les verrous se recréent.
	if !existe(filepath.Join(origine, "levelup-queue.json")) || !existe(filepath.Join(origine, "levelup-index.json")) {
		t.Error("les anciens fichiers de file et d'index ne doivent pas être retirés")
	}
	if existe(filepath.Join(origine, ".verrous")) {
		t.Error("le dossier des verrous d'origine devrait être retiré")
	}
}
