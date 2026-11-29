package wire

import (
	"testing"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/halo_infinite"
	"levelup/go-api/internal/platform/duckdb"
)

// TestMapThumbURLFor : le résolveur n'existe que pour un titre qui déclare `map.derived_images`.
func TestMapThumbURLFor(t *testing.T) {
	pdb := &duckdb.PlayerDB{TitleSlug: "halo_infinite"}

	avec := &ServiceRegistry{hiCapabilities: games.CapabilityMap{games.CapMapDerivedImages: games.CapSupported}}
	fn := avec.mapThumbURLFor(pdb)
	if fn == nil {
		t.Fatal("capability déclarée : résolveur nil")
	}
	if got, want := fn("map-1"), "/api/v1/assets/maps/halo_infinite/map-1/thumb"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}

	if (&ServiceRegistry{}).mapThumbURLFor(pdb) != nil {
		t.Error("capability absente : le résolveur doit être nil")
	}
	degraded := &ServiceRegistry{hiCapabilities: games.CapabilityMap{games.CapMapDerivedImages: games.CapNotExposed}}
	if degraded.mapThumbURLFor(pdb) != nil {
		t.Error("capability not_exposed : le résolveur doit être nil")
	}
}

// CapabilitiesForTitle lit la CapabilityMap de l'adapter de données du titre ; sans résolveur ou pour
// un titre inconnu, aucune capability (jamais d'appel sortant sur une supposition).
func TestCapabilitiesForTitle(t *testing.T) {
	res := games.NewStaticResolver("halo_infinite")
	res.RegisterData(halo_infinite.NewDataAdapter(nil, nil).WithCapabilities(
		games.CapabilityMap{games.CapMapDerivedImages: games.CapSupported}))
	r := (&ServiceRegistry{}).WithTitleResolver(res)

	if !r.CapabilitiesForTitle("halo_infinite").Has(games.CapMapDerivedImages) {
		t.Error("halo_infinite : capability absente")
	}
	if r.CapabilitiesForTitle("halo_5").Has(games.CapMapDerivedImages) {
		t.Error("titre inconnu du résolveur : capability présente")
	}
	if (&ServiceRegistry{}).CapabilitiesForTitle("halo_infinite") != nil {
		t.Error("sans résolveur : une CapabilityMap non nil")
	}
}
