package migration

// steps_shared_registry_retrait_coup_d_envoi.go — retrait de match_registry.t0_quality,
// match_registry.film_match_start_ms et match_registry.playable_duration_seconds (ADR 0050).
//
// POURQUOI. Aucune des trois n'a plus de lecteur ni d'écrivain dans le code de production (gardes
// `archlint/kickoff_read_guard_test.go` et `archlint/kickoff_write_guard_test.go`) : le coup d'envoi se range
// dans `real_start_time` et `real_start_source`, la durée du match dans `duration_seconds`. Elles restaient en
// table parce que DuckDB refuse `ALTER TABLE … DROP COLUMN` sur `match_registry` (clé primaire, index, vues) ; la
// reconstruction par échange de table de `shared_registry_drop_integrity_columns_v1` sait le faire sans UPDATE ni
// DELETE, et ce step la rejoue avec ces trois colonnes.
//
// ORDRE. Après `shared_registry_real_start_source_v1`, qui lit `t0_quality` (valeur `film_movement`) pour
// amorcer la source du coup d'envoi des bases qui l'avaient posé : retirer la colonne avant lui perdrait cette
// source. `mv_player_matches` ne cite plus `playable_duration_seconds` (sa définition canonique est rejouée).
//
// CE QUE LE RETRAIT EFFACE. Les valeurs de ces trois colonnes, qui ne servent plus : `t0_quality`,
// `film_match_start_ms` et la durée jouable de l'API. Les gardes, les mêmes que celles du retrait des colonnes
// d'intégrité, prouvent avant le COMMIT que les lignes, les clés, les autres colonnes, les contraintes, les index
// et les vues sont identiques. Idempotent : no-op sur une base qui ne porte plus les trois colonnes.

import "database/sql"

// colonnesCoupDEnvoiMortes : les colonnes de match_registry que ce step retire.
var colonnesCoupDEnvoiMortes = []string{"t0_quality", "film_match_start_ms", "playable_duration_seconds"}

func init() {
	Register(Migration{
		Name:     "shared_registry_drop_kickoff_dead_columns_v1",
		TargetDB: TargetShared,
		Description: "Retire match_registry.t0_quality, film_match_start_ms et playable_duration_seconds " +
			"(swap sans UPDATE, vues rejouées)",
		ApplySchema: func(db *sql.DB) error {
			return applyRegistryRetrait(db, colonnesCoupDEnvoiMortes, "colonnes mortes du coup d'envoi", false)
		},
	})
}
