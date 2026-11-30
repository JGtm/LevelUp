//go:build integration

package duckdb

import (
	"context"
	"log/slog"
	"testing"

	titlepkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/migration"
)

// Le libellé du mode d'un match est celui de la langue de la requête, jamais le pair_name brut : un vrai pair_name à
// préfixe de conteneur et suffixe de carte rend le mode seul, traduit par mode_name_tr ; la carte vient de
// asset_translations.
func TestReplayRegistryRepo_DisplayLabels_ModeEtCarteParLangue(t *testing.T) {
	root := t.TempDir()
	pr := titlepkg.NewPathResolver(root)
	slug := titlepkg.DefaultSlug
	migratedFile(t, pr.SharedDBPath(slug), migration.TargetShared,
		`INSERT INTO match_registry (match_id, map_name, map_id, pair_name, pair_id) VALUES
			('39910eb1-8c01-4e26-bc60-965cb2dcc789', 'Bazaar', 'a', 'Arena:Slayer on Bazaar', 'p1')`)
	migratedFile(t, pr.MetadataDBPath(slug), migration.TargetMetadata,
		`INSERT INTO asset_translations (asset_type, asset_id, lang, name) VALUES
			('map', 'a', 'en-US', 'Bazaar'), ('map', 'a', 'fr-FR', 'Bazar')`)
	h, err := TitleBases{Paths: pr, Log: slog.Default()}.Open(context.Background(), slug)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer h.Close()
	repo := NewReplayRegistryRepo(h.Shared, h.Meta)
	ctx := context.Background()
	hits, err := repo.MatchesByIDOrPrefix(ctx, "39910eb1")
	if err != nil || len(hits) != 1 {
		t.Fatalf("lecture du registre : %v, %v", hits, err)
	}
	if hits[0].PairName != "Arena:Slayer on Bazaar" || hits[0].PairID != "p1" {
		t.Fatalf("ligne = %+v", hits[0])
	}

	fr := i18n.Parse("fr")
	maps, modes := repo.DisplayLabels(ctx, hits[0])
	if got := modes.Pick(i18n.Fallback); got != "Slayer" {
		t.Errorf("mode (langue de repli) = %q, attendu Slayer (ni préfixe « Arena: » ni suffixe de carte)", got)
	}
	var wantFR string
	if err := h.Meta.QueryRowContext(ctx, `SELECT name FROM mode_name_tr WHERE mode_en = 'Slayer' AND lang = 'fr'`).Scan(&wantFR); err != nil || wantFR == "" || wantFR == "Slayer" {
		t.Fatalf("la migration ne sème pas de traduction fr de Slayer : %q, %v", wantFR, err)
	}
	if got := modes.Pick(fr); got != wantFR {
		t.Errorf("mode (fr) = %q, attendu %q (mode_name_tr)", got, wantFR)
	}
	if maps.Pick(i18n.Fallback) != "Bazaar" || maps.Pick(fr) != "Bazar" {
		t.Errorf("cartes = %v", maps)
	}

	// Sans metadata : le mode de la langue de repli, tiré du pair_name du registre, et le nom brut de la carte.
	maps, modes = NewReplayRegistryRepo(h.Shared, nil).DisplayLabels(ctx, hits[0])
	if modes.Pick(i18n.Fallback) != "Slayer" || maps.Pick(i18n.Fallback) != "Bazaar" {
		t.Errorf("sans metadata : mode %v, carte %v", modes, maps)
	}
}
