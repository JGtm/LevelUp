package clips

// receive.go — le MP4 que la page de rendu envoie en flux : écrit dans un fichier temporaire du dossier des médias avec
// un plafond de taille, contrôlé (c'est bien un MP4), puis rangé dans la bibliothèque (ADR 0046). Le clip est clos quand
// le média existe ; un média de même contenu déjà présent est repris tel quel (jamais de doublon).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
)

// mp4HeadLen : les octets de tête lus pour reconnaître un MP4 : la taille de la première boîte (4 octets), puis `ftyp`.
const mp4HeadLen = 12

// stagedClipPattern nomme le fichier temporaire de réception : caché et d'extension non média, donc ignoré par
// l'indexation tant qu'il n'est pas rangé (même convention que l'envoi de captures).
const stagedClipPattern = ".upload-clip-*.part"

// clipStemMaxLen : la longueur du nom d'un clip sans extension.
const clipStemMaxLen = 80

// claimedJob rend une copie du clip dont la page tient la prise et le passe « en réception », ou l'erreur : clip inconnu,
// prise perdue, envoi déjà en cours. Tant qu'il est en réception (jusqu'à [Service.endReceive]), la surveillance ne le
// reprend pas, quelle que soit la durée du rangement (attente du verrou d'indexation comprise).
func (s *Service) claimedJob(jobID, claim string) (domain.ClipJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, _ := s.findLocked(jobID)
	switch {
	case j == nil:
		return domain.ClipJob{}, domain.ErrClipNotFound
	case j.State != domain.ClipStateRunning || claim == "" || j.claim != claim || j.receiving:
		return domain.ClipJob{}, domain.ErrClipClaimLost
	}
	j.receiving, j.lastBeat = true, s.deps.now()
	return j.ClipJob, nil
}

// endReceive retire le clip de la réception, quel que soit le résultat, et note un signe de vie : le silence de la page se
// compte depuis la fin de l'envoi, pas depuis son début.
func (s *Service) endReceive(jobID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j, _ := s.findLocked(jobID); j != nil {
		j.receiving, j.lastBeat = false, s.deps.now()
	}
}

// Receive reçoit le MP4 du clip, le range dans la bibliothèque et clôt le clip.
func (s *Service) Receive(ctx context.Context, jobID, claim string, body io.Reader) error {
	if err := s.requireBound(); err != nil {
		return err
	}
	if s.deps.Media == nil || s.deps.TempDir == nil {
		return domain.ErrClipUnavailable
	}
	cj, err := s.claimedJob(jobID, claim)
	if err != nil {
		return err
	}
	defer s.endReceive(jobID)
	tmp, size, err := s.stage(ctx, cj, body)
	if err != nil {
		return err
	}
	res, err := s.deps.Media.Ingest(ctx, port.ClipMedia{
		TitleSlug: cj.TitleSlug, PlayerSlug: cj.PlayerSlug, MatchID: cj.MatchID, MomentID: cj.MomentID, XUID: cj.XUID,
		TempPath: tmp, Stem: clipStem(cj), StartMatchMs: cj.StartMatchMs,
		StartReplayMs: cj.StartReplayMs, EndReplayMs: cj.EndReplayMs,
	})
	if err != nil {
		removeStaged(ctx, tmp)
		slog.ErrorContext(ctx, "clips: clip non rangé dans la bibliothèque", "id", jobID, "match_id", cj.MatchID, "err", err)
		s.markStoreFailed(ctx, jobID, claim)
		return fmt.Errorf("rangement du clip: %w", err)
	}
	s.markReady(ctx, jobID, res)
	if s.deps.MediaStored != nil {
		s.deps.MediaStored()
	}
	if s.deps.RenderFinished != nil {
		s.deps.RenderFinished(ctx)
	}
	slog.InfoContext(ctx, "clips: clip prêt", "id", jobID, "match_id", cj.MatchID, "moment_id", cj.MomentID,
		"media_id", res.MediaID, "media_path", res.FilePath, "size_bytes", size, "created", res.Created)
	return nil
}

// stage écrit le corps dans un fichier temporaire du dossier des médias du joueur. Plafond [domain.ClipMaxBytes] et
// contrôle de la tête : un échec ne laisse aucun fichier derrière lui.
func (s *Service) stage(ctx context.Context, cj domain.ClipJob, body io.Reader) (path string, size int64, err error) {
	dir, err := s.deps.TempDir(ctx, cj.TitleSlug, cj.PlayerSlug)
	if err != nil {
		slog.ErrorContext(ctx, "clips: dossier de réception introuvable", "id", cj.ID, "match_id", cj.MatchID, "err", err)
		return "", 0, fmt.Errorf("dossier de réception des clips: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, fmt.Errorf("dossier de réception des clips: %w", err)
	}
	f, err := os.CreateTemp(dir, stagedClipPattern)
	if err != nil {
		return "", 0, fmt.Errorf("fichier temporaire du clip: %w", err)
	}
	staged := f.Name() // copie locale : les résultats nommés sont remis à zéro par un `return` en échec
	defer func() {
		if err != nil {
			_ = f.Close()
			removeStaged(ctx, staged)
		}
	}()
	limited := io.LimitReader(body, s.deps.maxBytes()+1)
	head := make([]byte, mp4HeadLen)
	n, rerr := io.ReadFull(limited, head)
	if rerr != nil && !errors.Is(rerr, io.ErrUnexpectedEOF) && !errors.Is(rerr, io.EOF) {
		return "", 0, fmt.Errorf("lecture du clip: %w", rerr)
	}
	if n < mp4HeadLen || string(head[4:8]) != "ftyp" {
		return "", 0, domain.ErrClipBadType
	}
	if _, err := f.Write(head); err != nil {
		return "", 0, fmt.Errorf("écriture du clip: %w", err)
	}
	rest, err := io.Copy(f, limited)
	if err != nil {
		return "", 0, fmt.Errorf("copie du clip: %w", err)
	}
	if size = int64(mp4HeadLen) + rest; size > s.deps.maxBytes() {
		return "", 0, domain.ErrClipTooLarge
	}
	if err := f.Close(); err != nil {
		return "", 0, fmt.Errorf("fermeture du clip: %w", err)
	}
	return staged, size, nil
}

// removeStaged supprime un fichier temporaire ; un échec se journalise.
func removeStaged(ctx context.Context, path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.WarnContext(ctx, "clips: fichier temporaire non supprimé", "path", filepath.Base(path), "err", err)
	}
}

// clipStem : le nom d'un nouveau média, sans extension : le match (forme courte) et le moment.
func clipStem(cj domain.ClipJob) string {
	stem := "LevelUp-clip-" + cj.MomentID
	if len(stem) > clipStemMaxLen {
		stem = stem[:clipStemMaxLen]
	}
	return stem
}

// markStoreFailed clôt en échec le clip dont le MP4 n'a pas pu être rangé (`store_failed`) : il ne reste ni en cours ni
// remis en rendu, et sa prise est perdue pour tout renvoi. Un clip déjà clos (annulé pendant l'envoi) reste tel quel.
func (s *Service) markStoreFailed(ctx context.Context, jobID, claim string) {
	s.mu.Lock()
	j, active := s.findLocked(jobID)
	if j == nil || !active || j.State != domain.ClipStateRunning || j.claim != claim {
		s.mu.Unlock()
		return
	}
	s.finishLocked(ctx, j, domain.ClipStateFailed, domain.ClipReasonStoreFailed)
	s.mu.Unlock()
	observability.IncCounter(MetricFailed)
}

// markReady clôt le clip sur le média rangé. Le média existe : le clip est prêt même si la prise a été perdue
// pendant l'envoi (annulation, partie lancée) ; il ne reste alors ni en file ni en échec.
func (s *Service) markReady(ctx context.Context, jobID string, res port.ClipMediaResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, _ := s.findLocked(jobID)
	if j == nil {
		return
	}
	j.MediaID, j.MediaPath, j.SizeBytes, j.MediaThumbPath = res.MediaID, res.FilePath, res.SizeBytes, res.ThumbnailPath
	s.finishLocked(ctx, j, domain.ClipStateReady, "")
	observability.IncCounter(MetricDone)
}
