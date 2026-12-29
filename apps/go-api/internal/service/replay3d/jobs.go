package replay3d

// jobs.go — la page « Tâches » de l'administration : le détail de la préparation (en cours, file ordonnée, échecs
// récents, derniers prêts) que l'état d'ensemble sert, et les commandes de cette page (passer devant, annuler,
// réessayer, effacer la liste des échecs). Les règles d'ordre sont celles de la file ([replay3dqueue.Order]) ; ce
// fichier ne décide rien de neuf, il montre ce que la boucle sait et lui passe les ordres du joueur.

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

const (
	// RecentFailuresMax borne la liste des échecs récents (et ce que « Tout réessayer » relance) ; RecentReadyMax
	// celle des derniers rejeux prêts.
	RecentFailuresMax = 50
	RecentReadyMax    = 20
	// metaReadsPerState borne les lectures du registre qu'une lecture de l'état d'ensemble fait pour nommer la carte et
	// le mode des demandes en file : le reste se lit aux relevés suivants, chaque match une seule fois par processus.
	metaReadsPerState = 5
)

// qualities liste les deux qualités, dans l'ordre où l'index les range.
var qualities = [...]string{domain.Replay3DQualityStandard, domain.Replay3DQualityHigh}

// settledRow est un échec ou un rejeu prêt tel que l'index le tient.
type settledRow struct {
	matchID string
	quality string
	match   *indexMatch
	rec     indexQuality
}

func (r settledRow) retryable() bool {
	return (r.rec.State == indexNoSpace || r.rec.Retryable) && r.rec.XUID != ""
}

func (r settledRow) key() string {
	return queueItem{TitleSlug: r.match.TitleSlug, MatchID: r.matchID, Quality: r.quality}.key()
}

// fillJobs range dans l'état d'ensemble la demande en cours, la file, les échecs récents et les derniers prêts.
func (s *Service) fillJobs(ctx context.Context, h *hosted, st *domain.Replay3DDesktopState) {
	loc := i18n.FromContext(ctx)
	s.readMissingMeta(ctx, h)
	gameFree := s.cfg.Prep.heavyAllowed()
	hold := s.downloadHold(h)
	h.mu.Lock()
	var active activeItem
	if h.active != nil && !h.active.cancelled {
		active = *h.active
		st.Active = h.jobActiveLocked(active, loc)
	}
	st.Queue = h.jobQueueLocked(loc, gameFree, hold)
	failures, ready := h.settledRowsLocked()
	st.FailuresTotal, st.ReadyTotal = len(failures), len(ready)
	for _, r := range failures[:min(len(failures), RecentFailuresMax)] {
		st.Failures = append(st.Failures, h.jobFailedLocked(r, loc))
	}
	for _, r := range ready[:min(len(ready), RecentReadyMax)] {
		st.Recent = append(st.Recent, domain.Replay3DJobDone{
			Match: h.jobMatchLocked(loc, r.match.TitleSlug, r.matchID, r.rec.XUID, nil), Quality: r.quality,
			FinishedAt: r.rec.At, DurationMS: r.rec.DurationMS,
		})
	}
	h.mu.Unlock()
	if st.Active != nil && active.step == domain.Replay3DStepBuilding {
		st.Active.Progress = h.scene.Status(active.item.MatchID, active.item.Quality).Progress
		st.Active.Message = buildingMessage(loc, domain.Replay3DQualityState{Step: active.step, Progress: st.Active.Progress})
	}
}

// jobMatchLocked rend le match d'un travail : la carte et le mode dans la langue loc, tels que le registre les a dits
// (lus pour la page, ou notés à l'index avec l'issue), puis la date de fin portée par la demande. xuid est le joueur de
// la demande ou de l'issue. h.mu est tenu.
func (h *hosted) jobMatchLocked(loc i18n.Locale, titleSlug, matchID, xuid string, it *queueItem) domain.Replay3DJobMatch {
	m := domain.Replay3DJobMatch{TitleSlug: titleSlug, MatchID: matchID, XUID: xuid}
	var played time.Time
	if im := h.index[matchID]; im != nil {
		m.MapName, m.ModeName, played = im.MapNames.PickOptional(loc), im.ModeNames.PickOptional(loc), im.PlayedAt
	}
	if mi, ok := h.meta[matchID]; ok && mi.Known {
		m.MapName, m.ModeName, played = mi.MapLabels.PickOptional(loc), mi.ModeLabels.PickOptional(loc), mi.EndedAt
	}
	if it != nil && played.IsZero() {
		played = it.EndedAt
	}
	if !played.IsZero() {
		m.PlayedAt = &played
	}
	return m
}

// jobActiveLocked : la demande que la boucle traite. Le pourcentage et le texte de l'étape de construction se lisent à
// la scène, hors du verrou (fillJobs). h.mu est tenu.
func (h *hosted) jobActiveLocked(a activeItem, loc i18n.Locale) *domain.Replay3DJobActive {
	it := a.item
	st := domain.Replay3DQualityState{Step: a.step}
	return &domain.Replay3DJobActive{
		Match: h.jobMatchLocked(loc, it.TitleSlug, it.MatchID, it.XUID, &it), Quality: it.Quality, Step: a.step,
		StartedAt: a.started, Message: buildingMessage(loc, st),
	}
}

// jobQueueLocked : les demandes en file, dans l'ordre de traitement. h.mu est tenu.
func (h *hosted) jobQueueLocked(loc i18n.Locale, gameFree bool, hold downloadHold) []domain.Replay3DJobQueued {
	out := make([]domain.Replay3DJobQueued, 0, len(h.items))
	now := h.now()
	for i, r := range replay3dqueue.Order(rulesOf(h.items)) {
		it := h.items[slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == r.Key })]
		q := domain.Replay3DJobQueued{
			Position: i + 1, Match: h.jobMatchLocked(loc, it.TitleSlug, it.MatchID, it.XUID, &it), Quality: it.Quality, Requested: it.Requested,
		}
		switch {
		case hold.holds(r.Key):
			q.WaitingFor = domain.Replay3DWaitDownload
		case it.FilmRetries > 0 && it.NotBefore.After(now):
			// L'attente du film ne se montre que tant que la prochaine tentative est à venir : passée l'heure, la
			// demande est due et attend son tour comme les autres.
			q.WaitingFor, q.NextAttemptAt = domain.Replay3DWaitFilm, &it.NotBefore
		case !it.Requested && !gameFree:
			q.WaitingFor = domain.Replay3DWaitGame
		}
		out = append(out, q)
	}
	return out
}

// settledRowsLocked sépare ce que l'index tient en échecs (échec ou refus d'espace) et en rejeux prêts, les plus
// récents d'abord. Une demande en file ou en cours n'y figure pas. h.mu est tenu.
func (h *hosted) settledRowsLocked() (failures, ready []settledRow) {
	busy := map[string]bool{}
	for _, it := range h.items {
		busy[it.key()] = true
	}
	if h.active != nil {
		busy[h.active.item.key()] = true
	}
	for id, m := range h.index {
		for _, q := range qualities {
			r := settledRow{matchID: id, quality: q, match: m, rec: *m.quality(q)}
			if busy[r.key()] {
				continue
			}
			switch r.rec.State {
			case indexFailed, indexNoSpace:
				failures = append(failures, r)
			case indexReady:
				ready = append(ready, r)
			}
		}
	}
	for _, rows := range [][]settledRow{failures, ready} {
		slices.SortFunc(rows, func(a, b settledRow) int {
			if c := b.rec.At.Compare(a.rec.At); c != 0 {
				return c
			}
			return strings.Compare(a.matchID+"/"+a.quality, b.matchID+"/"+b.quality)
		})
	}
	return failures, ready
}

// jobFailedLocked : un échec avec sa cause en clair (les textes de l'état d'un match). h.mu est tenu.
func (h *hosted) jobFailedLocked(r settledRow, loc i18n.Locale) domain.Replay3DJobFailed {
	var st domain.Replay3DQualityState
	if r.rec.State == indexNoSpace {
		st = noSpaceStateOf(loc, r.rec.MissingBytes)
	} else {
		st = failedState(loc, r.rec.Reason, r.rec.Retryable)
	}
	return domain.Replay3DJobFailed{
		Match: h.jobMatchLocked(loc, r.match.TitleSlug, r.matchID, r.rec.XUID, nil), Quality: r.quality,
		Message: st.Message, Retryable: r.retryable(), FailedAt: r.rec.At,
	}
}

// readMissingMeta lit au registre la carte et le mode des demandes en file que la page n'a pas encore vues : au plus
// metaReadsPerState lectures par relevé, chaque match une seule fois par processus (une lecture en échec ne se refait
// pas : la ligne s'affiche sans carte).
func (s *Service) readMissingMeta(ctx context.Context, h *hosted) {
	if s.cfg.Prep.MatchInfo == nil {
		return
	}
	h.mu.Lock()
	var todo []queueItem
	pending := slices.Clone(h.items)
	if h.active != nil {
		pending = append([]queueItem{h.active.item}, pending...) // la préparation en cours se nomme avant la file
	}
	for _, it := range pending {
		if len(todo) == metaReadsPerState {
			break
		}
		if im := h.index[it.MatchID]; (im != nil && !im.MapNames.Empty()) || h.metaTried[it.MatchID] || slices.ContainsFunc(todo,
			func(q queueItem) bool { return q.MatchID == it.MatchID }) {
			continue
		}
		h.metaTried[it.MatchID] = true
		todo = append(todo, it)
	}
	h.mu.Unlock()
	for _, it := range todo {
		info, err := s.cfg.Prep.MatchInfo(ctx, it.TitleSlug, it.MatchID)
		if err != nil {
			slog.WarnContext(ctx, "replay3d: carte et mode du match illisibles pour la page des tâches",
				"title_slug", it.TitleSlug, "match_id", it.MatchID, "err", err)
			continue
		}
		if info.Known {
			h.mu.Lock()
			h.meta[it.MatchID] = info
			h.mu.Unlock()
		}
	}
}

// PromoteJob fait passer une demande de la file en tête : elle devient une demande du joueur, la première de celles
// qui attendent, et n'attend plus ni l'arrivée du film ni son délai de reprise. Rend l'état d'ensemble mis à jour.
func (s *Service) PromoteJob(ctx context.Context, ref domain.Replay3DJobRef) (domain.Replay3DDesktopState, error) {
	if !validQuality(ref.Quality) {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DInvalidQuality
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DUnavailable
	}
	key := queueItem{TitleSlug: ref.TitleSlug, MatchID: ref.MatchID, Quality: ref.Quality}.key()
	h.mu.Lock()
	i := slices.IndexFunc(h.items, func(q queueItem) bool { return q.key() == key })
	if i < 0 {
		h.mu.Unlock()
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DJobNotFound
	}
	front := h.seq
	for _, q := range h.items {
		if q.Requested {
			front = min(front, q.Seq)
		}
	}
	h.items[i].Requested, h.items[i].Seq = true, front-1
	h.items[i].NotBefore, h.items[i].FilmRetries = time.Time{}, 0
	h.persistQueueLocked(ctx)
	h.mu.Unlock()
	slog.InfoContext(ctx, "replay3d: demande passée en tête de file", "match_id", ref.MatchID, "quality", ref.Quality)
	h.kick()
	return s.DesktopState(ctx)
}

// CancelJob retire une demande de la file ou arrête sa construction, comme l'annulation d'un match depuis sa page.
func (s *Service) CancelJob(ctx context.Context, ref domain.Replay3DJobRef) (domain.Replay3DDesktopState, error) {
	if _, err := s.Cancel(ctx, port.Replay3DRef{TitleSlug: ref.TitleSlug, MatchID: ref.MatchID}, ref.Quality); err != nil {
		return domain.Replay3DDesktopState{}, err
	}
	return s.DesktopState(ctx)
}

// RetryFailed remet en file, comme une demande du joueur, les échecs récents réessayables (ceux que la liste montre
// et dont le joueur du match est connu), ou celui que job désigne. Un échec qui échoue encore à sa remise en file est
// journalisé et laissé à la liste.
func (s *Service) RetryFailed(ctx context.Context, job *domain.Replay3DJobRef) (domain.Replay3DDesktopState, error) {
	if job != nil && !validQuality(job.Quality) {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DInvalidQuality
	}
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DUnavailable
	}
	rows := h.retryableRows(job)
	if job != nil && len(rows) == 0 {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DJobNotFound
	}
	retried := 0
	for _, r := range rows {
		ref := port.Replay3DRef{TitleSlug: r.match.TitleSlug, MatchID: r.matchID, XUID: r.rec.XUID}
		if _, err := s.Prepare(ctx, ref, r.quality); err != nil {
			slog.WarnContext(ctx, "replay3d: échec non remis en file", "match_id", r.matchID, "quality", r.quality, "err", err)
			continue
		}
		retried++
	}
	slog.InfoContext(ctx, "replay3d: échecs remis en file à la demande du joueur", "retried", retried, "candidates", len(rows))
	return s.DesktopState(ctx)
}

// retryableRows rend les échecs récents réessayables, le plus récent d'abord ; avec job, celui-là seulement.
func (h *hosted) retryableRows(job *domain.Replay3DJobRef) []settledRow {
	h.mu.Lock()
	defer h.mu.Unlock()
	failures, _ := h.settledRowsLocked()
	var out []settledRow
	for _, r := range failures[:min(len(failures), RecentFailuresMax)] {
		if !r.retryable() {
			continue
		}
		if job != nil && (r.match.TitleSlug != job.TitleSlug || r.matchID != job.MatchID || r.quality != job.Quality) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// ClearFailures efface la liste des échecs récents : le match redevient « absent » (il se redemande depuis sa page).
// Les fichiers construits, les rejeux prêts et la file ne sont pas touchés.
func (s *Service) ClearFailures(ctx context.Context) (domain.Replay3DDesktopState, error) {
	h, done, ok := s.acquire()
	defer done()
	if !ok {
		return domain.Replay3DDesktopState{}, domain.ErrReplay3DUnavailable
	}
	cleared := 0
	h.mu.Lock()
	for _, m := range h.index {
		for _, q := range qualities {
			if rec := m.quality(q); rec.State == indexFailed || rec.State == indexNoSpace {
				*rec = indexQuality{}
				cleared++
			}
		}
	}
	if cleared > 0 {
		h.persistIndexLocked(ctx)
	}
	h.mu.Unlock()
	slog.InfoContext(ctx, "replay3d: liste des échecs effacée à la demande du joueur", "cleared", cleared)
	return s.DesktopState(ctx)
}
