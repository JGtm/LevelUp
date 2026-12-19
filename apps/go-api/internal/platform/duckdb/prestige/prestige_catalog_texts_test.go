//go:build integration

// Les textes des modèles et des arcs prédéfinis sont servis depuis asset_translations, que seul le
// seed du catalogue écrit, une fois par étape de migration. Ces tests tiennent la promesse
// « modifier un texte des TOML + redémarrer = le nouveau texte à l'écran ».

package prestige

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"

	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/prestige"
)

const catalogSeedLatest = "seed_prestige_catalog_v3"

type catalogTextsTOML struct {
	Templates []struct {
		ID          string    `toml:"id"`
		Label       i18n.Text `toml:"label"`
		Description i18n.Text `toml:"description"`
	} `toml:"templates"`
	Arcs []struct {
		ID          string    `toml:"id"`
		Title       i18n.Text `toml:"title"`
		Description i18n.Text `toml:"description"`
	} `toml:"arcs"`
}

func readCatalogTexts(t *testing.T, path string) catalogTextsTOML {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lecture %s: %v", path, err)
	}
	var doc catalogTextsTOML
	if err := toml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return doc
}

// noChallenges : aucun défi du joueur (le service lit ses défis pour annoter les périodes de repos).
type noChallenges struct{ prestige.ChallengeRepo }

func (noChallenges) List(context.Context, prestige.ChallengeFilter) ([]prestige.Challenge, error) {
	return nil, nil
}

// TestCatalogueServiLesTextesDesTOMLApresRedemarrage : une base qui a déjà passé les anciennes
// étapes du seed avec des textes périmés sert, après le redémarrage (étapes en attente rejouées),
// les textes du TOML courant, par les mêmes méthodes de service que les routes de liste des modèles
// (suggestions du formulaire) et des arcs prédéfinis, dans chaque langue.
func TestCatalogueServiLesTextesDesTOMLApresRedemarrage(t *testing.T) {
	root := repoRoot(t)
	titleDir := filepath.Join(root, "config", "titles", "halo_infinite")
	// Etapes de seed passées explicitement, jamais au registre global : il sèmerait les bases des autres tests.
	seedSteps := halomigrations.PrestigeSeedSteps(titleDir)

	dir := t.TempDir()
	path := filepath.Join(dir, "metadata.duckdb")
	raw, err := sql.Open("duckdb", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if err := migration.RunForDB(raw, migration.TargetMetadata); err != nil {
		raw.Close()
		t.Fatalf("RunForDB: %v", err)
	}
	if err := migration.RunSteps(raw, migration.TargetMetadata, seedSteps); err != nil {
		raw.Close()
		t.Fatalf("seed: %v", err)
	}
	// Un modèle que le catalogue ne déclare plus : doit rester retiré après le re-semis.
	if _, err := raw.Exec(`INSERT INTO challenge_template
		(id, title_slug, metric, window_type, cadence, eval_type, normal_target, heroic_target, legendary_target, mythic_target, source)
		VALUES ('halo_infinite.gone', 'halo_infinite', 'kda', 'session', 'weekly', 'threshold', 1, 2, 3, 4, 'catalog')`); err != nil {
		t.Fatalf("modèle hors catalogue: %v", err)
	}
	// Etat d'une base de la version précédente : textes périmés, étape courante pas encore passée.
	if _, err := raw.Exec(`UPDATE asset_translations SET name = 'périmé', description = 'périmé'
		WHERE asset_type IN ('challenge_template', 'preset_arc')`); err != nil {
		t.Fatalf("péremption des textes: %v", err)
	}
	if res, err := raw.Exec(`DELETE FROM schema_migrations WHERE name = ?`, catalogSeedLatest); err != nil {
		t.Fatalf("retrait de l'étape: %v", err)
	} else if n, _ := res.RowsAffected(); n != 1 {
		t.Fatalf("étape %s absente de schema_migrations (%d ligne)", catalogSeedLatest, n)
	}
	if err := migration.RunSteps(raw, migration.TargetMetadata, seedSteps); err != nil {
		raw.Close()
		t.Fatalf("seed (redémarrage): %v", err)
	}
	raw.Close()

	db, err := duckdb.OpenReadWrite(path)
	if err != nil {
		t.Fatalf("OpenReadWrite: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	svc := prestige.NewService(prestige.Deps{
		Templates:  NewPrestigeTemplateRepo(db),
		PresetArcs: NewPrestigePresetArcRepo(db),
		Challenges: noChallenges{},
		Now:        time.Now,
	})
	templates := readCatalogTexts(t, filepath.Join(titleDir, "challenges", "templates.toml"))
	arcs := readCatalogTexts(t, filepath.Join(titleDir, "arcs", "presets.toml"))
	if len(templates.Templates) == 0 || len(arcs.Arcs) == 0 {
		t.Fatalf("catalogue vide : %d modèles, %d arcs", len(templates.Templates), len(arcs.Arcs))
	}

	var src string
	if err := db.QueryRow(context.Background(), `SELECT source FROM challenge_template WHERE id = 'halo_infinite.gone'`).Scan(&src); err != nil || src != "retired" {
		t.Errorf("le modèle hors catalogue doit être retiré après le re-semis : source %q (%v)", src, err)
	}

	for _, loc := range i18n.Locales() {
		ctx := i18n.WithContext(context.Background(), loc)
		served, err := svc.SuggestTemplates(ctx, "u", "halo_infinite", 10000)
		if err != nil {
			t.Fatalf("SuggestTemplates(%s): %v", loc, err)
		}
		byID := map[string]prestige.Template{}
		for _, s := range served {
			byID[s.ID] = s
		}
		if _, retired := byID["halo_infinite.gone"]; retired {
			t.Errorf("le modèle retiré apparaît dans la liste (%s)", loc)
		}
		for _, want := range templates.Templates {
			got, ok := byID[want.ID]
			if !ok {
				t.Errorf("modèle %s absent de la liste (%s)", want.ID, loc)
				continue
			}
			if got.Label != want.Label.Pick(loc) || got.Description != want.Description.PickOptional(loc) {
				t.Errorf("modèle %s (%s) : servi %q / %q, TOML %q / %q", want.ID, loc,
					got.Label, got.Description, want.Label.Pick(loc), want.Description.PickOptional(loc))
			}
		}

		presets, err := svc.ListArcPresets(ctx, "u", "halo_infinite")
		if err != nil {
			t.Fatalf("ListArcPresets(%s): %v", loc, err)
		}
		arcByID := map[string]prestige.PresetArc{}
		for _, p := range presets {
			arcByID[p.ID] = p
		}
		for _, want := range arcs.Arcs {
			got, ok := arcByID[want.ID]
			if !ok {
				t.Errorf("arc %s absent de la liste (%s)", want.ID, loc)
				continue
			}
			if got.Title != want.Title.Pick(loc) || got.Description != want.Description.PickOptional(loc) {
				t.Errorf("arc %s (%s) : servi %q / %q, TOML %q / %q", want.ID, loc,
					got.Title, got.Description, want.Title.Pick(loc), want.Description.PickOptional(loc))
			}
		}
	}
}
