package profilerepo

// dims_validity.go — la lecture qui sert le garde-fou de validité des mesures nouvelles (`levelup ascension-validity`) :
// tous les participants humains des matchs d'une période, avec l'instant de début du match et son issue pour eux.
// Elle ne passe pas par le service : aucun joueur n'est désigné, la population est celle de la base.

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// ValidityParticipant est un joueur humain d'un match de la période.
type ValidityParticipant struct {
	MatchID   string
	XUID      string
	StartedAt time.Time
	Outcome   playerdims.Outcome
}

// ValidityParticipants rend les participants humains (ni bot ni fantôme) des matchs entre since et until, Campagne
// exclue. Ni bornée par joueur ni par nombre : l'appelant découpe les matchs en lots pour lire les mesures.
func (r *Repo) ValidityParticipants(ctx context.Context, since, until time.Time) ([]ValidityParticipant, error) {
	slug := r.pdb.TitleSlug
	win := duckdb.OutcomeSQLEqSlug(slug, "mp.outcome", canonical.OutcomeWin, "mp.outcome = 2")
	loss := duckdb.OutcomeSQLEqSlug(slug, "mp.outcome", canonical.OutcomeLoss, "mp.outcome = 3")
	rows, err := r.queryShared(ctx, `SELECT mp.match_id, mp.xuid, `+startTimeCanonicalMR+`,
  CASE WHEN `+win+` THEN 1 WHEN `+loss+` THEN 2 ELSE 0 END
FROM match_participants mp JOIN match_registry mr ON mr.match_id = mp.match_id
WHERE `+sqlfrag.SQLIsNotBotCol("mp.xuid")+` AND NOT (`+sqlfrag.SQLParticipantFantome("mp")+`)`+sqlfrag.SQLExcludeCampaignVariants(r.pdb.TitleSlug, "mr")+`
  AND `+startTimeCanonicalMR+` >= ? AND `+startTimeCanonicalMR+` <= ?`, since, until)
	if err != nil {
		return nil, fmt.Errorf("profile dims: participants de la période: %w", err)
	}
	defer rows.Close()
	var out []ValidityParticipant
	for rows.Next() {
		var (
			p     ValidityParticipant
			at    sql.NullTime
			issue int
		)
		if err := rows.Scan(&p.MatchID, &p.XUID, &at, &issue); err != nil {
			return nil, fmt.Errorf("profile dims: participants de la période, scan: %w", err)
		}
		if !at.Valid {
			continue
		}
		p.StartedAt = at.Time
		p.Outcome = map[int]playerdims.Outcome{1: playerdims.OutcomeWin, 2: playerdims.OutcomeLoss}[issue]
		out = append(out, p)
	}
	return out, rows.Err()
}
