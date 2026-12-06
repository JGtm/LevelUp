package duckdb

// clip_media_repo.go : la lecture du média d'un clip par son moment, derrière `port.ClipMediaStore`. La file des clips
// décide d'un doublon sur CETTE lecture (le moment que `media_files.clip_moment_id` et `clip_xuid` retiennent, le match
// du rattachement), jamais sur un chemin : la réconciliation avec le disque change `file_path` (ADR 0046).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

// clipMediaReadTimeout : le temps accordé à la lecture.
const clipMediaReadTimeout = 5 * time.Second

// ClipMediaRepo lit les clips générés de la bibliothèque d'un titre.
type ClipMediaRepo struct{}

// FindRenderedClip rend le média PRÉSENT du clip de ce moment : généré depuis le rejeu 3D, rattaché à ce match (la forme
// courte et la forme complète de l'identifiant désignent le même match), portant ce moment et ce joueur. Présent = ni
// supprimé ni introuvable (`MediaVisiblePredicate`, la règle de la galerie, ADR 0046) : un clip dont le fichier a
// disparu ou que l'utilisateur a supprimé se redemande. Plusieurs médias : le plus ancien. Une base absente (aucun média
// encore) n'est pas une erreur.
//
// La lecture passe par `OpenReadForQuery` : la base est tenue RW par le processus, jamais ouverte RO en plus.
func (ClipMediaRepo) FindRenderedClip(ctx context.Context, sharedSocialDBPath, matchID, momentID, xuid string) (port.ClipMediaResult, bool, error) {
	if _, err := os.Stat(sharedSocialDBPath); errors.Is(err, os.ErrNotExist) {
		return port.ClipMediaResult{}, false, nil
	}
	db, release, err := OpenReadForQuery(sharedSocialDBPath)
	if err != nil {
		return port.ClipMediaResult{}, false, fmt.Errorf("ouverture de la base sociale en lecture: %w", err)
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, clipMediaReadTimeout)
	defer cancel()
	var (
		res         port.ClipMediaResult
		path, thumb sql.NullString
		size        sql.NullInt64
	)
	err = db.QueryRowContext(ctx, `
		SELECT mf.id, mf.file_path, mf.source_size, mf.thumbnail_path
		FROM media_files mf
		JOIN media_match_associations_latest mma ON mma.media_file_id = mf.id
		WHERE mf.origin = ? AND mf.clip_moment_id = ? AND mf.clip_xuid = ?
		  AND split_part(mma.match_id, '-', 1) = ? AND `+MediaVisiblePredicate("mf")+`
		ORDER BY mf.id LIMIT 1`,
		domain.MediaOriginReplay3DClip, momentID, xuid, title.FilmShortMatchID(matchID)).Scan(&res.MediaID, &path, &size, &thumb)
	if errors.Is(err, sql.ErrNoRows) {
		return port.ClipMediaResult{}, false, nil
	}
	if err != nil {
		return port.ClipMediaResult{}, false, fmt.Errorf("média du clip par son moment: %w", err)
	}
	res.FilePath, res.SizeBytes, res.ThumbnailPath = path.String, size.Int64, thumb.String
	return res, true, nil
}
