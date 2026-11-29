package games

import (
	"path/filepath"
	"runtime"
	"testing"

	"levelup/go-api/internal/games/mappings"
)

// capabilitiesLivreesDuTitre charge le capabilities.toml livré de `slug` (config/titles).
func capabilitiesLivreesDuTitre(t *testing.T, slug string) CapabilityMap {
	t.Helper()
	_, ici, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller(0) a échoué")
	}
	// apps/go-api/internal/games -> racine du dépôt (4 niveaux).
	racine := filepath.Join(filepath.Dir(ici), "..", "..", "..", "..")
	set, err := mappings.LoadCapabilitiesFromFile(filepath.Join(racine, "config", "titles", slug, "mappings", "capabilities.toml"))
	if err != nil {
		t.Fatalf("LoadCapabilitiesFromFile(%s): %v", slug, err)
	}
	caps, err := CapabilityMapFromMappings(set)
	if err != nil {
		t.Fatalf("CapabilityMapFromMappings(%s): %v", slug, err)
	}
	return caps
}

// TestCapMapDerivedImages_DeclareeParHaloInfiniteSeulement : la clé est connue du vocabulaire, Halo
// Infinite la déclare, Halo 5 et le titre synthétique ne la déclarent pas.
func TestCapMapDerivedImages_DeclareeParHaloInfiniteSeulement(t *testing.T) {
	if !IsKnownCapabilityKey(CapMapDerivedImages) {
		t.Fatalf("%q absente de AllCapabilityKeys()", CapMapDerivedImages)
	}
	if !capabilitiesLivreesDuTitre(t, "halo_infinite").Has(CapMapDerivedImages) {
		t.Errorf("halo_infinite doit déclarer %q supported", CapMapDerivedImages)
	}
	for _, slug := range []string{"halo_5", "synthetic_title_b"} {
		if capabilitiesLivreesDuTitre(t, slug).Has(CapMapDerivedImages) {
			t.Errorf("%s ne doit pas déclarer %q", slug, CapMapDerivedImages)
		}
	}
}
