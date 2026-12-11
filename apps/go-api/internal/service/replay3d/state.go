package replay3d

// state.go — l'état d'un match et l'état d'ensemble de la préparation, tels que la page les lit. LevelUp pose
// seul le rang dans la file, l'étape, `no_space` et la raison d'un échec ; le pourcentage et les états de
// construction viennent de la scène. Le texte de la scène (`Status.Error`, en anglais) se journalise et ne
// s'affiche jamais : tout texte montré vient du catalogue `replay3d.*`, dans la langue de la requête.

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

type matchInfo = port.Replay3DMatchInfo

// isMapUnknown dit si l'échec d'enregistrement vient d'une carte que la scène ne reconnaît pas : l'hôte range
// ce refus (typé par la scène) sous `domain.ErrReplay3DMapUnknown`.
func isMapUnknown(err error) bool {
	return errors.Is(err, domain.ErrReplay3DMapUnknown)
}

// matchState rend l'état du match aux deux qualités.
func (s *Service) matchState(ctx context.Context, h *hosted, info matchInfo, titleSlug string) domain.Replay3DMatchState {
	st := domain.Replay3DMatchState{
		Standard: s.qualityState(ctx, h, info, titleSlug, domain.Replay3DQualityStandard),
		High:     s.qualityState(ctx, h, info, titleSlug, domain.Replay3DQualityHigh),
	}
	// La clé de la carte ne se lit que pour un match que la scène a construit : la mesure du dossier (brève en cache)
	// n'est pas payée à chaque relevé d'un match en file.
	if st.Standard.State == domain.Replay3DBuildReady || st.High.State == domain.Replay3DBuildReady {
		st.MapKey = s.mapKeyOfBuilt(ctx, h, info.FullID)
	}
	return st
}

// mapKeyOfBuilt rend la clé de la carte d'un match que la scène dit construit. La mesure en cache peut précéder la
// construction : si elle ne connaît pas le match, elle est refaite une fois, pour que le premier état « prêt » porte la
// clé (une clé qui arrive plus tard change l'identité de la carte d'une scène déjà ouverte).
func (s *Service) mapKeyOfBuilt(ctx context.Context, h *hosted, fullID string) string {
	u, ok := s.measure(ctx, h, false)
	if !ok {
		return ""
	}
	if key := mapKeyOf(u, fullID); key != "" {
		return key
	}
	if u, ok = s.measure(ctx, h, true); ok {
		return mapKeyOf(u, fullID)
	}
	return ""
}

// qualityState rend l'état d'un match à une qualité : la demande en cours, la file, puis la scène, puis ce que
// l'index a retenu d'un échec ou d'un refus d'espace.
func (s *Service) qualityState(ctx context.Context, h *hosted, info matchInfo, titleSlug, quality string) domain.Replay3DQualityState {
	loc := i18n.FromContext(ctx)
	key := queueItem{TitleSlug: titleSlug, MatchID: info.FullID, Quality: quality}.key()
	if st, ok := s.inFlight(h, key, info.FullID, quality, loc); ok {
		return st
	}
	if st, ok := s.waiting(h, key, loc); ok {
		return st
	}
	return s.settled(ctx, h, info.FullID, titleSlug, quality, loc)
}

// inFlight : la demande que la boucle traite en ce moment.
func (s *Service) inFlight(h *hosted, key, fullID, quality string, loc i18n.Locale) (domain.Replay3DQualityState, bool) {
	h.mu.Lock()
	var step string
	match := h.active != nil && h.active.item.key() == key
	if match {
		step = h.active.step
	}
	h.mu.Unlock()
	if !match {
		return domain.Replay3DQualityState{}, false
	}
	st := domain.Replay3DQualityState{State: domain.Replay3DBuildBuilding, Step: step}
	if step == domain.Replay3DStepBuilding {
		st.Progress = h.scene.Status(fullID, quality).Progress
	}
	st.Message = buildingMessage(loc, st)
	return st, true
}

// waiting : la demande qui attend dans la file. Une préparation automatique attend la fin de la partie.
func (s *Service) waiting(h *hosted, key string, loc i18n.Locale) (domain.Replay3DQualityState, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, r := range replay3dqueue.Order(rulesOf(h.items)) {
		if r.Key != key {
			continue
		}
		if it := h.items[slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == key })]; it.FilmRetries > 0 {
			return filmWaitingState(loc), true // le film n'est pas encore à l'archive : la reprise se fait seule
		}
		st := domain.Replay3DQualityState{State: domain.Replay3DBuildQueued, Position: i + 1}
		st.WaitingForGame = !r.Requested && !s.cfg.Prep.heavyAllowed()
		if st.WaitingForGame {
			st.Message = i18n.Msg(loc, "replay3d.waiting_for_game", nil)
		} else {
			st.Message = i18n.Msg(loc, "replay3d.queued", i18n.Params{"position": st.Position})
		}
		return st, true
	}
	return domain.Replay3DQualityState{}, false
}

// settled : le match n'est ni en cours ni en file ; la scène dit ce qui est construit, l'index ce qui a échoué.
func (s *Service) settled(ctx context.Context, h *hosted, fullID, titleSlug, quality string, loc i18n.Locale) domain.Replay3DQualityState {
	sc := h.scene.Status(fullID, quality)
	switch sc.State {
	case domain.Replay3DBuildReady:
		if h.registrationStale(fullID) { // la demande suivante l'enregistre de nouveau, la scène refait ce qui en dépend
			return domain.Replay3DQualityState{State: domain.Replay3DBuildOutdated, Message: i18n.Msg(loc, "replay3d.outdated", nil)}
		}
		s.markOpened(ctx, h, titleSlug, fullID)
		return domain.Replay3DQualityState{State: domain.Replay3DBuildReady, Progress: 1}
	case domain.Replay3DBuildBuilding, domain.Replay3DBuildQueued:
		st := domain.Replay3DQualityState{State: domain.Replay3DBuildBuilding, Step: domain.Replay3DStepBuilding, Progress: sc.Progress}
		st.Message = buildingMessage(loc, st)
		return st
	case domain.Replay3DBuildOutdated:
		return domain.Replay3DQualityState{State: domain.Replay3DBuildOutdated, Message: i18n.Msg(loc, "replay3d.outdated", nil)}
	case domain.Replay3DBuildUnavailable:
		return failedState(loc, domain.Replay3DReasonGameFilesMissing, false)
	}
	if sc.State == domain.Replay3DBuildFailed {
		slog.WarnContext(ctx, "replay3d: construction échouée dans la scène", "match_id", fullID, "quality", quality, "scene_error", sc.Error)
	}
	if sc.State == domain.Replay3DBuildAbsent {
		h.forgetStaleReady(ctx, fullID, quality)
	}
	return s.remembered(ctx, h, fullID, quality, sc.State == domain.Replay3DBuildFailed, loc)
}

// remembered rend ce que l'index a retenu du match : un échec, un refus d'espace, une annulation. Sans rien de tel,
// le match est absent. sceneFailed : la scène elle-même dit « échec » sans que l'index en sache la raison.
func (s *Service) remembered(ctx context.Context, h *hosted, fullID, quality string, sceneFailed bool, loc i18n.Locale) domain.Replay3DQualityState {
	h.mu.Lock()
	var rec indexQuality
	if m := h.index[fullID]; m != nil {
		rec = *m.quality(quality)
	}
	h.mu.Unlock()
	switch {
	case rec.State == indexFailed:
		return failedState(loc, rec.Reason, rec.Retryable)
	case rec.State == indexNoSpace:
		return s.noSpaceState(ctx, h, quality, loc)
	case rec.State == indexCancelled:
		return domain.Replay3DQualityState{State: domain.Replay3DBuildAbsent, Message: i18n.Msg(loc, "replay3d.cancelled", nil)}
	case sceneFailed:
		return failedState(loc, domain.Replay3DReasonBuildFailed, true)
	}
	return domain.Replay3DQualityState{State: domain.Replay3DBuildAbsent}
}

// noSpaceState rend un refus d'espace avec la place qui manque MAINTENANT : si le joueur a libéré de la place
// depuis, le match est de nouveau absent (et se demande).
func (s *Service) noSpaceState(ctx context.Context, h *hosted, quality string, loc i18n.Locale) domain.Replay3DQualityState {
	d, checked := s.spaceDecision(ctx, h, quality)
	if !checked || d.Allowed {
		return domain.Replay3DQualityState{State: domain.Replay3DBuildAbsent}
	}
	return noSpaceStateOf(loc, d.MissingBytes)
}

func noSpaceStateOf(loc i18n.Locale, missing int64) domain.Replay3DQualityState {
	return domain.Replay3DQualityState{
		State:   domain.Replay3DBuildNoSpace,
		Message: i18n.Msg(loc, "replay3d.no_space", i18n.Params{paramSize: sizeText(loc, missing)}),
	}
}

// failedState rend un échec avec son texte : trois causes définitives ou réessayables, un texte chacune.
func failedState(loc i18n.Locale, reason string, retryable bool) domain.Replay3DQualityState {
	st := domain.Replay3DQualityState{State: domain.Replay3DBuildFailed, Retryable: retryable}
	switch reason {
	case domain.Replay3DReasonMapUnknown:
		st.Message = i18n.Msg(loc, "replay3d.failed.map_unknown", nil)
	case domain.Replay3DReasonGameFilesMissing:
		st.Message = i18n.Msg(loc, "replay3d.failed.game_files_missing", nil)
	case domain.Replay3DReasonFilmMissing:
		st.Message = i18n.Msg(loc, "replay3d.failed.film_missing", nil)
	default:
		st.Message = i18n.Msg(loc, "replay3d.failed.retryable", nil)
	}
	return st
}

// filmWaitingState : la demande attend l'arrivée du film à l'archive et reprend seule. L'état est `failed`
// réessayable : la page offre « Réessayer », qui rend la main tout de suite, et dit que la préparation reprendra seule.
func filmWaitingState(loc i18n.Locale) domain.Replay3DQualityState {
	return domain.Replay3DQualityState{
		State: domain.Replay3DBuildFailed, Retryable: true,
		Message: i18n.Msg(loc, "replay3d.failed.film_missing", nil),
	}
}

// buildingMessage : « préparation des données » avant le premier pourcentage, le pourcentage ensuite.
func buildingMessage(loc i18n.Locale, st domain.Replay3DQualityState) string {
	if st.Step == domain.Replay3DStepRegistering {
		return i18n.Msg(loc, "replay3d.registering", nil)
	}
	return i18n.Msg(loc, "replay3d.building", i18n.Params{"percent": percent(st.Progress)})
}

func percent(progress float64) int {
	return int(min(max(progress, 0), 1) * 100)
}

// paramSize : la variable `{size}` des messages qui citent une taille (catalogue replay3d.*).
const paramSize = "size"

// sizeText écrit une taille en gigaoctets, une décimale arrondie au-dessus (ce qui manque ne se sous-estime pas),
// dans le format de la langue.
func sizeText(loc i18n.Locale, bytes int64) string {
	tenths := (max(bytes, 0)*10 + replay3dcache.EstimatedStandardBuildBytes - 1) / replay3dcache.EstimatedStandardBuildBytes
	return i18n.Msg(loc, "replay3d.size", i18n.Params{"whole": tenths / 10, "tenth": tenths % 10})
}

// purgeMessage dit ce que la libération a fait ; quand elle ne rend pas la place d'une construction, le texte le dit
// avec ce qu'il manque encore.
func purgeMessage(ctx context.Context, p purged) string {
	loc := i18n.FromContext(ctx)
	nothing := p.removed == 0 && p.freed == 0
	switch {
	case nothing && p.missing > 0:
		return i18n.Msg(loc, "replay3d.purge.nothing_short", i18n.Params{"missing": sizeText(loc, p.missing)})
	case nothing:
		return i18n.Msg(loc, "replay3d.purge.nothing", nil)
	case p.missing > 0:
		return i18n.Msg(loc, "replay3d.purge.short", i18n.Params{paramSize: sizeText(loc, p.freed), "missing": sizeText(loc, p.missing)})
	}
	return i18n.Msg(loc, "replay3d.purge.done", i18n.Params{paramSize: sizeText(loc, p.freed)})
}

// librariesState rend l'état des bibliothèques communes.
func librariesState(loc i18n.Locale, sc domain.Replay3DBuildStatus) domain.Replay3DLibrariesState {
	st := domain.Replay3DLibrariesState{State: sc.State}
	switch sc.State {
	case domain.Replay3DBuildBuilding, domain.Replay3DBuildQueued:
		st.State = domain.Replay3DLibrariesBuilding
		st.Message = i18n.Msg(loc, "replay3d.libraries.building", i18n.Params{"percent": percent(sc.Progress)})
	case domain.Replay3DBuildReady:
		st.Message = i18n.Msg(loc, "replay3d.libraries.ready", nil)
	case domain.Replay3DBuildFailed:
		if errors.Is(sc.Err, domain.ErrReplay3DGameNotFound) {
			st.Message = i18n.Msg(loc, "replay3d.libraries.game_not_found", nil)
		} else {
			st.Message = i18n.Msg(loc, "replay3d.libraries.failed", nil)
		}
	}
	return st
}
