package wire

import (
	"testing"

	"levelup/go-api/internal/games"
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
