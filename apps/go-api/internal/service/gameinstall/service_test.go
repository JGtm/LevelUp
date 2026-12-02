package gameinstall

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"levelup/go-api/internal/domain"
)

// fauxSysteme est une lecture du système scriptée : les chemins de `valides` sont des racines deploy.
type fauxSysteme struct {
	candidats  []string
	errLecture error
	valides    map[string]bool
	demandee   string
}

func (f *fauxSysteme) Candidates(store string) ([]string, error) {
	f.demandee = store
	return f.candidats, f.errLecture
}

func (f *fauxSysteme) ValidateDeploy(path string) error {
	if f.valides[path] {
		return nil
	}
	return domain.ErrGameInstallInvalid
}

func TestValidateDeploy_RendLErreurDuSysteme(t *testing.T) {
	s := New(&fauxSysteme{valides: map[string]bool{"/ok": true}})
	if err := s.ValidateDeploy("/ok"); err != nil {
		t.Fatalf("racine valide refusée : %v", err)
	}
	if err := s.ValidateDeploy("/non"); !errors.Is(err, domain.ErrGameInstallInvalid) {
		t.Errorf("racine invalide : %v, attendu domain.ErrGameInstallInvalid", err)
	}
}

func TestSearch_FiltreLesCandidatsParLaVerification(t *testing.T) {
	f := &fauxSysteme{candidats: []string{"/mauvais", "/bon"}, valides: map[string]bool{"/bon": true}}
	got, err := New(f).Search(context.Background(), "steam")
	if err != nil {
		t.Fatal(err)
	}
	if f.demandee != domain.GameStoreSteam {
		t.Errorf("boutique demandée au système = %q", f.demandee)
	}
	if want := []string{"/bon"}; !reflect.DeepEqual(got.Candidates, want) || got.Store != "steam" {
		t.Errorf("résultat = %+v, attendu le seul dossier valide %v", got, want)
	}
}

func TestSearch_ErreurDeLectureNArretePasLaRecherche(t *testing.T) {
	f := &fauxSysteme{candidats: []string{"/bon"}, errLecture: errors.New("registre illisible"), valides: map[string]bool{"/bon": true}}
	got, err := New(f).Search(context.Background(), "xbox")
	if err != nil {
		t.Fatalf("une erreur de lecture ne doit pas devenir une erreur de recherche : %v", err)
	}
	if len(got.Candidates) != 1 {
		t.Errorf("candidats = %v, attendu celui déjà trouvé", got.Candidates)
	}
}

func TestSearch_RienTrouveRendUneListeVideNonNulle(t *testing.T) {
	got, err := New(&fauxSysteme{}).Search(context.Background(), "xbox")
	if err != nil {
		t.Fatal(err)
	}
	if got.Candidates == nil || len(got.Candidates) != 0 {
		t.Errorf("candidats = %#v, attendu une liste vide non nulle (le JSON dit [])", got.Candidates)
	}
}

func TestSearch_BoutiqueInconnue(t *testing.T) {
	f := &fauxSysteme{}
	_, err := New(f).Search(context.Background(), "epic")
	if !errors.Is(err, domain.ErrGameInstallUnknownStore) {
		t.Errorf("boutique inconnue : %v, attendu domain.ErrGameInstallUnknownStore", err)
	}
	if f.demandee != "" {
		t.Errorf("le système ne doit pas être interrogé pour une boutique inconnue (demandée : %q)", f.demandee)
	}
}
