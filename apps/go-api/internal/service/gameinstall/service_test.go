package gameinstall

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"levelup/go-api/internal/domain"
)

// fauxDeploy bâtit un faux arbre `deploy` (une variante avec son dossier de cartes) sous t.TempDir().
func fauxDeploy(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "deploy")
	if err := os.MkdirAll(filepath.Join(root, "pc", "levels", "multi"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestValidateDeploy(t *testing.T) {
	s := New()
	if err := s.ValidateDeploy(fauxDeploy(t)); err != nil {
		t.Fatalf("faux arbre valide refusé : %v", err)
	}
	vide := t.TempDir()
	if err := s.ValidateDeploy(vide); !errors.Is(err, domain.ErrGameInstallInvalid) {
		t.Errorf("dossier sans cartes : %v, attendu domain.ErrGameInstallInvalid", err)
	}
	absent := filepath.Join(t.TempDir(), "nulle-part")
	if err := s.ValidateDeploy(absent); !errors.Is(err, domain.ErrGameInstallInvalid) {
		t.Errorf("dossier absent : %v, attendu domain.ErrGameInstallInvalid", err)
	}
}

func TestSearch_FiltreLesCandidatsParLaVerification(t *testing.T) {
	bon := fauxDeploy(t)
	mauvais := t.TempDir()
	var demandee himap.Boutique
	s := &Service{
		candidates: func(b himap.Boutique) ([]string, error) { demandee = b; return []string{mauvais, bon}, nil },
		validate:   himap.ValideDeploy,
	}
	got, err := s.Search(context.Background(), "steam")
	if err != nil {
		t.Fatal(err)
	}
	if demandee != himap.BoutiqueSteam {
		t.Errorf("boutique demandée à la brique = %q", demandee)
	}
	if want := []string{bon}; !reflect.DeepEqual(got.Candidates, want) || got.Store != "steam" {
		t.Errorf("résultat = %+v, attendu le seul dossier valide %v", got, want)
	}
}

func TestSearch_ErreurDeLectureNArretePasLaRecherche(t *testing.T) {
	bon := fauxDeploy(t)
	s := &Service{
		candidates: func(himap.Boutique) ([]string, error) { return []string{bon}, errors.New("registre illisible") },
		validate:   himap.ValideDeploy,
	}
	got, err := s.Search(context.Background(), "xbox")
	if err != nil {
		t.Fatalf("une erreur de lecture ne doit pas devenir une erreur de recherche : %v", err)
	}
	if len(got.Candidates) != 1 {
		t.Errorf("candidats = %v, attendu celui déjà trouvé", got.Candidates)
	}
}

func TestSearch_RienTrouveRendUneListeVideNonNulle(t *testing.T) {
	s := &Service{
		candidates: func(himap.Boutique) ([]string, error) { return nil, nil },
		validate:   himap.ValideDeploy,
	}
	got, err := s.Search(context.Background(), "xbox")
	if err != nil {
		t.Fatal(err)
	}
	if got.Candidates == nil || len(got.Candidates) != 0 {
		t.Errorf("candidats = %#v, attendu une liste vide non nulle (le JSON dit [])", got.Candidates)
	}
}

func TestSearch_BoutiqueInconnue(t *testing.T) {
	_, err := New().Search(context.Background(), "epic")
	if !errors.Is(err, domain.ErrGameInstallUnknownStore) {
		t.Errorf("boutique inconnue : %v, attendu domain.ErrGameInstallUnknownStore", err)
	}
}
