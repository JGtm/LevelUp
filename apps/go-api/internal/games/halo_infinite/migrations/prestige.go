package migrations

// prestige.go — seed_prestige_catalog_v1 (named-func + TOML loaders), déplacé
// depuis internal/migration/steps_metadata_prestige_seed.go (Phase 1.5 b10, voie B).
//
// Particularité : ce step est enregistré DYNAMIQUEMENT au boot avec le chemin
// config (RegisterPrestigeSeedMigration(tomlDir)) car son backfill lit des TOML —
// le slice statique Steps() ne porte pas de repoRoot. Boot appelle
// halomigrations.RegisterPrestigeSeedMigration ; pour un 2e titre, boot appellera
// l'équivalent du titre. Le schéma (create_prestige_metadata_schema) + les ALTER
// challenge_template restent dans Steps() (inline, voir steps.go).

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/migration"
)

const (
	prestigeSeedMigrationName = "seed_prestige_catalog_v1"

	// prestigeSeedRetireMigrationName rejoue le seed après un retrait de modèles du catalogue :
	// les lignes ne sont jamais supprimées (bug ART), les modèles disparus du fichier sont marqués
	// `retired` et les métriques modifiées sont réécrites.
	prestigeSeedRetireMigrationName = "seed_prestige_catalog_v2"

	// prestigeSeedTextsMigrationName rejoue le seed après une réécriture des textes du catalogue.
	// Les libellés et descriptions des modèles et des arcs sont servis depuis asset_translations,
	// écrite par le seed ; une migration ne passe qu'une fois par base, donc modifier un texte des
	// TOML sans nouvelle étape laisse l'écran sur l'ancien texte. Règle : toute réécriture de
	// texte de templates.toml ou presets.toml s'accompagne d'une étape seed_prestige_catalog_v<N+1>
	// (cette liste, plus TestCatalogueServiLesTextesDesTOMLApresRedemarrage (platform/duckdb/prestige)).
	prestigeSeedTextsMigrationName = "seed_prestige_catalog_v3"

	// templateSourceCatalog et templateSourceRetired : valeurs de `challenge_template.source`.
	templateSourceCatalog = "catalog"
	templateSourceRetired = "retired"
)

// RegisterPrestigeSeedMigration enregistre la migration de seed des catalogues
// Prestige (challenge_template + preset_arc) depuis les TOML. Idempotent.
// Doit être appelé avant RunForDB(_, TargetMetadata). tomlDir = config/titles/{slug}/.
func RegisterPrestigeSeedMigration(tomlDir string) {
	if migration.IsRegistered(prestigeSeedMigrationName) {
		return
	}
	for _, m := range PrestigeSeedSteps(tomlDir) {
		migration.Register(m)
	}
}

// PrestigeSeedSteps rend les étapes de seed du catalogue Prestige sans les enregistrer : le registre
// est global au processus, un test qui les y poserait sèmerait toutes les bases créées après lui.
func PrestigeSeedSteps(tomlDir string) []migration.Migration {
	steps := make([]migration.Migration, 0, 3)
	for _, step := range []struct{ name, description string }{
		{prestigeSeedMigrationName, "Seed challenge_template et preset_arc depuis TOML config"},
		{prestigeSeedRetireMigrationName, "Rejoue le seed Prestige et retire du catalogue les modèles absents du fichier"},
		{prestigeSeedTextsMigrationName, "Rejoue le seed Prestige pour servir les textes (libellés, descriptions, arcs) du catalogue courant"},
	} {
		steps = append(steps, migration.Migration{
			Name:        step.name,
			TargetDB:    migration.TargetMetadata,
			Description: step.description,
			ApplySchema: func(db *sql.DB) error { return nil },
			ApplyBackfill: func(db *sql.DB) error {
				return seedPrestigeFromTOML(db, tomlDir)
			},
		})
	}
	return steps
}

// seedPrestigeFromTOML seede templates et preset arcs depuis les fichiers TOML.
// INSERT … ON CONFLICT DO UPDATE — jamais de DELETE/TRUNCATE (bug ART DuckDB).
func seedPrestigeFromTOML(db *sql.DB, tomlDir string) error {
	if err := seedTemplates(db, filepath.Join(tomlDir, "challenges", "templates.toml")); err != nil {
		return err
	}
	return seedPresets(db, filepath.Join(tomlDir, "arcs", "presets.toml"))
}

// ─────────── structs TOML (indépendantes du package prestige) ───────────

type seedCatalogMeta struct {
	TitleSlug string `toml:"title_slug"`
}

type seedTemplateEntry struct {
	ID              string    `toml:"id"`
	Metric          string    `toml:"metric"`
	WindowType      string    `toml:"window_type"`
	WindowValue     string    `toml:"window_value"`
	Cadence         string    `toml:"cadence"`
	EvalType        string    `toml:"eval_type"`
	ModeFilter      string    `toml:"mode_filter"`
	Label           i18n.Text `toml:"label"`
	Description     i18n.Text `toml:"description"`
	NormalTarget    float64   `toml:"normal_target"`
	HeroicTarget    float64   `toml:"heroic_target"`
	LegendaryTarget float64   `toml:"legendary_target"`
	MythicTarget    float64   `toml:"mythic_target"`
}

type seedTemplatesTOML struct {
	Meta      seedCatalogMeta     `toml:"meta"`
	Templates []seedTemplateEntry `toml:"templates"`
}

type seedArcStep struct {
	Position   int    `toml:"position"`
	TemplateID string `toml:"template_id"`
	TargetTier string `toml:"target_tier"`
}

type seedArcEntry struct {
	ID          string        `toml:"id"`
	Title       i18n.Text     `toml:"title"`
	Description i18n.Text     `toml:"description"`
	Steps       []seedArcStep `toml:"steps"`
}

type seedPresetsTOML struct {
	Meta seedCatalogMeta `toml:"meta"`
	Arcs []seedArcEntry  `toml:"arcs"`
}

// ─────────── fonctions de seed ───────────

func seedTemplates(db *sql.DB, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("seed templates: read %s: %w", path, err)
	}
	var doc seedTemplatesTOML
	if err := toml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("seed templates: parse: %w", err)
	}
	if doc.Meta.TitleSlug == "" {
		return fmt.Errorf("seed templates: meta.title_slug manquant dans %s", path)
	}
	now := time.Now().UTC()
	for _, t := range doc.Templates {
		modeFilter := t.ModeFilter
		if modeFilter == "" {
			modeFilter = "universal"
		}
		_, err := db.ExecContext(migration.BootCtx(), `
			INSERT INTO challenge_template (
				id, title_slug, metric, window_type, window_value, cadence, eval_type,
				mode_filter,
				normal_target, heroic_target, legendary_target, mythic_target,
				schema_version, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)
			ON CONFLICT (id) DO UPDATE SET
				title_slug       = excluded.title_slug,
				metric           = excluded.metric,
				window_type      = excluded.window_type,
				window_value     = excluded.window_value,
				cadence          = excluded.cadence,
				eval_type        = excluded.eval_type,
				mode_filter      = excluded.mode_filter,
				normal_target    = excluded.normal_target,
				heroic_target    = excluded.heroic_target,
				legendary_target = excluded.legendary_target,
				mythic_target    = excluded.mythic_target,
				source           = CASE WHEN challenge_template.source = ? THEN ? ELSE challenge_template.source END,
				schema_version   = excluded.schema_version,
				updated_at       = excluded.updated_at`,
			t.ID, doc.Meta.TitleSlug, t.Metric, t.WindowType, t.WindowValue,
			t.Cadence, t.EvalType, modeFilter,
			t.NormalTarget, t.HeroicTarget, t.LegendaryTarget, t.MythicTarget,
			now, templateSourceRetired, templateSourceCatalog,
		)
		if err != nil {
			return fmt.Errorf("seed templates: upsert %s: %w", t.ID, err)
		}
		if err := migration.UpsertAssetTexts(migration.BootCtx(), db, migration.AssetTypeChallengeTemplate, t.ID, t.Label, t.Description); err != nil {
			return fmt.Errorf("seed templates: textes de %s: %w", t.ID, err)
		}
	}
	return retireAbsentTemplates(db, doc)
}

// retireAbsentTemplates marque `retired` les modèles du catalogue que le fichier ne déclare plus.
// UPDATE seulement : pas de DELETE (bug ART). Un défi déjà créé sur un modèle retiré se relit
// par son identifiant (GetByID ne filtre pas) ; seuls les listes et les tirages l'ignorent.
// Les modèles synthétisés par le coach (source autre que `catalog`) ne sont pas touchés.
func retireAbsentTemplates(db *sql.DB, doc seedTemplatesTOML) error {
	args := []any{templateSourceRetired, doc.Meta.TitleSlug, templateSourceCatalog}
	q := `UPDATE challenge_template SET source = ? WHERE title_slug = ? AND COALESCE(source, ?) = ?`
	args = append(args, templateSourceCatalog)
	if len(doc.Templates) > 0 {
		q += " AND id NOT IN (" + strings.TrimSuffix(strings.Repeat("?,", len(doc.Templates)), ",") + ")"
		for _, t := range doc.Templates {
			args = append(args, t.ID)
		}
	}
	if _, err := db.ExecContext(migration.BootCtx(), q, args...); err != nil {
		return fmt.Errorf("seed templates: retrait des modèles absents: %w", err)
	}
	return nil
}

func seedPresets(db *sql.DB, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("seed presets: read %s: %w", path, err)
	}
	var doc seedPresetsTOML
	if err := toml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("seed presets: parse: %w", err)
	}
	if doc.Meta.TitleSlug == "" {
		return fmt.Errorf("seed presets: meta.title_slug manquant dans %s", path)
	}
	now := time.Now().UTC()
	for _, a := range doc.Arcs {
		_, err := db.ExecContext(migration.BootCtx(), `
			INSERT INTO preset_arc (id, title_slug, schema_version, updated_at)
			VALUES (?, ?, 1, ?)
			ON CONFLICT (id) DO UPDATE SET
				title_slug     = excluded.title_slug,
				schema_version = excluded.schema_version,
				updated_at     = excluded.updated_at`,
			a.ID, doc.Meta.TitleSlug, now,
		)
		if err != nil {
			return fmt.Errorf("seed presets: upsert arc %s: %w", a.ID, err)
		}
		if err := migration.UpsertAssetTexts(migration.BootCtx(), db, migration.AssetTypePresetArc, a.ID, a.Title, a.Description); err != nil {
			return fmt.Errorf("seed presets: textes de l'arc %s: %w", a.ID, err)
		}
		for _, s := range a.Steps {
			_, err := db.ExecContext(migration.BootCtx(), `
				INSERT INTO preset_arc_step (preset_arc_id, position, template_id, target_tier)
				VALUES (?, ?, ?, ?)
				ON CONFLICT (preset_arc_id, position) DO UPDATE SET
					template_id = excluded.template_id,
					target_tier = excluded.target_tier`,
				a.ID, s.Position, s.TemplateID, s.TargetTier,
			)
			if err != nil {
				return fmt.Errorf("seed presets: upsert step arc=%s pos=%d: %w", a.ID, s.Position, err)
			}
		}
	}
	return nil
}
