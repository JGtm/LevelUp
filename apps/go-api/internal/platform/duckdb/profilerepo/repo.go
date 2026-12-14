// Package profilerepo — les lectures DuckDB du profil de progression d'un joueur (Ascension) : le profil par
// dimensions (port.PlayerDimsStore), la note LUSR et les jours joués.
//
// Les accès croisés (match_registry, match_participants, highlight_events) passent par le SharedReader du
// joueur (ADR 0016), sans préfixe `shared.` ; les tables du joueur (match_skill_rank_latest,
// lusr_component_history_latest) se lisent sur sa base. Le paquet est un
// sous-paquet de platform/duckdb parce qu'il compose des lectures qui importent platform/duckdb
// (sync/skill pour les exclusions).
package profilerepo

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

// startTimeCanonicalMR : expression timezone-canonique du début de match pour l'alias `mr` — jamais de
// `start_time` brut dans un filtre/tri temporel (piège start_time_utc NULL / start_time naïf). Source
// unique : duckdb.StartTimeCanonicalSQL.
var startTimeCanonicalMR = duckdb.StartTimeCanonicalSQL("mr")

// Repo lit le profil d'un joueur dans ses bases.
type Repo struct {
	pdb *duckdb.PlayerDB
	// radar : portée du radar par variante de jeu, pour l'isolement des morts ; nil = aucune mort examinée.
	radar map[string]int
	// classifier traduit une source de dégât en clé d'arme ; nil : le titre n'en fournit pas.
	classifier port.KillSourceClassifier
}

// New lie le dépôt aux bases du joueur. pdb.Player est requis.
func New(pdb *duckdb.PlayerDB) *Repo {
	return &Repo{pdb: pdb}
}

// TitleSlug rend le titre des bases du joueur.
func (r *Repo) TitleSlug() string { return r.pdb.TitleSlug }

// campaignExclMR retourne la clause littérale de masquage des matchs Campagne pour l'alias registre `mr`
// (title-aware via le titre du joueur ; no-op Infinite). Source unique sqlfrag.SQLExcludeCampaignVariants :
// sans ce filtre les matchs Campagne (Halo 5) biaiseraient les axes et compteurs de la page Ascension.
func (r *Repo) campaignExclMR() string {
	return sqlfrag.SQLExcludeCampaignVariants(r.pdb.TitleSlug, "mr")
}

// CountWindowMatches retourne le nombre de matchs distincts du joueur dans la fenêtre. Source :
// match_participants côté shared (filtré par xuid), lu via SharedReader (ADR 0016).
func (r *Repo) CountWindowMatches(ctx context.Context, userID string, since, until time.Time) (int, error) {
	sharedDB, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("countMatchesInWindow: shared reader: %w", err)
	}
	defer release()
	var count int
	err = sharedDB.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT mp.match_id)
			FROM match_participants mp
			JOIN match_registry mr ON mr.match_id = mp.match_id
			WHERE mp.xuid = ?`+r.campaignExclMR()+`
			  AND `+startTimeCanonicalMR+` >= ? AND `+startTimeCanonicalMR+` <= ?
		`, userID, since, until).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("countMatchesInWindow: %w", err)
	}
	return count, nil
}

func nullFloat(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

// MatchDays rend (match, début canonique) des matchs du joueur dans la fenêtre, pour le calendrier
// d'activité (motif A6 : le bucket jour se calcule en Go, pas par un CAST DATE côté DuckDB).
func (r *Repo) MatchDays(ctx context.Context, userID string, since, until time.Time) ([]port.ProfileMatchTime, error) {
	sharedDB, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("LoadActivityCalendar: shared reader: %w", err)
	}
	defer release()
	rows, err := sharedDB.QueryContext(ctx, `
			SELECT mp.match_id, `+startTimeCanonicalMR+`
			FROM match_participants mp
			JOIN match_registry mr ON mr.match_id = mp.match_id
			WHERE mp.xuid = ?`+r.campaignExclMR()+`
			  AND `+startTimeCanonicalMR+` >= ? AND `+startTimeCanonicalMR+` <= ?
		`, userID, since, until)
	if err != nil {
		return nil, fmt.Errorf("LoadActivityCalendar: %w", err)
	}
	defer rows.Close()
	var out []port.ProfileMatchTime
	for rows.Next() {
		var (
			matchID string
			at      sql.NullTime
		)
		if err := rows.Scan(&matchID, &at); err != nil {
			return nil, err
		}
		if !at.Valid {
			continue
		}
		out = append(out, port.ProfileMatchTime{MatchID: matchID, At: at.Time})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ObjectiveTeamRows charge les lignes d'objectif des deux camps des matchs donnés (vue match_objective_stats_latest).
func (r *Repo) ObjectiveTeamRows(ctx context.Context, matchIDs []string) (map[string][]narrative.ObjectiveTeamRow, error) {
	return duckdb.NewObjectiveStatsRepo(r.pdb).LoadObjectiveTeamRows(ctx, matchIDs)
}

// KillDeathEvents charge les événements de frag et de mort par le chargeur unifié (highlight_events pour
// Infinite ; repli sur les frags horodatés du titre quand highlight_events n'en porte pas).
func (r *Repo) KillDeathEvents(ctx context.Context, matchIDs []string) ([]canonical.HighlightEvent, error) {
	return duckdb.NewHighlightEventsRepo(r.pdb).Load(ctx, port.HighlightEventFilters{
		MatchIDs:   matchIDs,
		EventTypes: []canonical.HighlightEventType{canonical.EventKill, canonical.EventDeath},
	})
}
