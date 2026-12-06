package clips

// view.go — ce que les routes servent : l'état de la file avec ses textes dans la langue de la requête, et la réponse
// quand la page de rendu n'a rien à rendre maintenant.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// bytesPerGiB : octets d'un Gio, pour écrire une taille en « Go ».
const bytesPerGiB = 1 << 30

// State rend la file, la place occupée par les clips et l'espace libre. Lecture seule : aucune tâche n'est prise.
func (s *Service) State(ctx context.Context) (domain.ClipQueueState, error) {
	if err := s.requireBound(); err != nil {
		return domain.ClipQueueState{}, err
	}
	reason := s.blockReason()
	free, freeKnown := s.freeBytes(ctx)
	if reason == "" && freeKnown && free < domain.ClipMinFreeBytes {
		reason = domain.ClipWaitLowDisk
	}
	s.fillMissingInfo(ctx)
	usage := s.usage(ctx)
	loc := i18n.FromContext(ctx)

	s.mu.Lock()
	defer s.mu.Unlock()
	warn := s.warnLocked()
	st := domain.ClipQueueState{
		Jobs:      make([]domain.ClipJobView, 0, len(s.jobs)+len(s.done)),
		Block:     domain.ClipQueueBlock{Reason: reason, Message: blockMessage(loc, reason, free)},
		ClipCount: usage.Count, UsedBytes: usage.Bytes, WarnBytes: warn, OverWarn: usage.Bytes > warn,
	}
	if freeKnown {
		st.FreeBytes = free
	}
	if st.OverWarn {
		st.WarnMessage = i18n.Msg(loc, "clips.warn.size", i18n.Params{"used": sizeText(loc, usage.Bytes), "limit": sizeText(loc, warn)})
	}
	for _, j := range s.jobs {
		st.Jobs = append(st.Jobs, s.viewLocked(ctx, j, reason))
	}
	for _, j := range s.done {
		st.Jobs = append(st.Jobs, s.viewLocked(ctx, j, ""))
	}
	return st, nil
}

// Rendering dit si la page rend un clip en ce moment (un clip pris, pas encore terminé) et son avancement, de 0 à 1.
// Lecture seule et sans lecture de fichier : l'état publié à la coquille de bureau la consulte toutes les quelques
// secondes. Un service non relié n'a aucun rendu.
func (s *Service) Rendering() (bool, float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if j.State == domain.ClipStateRunning {
			return true, j.progress
		}
	}
	return false, 0
}

// usage lit le total des clips de la bibliothèque ; une panne se journalise et laisse zéro.
func (s *Service) usage(ctx context.Context) port.ClipUsage {
	if s.deps.Usage == nil {
		return port.ClipUsage{}
	}
	got, err := s.deps.Usage(ctx)
	if err != nil {
		slog.WarnContext(ctx, "clips: place occupée illisible", "err", err)
		return port.ClipUsage{}
	}
	return got
}

// warnLocked : le seuil d'avertissement courant ; s.mu est tenu.
func (s *Service) warnLocked() int64 {
	if s.warn > 0 {
		return s.warn
	}
	return domain.ClipDefaultWarnBytes
}

// viewLocked : un clip tel que la route le sert. blockReason : ce qui retient la file ; un clip `queued` devient alors
// `paused`. Vide pour un clip terminé ou quand l'appelant ne le connaît pas ; s.mu est tenu.
func (s *Service) viewLocked(ctx context.Context, j *job, blockReason string) domain.ClipJobView {
	loc := i18n.FromContext(ctx)
	v := domain.ClipJobView{
		ID: j.ID, TitleSlug: j.TitleSlug, MatchID: j.MatchID, PlayerSlug: j.PlayerSlug, MomentID: j.MomentID, XUID: j.XUID,
		StartReplayMs: j.StartReplayMs, EndReplayMs: j.EndReplayMs, FPS: j.FPS, State: j.State, Progress: j.progress,
		RequestedAt: j.RequestedAt, FinishedAt: j.FinishedAt, SizeBytes: j.SizeBytes,
		MapName: j.MapNames.PickOptional(loc), ModeName: j.ModeNames.PickOptional(loc),
		StartMatchMs: copyOf(j.StartMatchMs), PlayedAt: copyOf(j.PlayedAt),
	}
	switch j.State {
	case domain.ClipStateQueued:
		v.Position = s.positionLocked(j)
		if blockReason != "" {
			v.State = domain.ClipStatePaused
			v.Message = blockMessage(loc, blockReason, 0)
		}
	case domain.ClipStateFailed:
		v.Message = failMessage(loc, j.Reason)
	case domain.ClipStateReady:
		v.ThumbnailURL = domain.MediaFileURL(j.PlayerSlug, j.MediaThumbPath)
	}
	return v
}

// copyOf rend une copie de la valeur pointée (nil reste nil) : la vue servie ne partage rien avec la file.
func copyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// positionLocked : le rang d'un clip qui attend (1 = le suivant) ; 0 s'il n'attend pas.
func (s *Service) positionLocked(j *job) int {
	rank := 0
	for _, o := range s.jobs {
		if o.State == domain.ClipStateQueued {
			rank++
		}
		if o == j {
			return rank
		}
	}
	return 0
}

// waitResponse : la réponse de la page de rendu quand il n'y a rien à rendre maintenant.
func (s *Service) waitResponse(ctx context.Context, wait string) domain.ClipNextResponse {
	loc := i18n.FromContext(ctx)
	r := domain.ClipNextResponse{Wait: wait, RetryAfterS: retryAfterS}
	switch wait {
	case waitBusy, waitIdle:
	case domain.ClipWaitLowDisk:
		free, _ := s.freeBytes(ctx)
		r.Message = blockMessage(loc, wait, free)
	default:
		r.Message = blockMessage(loc, wait, 0)
	}
	return r
}

// blockMessage : le texte d'une cause qui retient la file ; vide pour une cause inconnue ou absente. free : l'espace
// libre lu, pour le message de place.
func blockMessage(loc i18n.Locale, reason string, free int64) string {
	switch reason {
	case domain.ClipWaitGame:
		return i18n.Msg(loc, "clips.wait.game", nil)
	case domain.ClipWaitReplayRegen:
		return i18n.Msg(loc, "clips.wait.replay_regen", nil)
	case domain.ClipWaitSync:
		return i18n.Msg(loc, "clips.wait.sync", nil)
	case domain.ClipWaitPreparation3D:
		return i18n.Msg(loc, "clips.wait.preparation_3d", nil)
	case domain.ClipWaitScene3DStarting:
		return i18n.Msg(loc, "clips.wait.scene_3d_starting", nil)
	case domain.ClipWaitLowDisk:
		return i18n.Msg(loc, "clips.wait.low_disk", i18n.Params{
			"free": sizeText(loc, free), "min": sizeText(loc, domain.ClipMinFreeBytes),
		})
	}
	return ""
}

// failMessage : le texte d'une raison d'échec.
func failMessage(loc i18n.Locale, reason string) string {
	switch reason {
	case domain.ClipReasonRenderStalled:
		return i18n.Msg(loc, "clips.fail.render_stalled", nil)
	case domain.ClipReasonMomentGone:
		return i18n.Msg(loc, "clips.fail.moment_gone", nil)
	case domain.ClipReasonPreparation3DFailed:
		return i18n.Msg(loc, "clips.fail.preparation_3d_failed", nil)
	case domain.ClipReasonStoreFailed:
		return i18n.Msg(loc, "clips.fail.store_failed", nil)
	}
	return i18n.Msg(loc, "clips.fail.render_failed", nil)
}

// sizeText écrit une taille en gibioctets, à un dixième près (arrondi au-dessus).
func sizeText(loc i18n.Locale, bytes int64) string {
	tenths := (max(bytes, 0)*10 + bytesPerGiB - 1) / bytesPerGiB
	return i18n.Msg(loc, "clips.size", i18n.Params{"whole": tenths / 10, "tenth": tenths % 10})
}
