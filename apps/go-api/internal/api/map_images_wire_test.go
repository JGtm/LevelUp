package api

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
)

// sourceImageEspion est une mapImageSource qui note ses appels.
type sourceImageEspion struct {
	appels *[]string
	octets []byte
	err    error
}

func (s sourceImageEspion) FetchMapImage(_ context.Context, mapID, versionID string, grande bool) ([]byte, error) {
	*s.appels = append(*s.appels, mapID+"/"+versionID)
	if grande {
		*s.appels = append(*s.appels, "grande")
	}
	return s.octets, s.err
}

func capsAvec(statut games.CapabilityStatus) func(string) games.CapabilityMap {
	return func(string) games.CapabilityMap {
		return games.CapabilityMap{games.CapMapDerivedImages: statut}
	}
}

func jetonsFixes(_ context.Context) (*domain.HaloTokens, error) {
	return &domain.HaloTokens{SpartanToken: "s", ClearanceToken: "c"}, nil
}

// Un titre sans la capability ne déclenche aucun appel (ni jetons, ni lecture) : (nil, nil).
func TestMapImageBytesFetcher_SansCapabilityAucunAppel(t *testing.T) {
	var appels []string
	jetonsLus := false
	f := mapImageBytesFetcher(
		func(context.Context) (*domain.HaloTokens, error) { jetonsLus = true; return nil, nil },
		func(*domain.HaloTokens) mapImageSource { return sourceImageEspion{appels: &appels} },
		func(string) games.CapabilityMap { return nil },
	)
	got, err := f(context.Background(), "halo_5", "map-1", "ver-1", true)
	if got != nil || err != nil {
		t.Errorf("(%q, %v), attendu nil, nil", got, err)
	}
	if jetonsLus || len(appels) != 0 {
		t.Errorf("jetons lus=%v, appels=%v : aucun attendu sans la capability", jetonsLus, appels)
	}

	for _, statut := range []games.CapabilityStatus{games.CapNotExposed, ""} {
		f = mapImageBytesFetcher(jetonsFixes,
			func(*domain.HaloTokens) mapImageSource { return sourceImageEspion{appels: &appels} }, capsAvec(statut))
		if got, err := f(context.Background(), "halo_infinite", "m", "v", false); got != nil || err != nil || len(appels) != 0 {
			t.Errorf("statut %q : (%q, %v, appels %v), attendu aucun appel", statut, got, err, appels)
		}
	}
}

// Avec la capability : les jetons du pool servent à lire l'image de la carte et de la version.
func TestMapImageBytesFetcher_AvecCapability(t *testing.T) {
	var appels []string
	var jetons *domain.HaloTokens
	f := mapImageBytesFetcher(jetonsFixes,
		func(tk *domain.HaloTokens) mapImageSource {
			jetons = tk
			return sourceImageEspion{appels: &appels, octets: []byte("img")}
		}, capsAvec(games.CapSupported))

	got, err := f(context.Background(), "halo_infinite", "map-1", "ver-1", true)
	if err != nil || string(got) != "img" {
		t.Fatalf("(%q, %v), attendu img, nil", got, err)
	}
	if jetons == nil || jetons.SpartanToken != "s" {
		t.Errorf("jetons transmis %v, attendu ceux du pool", jetons)
	}
	if len(appels) != 2 || appels[0] != "map-1/ver-1" || appels[1] != "grande" {
		t.Errorf("appels %v, attendu la grande image de map-1/ver-1", appels)
	}
}

// Pas de jeton dans le pool, ou lecture en échec : l'erreur remonte (le cache répond 502).
func TestMapImageBytesFetcher_Erreurs(t *testing.T) {
	boom := errors.New("pool vide")
	f := mapImageBytesFetcher(
		func(context.Context) (*domain.HaloTokens, error) { return nil, boom },
		func(*domain.HaloTokens) mapImageSource { return sourceImageEspion{appels: new([]string)} },
		capsAvec(games.CapSupported))
	if _, err := f(context.Background(), "halo_infinite", "m", "v", false); !errors.Is(err, boom) {
		t.Errorf("sans jeton : erreur %v, attendu la cause du pool", err)
	}

	lecture := errors.New("discovery en panne")
	f = mapImageBytesFetcher(jetonsFixes,
		func(*domain.HaloTokens) mapImageSource { return sourceImageEspion{appels: new([]string), err: lecture} },
		capsAvec(games.CapSupported))
	if _, err := f(context.Background(), "halo_infinite", "m", "v", false); !errors.Is(err, lecture) {
		t.Errorf("lecture en échec : erreur %v, attendu la cause", err)
	}
}
