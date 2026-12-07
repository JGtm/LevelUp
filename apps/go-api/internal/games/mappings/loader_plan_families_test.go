package mappings

import (
	"path/filepath"
	"testing"

	"levelup/go-api/internal/testutil"
)

// La table versionnée mode -> radical du plan par mode charge, et range les variantes du parc : Infection avant
// les autres, un mode sans radical (Fiesta) reste sans radical.
func TestPlanFamilies_FichierDuDepot(t *testing.T) {
	root, err := testutil.RepoRoot()
	if err != nil {
		t.Fatalf("racine du dépôt introuvable : %v", err)
	}
	set, err := LoadSpawnFamiliesFromFile(filepath.Join(root, "config", "titles", "halo_infinite", "mappings", "plan_families.toml"))
	if err != nil {
		t.Fatalf("le fichier versionné doit charger : %v", err)
	}
	cas := map[string]string{
		"Infection:Arena":        "infection",
		"Team Slayer:Arena":      "slayer",
		"CTF:Arena":              "ctf",
		"Strongholds:Arena":      "strongholds",
		"King of the Hill:Arena": "koth",
		"Oddball:Arena":          "oddball",
		"Total Control":          "totalcontrol",
		"Elimination":            "elimination",
		"Fiesta:Arena":           "",
	}
	for variante, attendu := range cas {
		if got := set.FamilyOf(variante, ""); got != attendu {
			t.Errorf("FamilyOf(%q) = %q ; attendu %q", variante, got, attendu)
		}
	}
}
