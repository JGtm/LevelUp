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
	"strings"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// momentVoteReadTimeout : le temps accordé à la lecture des rejets.
const momentVoteReadTimeout = 5 * time.Second

// loadClipMoment lit le moment, le joueur et le match d'un média de clip. Un média qui n'est pas un clip, ou une base
// sans ces colonnes, rend des chaînes vides : la suppression ne rejette alors aucun moment.
func (r *MediaRepo) loadClipMoment(ctx context.Context, mediaID int64) (momentID, xuid, matchID string, winStart, winEnd *int64) {
	var mom, xu, match sql.NullString
	var start, end sql.NullInt64
	err := r.socialDB().QueryRow(ctx, `
		SELECT mf.clip_moment_id, mf.clip_xuid, mma.match_id, mf.clip_window_start_ms, mf.clip_window_end_ms
		FROM media_files mf
		LEFT JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
		WHERE mf.id = ? AND mf.origin = ? AND `+MediaNotDeletedPredicate("mf")+`
		LIMIT 1`, mediaID, domain.MediaOriginReplay3DClip).Scan(&mom, &xu, &match, &start, &end)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			slog.DebugContext(ctx, "media_delete: moment du clip indisponible", "err", err, "media_id", mediaID)
		}
		return "", "", "", nil, nil
	}
	if start.Valid && end.Valid {
		winStart, winEnd = &start.Int64, &end.Int64
	}
	return mom.String, xu.String, match.String, winStart, winEnd
}

// RejectClipMoment range le vote d'un joueur qui écarte un moment. Sans SocialPersister (tests), rien n'est écrit et
// l'erreur le dit : un rejet perdu en silence rendrait le moment à la liste.
func (r *MediaRepo) RejectClipMoment(ctx context.Context, v domain.MomentVote) error {
	if r.pdb.SocialPersister == nil {
		return errors.New("RejectClipMoment: aucun persister social")
	}
	v.VoterSlug = domain.MomentVoter(v.VoterSlug)
	return r.pdb.SocialPersister.AppendMomentVote(ctx, v)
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
// (règle append-only), avec la fenêtre de ceux dont le rejet en porte une (colonnes nulles : rejet d'avant la fenêtre). Un moment dont un clip VIVANT du même joueur existe n'est pas écarté : refaire un clip le rend à la
// liste, sans écrire de vote contraire. Une base
// absente n'est pas une erreur. La lecture passe par `OpenReadForQuery` : la base est tenue RW par le processus.
func (r *MomentVoteRepo) RejectedMoments(ctx context.Context, voterSlug string) (domain.RejectedMoments, error) {
	out := domain.RejectedMoments{Exact: map[string]struct{}{}, Alive: map[string]struct{}{}}
	if r == nil || r.sharedSocialDBPath == "" || domain.MomentVoter(voterSlug) == "" {
		return out, nil
	}
	if _, err := os.Stat(r.sharedSocialDBPath); errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	db, release, err := OpenReadForQuery(r.sharedSocialDBPath)
	if err != nil {
		return domain.RejectedMoments{}, fmt.Errorf("ouverture de la base sociale en lecture: %w", err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, momentVoteReadTimeout)
	defer cancel()
	rows, err := db.QueryContext(ctx, rejectedMomentsSQL(`AND v.voter_slug = ?`),
		domain.MomentVoteNul, domain.MediaOriginReplay3DClip, domain.MomentVoter(voterSlug))
	if err != nil {
		return domain.RejectedMoments{}, fmt.Errorf("moments écartés: %w", err)
	}
	defer rows.Close()
	if err := scanRejectedVotes(rows, &out); err != nil {
		return domain.RejectedMoments{}, err
	}
	if err := liveClipMoments(ctx, db, domain.MomentVoter(voterSlug), out.Alive); err != nil {
		return domain.RejectedMoments{}, err
	}
	return out, nil
}

// scanRejectedVotes range chaque vote « nul » lu dans `out.Exact`, et sa fenêtre dans `out.Windows` quand le rejet en porte une.
func scanRejectedVotes(rows *sql.Rows, out *domain.RejectedMoments) error {
	for rows.Next() {
		var matchID, momentID, xuid, voter string
		var start, end sql.NullInt64
		if err := rows.Scan(&matchID, &momentID, &xuid, &start, &end, &voter); err != nil {
			return fmt.Errorf("moments écartés, lecture d'une ligne: %w", err)
		}
		short := title.FilmShortMatchID(matchID)
		out.Exact[domain.MomentVoteKey(short, momentID, xuid)] = struct{}{}
		if start.Valid && end.Valid {
			out.Windows = append(out.Windows, domain.RejectedWindow{
				ShortMatchID: strings.ToLower(short), XUID: xuid, StartMs: start.Int64, EndMs: end.Int64,
			})
		}
	}
	return rows.Err()
}

// liveClipMoments range dans `alive` les moments que porte un clip vivant du joueur, sous la clé de [domain.MomentVoteKey] :
// un clip refait rend son moment à la liste, quelle que soit la fenêtre d'un autre rejet qui le recouvre.
func liveClipMoments(ctx context.Context, db *sql.DB, voter string, alive map[string]struct{}) error {
	rows, err := db.QueryContext(ctx, `
		SELECT mma.match_id, mf.clip_moment_id, mf.clip_xuid
		FROM media_files mf
		JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
		WHERE mf.origin = ? AND mf.clip_moment_id IS NOT NULL AND mf.clip_xuid IS NOT NULL
		  AND lower(trim(mf.player_slug)) = ? AND `+MediaVisiblePredicate("mf"),
		domain.MediaOriginReplay3DClip, voter)
	if err != nil {
		return fmt.Errorf("moments portés par un clip vivant: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var matchID, momentID, xuid string
		if err := rows.Scan(&matchID, &momentID, &xuid); err != nil {
			return fmt.Errorf("moments portés par un clip vivant, lecture d'une ligne: %w", err)
		}
		alive[domain.MomentVoteKey(title.FilmShortMatchID(matchID), momentID, xuid)] = struct{}{}
	}
	return rows.Err()
}

// rejectedMomentsSQL : les rejets courants (vue `_latest`) que ne contredit aucun clip vivant du même moment, avec leur
// fenêtre ; `filter` restreint la lecture (un joueur). Arguments : le vote, l'origine des clips, puis ceux de `filter`.
func rejectedMomentsSQL(filter string) string {
	return `
		SELECT v.match_id, v.moment_id, v.xuid, v.window_start_ms, v.window_end_ms, v.voter_slug
		FROM highlight_moment_votes_latest v
		WHERE v.vote = ? AND NOT EXISTS (
			SELECT 1 FROM media_files mf
			JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
			WHERE mf.origin = ? AND mf.clip_moment_id = v.moment_id AND mf.clip_xuid = v.xuid
			  AND lower(trim(mf.player_slug)) = v.voter_slug
			  AND lower(split_part(mma.match_id, '-', 1)) = lower(split_part(v.match_id, '-', 1))
			  AND ` + MediaVisiblePredicate("mf") + `) ` + filter
}

// NewMomentVoteRepoAt ouvre le lecteur sur une base sociale désignée par son chemin (outils d'exploitation).
func NewMomentVoteRepoAt(sharedSocialDBPath string) *MomentVoteRepo {
	return &MomentVoteRepo{sharedSocialDBPath: sharedSocialDBPath}
}

// Rejections rend les rejets courants de TOUS les joueurs, dans un ordre stable : la matière du calibrage du détecteur
// (ADR 0052, D-21). Mêmes règles que [MomentVoteRepo.RejectedMoments] : vue `_latest` seule, un clip vivant du même moment
// annule le rejet, base ouverte par `OpenReadForQuery`. Une base absente rend aucun rejet.
func (r *MomentVoteRepo) Rejections(ctx context.Context) ([]domain.MomentVote, error) {
	if r == nil || r.sharedSocialDBPath == "" {
		return nil, nil
	}
	if _, err := os.Stat(r.sharedSocialDBPath); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	db, release, err := OpenReadForQuery(r.sharedSocialDBPath)
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base sociale en lecture: %w", err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, momentVoteReadTimeout)
	defer cancel()
	rows, err := db.QueryContext(ctx, rejectedMomentsSQL(`ORDER BY v.match_id, v.xuid, v.moment_id, v.voter_slug`),
		domain.MomentVoteNul, domain.MediaOriginReplay3DClip)
	if err != nil {
		return nil, fmt.Errorf("rejets de moments: %w", err)
	}
	defer rows.Close()
	var out []domain.MomentVote
	for rows.Next() {
		v := domain.MomentVote{Vote: domain.MomentVoteNul}
		var start, end sql.NullInt64
		if err := rows.Scan(&v.MatchID, &v.MomentID, &v.XUID, &start, &end, &v.VoterSlug); err != nil {
			return nil, fmt.Errorf("rejets de moments, lecture d'une ligne: %w", err)
		}
		if start.Valid && end.Valid {
			v.HasWindow, v.WindowStartMs, v.WindowEndMs = true, start.Int64, end.Int64
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
