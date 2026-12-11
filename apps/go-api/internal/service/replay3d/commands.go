package replay3d

// commands.go — ce que les routes et la synchronisation demandent à la préparation 3D : l'état d'un match, la
// demande du joueur (qui passe devant), son annulation, la préparation automatique d'un match que la
// synchronisation vient d'enregistrer, l'état d'ensemble de l'onglet Jeux et la libération de la place.

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
)

var _ port.Replay3DControl = (*Service)(nil)

// acquire rend l'hôte ouvert et le relâchement à appeler quand la requête a fini : la fermeture de la scène attend
// les requêtes en cours. Faux : aucune scène n'est ouverte.
func (s *Service) acquire() (*hosted, func(), bool) {
	s.rw.RLock()
	h := s.cur
	if h != nil {
		h.inflight.Add(1)
	}
	s.rw.RUnlock()
	if h == nil {
		return nil, func() {}, false
	}
	return h, h.inflight.Done, true
}

// resolve lit le match au registre pour une demande du joueur : il doit exister, son mode se rejouer, et son
// rejeu 2D être rangé (la 3D le suppose).
func (s *Service) resolve(ctx context.Context, ref port.Replay3DRef) (matchInfo, error) {
	if s.cfg.Prep.MatchInfo == nil {
		return matchInfo{}, domain.ErrReplay3DUnavailable
	}
	info, err := s.cfg.Prep.MatchInfo(ctx, ref.TitleSlug, ref.MatchID)
	if err != nil {
		return matchInfo{}, err
	}
	if !info.Known || info.UnmanagedMode {
		return matchInfo{}, domain.ErrReplay3DUnknownMatch
	}
	return info, nil
}

// MatchState rend l'état du match aux deux qualités ; sans scène ouverte, les deux sont indisponibles.
func (s *Service) MatchState(ctx context.Context, ref port.Replay3DRef) (domain.Replay3DMatchState, error) {
	info, err := s.resolve(ctx, ref)
	if err != nil {
		return domain.Replay3DMatchState{}, err
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return s.sceneAbsentMatch(ctx), nil
	}
	return s.matchState(ctx, h, info, ref.TitleSlug), nil
}

// sceneAbsentMatch : l'état d'un match quand aucune scène n'est ouverte : « starting » tant que le démarrage du serveur ouvre
// celle que le réglage veut, « unavailable » sinon.
func (s *Service) sceneAbsentMatch(ctx context.Context) domain.Replay3DMatchState {
	loc := i18n.FromContext(ctx)
	st := domain.Replay3DQualityState{State: domain.Replay3DBuildUnavailable, Message: i18n.Msg(loc, "replay3d.unavailable", nil)}
	if s.Starting() {
		st = domain.Replay3DQualityState{State: domain.Replay3DBuildStarting, Message: i18n.Msg(loc, "replay3d.starting", nil)}
	}
	return domain.Replay3DMatchState{Standard: st, High: st}
}

// Prepare met la demande du joueur devant la file. La garde d'espace s'applique tout de suite : un refus est l'état
// `no_space` rendu à la page, la demande n'entre pas en file.
func (s *Service) Prepare(ctx context.Context, ref port.Replay3DRef, quality string) (domain.Replay3DMatchState, error) {
	if !validQuality(quality) {
		return domain.Replay3DMatchState{}, domain.ErrReplay3DInvalidQuality
	}
	info, err := s.resolve(ctx, ref)
	if err != nil {
		return domain.Replay3DMatchState{}, err
	}
	if !info.ArtifactPresent {
		return domain.Replay3DMatchState{}, domain.ErrReplay3DNoReplay
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DMatchState{}, domain.ErrReplay3DUnavailable
	}
	it := queueItem{TitleSlug: ref.TitleSlug, MatchID: info.FullID, XUID: ref.XUID, Quality: quality, Requested: true, EnqueuedAt: s.now()}
	if h.scene.Status(info.FullID, quality).State == domain.Replay3DBuildReady && !h.registrationStale(info.FullID) {
		s.markOpened(ctx, h, ref.TitleSlug, info.FullID) // déjà prêt : rien à construire, le rejeu s'ouvre
		return s.matchState(ctx, h, info, ref.TitleSlug), nil
	}
	if d, checked := s.spaceDecision(ctx, h, quality); checked && !d.Allowed {
		h.noteRun(ctx, it, indexQuality{State: indexNoSpace, MissingBytes: d.MissingBytes}, runInfo{match: info})
		observability.IncCounter(MetricNoSpace)
		slog.WarnContext(ctx, "replay3d: place insuffisante, demande refusée",
			"match_id", it.MatchID, "quality", quality, "missing_bytes", d.MissingBytes)
		return s.matchState(ctx, h, info, ref.TitleSlug), nil
	}
	s.markOpened(ctx, h, ref.TitleSlug, info.FullID)
	h.noteRun(ctx, it, indexQuality{}, runInfo{match: info})
	h.enqueue(ctx, it)
	slog.InfoContext(ctx, "replay3d: demande du joueur en file", "match_id", it.MatchID, "quality", quality)
	return s.matchState(ctx, h, info, ref.TitleSlug), nil
}

// enqueue met une demande en file. Une demande du même match et de la même qualité déjà là devient, au besoin,
// une demande du joueur (elle passe devant) ; celle qu'on traite déjà ne se double pas.
func (h *hosted) enqueue(ctx context.Context, it queueItem) {
	h.mu.Lock()
	switch {
	case h.active != nil && h.active.item.key() == it.key() && !h.active.cancelled:
		// déjà en cours ; une demande annulée, elle, ne l'absorbe pas
	case h.promoteLocked(it):
	default:
		h.seq++
		it.Seq = h.seq
		h.items = append(h.items, it)
	}
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	observability.IncCounter(MetricQueued)
	h.kick()
}

// promoteLocked fait de la demande du même match et de la même qualité, si elle attend, une demande du joueur.
func (h *hosted) promoteLocked(it queueItem) bool {
	i := slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == it.key() })
	if i < 0 {
		return false
	}
	if it.Requested && !h.items[i].Requested {
		h.seq++
		h.items[i].Requested, h.items[i].Seq = true, h.seq
		h.items[i].XUID = it.XUID
	}
	if it.Requested {
		h.items[i].NotBefore, h.items[i].FilmRetries = time.Time{}, 0 // « Réessayer » n'attend pas le délai de reprise du film et repart d'un budget entier
	}
	return true
}

// Cancel retire la demande de la file ; celle qu'on traite est annulée dans la scène, qui l'arrête à son
// prochain point de contrôle. Annuler ce qui n'est pas en file demande quand même la scène : un reste d'une
// construction lancée avant un redémarrage s'arrête.
func (s *Service) Cancel(ctx context.Context, ref port.Replay3DRef, quality string) (domain.Replay3DMatchState, error) {
	if !validQuality(quality) {
		return domain.Replay3DMatchState{}, domain.ErrReplay3DInvalidQuality
	}
	info, err := s.resolve(ctx, ref)
	if err != nil {
		return domain.Replay3DMatchState{}, err
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DMatchState{}, domain.ErrReplay3DUnavailable
	}
	it := queueItem{TitleSlug: ref.TitleSlug, MatchID: info.FullID, Quality: quality}
	h.mu.Lock()
	queued := len(h.items)
	h.items = slices.DeleteFunc(h.items, func(q queueItem) bool { return q.key() == it.key() })
	removed := len(h.items) != queued
	if h.active != nil && h.active.item.key() == it.key() {
		h.active.cancelled, removed = true, true
	}
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	st := h.scene.Cancel(info.FullID, quality)
	slog.InfoContext(ctx, "replay3d: préparation annulée par le joueur", "match_id", it.MatchID, "quality", quality, "scene_state", st.State)
	// Une annulation qui ne trouve rien à annuler n'écrit rien : elle écraserait l'état final (prêt, échec) de l'index.
	if removed && !h.isActive(it.key()) {
		h.noteQuality(ctx, it, indexQuality{State: indexCancelled})
	}
	return s.matchState(ctx, h, info, ref.TitleSlug), nil
}

func (h *hosted) isActive(key string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.active != nil && h.active.item.key() == key
}

// EnqueueAuto met en file la préparation automatique (Standard) des matchs que la synchronisation du joueur xuid
// vient d'enregistrer. Rien quand aucune scène n'est ouverte, quand le titre n'a pas la capacité, ou pour un match
// déjà prêt ou déjà en file. La file garde les [replay3dqueue.DefaultMaxAuto] plus récents : les autres sortent et
// se préparent à l'ouverture. Aucune écriture en base, aucune lecture du registre : l'ordre se règle plus tard,
// hors de la synchronisation. Ne bloque ni n'échoue la synchronisation.
func (s *Service) EnqueueAuto(ctx context.Context, titleSlug, xuid string, matchIDs []string) {
	if len(matchIDs) == 0 || !s.cfg.Prep.supports(titleSlug) {
		return
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return
	}
	added := 0
	now := s.now()
	h.mu.Lock()
	for _, id := range matchIDs {
		it := queueItem{TitleSlug: titleSlug, MatchID: id, XUID: xuid, Quality: domain.Replay3DQualityStandard, EnqueuedAt: now}
		if h.promoteBackgroundLocked(it) || h.knownLocked(it) {
			continue
		}
		h.seq++
		it.Seq = h.seq
		h.items = append(h.items, it)
		added++
	}
	dropped := h.trimAutoLocked(s.cfg.Prep.maxAuto())
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	for range added {
		observability.IncCounter(MetricQueued)
	}
	for range dropped {
		observability.IncCounter(MetricDropped)
	}
	slog.InfoContext(ctx, "replay3d: préparation automatique en file",
		"title_slug", titleSlug, "matches", len(matchIDs), "added", added, "dropped_over_cap", dropped)
	h.kick()
}

// promoteBackgroundLocked fait de la préparation de fond en attente du même match une préparation automatique de la
// synchronisation : elle passe devant le fond. Rend vrai quand il y en avait une.
func (h *hosted) promoteBackgroundLocked(it queueItem) bool {
	i := slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == it.key() && q.background() })
	if i < 0 {
		return false
	}
	h.items[i].Origin = ""
	return true
}

// knownLocked : le match est déjà prêt à cette qualité, en cours ou en file.
func (h *hosted) knownLocked(it queueItem) bool {
	if h.active != nil && h.active.item.key() == it.key() && !h.active.cancelled {
		return true
	}
	if slices.ContainsFunc(h.items, func(q queueItem) bool { return q.key() == it.key() }) {
		return true
	}
	m := h.index[it.MatchID]
	return m != nil && m.quality(it.Quality).State == indexReady
}

// trimAutoLocked retire de la file les préparations automatiques que la borne écarte et rend leur nombre.
func (h *hosted) trimAutoLocked(maxAuto int) int {
	drop := replay3dqueue.TrimAuto(rulesOf(h.items), maxAuto)
	if len(drop) == 0 {
		return 0
	}
	h.items = slices.DeleteFunc(h.items, func(q queueItem) bool { return slices.Contains(drop, q.key()) })
	return len(drop)
}

// DesktopState rend l'état d'ensemble pour l'onglet Jeux : le nombre de demandes en file, la place occupée, le plafond,
// l'espace libre, l'état des bibliothèques et le détail des tâches (jobs.go). Sans scène ouverte, seuls le plafond et
// l'espace du dossier par défaut se lisent.
func (s *Service) DesktopState(ctx context.Context) (domain.Replay3DDesktopState, error) {
	loc := i18n.FromContext(ctx)
	st := domain.Replay3DDesktopState{
		Libraries: domain.Replay3DLibrariesState{State: domain.Replay3DBuildUnavailable},
		Maps:      []domain.Replay3DMapEntry{},
		Queue:     []domain.Replay3DJobQueued{},
		Failures:  []domain.Replay3DJobFailed{},
		Recent:    []domain.Replay3DJobDone{},
		CapBytes:  s.capBytes(),
	}
	st.FormatNotice = s.formatNotice(loc)
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		st.FreeBytes = s.freeBytesOf(ctx, s.effectiveDir())
		return st, nil
	}
	st.FreeBytes = s.freeBytesOf(ctx, h.at.DataDir)
	st.Libraries = librariesState(loc, h.scene.LibrariesStatus())
	if missing := h.librariesMissing(); missing > 0 {
		st.Libraries = domain.Replay3DLibrariesState{
			State:   domain.Replay3DLibrariesNoSpace,
			Message: i18n.Msg(loc, "replay3d.libraries.no_space", i18n.Params{paramSize: sizeText(loc, missing)}),
		}
	}
	st.QueueLength = h.queueLength()
	s.fillJobs(ctx, h, &st)
	if u, known := s.measure(ctx, h, false); known {
		s.fillUsage(ctx, h, u, &st)
	}
	return st, nil
}

func (s *Service) freeBytesOf(ctx context.Context, dir string) int64 {
	if s.cfg.Prep.FreeBytes == nil || dir == "" {
		return 0
	}
	free, err := s.cfg.Prep.FreeBytes(dir)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: espace libre illisible", "data_dir", dir, "err", err)
		return 0
	}
	return free
}

// queueLength rend le nombre de demandes en file, la demande en cours comprise.
func (h *hosted) queueLength() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := len(h.items)
	if h.active != nil {
		n++
	}
	return n
}

// fillUsage range la place occupée et les cartes, la plus anciennement ouverte d'abord.
func (s *Service) fillUsage(ctx context.Context, h *hosted, u domain.Replay3DUsage, st *domain.Replay3DDesktopState) {
	st.LibrariesBytes = u.Libraries
	for _, m := range u.Maps {
		st.MapsBytes += m.Bytes
	}
	st.OverCapBytes = max(cappedBytes(u)-st.CapBytes, 0)
	order := replay3dcache.OldestFirst(s.mapEntries(ctx, h, u, ""))
	listed := make(map[string]bool, len(order))
	for _, key := range order {
		listed[key] = true
		st.Maps = append(st.Maps, domain.Replay3DMapEntry{MapKey: key})
	}
	for _, m := range u.Maps {
		if !listed[m.MapKey] {
			st.Maps = append(st.Maps, domain.Replay3DMapEntry{MapKey: m.MapKey})
		}
	}
}

// Purge libère de la place. Sans scène ouverte, rien ne se libère : [domain.ErrReplay3DUnavailable].
func (s *Service) Purge(ctx context.Context, req domain.Replay3DPurgeRequest) (domain.Replay3DPurgeResult, error) {
	req.MapKey, req.MatchID = strings.TrimSpace(req.MapKey), strings.TrimSpace(req.MatchID)
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DPurgeResult{}, domain.ErrReplay3DUnavailable
	}
	done2, err := s.purge(ctx, h, req)
	if err != nil {
		return domain.Replay3DPurgeResult{}, err
	}
	slog.InfoContext(ctx, "replay3d: place libérée à la demande du joueur", "freed_bytes", done2.freed, "removed_maps", done2.removed)
	return domain.Replay3DPurgeResult{Message: purgeMessage(ctx, done2), Satisfied: done2.missing == 0}, nil
}

// ConstructionRunning dit si la scène construit un rejeu 3D à cet instant : une demande a été donnée à la scène (étape
// `building`) et n'a pas fini. Une demande qui attend dans la file, ou qui attend son film absent, ne construit rien :
// elle ne compte pas. Sans scène ouverte : faux. Lecture seule, sans effet sur la file ; la file des clips la consulte
// (port [port.Replay3DConstructionState]).
func (s *Service) ConstructionRunning() bool {
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.active != nil && h.active.step == domain.Replay3DStepBuilding
}

// PendingCount rend le nombre de préparations 3D en cours ou en file : la demande en cours (sauf annulée) plus celles
// qui attendent, demandes du joueur et préparations automatiques confondues. Sans scène ouverte : zéro. Lecture seule ;
// l'état publié à la coquille de bureau la consulte.
func (s *Service) PendingCount() int {
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	n := len(h.items)
	if h.active != nil && !h.active.cancelled {
		n++
	}
	return n
}
