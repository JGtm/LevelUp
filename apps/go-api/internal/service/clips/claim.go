package clips

// claim.go — la prise d'un clip par la page de rendu, son suivi et sa surveillance. La page DEMANDE (NextTask), le
// serveur décide si c'est le moment : partie en cours, synchronisation, régénération des rejeux, préparation 3D, place
// libre insuffisante, scène haute définition pas prête. Une fois prise, la tâche porte un jeton (claim) que la page
// rend avec chaque appel ; une prise perdue (partie lancée, annulation, silence de la page) fait répondre `abort`.

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
)

// Valeurs de `wait` qui ne sont pas des causes de pause.
const (
	waitBusy = "busy"
	waitIdle = "idle"
)

// maxFailureDetail : la longueur du détail d'un échec qu'on journalise.
const maxFailureDetail = 500

// blockReason lit ce qui retient la file maintenant, dans l'ordre de priorité : la partie, les rejeux, la
// synchronisation, la préparation 3D, l'ouverture de la scène 3D. Vide : rien ne la retient.
func (s *Service) blockReason() string {
	d := s.deps
	switch {
	case d.HeavyAllowed != nil && !d.HeavyAllowed():
		return domain.ClipWaitGame
	case d.ReplayRegenBusy != nil && d.ReplayRegenBusy():
		return domain.ClipWaitReplayRegen
	case d.SyncRunning != nil && d.SyncRunning():
		return domain.ClipWaitSync
	case d.Preparation3DBusy != nil && d.Preparation3DBusy():
		return domain.ClipWaitPreparation3D
	case d.Scene3DStarting != nil && d.Scene3DStarting():
		return domain.ClipWaitScene3DStarting
	}
	return ""
}

// interruptReason lit ce qui doit couper un rendu EN COURS maintenant, vide si rien : une partie qui démarre, ou une
// construction 3D qui démarre (la carte graphique et la mémoire ne se partagent pas entre les deux). C'est le seul point
// où la file décide d'abandonner un rendu ; les autres causes de [Service.blockReason] n'empêchent que la prise d'un clip.
func (s *Service) interruptReason() string {
	d := s.deps
	switch {
	case d.HeavyAllowed != nil && !d.HeavyAllowed():
		return domain.ClipWaitGame
	case d.Preparation3DBusy != nil && d.Preparation3DBusy():
		return domain.ClipWaitPreparation3D
	}
	return ""
}

// freeBytes lit l'espace libre du disque des clips ; ok faux quand il ne se lit pas (la garde s'efface, journalisé).
func (s *Service) freeBytes(ctx context.Context) (free int64, ok bool) {
	if s.deps.FreeBytes == nil {
		return 0, false
	}
	free, err := s.deps.FreeBytes()
	if err != nil {
		slog.WarnContext(ctx, "clips: espace libre illisible, garde de place levée", "err", err)
		return 0, false
	}
	return free, true
}

// NextTask donne à la page de rendu son prochain clip, ou dit pourquoi il n'y en a pas.
func (s *Service) NextTask(ctx context.Context) (domain.ClipNextResponse, error) {
	if err := s.requireBound(); err != nil {
		return domain.ClipNextResponse{}, err
	}
	for range maxNextSkips {
		if s.verifyResumed(ctx) {
			return s.waitResponse(ctx, waitIdle), nil
		}
		head, state := s.headOrWait()
		if state != "" {
			return s.waitResponse(ctx, state), nil
		}
		if reason := s.blockReason(); reason != "" {
			return s.waitResponse(ctx, reason), nil
		}
		if free, ok := s.freeBytes(ctx); ok && free < domain.ClipMinFreeBytes {
			return s.waitResponse(ctx, domain.ClipWaitLowDisk), nil
		}
		gone, err := s.momentGone(ctx, head)
		if err != nil {
			slog.WarnContext(ctx, "clips: temps forts illisibles, le clip attend", "id", head.ID, "match_id", head.MatchID, "err", err)
			return s.waitResponse(ctx, waitIdle), nil
		}
		if gone {
			s.failQueued(ctx, head.ID, domain.ClipReasonMomentGone)
			continue
		}
		switch s.highState(ctx, head) {
		case HighPending:
			return s.waitResponse(ctx, domain.ClipWaitPreparation3D), nil
		case HighFailed:
			s.failQueued(ctx, head.ID, domain.ClipReasonPreparation3DFailed)
			continue
		}
		if task, ok := s.claim(ctx, head.ID); ok {
			return domain.ClipNextResponse{Task: &task}, nil
		}
	}
	return s.waitResponse(ctx, waitIdle), nil
}

// maxNextSkips : les clips d'une même demande de tâche que la file écarte (échec de préparation, course) avant de dire
// qu'elle n'a rien.
const maxNextSkips = 16

// headOrWait rend une copie du clip en tête qui attend, ou la raison de ne rien donner : un rendu déjà en cours, ou la
// file vide. Une copie : le clip est lu après la libération du verrou.
func (s *Service) headOrWait() (domain.ClipJob, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if j.State == domain.ClipStateRunning {
			return domain.ClipJob{}, waitBusy
		}
	}
	if len(s.jobs) == 0 {
		return domain.ClipJob{}, waitIdle
	}
	return s.jobs[0].ClipJob, ""
}

// momentGone dit si le moment du clip n'est plus dans les temps forts du match (recalcul, rejeu régénéré, titre sans
// temps forts) ou n'a plus de bornes ni de joueur exploitables. Une erreur : la lecture est impossible, le clip attend.
func (s *Service) momentGone(ctx context.Context, cj domain.ClipJob) (bool, error) {
	if s.deps.ResolveMoment == nil {
		return false, nil
	}
	m, err := s.deps.ResolveMoment(ctx, cj.TitleSlug, cj.PlayerSlug, cj.MatchID, cj.MomentID)
	switch {
	case errors.Is(err, domain.ErrClipMomentNotFound), errors.Is(err, games.ErrCapabilityNotSupported):
		return true, nil
	case err != nil:
		return false, err
	}
	return !validBounds(m.StartReplayMs, m.EndReplayMs) || m.XUID == "", nil
}

// highState dit si la scène haute définition du match du clip est prête (D-11) ; la façade en demande la préparation au
// besoin. Une erreur de lecture se journalise et laisse le clip attendre.
func (s *Service) highState(ctx context.Context, cj domain.ClipJob) HighState {
	if s.deps.High == nil {
		return HighReady
	}
	st, err := s.deps.High(ctx, cj)
	if err != nil {
		slog.WarnContext(ctx, "clips: scène haute définition illisible, le clip attend", "id", cj.ID, "match_id", cj.MatchID, "err", err)
		return HighPending
	}
	return st
}

// claim prend le clip : état « en cours », jeton neuf, signe de vie initial. Faux : le clip a changé entre-temps.
func (s *Service) claim(ctx context.Context, id string) (domain.ClipTask, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.jobs) == 0 || s.jobs[0].ID != id || s.jobs[0].State != domain.ClipStateQueued {
		return domain.ClipTask{}, false
	}
	j := s.jobs[0]
	j.State, j.claim, j.progress, j.lastBeat = domain.ClipStateRunning, newClaim(), 0, s.deps.now()
	s.persistLocked(ctx)
	observability.IncCounter(MetricStarted)
	slog.InfoContext(ctx, "clips: rendu démarré", "id", j.ID, "title_slug", j.TitleSlug, "match_id", j.MatchID,
		"moment_id", j.MomentID, "xuid", j.XUID, "fps", j.FPS, "attempt", j.Attempts+1)
	acts := j.ActsMs
	if acts == nil {
		acts = []int64{}
	}
	return domain.ClipTask{
		JobID: j.ID, Claim: j.claim, TitleSlug: j.TitleSlug, MatchID: j.MatchID, PlayerSlug: j.PlayerSlug, XUID: j.XUID, Kind: j.Kind,
		StartReplayMs: j.StartReplayMs, EndReplayMs: j.EndReplayMs, ActsMs: acts, Rules: domain.ClipRulesMoment,
		FPS: j.FPS, Resolution: domain.ClipResolution, Quality: domain.Replay3DQualityHigh,
	}, true
}

// failQueued clôt en échec un clip qui attend (moment disparu, scène haute définition qui ne se prépare pas).
func (s *Service) failQueued(ctx context.Context, id, reason string) {
	s.mu.Lock()
	j, active := s.findLocked(id)
	if j == nil || !active || j.State != domain.ClipStateQueued {
		s.mu.Unlock()
		return
	}
	s.finishLocked(ctx, j, domain.ClipStateFailed, reason)
	s.mu.Unlock()
	observability.IncCounter(MetricFailed)
	slog.WarnContext(ctx, "clips: clip en échec", "id", id, "reason", reason)
}

// Progress note l'avancement du rendu et dit si la prise est perdue. Une partie ou une construction 3D qui démarre
// abandonne le rendu ici même (sans attendre la surveillance) : le clip repart en tête de file et la page reçoit `abort`.
func (s *Service) Progress(ctx context.Context, jobID, claim string, progress float64) (domain.ClipProgressResponse, error) {
	if err := s.requireBound(); err != nil {
		return domain.ClipProgressResponse{}, err
	}
	interrupt := s.interruptReason()
	s.mu.Lock()
	defer s.mu.Unlock()
	j, _ := s.findLocked(jobID)
	if j == nil {
		return domain.ClipProgressResponse{}, domain.ErrClipNotFound
	}
	if j.State != domain.ClipStateRunning || j.claim != claim || claim == "" {
		return domain.ClipProgressResponse{Abort: true}, nil
	}
	if interrupt != "" {
		s.abandonLocked(ctx, j, interrupt)
		return domain.ClipProgressResponse{Abort: true}, nil
	}
	j.progress, j.lastBeat = min(max(progress, 0), 1), s.deps.now()
	return domain.ClipProgressResponse{}, nil
}

// abandonLocked reprend un rendu en cours : le clip repart en tête de file (la partie, la construction 3D, le silence de la
// page). Il ne
// compte pas comme une tentative ratée ; s.mu est tenu.
func (s *Service) abandonLocked(ctx context.Context, j *job, why string) {
	s.requeueHeadLocked(j)
	s.persistLocked(ctx)
	observability.IncCounter(MetricAbandoned)
	slog.InfoContext(ctx, "clips: rendu abandonné, clip remis en tête de file", "id", j.ID, "match_id", j.MatchID, "why", why)
}

// Fail clôt le clip en échec à la demande de la page de rendu. Le détail va au journal, jamais au client.
func (s *Service) Fail(ctx context.Context, jobID, claim, code, detail string) error {
	if err := s.requireBound(); err != nil {
		return err
	}
	s.mu.Lock()
	j, _ := s.findLocked(jobID)
	if j == nil {
		s.mu.Unlock()
		return domain.ErrClipNotFound
	}
	if j.State != domain.ClipStateRunning || j.claim != claim || claim == "" {
		s.mu.Unlock()
		return domain.ErrClipClaimLost
	}
	s.finishLocked(ctx, j, domain.ClipStateFailed, domain.ClipReasonRenderFailed)
	s.mu.Unlock()
	if len(detail) > maxFailureDetail {
		detail = detail[:maxFailureDetail]
	}
	observability.IncCounter(MetricFailed)
	slog.ErrorContext(ctx, "clips: rendu en échec", "id", jobID, "code", strings.TrimSpace(code), "detail", detail)
	return nil
}

// supervise surveille le rendu en cours jusqu'à l'arrêt : une partie ou une construction 3D qui démarre l'abandonne, une page muette depuis
// trop longtemps le fait reprendre. Elle est la tâche de fond de la file (profil desktop).
func (s *Service) supervise(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-time.After(s.deps.every()):
		}
		s.Supervise(ctx)
	}
}

// Supervise fait UN pas de surveillance (la boucle l'appelle à chaque période ; les tests l'appellent à la main). Un clip en
// réception n'est jamais repris.
func (s *Service) Supervise(ctx context.Context) {
	interrupt := s.interruptReason()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.bound {
		return
	}
	for _, j := range s.jobs {
		if j.State != domain.ClipStateRunning {
			continue
		}
		if j.receiving {
			return // le MP4 arrive ou se range : ni partie, ni construction 3D, ni silence ne reprennent un clip en réception
		}
		switch {
		case interrupt != "":
			s.abandonLocked(ctx, j, interrupt)
		case s.deps.now().Sub(j.lastBeat) > s.deps.staleAfter():
			s.stalledLocked(ctx, j)
		}
		return // un seul rendu à la fois
	}
}

// stalledLocked reprend le rendu d'une page muette ; au-delà de [Deps.MaxAttempts] prises qui calent, le clip échoue.
func (s *Service) stalledLocked(ctx context.Context, j *job) {
	j.Attempts++
	if j.Attempts >= s.deps.maxAttempts() {
		s.finishLocked(ctx, j, domain.ClipStateFailed, domain.ClipReasonRenderStalled)
		observability.IncCounter(MetricFailed)
		slog.ErrorContext(ctx, "clips: rendu calé, clip en échec", "id", j.ID, "attempts", j.Attempts)
		return
	}
	s.requeueHeadLocked(j)
	s.persistLocked(ctx)
	observability.IncCounter(MetricAbandoned)
	slog.WarnContext(ctx, "clips: page de rendu muette, clip remis en tête de file", "id", j.ID, "attempts", j.Attempts)
}
