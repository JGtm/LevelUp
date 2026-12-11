// Package ops — snapshot_read.go : couche de LECTURE des snapshots immuables.
//
// OpenSnapshotShared ouvre la version COURANTE du snapshot d'un titre comme une base
// DuckDB :memory: reconstruisant le SCHÉMA SHARED COMPLET (tables de base matérialisées
// + toutes les vues aux noms live). Conséquence : une requête de lecture shared existante
// tourne dessus SANS réécriture, sur des fichiers Parquet immuables → ZÉRO contact avec
// la base RW, donc jamais stallée par une fenêtre d'écriture du B-swap (c'est l'intérêt).
// Utilisé par sync.SnapshotPreferredSharedReader (scoped MatchView), avec fallback live.
package ops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/migration"
)

// ErrNoSnapshot : aucune version de snapshot active pour ce titre (CURRENT.json absent /
// version 0). Le caller doit dégrader vers la lecture live.
var ErrNoSnapshot = errors.New("snapshot: aucune version active")

// ErrSnapshotIncomplete : la version active n'a pas toutes les relations requises pour
// reconstruire le schéma shared complet (fixture partielle / titre sans certaines
// tables). Le caller doit dégrader vers la lecture live (jamais servir un schéma partiel).
var ErrSnapshotIncomplete = errors.New("snapshot: schéma shared incomplet")

// ErrSnapshotStale : la version active a été produite sous un autre schéma shared que celui
// du binaire (migration appliquée depuis le cut). Le caller dégrade vers la lecture live
// jusqu'au cut suivant.
var ErrSnapshotStale = errors.New("snapshot: version d'un autre schéma shared")

// CurrentSnapshotVersion retourne le numéro de version active d'un titre (0 si aucune).
// Lecture légère de CURRENT.json — sert au cache versionné d'un SharedReader snapshot.
func CurrentSnapshotVersion(paths *title.PathResolver, titleSlug string) (int64, error) {
	if paths == nil {
		return 0, fmt.Errorf("CurrentSnapshotVersion: paths nil")
	}
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	return readCurrent(paths.SnapshotCurrentManifestPath(titleSlug))
}

// SnapshotQuerier expose la version courante du snapshot comme une DuckDB :memory'
// interrogeable. Fermer après usage (libère le handle :memory:).
type SnapshotQuerier struct {
	DB      *sql.DB
	Version int64
	closeFn func()
}

// Close libère le handle :memory: du snapshot.
func (q *SnapshotQuerier) Close() {
	if q != nil && q.closeFn != nil {
		q.closeFn()
	}
}

// createParquetViewStrict crée la vue read_parquet et ERRE si le fichier est absent
// (relation REQUISE). Utilisé par OpenSnapshotShared où un schéma partiel = fallback live.
func createParquetViewStrict(ctx context.Context, db *sql.DB, viewName, file string) error {
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("%w: %s", ErrSnapshotIncomplete, viewName)
	}
	stmt := fmt.Sprintf("CREATE VIEW %s AS SELECT * FROM read_parquet(%s)",
		viewName, sqlQuote(filepath.ToSlash(file)))
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("snapshot read: vue %s: %w", viewName, err)
	}
	return nil
}

// sharedSnapshotRequiredTables : tables de base REQUISES pour reconstruire le schéma
// shared COMPLET (sinon ErrSnapshotIncomplete → fallback live global). Matérialisées en
// TABLES :memory: (pas vues) pour que les fonctions canoniques de création de vues
// (CREATE TABLE IF NOT EXISTS + CREATE VIEW) s'appliquent sans conflit de nom.
// Les tables d'un titre seulement (sharedSnapshotTitleOwnedRaw) n'en font pas partie.
func sharedSnapshotRequiredTables() []string {
	out := append([]string{}, sharedSnapshotTables...)
	out = append(out, sharedSnapshotMatchKeyedRaw...) // match_csrs, match_objective_stats, match_kill_events, résumés S0-S2, résumé d'usage (raw)
	out = append(out, sharedSnapshotGlobalTables...)  // xuid_aliases
	return out
}

// vueWeaponKillsSQL : v_weapon_kills (DENSE_RANK sur generation_id), DDL inline aligné sur
// migration/steps_shared_append_only_weapon_kills.go. Posée seulement quand le snapshot porte
// `weapon_kills` (cf. sharedSnapshotTitleOwnedRaw).
const vueWeaponKillsSQL = `CREATE OR REPLACE VIEW v_weapon_kills AS
			SELECT * EXCLUDE (rk) FROM (
				SELECT *, COALESCE(reconciled_as, weapon_id) AS effective_weapon_id,
				       DENSE_RANK() OVER (PARTITION BY match_id, xuid ORDER BY generation_id DESC) AS rk
				FROM weapon_kills
			) WHERE rk = 1`

// vuesDesTablesDuTitre : la vue de dernière génération (nom live) de chaque table de sharedSnapshotTitleOwnedRaw.
var vuesDesTablesDuTitre = map[string]string{
	tableWeaponKills:    vueWeaponKillsSQL,
	tableMatchBombStats: migration.MatchBombStatsLatestViewSQL(tableMatchBombStats),
}

// OpenSnapshotShared ouvre la version courante comme une DuckDB :memory: reconstruisant
// le SCHÉMA SHARED COMPLET — toutes les tables de base + TOUTES les vues aux noms live
// (v_gamertag_lookup, v_match_full, match_kill_events_latest, match_csrs_latest,
// match_objective_stats_latest, mv_player_matches, v_medals_earned avec les vues du résumé d'usage, et les vues des tables de
// sharedSnapshotTitleOwnedRaw que le titre porte : v_weapon_kills, match_bomb_stats_latest) → un SharedReader peut servir TOUTES les lectures shared de l'app depuis
// le snapshot, hors fenêtre RW. Retourne ErrNoSnapshot (aucune version) ou
// ErrSnapshotIncomplete (table requise absente) → le caller dégrade vers live (jamais de
// schéma partiel servi : soit le schéma complet du titre, soit le live).
//
// Zéro divergence : les vues sont créées par les MÊMES fonctions canoniques que le boot/
// migrations (migration.ApplyResolutionViews + ApplyMvPlayerMatchesView, qui réutilisent
// sqlfrag.GamertagLookupViewSQL — source unique du chokepoint gamertag ;
// migration.MatchObjectiveStatsLatestViewSQL pour match_objective_stats_latest). Seules
// v_weapon_kills / match_csrs_latest sont inlinées (DDL court, gardé par le test de
// fidélité). Le test de contrat TestOpenSnapshotShared_SchemaContract_integration liste
// les relations que les requêtes MatchView (Q12/Q13...) attendent de ce schéma.
func OpenSnapshotShared(ctx context.Context, paths *title.PathResolver, titleSlug string) (*SnapshotQuerier, error) {
	if paths == nil {
		return nil, fmt.Errorf("OpenSnapshotShared: paths nil")
	}
	if titleSlug == "" {
		titleSlug = title.DefaultSlug
	}
	version, err := readCurrent(paths.SnapshotCurrentManifestPath(titleSlug))
	if err != nil {
		return nil, err
	}
	if version == 0 {
		return nil, ErrNoSnapshot
	}
	if err := verifierSchemaDuCut(paths, titleSlug, version); err != nil {
		return nil, err
	}
	versionDir := paths.SnapshotVersionDir(titleSlug, version)
	sharedFile := func(name string) string { return filepath.Join(versionDir, "shared", name+".parquet") }

	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, fmt.Errorf("snapshot read shared: open :memory:: %w", err)
	}
	if err := reconstruireSchemaShared(ctx, db, sharedFile); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SnapshotQuerier{DB: db, Version: version, closeFn: func() { _ = db.Close() }}, nil
}

// verifierSchemaDuCut refuse (ErrSnapshotStale) une version produite sous un autre schéma shared
// que celui du binaire : après une migration qui ajoute une colonne, les requêtes la citent et
// elle manque aux tables du cut. Un manifest sans empreinte (cut antérieur à ce contrôle) est
// refusé de même. Le producteur refait un cut au prochain passage (snapshotUnchanged).
func verifierSchemaDuCut(paths *title.PathResolver, slug string, version int64) error {
	m, err := readManifest(paths, slug, version)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSnapshotIncomplete, err)
	}
	if binaire := sharedSchemaFingerprint(slug); m.SharedSchema != binaire {
		return fmt.Errorf("%w: version %d, schéma du cut %q, schéma du binaire %q",
			ErrSnapshotStale, version, m.SharedSchema, binaire)
	}
	return nil
}

// reconstruireSchemaShared matérialise les tables du snapshot dans `db` puis y recrée les vues
// shared aux noms live. `sharedFile` rend le chemin Parquet d'une table de la version.
func reconstruireSchemaShared(ctx context.Context, db *sql.DB, sharedFile func(string) string) error {
	// Matérialise les tables de base (REQUISES) depuis les Parquet.
	for _, tbl := range sharedSnapshotRequiredTables() {
		if err := materializeParquetTable(ctx, db, tbl, sharedFile(tbl)); err != nil {
			return err
		}
	}
	vues := []string{
		// match_csrs_latest (QUALIFY) : DDL inline aligné sur sync/schema.go.
		`CREATE OR REPLACE VIEW match_csrs_latest AS
			SELECT * FROM match_csrs
			QUALIFY ROW_NUMBER() OVER (PARTITION BY match_id, xuid ORDER BY written_at DESC, id DESC) = 1`,
		// match_objective_stats_latest : DDL canonique partagé (Q12 la LEFT JOIN — son
		// absence du schéma snapshot rendait TOUT match du cut scoreboard_empty).
		migration.MatchObjectiveStatsLatestViewSQL("match_objective_stats"),
	}
	// Tables d'un titre seulement : présentes au snapshot ssi la base du titre les portait.
	for _, tbl := range sharedSnapshotTitleOwnedRaw {
		if _, err := os.Stat(sharedFile(tbl)); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := materializeParquetTable(ctx, db, tbl, sharedFile(tbl)); err != nil {
			return err
		}
		if vue, ok := vuesDesTablesDuTitre[tbl]; ok {
			vues = append(vues, vue)
		}
	}
	// Recrée les vues shared via les fonctions canoniques (zéro divergence).
	if err := migration.ApplyResolutionViews(db); err != nil { // v_gamertag_lookup, v_match_full, killer_victim_pairs (compat)
		return fmt.Errorf("snapshot read shared: resolution views: %w", err)
	}
	if err := migration.ApplyMvPlayerMatchesView(db); err != nil { // mv_player_matches
		return fmt.Errorf("snapshot read shared: mv_player_matches: %w", err)
	}
	for _, ddl := range vues {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("snapshot read shared: vue append-only: %w", err)
		}
	}
	// match_kill_events_latest : par la fonction canonique de la migration (zéro
	// divergence — c'est elle qui porte la sémantique de sélection de passe). Sur le
	// :memory:, la table matérialisée depuis le Parquet est déjà là : les CREATE ... IF
	// NOT EXISTS sont des no-ops, seule la vue (OR REPLACE) est posée. Q21b/Q21c (arme +
	// assistant du kill feed) la lisent : sans elle, MatchView servi du snapshot rendrait
	// ces lectures vides. La même fonction pose les vues des résumés par match (S0-S2, ADR 0039).
	if err := migration.EnsureMatchKillEvents(db); err != nil {
		return fmt.Errorf("snapshot read shared: match_kill_events_latest: %w", err)
	}
	return poserVueDesMedailles(db)
}

// poserVueDesMedailles pose `v_medals_earned` aux noms live : les vues `_latest` du résumé d'usage
// d'abord (la vue des médailles se définit dessus), puis la vue de fusion, par les fonctions
// canoniques de la migration. Sans elle, la vue du match servie du snapshot échouerait en Catalog
// Error, et avec une vue posée sans le résumé d'usage elle servirait les Vengeur hérités.
func poserVueDesMedailles(db *sql.DB) error {
	if err := migration.ApplyMatchUsageLatestViews(db); err != nil {
		return fmt.Errorf("snapshot read shared: vues du résumé d'usage: %w", err)
	}
	if err := migration.ApplyMedalsEarnedView(db); err != nil {
		return fmt.Errorf("snapshot read shared: v_medals_earned: %w", err)
	}
	return nil
}

// materializeParquetTable crée une TABLE :memory: `name` matérialisant le Parquet `file`.
// Erre ErrSnapshotIncomplete si le fichier est absent (table requise → fallback live).
func materializeParquetTable(ctx context.Context, db *sql.DB, name, file string) error {
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("%w: %s", ErrSnapshotIncomplete, name)
	}
	stmt := fmt.Sprintf("CREATE TABLE %s AS SELECT * FROM read_parquet(%s)", name, sqlQuote(filepath.ToSlash(file)))
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		return fmt.Errorf("snapshot read shared: matérialise %s: %w", name, err)
	}
	return nil
}
