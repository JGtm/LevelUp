//go:build integration

// prestige_test.go — tests autonomes des seeds Prestige (déplacés depuis
// internal/migration/steps_metadata_prestige_seed_test.go, Phase 1.5 b10).
//
// Volontairement self-contained : crée le schéma challenge_template/preset_arc/
// preset_arc_step à la main + des TOML synthétiques dans t.TempDir(), sans passer
// par RunForDB ni le registry global. Couvre seedTemplates/seedPresets/
// seedPrestigeFromTOML (populate + idempotence + erreurs fichier/slug manquant).
package migrations

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
)

// setupPrestigeSchema crée les tables Prestige (base, sans les ALTER additifs qui
// portent des defaults et ne sont pas requis par les INSERT de seed).
func setupPrestigeSchema(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
		CREATE TABLE challenge_template (
			id                  VARCHAR PRIMARY KEY,
			title_slug          VARCHAR NOT NULL,
			metric              VARCHAR NOT NULL,
			window_type         VARCHAR NOT NULL,
			window_value        VARCHAR,
			cadence             VARCHAR NOT NULL,
			eval_type           VARCHAR NOT NULL,
			mode_filter         VARCHAR NOT NULL DEFAULT 'universal',
			normal_target       DOUBLE NOT NULL,
			heroic_target       DOUBLE NOT NULL,
			legendary_target    DOUBLE NOT NULL,
			mythic_target       DOUBLE NOT NULL,
			schema_version      INTEGER NOT NULL DEFAULT 1,
			updated_at          TIMESTAMP DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP),
			source              VARCHAR DEFAULT 'catalog'
		);
		CREATE TABLE preset_arc (
			id              VARCHAR PRIMARY KEY,
			title_slug      VARCHAR NOT NULL,
			schema_version  INTEGER NOT NULL DEFAULT 1,
			updated_at      TIMESTAMP DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP)
		);
		CREATE TABLE asset_translations (asset_id VARCHAR, asset_type VARCHAR, lang VARCHAR, name VARCHAR NOT NULL,
			description VARCHAR, fetched_at TIMESTAMP, PRIMARY KEY (asset_id, asset_type, lang));
		CREATE TABLE preset_arc_step (
			preset_arc_id   VARCHAR NOT NULL,
			position        INTEGER NOT NULL,
			template_id     VARCHAR NOT NULL,
			target_tier     VARCHAR NOT NULL,
			PRIMARY KEY (preset_arc_id, position)
		);
	`); err != nil {
		t.Fatalf("schema: %v", err)
	}
	return db
}

const templatesTOML = `
[meta]
title_slug = "halo_infinite"

[[templates]]
id = "kills_weekly"
metric = "kills"
window_type = "rolling"
window_value = "7d"
cadence = "weekly"
eval_type = "sum"
mode_filter = "universal"
label    = { en = "Weekly Kills", fr = "Eliminations hebdo" }
description    = { en = "Kills over a week", fr = "Eliminations sur une semaine" }
normal_target = 50.0
heroic_target = 100.0
legendary_target = 200.0
mythic_target = 400.0

[[templates]]
id = "wins_ranked"
metric = "wins"
window_type = "season"
window_value = ""
cadence = "season"
eval_type = "sum"
label    = { en = "Ranked Wins", fr = "Victoires classees" }
description    = { en = "Wins in ranked", fr = "Victoires en classe" }
normal_target = 10.0
heroic_target = 25.0
legendary_target = 50.0
mythic_target = 100.0
`

const presetsTOML = `
[meta]
title_slug = "halo_infinite"

[[arcs]]
id = "arc_slayer"
title    = { en = "Slayer Arc", fr = "Arc Slayer" }
description    = { en = "Climb via slayer", fr = "Grimper via slayer" }

  [[arcs.steps]]
  position = 1
  template_id = "kills_weekly"
  target_tier = "normal"

  [[arcs.steps]]
  position = 2
  template_id = "wins_ranked"
  target_tier = "heroic"
`

// writePrestigeTOML écrit templates.toml + presets.toml sous tomlDir/{challenges,arcs}.
func writePrestigeTOML(t *testing.T, tomlDir, templates, presets string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(tomlDir, "challenges"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tomlDir, "arcs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tomlDir, "challenges", "templates.toml"), []byte(templates), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tomlDir, "arcs", "presets.toml"), []byte(presets), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestSeedPrestigeFromTOML_Populates vérifie le seed complet (templates + arcs + steps).
func TestSeedPrestigeFromTOML_Populates(t *testing.T) {
	db := setupPrestigeSchema(t)
	tomlDir := t.TempDir()
	writePrestigeTOML(t, tomlDir, templatesTOML, presetsTOML)

	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed: %v", err)
	}

	assertCount(t, db, "challenge_template", 2)
	assertCount(t, db, "preset_arc", 1)
	assertCount(t, db, "preset_arc_step", 2)

	var labelFR, labelEN, arcFR, modeFilter string
	if err := db.QueryRow(`SELECT mode_filter FROM challenge_template WHERE id = 'kills_weekly'`).Scan(&modeFilter); err != nil {
		t.Fatalf("query template: %v", err)
	}
	if err := db.QueryRow(`SELECT name FROM asset_translations WHERE asset_id = 'kills_weekly' AND asset_type = 'challenge_template' AND lang = 'fr-FR'`).Scan(&labelFR); err != nil {
		t.Fatalf("query libellé fr: %v", err)
	}
	if labelFR != "Eliminations hebdo" {
		t.Errorf("libellé fr = %q", labelFR)
	}
	if err := db.QueryRow(`SELECT name FROM asset_translations WHERE asset_id = 'kills_weekly' AND asset_type = 'challenge_template' AND lang = 'en-US'`).Scan(&labelEN); err != nil || labelEN != "Weekly Kills" {
		t.Errorf("libellé en = %q (%v)", labelEN, err)
	}
	if err := db.QueryRow(`SELECT name FROM asset_translations WHERE asset_id = 'arc_slayer' AND asset_type = 'preset_arc' AND lang = 'fr-FR'`).Scan(&arcFR); err != nil || arcFR != "Arc Slayer" {
		t.Errorf("titre d'arc fr = %q (%v)", arcFR, err)
	}
	// mode_filter vide dans le TOML (wins_ranked) → défaut 'universal'.
	var winsMode string
	if err := db.QueryRow(`SELECT mode_filter FROM challenge_template WHERE id = 'wins_ranked'`).Scan(&winsMode); err != nil {
		t.Fatalf("query wins_ranked: %v", err)
	}
	if winsMode != "universal" {
		t.Errorf("mode_filter défaut = %q, want universal", winsMode)
	}
}

// TestSeedPrestigeFromTOML_Idempotent : deux exécutions → mêmes cardinalités (ON CONFLICT).
func TestSeedPrestigeFromTOML_Idempotent(t *testing.T) {
	db := setupPrestigeSchema(t)
	tomlDir := t.TempDir()
	writePrestigeTOML(t, tomlDir, templatesTOML, presetsTOML)

	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed 1: %v", err)
	}
	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed 2: %v", err)
	}

	assertCount(t, db, "challenge_template", 2)
	assertCount(t, db, "preset_arc", 1)
	assertCount(t, db, "preset_arc_step", 2)
}

// TestSeedTemplates_MissingFile : erreur propre si templates.toml absent.
func TestSeedTemplates_MissingFile(t *testing.T) {
	db := setupPrestigeSchema(t)
	if err := seedTemplates(db, filepath.Join(t.TempDir(), "nope.toml")); err == nil {
		t.Fatal("attendu erreur sur fichier manquant")
	}
}

// TestSeedTemplates_MissingTitleSlug : erreur si meta.title_slug vide.
func TestSeedTemplates_MissingTitleSlug(t *testing.T) {
	db := setupPrestigeSchema(t)
	tomlDir := t.TempDir()
	path := filepath.Join(tomlDir, "templates.toml")
	if err := os.WriteFile(path, []byte("[[templates]]\nid = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := seedTemplates(db, path); err == nil {
		t.Fatal("attendu erreur sur meta.title_slug manquant")
	}
}

// TestSeedPresets_MissingTitleSlug : erreur si meta.title_slug vide côté arcs.
func TestSeedPresets_MissingTitleSlug(t *testing.T) {
	db := setupPrestigeSchema(t)
	tomlDir := t.TempDir()
	path := filepath.Join(tomlDir, "presets.toml")
	if err := os.WriteFile(path, []byte("[[arcs]]\nid = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := seedPresets(db, path); err == nil {
		t.Fatal("attendu erreur sur meta.title_slug manquant")
	}
}

func assertCount(t *testing.T, db *sql.DB, table string, want int) {
	t.Helper()
	var got int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&got); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if got != want {
		t.Errorf("%s: %d rows, want %d", table, got, want)
	}
}

// TestSeedPrestigeFromTOML_RetireLesModelesAbsents : un modèle que le fichier ne déclare plus est
// marqué `retired` (jamais supprimé : un défi déjà créé le relit), un modèle du coach n'est pas
// touché, une métrique modifiée est réécrite, et un modèle de retour redevient du catalogue.
func TestSeedPrestigeFromTOML_RetireLesModelesAbsents(t *testing.T) {
	db := setupPrestigeSchema(t)
	tomlDir := t.TempDir()
	writePrestigeTOML(t, tomlDir, templatesTOML, presetsTOML)
	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed initial: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO challenge_template
		(id, title_slug, metric, window_type, cadence, eval_type, normal_target, heroic_target, legendary_target, mythic_target, source)
		VALUES ('coach_one', 'halo_infinite', 'kda', 'last_n_matches', 'weekly', 'threshold', 1, 2, 3, 4, 'coach_synthesized')`); err != nil {
		t.Fatalf("modèle du coach: %v", err)
	}

	reduced := strings.Replace(templatesTOML, "wins_ranked", "wins_ranked_gone", 1)
	writePrestigeTOML(t, tomlDir, reduced, presetsTOML)
	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed réduit: %v", err)
	}
	sources := map[string]string{}
	rows, err := db.Query(`SELECT id, source FROM challenge_template`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, src string
		if err := rows.Scan(&id, &src); err != nil {
			t.Fatal(err)
		}
		sources[id] = src
	}
	want := map[string]string{"kills_weekly": "catalog", "wins_ranked": "retired", "wins_ranked_gone": "catalog", "coach_one": "coach_synthesized"}
	for id, src := range want {
		if sources[id] != src {
			t.Errorf("source de %s = %q, attendu %q (toutes : %v)", id, sources[id], src, sources)
		}
	}

	writePrestigeTOML(t, tomlDir, templatesTOML, presetsTOML)
	if err := seedPrestigeFromTOML(db, tomlDir); err != nil {
		t.Fatalf("seed de retour: %v", err)
	}
	var back string
	if err := db.QueryRow(`SELECT source FROM challenge_template WHERE id = 'wins_ranked'`).Scan(&back); err != nil || back != "catalog" {
		t.Errorf("modèle revenu : source %q (%v), attendu catalog", back, err)
	}
}
