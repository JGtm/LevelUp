package clips

// duplicate.go — le doublon d'une demande. Un clip en file ou en cours est un doublon. Un clip rendu l'est tant que son
// MÉDIA est dans la bibliothèque : la décision se prend sur la bibliothèque (titre, match, moment, joueur), jamais sur la
// liste des clips terminés (bornée) ni sur le chemin du média (la réconciliation avec le disque le change). Un média
// supprimé ou introuvable n'en est plus un : le moment se redemande.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// activeView rend le clip de cet identifiant s'il est en file ou en cours.
func (s *Service) activeView(ctx context.Context, id string) (domain.ClipJobView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j, active := s.findLocked(id); j != nil && active {
		return s.viewLocked(ctx, j, ""), true
	}
	return domain.ClipJobView{}, false
}

// doneJob rend une copie du clip terminé de cet identifiant, ou nil.
func (s *Service) doneJob(id string) *domain.ClipJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j, active := s.findLocked(id); j != nil && !active {
		cj := j.ClipJob
		return &cj
	}
	return nil
}

// settledByLibrary dit si la demande est réglée par la bibliothèque : le média du moment y est, le clip est prêt sur lui
// (res.Job). Une bibliothèque illisible règle aussi la demande, en `unavailable` : rien n'est rendu sans savoir si le
// média existe. Faux : aucun média, la demande suit son cours.
func (s *Service) settledByLibrary(ctx context.Context, cj domain.ClipJob, res *domain.ClipRequestResult) bool {
	if s.deps.Media == nil {
		return false
	}
	media, found, err := s.deps.Media.Find(ctx, cj.TitleSlug, cj.MatchID, cj.MomentID, cj.XUID)
	switch {
	case err != nil:
		slog.ErrorContext(ctx, "clips: bibliothèque illisible, demande refusée", "id", cj.ID, "match_id", cj.MatchID,
			"moment_id", cj.MomentID, "err", err)
		res.Error = domain.ClipErrorUnavailable
		return true
	case !found:
		return false
	}
	v := s.adoptReady(ctx, cj, media)
	res.Job = &v
	return true
}

// adoptReady inscrit le clip comme prêt sur le média de la bibliothèque, en tête des terminés, sauf s'il l'est déjà sur
// ce média (chemin compris) : rien n'est alors réécrit. Un clip en file entré entre-temps reste tel quel.
func (s *Service) adoptReady(ctx context.Context, cj domain.ClipJob, media port.ClipMediaResult) domain.ClipJobView {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, active := s.findLocked(cj.ID)
	if cur != nil && active {
		return s.viewLocked(ctx, cur, "")
	}
	if cur != nil && cur.State == domain.ClipStateReady && cur.MediaID == media.MediaID && cur.MediaPath == media.FilePath {
		return s.viewLocked(ctx, cur, "")
	}
	j := &job{ClipJob: cj}
	j.MediaID, j.MediaPath, j.SizeBytes = media.MediaID, media.FilePath, media.SizeBytes
	s.finishLocked(ctx, j, domain.ClipStateReady, "")
	slog.InfoContext(ctx, "clips: moment déjà dans la bibliothèque, aucun rendu", "id", cj.ID, "match_id", cj.MatchID,
		"moment_id", cj.MomentID, "media_id", media.MediaID, "media_path", media.FilePath)
	return s.viewLocked(ctx, j, "")
}
