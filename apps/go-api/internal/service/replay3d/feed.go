package replay3d

// feed.go — la boucle qui donne les matchs à la scène UN PAR UN : la file de LevelUp (borne, ordre, pause pendant
// une partie, reprise après arrêt) est la seule file qui décide ; la scène n'a qu'un match à la fois, ce qui est le
// seul moyen de tenir l'ordre « les plus récents d'abord » et la pause.
//
// Pour chaque demande, dans l'ordre : lecture du match au registre, garde d'espace libre, premier morceau du film
// lu à l'archive des films, causes des frags rangées depuis les faits, enregistrement auprès de la scène (jeton du
// joueur de la demande), mise en construction, puis attente de l'issue. Aucune écriture en base : la file et
// l'index sont des fichiers du dossier des fichiers 3D (ledger.go). Un échec se journalise et se compte, il ne
// touche ni la synchronisation ni la file des suivants.

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
)

// Compteurs expvar de la préparation.
const (
	MetricQueued    = "replay3d_queued_total"
	MetricDropped   = "replay3d_dropped_total"
	MetricReady     = "replay3d_ready_total"
	MetricFailed    = "replay3d_failed_total"
	MetricNoSpace   = "replay3d_no_space_total"
	MetricCancelled = "replay3d_cancelled_total"
	// MetricFilmRetried compte les demandes remises en file parce que le film du match n'était pas encore à l'archive.
	MetricFilmRetried = "replay3d_film_retried_total"
	MetricEvicted     = "replay3d_evicted_maps_total"
	// MetricEvictRefused compte les cartes que la scène a refusé de retirer parce qu'un autre processus les construit.
	MetricEvictRefused = "replay3d_evict_refused_total"
)

// Issues d'une demande qui ne s'inscrivent pas à l'index.
const (
	// outcomeDropped : la demande ne peut pas se servir (match inconnu du registre, mode non géré) ; elle est close
	// sans rien noter.
	outcomeDropped = "dropped"
	// outcomeInterrupted : l'arrêt du service coupe la demande ; elle reste au fichier et reprend à l'ouverture suivante.
	outcomeInterrupted = "interrupted"
	// outcomeFilmWait : le film du match n'est pas encore à l'archive ; la demande se remet en file pour plus tard
	// (requeueForFilm), jusqu'à la borne des reprises.
	outcomeFilmWait = "film_wait"
)

// activeItem est la demande que la boucle traite.
type activeItem struct {
	item queueItem
	// step : domain.Replay3DStepRegistering puis domain.Replay3DStepBuilding.
	step string
	// cancelled : le joueur a annulé la demande en cours.
	cancelled bool
	// started est le début de la préparation ; info ce que le registre dit du match, une fois lu.
	started time.Time
	info    matchInfo
}

// outcome est l'issue d'une demande.
type outcome struct {
	state     string
	reason    string
	retryable bool
	missing   int64
}

func failed(reason string, retryable bool) outcome {
	return outcome{state: indexFailed, reason: reason, retryable: retryable}
}

// feed est la boucle de l'hôte h, jusqu'à l'annulation de ctx.
func (s *Service) feed(ctx context.Context, h *hosted) {
	defer close(h.done)
	// Le redatage de la carte affichée ne dépend pas de la file : il tourne pendant les préparations aussi.
	var refresh sync.WaitGroup
	refresh.Add(1)
	go func() {
		defer refresh.Done()
		s.refreshLoop(ctx, h)
	}()
	defer refresh.Wait()
	s.dropReadyWithoutFiles(ctx, h)
	for ctx.Err() == nil {
		if s.formatSuperseded(ctx, h) {
			// Un autre serveur a posé un format plus récent dans ce dossier : rien ne s'y construit, le service
			// referme cet hôte et rouvre la scène sur le dossier par défaut ; la file reste intacte.
			s.refold(ctx, h)
			s.pause(ctx)
			continue
		}
		if h.takeCatchUp() {
			s.fillSameMap(ctx, h, mapRef{})
		}
		it, ok := s.claim(ctx, h)
		if !ok {
			s.idle(ctx, h)
			continue
		}
		s.process(ctx, h, it)
	}
}

// idle attend un réveil (nouvelle demande), la prochaine relève, ou l'arrêt.
func (s *Service) idle(ctx context.Context, h *hosted) {
	h.flushIndex(ctx)
	s.retryLibraries(ctx, h)
	select {
	case <-ctx.Done():
	case <-h.wake:
	case <-time.After(s.cfg.Prep.pollEvery()):
	}
}

// pause attend la prochaine passe (ou l'arrêt) sans rien relever : le tour de la boucle où elle ne doit pas construire.
func (s *Service) pause(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(s.cfg.Prep.pollEvery()):
	}
}

func (h *hosted) kick() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

// claim prend la demande suivante selon [replay3dqueue.Order] : les demandes du joueur d'abord, puis les
// préparations automatiques, le match le plus récent d'abord. Pendant une partie, aucune préparation automatique
// ne démarre ; une demande du joueur passe. Pendant le téléchargement du jeu, seul un match déjà construit passe.
func (s *Service) claim(ctx context.Context, h *hosted) (queueItem, bool) {
	s.resolveEndedAt(ctx, h)
	gameFree := s.cfg.Prep.heavyAllowed()
	hold := s.downloadHold(h)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != nil || len(h.items) == 0 {
		return queueItem{}, false
	}
	for _, r := range replay3dqueue.Order(rulesOf(h.items)) {
		i := slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == r.Key })
		it := h.items[i]
		if hold.holds(r.Key) || (!it.Requested && !gameFree) {
			continue
		}
		if !it.NotBefore.IsZero() && s.now().Before(it.NotBefore) {
			continue // attend l'arrivée du film : prochaine reprise plus tard
		}
		h.items = slices.Delete(h.items, i, i+1)
		h.active = &activeItem{item: it, step: domain.Replay3DStepRegistering, started: s.now()}
		return it, true
	}
	return queueItem{}, false
}

func rulesOf(items []queueItem) []replay3dqueue.Item {
	out := make([]replay3dqueue.Item, len(items))
	for i, it := range items {
		out[i] = it.rule()
	}
	return out
}

// resolveEndedAt lit au registre la fin des matchs automatiques en attente qui n'en ont pas encore : elle
// remplace la date d'entrée en file, qui ordonne la demande tant que la fin du match est inconnue. Une lecture qui
// échoue, ou un registre sans date, laisse la date d'entrée : jamais l'instant présent, jamais une date nulle. La
// lecture ne se refait pas dans ce processus. Une annulation du contexte (fermeture) n'écrit rien. Hors de la
// synchronisation : la boucle seule lit.
func (s *Service) resolveEndedAt(ctx context.Context, h *hosted) {
	if s.cfg.Prep.MatchInfo == nil {
		return
	}
	h.mu.Lock()
	var todo []queueItem
	for _, it := range h.items {
		if !it.Requested && it.EndedAt.IsZero() && !h.endedTried[it.key()] {
			todo = append(todo, it)
		}
	}
	h.mu.Unlock()
	for _, it := range todo {
		info, err := s.cfg.Prep.MatchInfo(ctx, it.TitleSlug, it.MatchID)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.WarnContext(ctx, "replay3d: fin du match illisible, date d'entrée en file gardée",
				"title_slug", it.TitleSlug, "match_id", it.MatchID, "err", err)
		}
		h.mu.Lock()
		h.endedTried[it.key()] = true
		if err == nil && !info.EndedAt.IsZero() {
			for i := range h.items {
				if h.items[i].key() == it.key() {
					h.items[i].EndedAt = info.EndedAt
				}
			}
			h.persistQueueLocked(ctx)
		}
		h.mu.Unlock()
	}
}

// process traite une demande jusqu'à son issue, qu'il range à l'index, puis la clôt.
func (s *Service) process(ctx context.Context, h *hosted, it queueItem) {
	out := s.build(ctx, h, it)
	run := h.currentRun()
	if out.state == outcomeInterrupted {
		return // la demande reste la demande en cours : toute écriture de la file la garde jusqu'au redémarrage
	}
	if out.state == outcomeFilmWait {
		out = s.requeueForFilm(ctx, h, it)
		if out.state == outcomeFilmWait {
			return
		}
	}
	h.mu.Lock()
	h.active = nil
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	if out.state == indexReady {
		out = s.holdCap(ctx, h, it, out)
	}
	s.record(ctx, h, it, out, run)
	if out.state == indexReady && it.Quality == domain.Replay3DQualityStandard {
		s.fillSameMap(ctx, h, mapRef{title: it.TitleSlug, mapID: run.match.MapID})
	}
}

// requeueForFilm remet en file la demande dont le film n'est pas encore à l'archive, plus tard (délai croissant),
// et rend outcomeFilmWait. Passé la borne des reprises elle rend l'échec `film_missing`, que la page lit comme un
// échec réessayable à la main. Une demande que le joueur vient d'annuler ne se remet pas en file.
func (s *Service) requeueForFilm(ctx context.Context, h *hosted, it queueItem) outcome {
	retries := it.FilmRetries + 1
	h.mu.Lock()
	cancelled := h.active != nil && h.active.cancelled
	giveUp := retries > s.cfg.Prep.filmMaxRetries()
	if !cancelled && !giveUp {
		it.FilmRetries = retries
		it.NotBefore = s.now().Add(s.cfg.Prep.filmRetryDelay(retries))
		h.items = append(h.items, it)
	}
	h.active = nil
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	switch {
	case cancelled:
		return outcome{state: indexCancelled}
	case giveUp:
		slog.WarnContext(ctx, "replay3d: film toujours absent de l'archive, reprises épuisées",
			"title_slug", it.TitleSlug, "match_id", it.MatchID, "retries", it.FilmRetries)
		return failed(domain.Replay3DReasonFilmMissing, true)
	}
	observability.IncCounter(MetricFilmRetried)
	slog.InfoContext(ctx, "replay3d: film pas encore à l'archive, reprise plus tard",
		"title_slug", it.TitleSlug, "match_id", it.MatchID, "retry", retries, "not_before", it.NotBefore)
	return outcome{state: outcomeFilmWait}
}

// record range l'issue à l'index et la compte.
func (s *Service) record(ctx context.Context, h *hosted, it queueItem, out outcome, run runInfo) {
	attrs := []any{"title_slug", it.TitleSlug, "match_id", it.MatchID, "quality", it.Quality, "requested", it.Requested}
	switch out.state {
	case outcomeDropped:
		observability.IncCounter(MetricDropped)
		return
	case indexReady:
		observability.IncCounter(MetricReady)
		slog.InfoContext(ctx, "replay3d: rejeu 3D prêt", attrs...)
		h.noteRun(ctx, it, indexQuality{State: indexReady}, run)
		return
	case indexNoSpace:
		observability.IncCounter(MetricNoSpace)
		slog.WarnContext(ctx, "replay3d: place insuffisante, rejeu 3D non préparé", append(attrs, "missing_bytes", out.missing)...)
	case indexCancelled:
		observability.IncCounter(MetricCancelled)
		slog.InfoContext(ctx, "replay3d: préparation annulée", attrs...)
	default:
		observability.IncCounter(MetricFailed)
		slog.WarnContext(ctx, "replay3d: rejeu 3D non préparé", append(attrs, "reason", out.reason, "retryable", out.retryable)...)
	}
	h.noteRun(ctx, it, indexQuality{State: out.state, Reason: out.reason, Retryable: out.retryable, MissingBytes: out.missing}, run)
}

// build exécute les étapes d'une demande et rend son issue.
func (s *Service) build(ctx context.Context, h *hosted, it queueItem) outcome {
	cfg := s.cfg.Prep
	if it.background() && !s.backgroundAllowed(ctx, h, it) {
		return outcome{state: outcomeDropped}
	}
	if cfg.MatchInfo == nil || cfg.ReadChunk0 == nil {
		slog.ErrorContext(ctx, "replay3d: préparation non câblée, demande écartée", "match_id", it.MatchID)
		return outcome{state: outcomeDropped}
	}
	info, err := cfg.MatchInfo(ctx, it.TitleSlug, it.MatchID)
	if err != nil {
		if ctx.Err() != nil {
			return outcome{state: outcomeInterrupted}
		}
		slog.ErrorContext(ctx, "replay3d: match illisible au registre", "title_slug", it.TitleSlug, "match_id", it.MatchID, "err", err)
		return failed(domain.Replay3DReasonBuildFailed, true)
	}
	if !info.Known || info.UnmanagedMode {
		slog.InfoContext(ctx, "replay3d: match sans rejeu 3D possible, demande écartée",
			"title_slug", it.TitleSlug, "match_id", it.MatchID, "known", info.Known, "unmanaged_mode", info.UnmanagedMode)
		return outcome{state: outcomeDropped}
	}
	h.setActiveInfo(info)
	if d, checked := s.spaceDecision(ctx, h, it.Quality); checked && !d.Allowed {
		return outcome{state: indexNoSpace, missing: d.MissingBytes}
	}
	chunk0, err := cfg.ReadChunk0(it.TitleSlug, info.FullID)
	if err != nil {
		if errors.Is(err, domain.ErrReplay3DFilmMissing) {
			return outcome{state: outcomeFilmWait}
		}
		slog.ErrorContext(ctx, "replay3d: premier morceau du film illisible", "match_id", info.FullID, "err", err)
		return failed(domain.Replay3DReasonBuildFailed, true)
	}
	s.ensureKillCauses(ctx, info, it)
	if h.wasCancelled() {
		return outcome{state: indexCancelled}
	}
	return s.registerAndPrepare(ctx, h, it, info.FullID, domain.Replay3DMatch{ID: info.FullID, MapName: info.MapName, Chunk0: chunk0})
}

// ensureKillCauses range les causes des frags d'un rejeu déjà généré qui n'en a pas, depuis les faits rangés.
// Best-effort : sans elles le rejeu se prépare quand même.
func (s *Service) ensureKillCauses(ctx context.Context, info matchInfo, it queueItem) {
	if s.cfg.Prep.EnsureKillCauses == nil || !info.ArtifactPresent {
		return
	}
	if err := s.cfg.Prep.EnsureKillCauses(ctx, it.TitleSlug, info.FullID); err != nil {
		slog.WarnContext(ctx, "replay3d: causes des frags non rangées, rejeu préparé sans elles",
			"title_slug", it.TitleSlug, "match_id", info.FullID, "err", err)
	}
}

// registerAndPrepare enregistre le match auprès de la scène s'il ne l'est pas, ou s'il l'est sous une révision
// d'enregistrement plus ancienne, le met en construction et attend l'issue. Un match que l'index tient pour
// enregistré mais que la scène ne connaît plus (dossier vidé à la main) s'enregistre une fois de nouveau.
func (s *Service) registerAndPrepare(ctx context.Context, h *hosted, it queueItem, fullID string, m domain.Replay3DMatch) outcome {
	for attempt := range 2 {
		if !h.isRegistered(fullID) {
			if err := h.scene.Register(ctx, it.XUID, m); err != nil {
				return s.registerFailure(ctx, fullID, err)
			}
			h.markRegistered(ctx, it)
		} else if h.registrationStale(fullID) && !s.refreshRegistration(ctx, h, it, m) {
			return outcome{state: outcomeInterrupted}
		}
		if h.wasCancelled() {
			return outcome{state: indexCancelled}
		}
		h.setStep(domain.Replay3DStepBuilding)
		st := h.scene.StartBuild(fullID, it.Quality)
		if st.State != domain.Replay3DBuildAbsent || attempt == 1 {
			return s.await(ctx, h, it, fullID, st)
		}
		slog.WarnContext(ctx, "replay3d: match inconnu de la scène malgré l'index, nouvel enregistrement", "match_id", fullID)
		h.markUnregistered(ctx, fullID)
		h.setStep(domain.Replay3DStepRegistering)
	}
	return failed(domain.Replay3DReasonBuildFailed, true)
}

// registerFailure classe l'échec de l'enregistrement : un arrêt coupe la demande ; une carte que la scène ne
// reconnaît pas est définitive ; le reste (réseau, jeton) se réessaie.
func (s *Service) registerFailure(ctx context.Context, matchID string, err error) outcome {
	if ctx.Err() != nil {
		return outcome{state: outcomeInterrupted}
	}
	slog.ErrorContext(ctx, "replay3d: enregistrement du match auprès de la scène impossible", "match_id", matchID, "err", err)
	if isMapUnknown(err) {
		return failed(domain.Replay3DReasonMapUnknown, false)
	}
	return failed(domain.Replay3DReasonBuildFailed, true)
}

func (h *hosted) setStep(step string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != nil {
		h.active.step = step
	}
}

// await relit l'état de la construction jusqu'à son issue.
func (s *Service) await(ctx context.Context, h *hosted, it queueItem, fullID string, st domain.Replay3DBuildStatus) outcome {
	rebuilt := false
	for {
		switch st.State {
		case domain.Replay3DBuildReady:
			h.invalidateUsage() // la mesure en cache précède cette construction
			return outcome{state: indexReady}
		case domain.Replay3DBuildUnavailable:
			return failed(domain.Replay3DReasonGameFilesMissing, false)
		case domain.Replay3DBuildFailed:
			slog.ErrorContext(ctx, "replay3d: construction échouée dans la scène", "match_id", fullID, "quality", it.Quality, "scene_error", st.Error)
			return failed(domain.Replay3DReasonBuildFailed, true)
		case domain.Replay3DBuildOutdated:
			if rebuilt {
				return failed(domain.Replay3DReasonBuildFailed, true)
			}
			rebuilt = true
			st = h.scene.StartBuild(fullID, it.Quality)
			continue
		case domain.Replay3DBuildAbsent:
			if h.wasCancelled() {
				return outcome{state: indexCancelled}
			}
			slog.ErrorContext(ctx, "replay3d: la scène ne tient plus la construction", "match_id", fullID, "scene_error", st.Error)
			return failed(domain.Replay3DReasonBuildFailed, true)
		}
		select {
		case <-ctx.Done():
			return outcome{state: outcomeInterrupted}
		case <-time.After(s.cfg.Prep.pollEvery()):
		}
		st = h.scene.Status(fullID, it.Quality)
	}
}

func (h *hosted) wasCancelled() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.active != nil && h.active.cancelled
}

// spaceDecision applique la garde d'espace libre à une construction de cette qualité. checked faux : l'espace libre
// n'a pas pu être lu (journalisé), la garde ne décide rien.
//
// Tant que les éléments communs sont refusés faute de place, la construction d'un match l'est aussi : la décision
// reprend leur manque, qui est le même disque.
func (s *Service) spaceDecision(ctx context.Context, h *hosted, quality string) (replay3dcache.SpaceDecision, bool) {
	if missing := h.librariesMissing(); missing > 0 {
		return replay3dcache.SpaceDecision{MissingBytes: missing}, true
	}
	return s.freeSpaceDecision(ctx, h, replay3dcache.EstimatedSize(quality == domain.Replay3DQualityHigh))
}

// freeSpaceDecision applique la garde d'espace libre à une construction de estimated octets. checked faux : l'espace
// libre n'a pas pu être lu (journalisé), la garde ne décide rien.
func (s *Service) freeSpaceDecision(ctx context.Context, h *hosted, estimated int64) (replay3dcache.SpaceDecision, bool) {
	if s.cfg.Prep.FreeBytes == nil {
		return replay3dcache.SpaceDecision{Allowed: true}, false
	}
	free, err := s.cfg.Prep.FreeBytes(h.at.DataDir)
	if err != nil {
		slog.WarnContext(ctx, "replay3d: espace libre illisible, garde non appliquée", "data_dir", h.at.DataDir, "err", err)
		return replay3dcache.SpaceDecision{Allowed: true}, false
	}
	return replay3dcache.CheckFreeSpace(free, estimated, s.cfg.Prep.minFree()), true
}

// currentRun rend le début et le match lu de la demande en cours, à lire avant qu'elle ne quitte la boucle.
func (h *hosted) currentRun() runInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active == nil {
		return runInfo{}
	}
	return runInfo{started: h.active.started, match: h.active.info}
}

// setActiveInfo range ce que le registre dit du match de la demande en cours, et le garde pour la page des tâches.
func (h *hosted) setActiveInfo(info matchInfo) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.active != nil {
		h.active.info = info
	}
	h.meta[info.FullID] = info
}
