package duckdb

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/port"
)

// ChallengeSnapshotsRepo lit l'historique des captures des défis officiels du jeu d'un joueur.
type ChallengeSnapshotsRepo struct {
	pdb *PlayerDB
}

// NewChallengeSnapshotsRepo construit le lecteur sur la base du joueur.
func NewChallengeSnapshotsRepo(pdb *PlayerDB) *ChallengeSnapshotsRepo {
	return &ChallengeSnapshotsRepo{pdb: pdb}
}

// finishedChallengesQuery rend une ligne par (défi terminé, langue capturée). Un défi est terminé à sa
// première capture à l'état « Completed » (casse indifférente) ; il n'entre dans la réponse que si cette
// première capture tombe à partir de `since`. L'XP est la plus haute récompense vue sur ses captures
// terminées ; le titre de chaque langue est le plus récent capturé.
const finishedChallengesQuery = `
	WITH done AS (
		SELECT challenge_path, MIN(snapshot_at) AS finished_at, MAX(COALESCE(xp_reward, 0)) AS xp
		FROM challenge_snapshots
		WHERE xuid = ? AND lower(status) = 'completed'
		GROUP BY challenge_path
		HAVING MIN(snapshot_at) >= ?
	)
	SELECT d.challenge_path, d.finished_at, d.xp, COALESCE(s.locale, ''), COALESCE(s.title, '')
	FROM done d
	LEFT JOIN (
		SELECT challenge_path, locale, title,
		       ROW_NUMBER() OVER (PARTITION BY challenge_path, COALESCE(locale, '') ORDER BY snapshot_at DESC) AS rn
		FROM challenge_snapshots
		WHERE xuid = ? AND title IS NOT NULL AND title <> ''
	) s ON s.challenge_path = d.challenge_path AND s.rn = 1
	ORDER BY d.finished_at DESC, d.challenge_path, COALESCE(s.locale, '')`

// FinishedChallenges rend les défis officiels terminés dont la première capture terminée est postérieure à
// `since`, du plus récent au plus ancien. Une table absente donne une liste vide.
func (r *ChallengeSnapshotsRepo) FinishedChallenges(ctx context.Context, since time.Time) ([]port.JourneyGameChallenge, error) {
	rows, err := r.pdb.ReadDB().QueryRecovered(ctx, finishedChallengesQuery, r.pdb.XUID, since.UTC(), r.pdb.XUID)
	if err != nil {
		if isTableNotFoundErr(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("challenge_snapshots: finished challenges query: %w", err)
	}
	defer rows.Close()

	var out []port.JourneyGameChallenge
	index := map[string]int{}
	for rows.Next() {
		var (
			path, locale, title string
			finishedAt          time.Time
			xp                  int
		)
		if err := rows.Scan(&path, &finishedAt, &xp, &locale, &title); err != nil {
			return nil, fmt.Errorf("challenge_snapshots: finished challenges scan: %w", err)
		}
		i, seen := index[path]
		if !seen {
			i = len(out)
			index[path] = i
			out = append(out, port.JourneyGameChallenge{
				Path: path, FinishedAt: finishedAt.UTC(), XP: xp, Titles: map[string]string{},
			})
		}
		if title != "" {
			out[i].Titles[locale] = title
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("challenge_snapshots: finished challenges rows: %w", err)
	}
	return out, nil
}
