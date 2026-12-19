package migration

// steps_shared_usage_summary_film_perfect.go — DEUX COLONNES SANS ÉCRIVAIN NI LECTEUR.
//
// Cette étape a ajouté `match_usage_players.perfect_kills` et `match_usage_films.perfect_read`
// (éliminations parfaites tirées du film). La règle retenue depuis : les éliminations parfaites sont
// celles de l'API officielle (`medals_earned`), rien ne se déduit du film. Plus aucun code ne les
// écrit ni ne les lit ; les passes écrites avant la règle gardent leurs valeurs, les nouvelles les
// laissent NULL.
//
// L'étape reste enregistrée (elle est appliquée sur des bases existantes et figure dans l'ordre
// canonique) et les colonnes restent en base : DuckDB refuse `ALTER TABLE ... DROP COLUMN` sur une
// table qui porte une clé primaire et un index, et reconstruire ces tables append-only à chaud
// exposerait l'ART (ADR 0019). Même précédent que `t0_quality` et `film_match_start_ms` (ADR 0050).

import "database/sql"

func init() {
	Register(Migration{
		Name:        "shared_match_usage_perfect_v1",
		TargetDB:    TargetShared,
		Description: "Colonnes perfect_kills sur match_usage_players et perfect_read sur match_usage_films (sans écrivain ni lecteur) + recréation des vues _latest",
		ApplySchema: applyMatchUsagePerfect,
	})
}

// applyMatchUsagePerfect ajoute les deux colonnes puis recrée les deux vues `_latest`, qui figent
// leur SELECT * à la création.
func applyMatchUsagePerfect(db *sql.DB) error {
	if err := addColumnIfMissing(db, "match_usage_players", "perfect_kills", "INTEGER"); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "match_usage_films", "perfect_read", "BOOLEAN"); err != nil {
		return err
	}
	return ApplyMatchUsageLatestViews(db)
}
