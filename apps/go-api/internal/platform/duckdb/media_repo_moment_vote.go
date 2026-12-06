package duckdb

// media_repo_moment_vote.go : l'écriture et la lecture du rejet d'un moment fort (D-12). Écrire : le vote « nul » passe
// par le SocialPersister (INSERT seul dans l'historique, CHECKPOINT, ADR 0022 et 0026). Lire : la vue `_latest` du joueur.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// momentVoteReadTimeout : le temps accordé à la lecture des rejets.
const momentVoteReadTimeout = 5 * time.Second

// loadClipMoment lit le moment, le joueur et le match d'un média de clip. Un média qui n'est pas un clip, ou une base
// sans ces colonnes, rend des chaînes vides : la suppression ne rejette alors aucun moment.
func (r *MediaRepo) loadClipMoment(ctx context.Context, mediaID int64) (momentID, xuid, matchID string) {
	var mom, xu, match sql.NullString
	err := r.socialDB().QueryRow(ctx, `
		SELECT mf.clip_moment_id, mf.clip_xuid, mma.match_id
		FROM media_files mf
		LEFT JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
		WHERE mf.id = ? AND mf.origin = ? AND `+MediaNotDeletedPredicate("mf")+`
		LIMIT 1`, mediaID, domain.MediaOriginReplay3DClip).Scan(&mom, &xu, &match)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.DebugContext(ctx, "media_delete: moment du clip indisponible", "err", err, "media_id", mediaID)
		}
		return "", "", ""
	}
	return mom.String, xu.String, match.String
}

// RejectClipMoment range le vote d'un joueur qui écarte un moment. Sans SocialPersister (tests), rien n'est écrit et
// l'erreur le dit : un rejet perdu en silence rendrait le moment à la liste.
func (r *MediaRepo) RejectClipMoment(ctx context.Context, v domain.MomentVote) error {
	if r.pdb.SocialPersister == nil {
		return errors.New("RejectClipMoment: aucun persister social")
	}
	return r.pdb.SocialPersister.AppendMomentVote(ctx, domain.MomentVoter(v.VoterSlug), v.MatchID, v.MomentID, v.XUID, v.Vote)
}

// MomentVoteRepo lit les moments écartés d'un joueur dans la base sociale d'un titre.
type MomentVoteRepo struct {
	sharedSocialDBPath string
}

// NewMomentVoteRepo ouvre le lecteur sur la base sociale du joueur du contexte.
func NewMomentVoteRepo(pdb *PlayerDB) *MomentVoteRepo {
	repo := &MomentVoteRepo{}
	if pdb != nil && pdb.SharedSocial != nil {
		repo.sharedSocialDBPath = pdb.SharedSocial.Path()
	}
	return repo
}

// RejectedMoments rend les moments écartés par `voterSlug` (normalisé comme à l'écriture), par la vue `_latest` seule
// (règle append-only). Un moment dont un clip VIVANT du même joueur existe n'est pas écarté : refaire un clip le rend à la
// liste, sans écrire de vote contraire. Une base
// absente n'est pas une erreur. La lecture passe par `OpenReadForQuery` : la base est tenue RW par le processus.
func (r *MomentVoteRepo) RejectedMoments(ctx context.Context, voterSlug string) (map[string]struct{}, error) {
	out := map[string]struct{}{}
	if r == nil || r.sharedSocialDBPath == "" || domain.MomentVoter(voterSlug) == "" {
		return out, nil
	}
	if _, err := os.Stat(r.sharedSocialDBPath); errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	db, release, err := OpenReadForQuery(r.sharedSocialDBPath)
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base sociale en lecture: %w", err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, momentVoteReadTimeout)
	defer cancel()
	rows, err := db.QueryContext(ctx, `
		SELECT v.match_id, v.moment_id, v.xuid FROM highlight_moment_votes_latest v
		WHERE v.voter_slug = ? AND v.vote = ?
		  AND NOT EXISTS (
			SELECT 1 FROM media_files mf
			JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
			WHERE mf.origin = ? AND mf.clip_moment_id = v.moment_id AND mf.clip_xuid = v.xuid
			  AND lower(trim(mf.player_slug)) = v.voter_slug
			  AND lower(split_part(mma.match_id, '-', 1)) = lower(split_part(v.match_id, '-', 1))
			  AND `+MediaVisiblePredicate("mf")+`)`,
		domain.MomentVoter(voterSlug), domain.MomentVoteNul, domain.MediaOriginReplay3DClip)
	if err != nil {
		return nil, fmt.Errorf("moments écartés: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var matchID, momentID, xuid string
		if err := rows.Scan(&matchID, &momentID, &xuid); err != nil {
			return nil, fmt.Errorf("moments écartés, lecture d'une ligne: %w", err)
		}
		out[domain.MomentVoteKey(title.FilmShortMatchID(matchID), momentID, xuid)] = struct{}{}
	}
	return out, rows.Err()
}
