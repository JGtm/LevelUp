package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// Une carte native dont aucun asset n'a de fichier lisible (absent ou vide) n'a pas de variante : le plan par
// mode est laissé de côté, sans erreur.
func TestVarianteDeNative_FichiersAbsentsOuVides(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "vide.mvar"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	e := &environnement{
		variantesNatives: dir,
		catalogue: &replay.MapObjectivesCatalog{Maps: map[string]replay.MapObjectivesEntry{
			"vide": {MapID: "vide"}, "absent": {MapID: "absent"},
		}},
	}
	if v := e.varianteDeNative(context.Background(), cible{cle: "carte", idsCatalogue: []string{"vide", "absent", "hors-catalogue"}}); v != nil {
		t.Errorf("variante = %v ; attendu nil", v)
	}
}
