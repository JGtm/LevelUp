package highlights

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// scope_read.go — LA LECTURE DES FICHIERS DE TEMPS FORTS D'UN PÉRIMÈTRE : un fichier par match, quelques lectures
// à la fois, le résultat rangé dans l'ordre des matchs.

// fileRead est le résultat de la lecture du fichier d'un match.
type fileRead struct {
	file port.MatchHighlights
	// missing : le match n'a pas de fichier (rejeu pas généré, calcul pas passé).
	missing bool
	// err : le fichier existe mais n'a pas pu être lu.
	err error
}

// readFiles lit le fichier de chaque match, [scopeReadWorkers] à la fois. Un titre sans temps forts
// (games.ErrCapabilityNotSupported) ou un contexte annulé arrête la lecture et sont rendus tels quels ; un
// fichier illisible est journalisé et marqué sur son match, les autres matchs sont lus.
func (b *Browser) readFiles(ctx context.Context, matches []domain.MatchHistoryRow) ([]fileRead, error) {
	out := make([]fileRead, len(matches))
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	jobs := make(chan int)
	workers := min(scopeReadWorkers, max(1, len(matches)))
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = b.readOne(ctx, matches[i].MatchID)
				if errors.Is(out[i].err, games.ErrCapabilityNotSupported) {
					mu.Lock()
					firstErr = out[i].err
					mu.Unlock()
				}
			}
		}()
	}
	for i := range matches {
		if ctx.Err() != nil {
			break
		}
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, firstErr
}

// readOne lit le fichier d'un match.
func (b *Browser) readOne(ctx context.Context, matchID string) fileRead {
	file, err := b.deps.Reader.Get(ctx, matchID)
	switch {
	case err == nil:
		return fileRead{file: file}
	case errors.Is(err, port.ErrHighlightsNotAvailable):
		return fileRead{missing: true}
	case errors.Is(err, games.ErrCapabilityNotSupported):
		return fileRead{err: err}
	default:
		if ctx.Err() == nil {
			slog.ErrorContext(ctx, "temps forts : fichier du périmètre illisible", "match_id", matchID, "err", err)
		}
		return fileRead{err: err}
	}
}
