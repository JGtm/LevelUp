package clips

// queue.go — le service : l'état de la file en mémoire, sa persistance, la liaison au serveur, la demande, l'annulation
// et le réglage du seuil. La prise d'un clip par la page de rendu est dans claim.go, le MP4 reçu dans receive.go, la
// lecture de l'état dans view.go.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
)

// Compteurs expvar de la file.
const (
	MetricQueued    = "clips_queued_total"
	MetricStarted   = "clips_render_started_total"
	MetricDone      = "clips_done_total"
	MetricFailed    = "clips_failed_total"
	MetricAbandoned = "clips_render_abandoned_total"
	MetricCancelled = "clips_cancelled_total"
)

// job : un clip de la file avec ce que le processus sait en plus du fichier.
type job struct {
	domain.ClipJob
	// claim : le jeton de la prise en cours ; vide hors du rendu.
	claim string
	// progress : l'avancement noté par la page ; lastBeat : la dernière fois que la page a donné signe de vie.
	progress float64
	lastBeat time.Time
	// receiving : le MP4 du clip est en cours de réception et de rangement (de l'arrivée du PUT à son résultat, quel qu'il
	// soit). La surveillance ne reprend pas un clip en réception ; un seul envoi à la fois. Jamais persisté.
	receiving bool
	// verify : le clip était « en cours » au fichier de la file (un arrêt a coupé son rendu) et la bibliothèque n'a pas
	// encore dit si son média y est déjà (voir [Service.verifyResumed]). Tant qu'il est posé, le clip ne se rend pas.
	// Jamais persisté.
	verify bool
	// labelsTried et momentTried : la carte du match, et l'instant du moment sur l'horloge du match, ont déjà été cherchés
	// dans ce processus (voir [Service.fillMissingInfo]). Jamais persistés.
	labelsTried, momentTried bool
}

// Service est la file des clips ; il implémente [port.ClipQueue]. Un seul rendu à la fois, jamais deux en parallèle.
type Service struct {
	mu   sync.Mutex
	deps Deps
	ctx  context.Context
	wg   *sync.WaitGroup
	// bound : Bind a été appelé. loaded : le fichier de la file a été lu (une fois par liaison).
	bound, loaded bool
	// jobs : le clip en cours (en tête, s'il existe) puis ceux qui attendent, dans l'ordre de la file.
	jobs []*job
	// done : les clips terminés, le plus récent d'abord. Les clips prêts y restent tous ; les échecs et les annulations
	// sont bornés par [maxDone].
	done []*job
	// warn : le seuil d'avertissement ; zéro = valeur par défaut.
	warn int64
	wake chan struct{}
}

var _ port.ClipQueue = (*Service)(nil)

// New crée un service non relié : chaque appel rend [domain.ErrClipUnavailable] jusqu'à [Service.Bind].
func New() *Service { return &Service{wake: make(chan struct{}, 1)} }

// Bind relie le service au serveur : ctx arrête la surveillance, wg la fait attendre avant la fermeture des bases.
func (s *Service) Bind(ctx context.Context, wg *sync.WaitGroup, deps Deps) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ctx, s.wg, s.deps, s.bound, s.loaded = ctx, wg, deps, true, false
	s.jobs, s.done = nil, nil
}

// Resume relit la file persistée à l'ouverture, remet en file le rendu que l'arrêt a interrompu (en tête, sans le
// compter comme un échec, après avoir vérifié que son média n'est pas déjà dans la bibliothèque) et lance la
// surveillance du rendu en cours. Sans liaison, ne fait rien.
func (s *Service) Resume() {
	s.mu.Lock()
	if !s.bound {
		s.mu.Unlock()
		return
	}
	s.loadLocked(s.ctx)
	ctx, wg := s.ctx, s.wg
	s.mu.Unlock()
	s.verifyResumed(ctx)
	wg.Add(1)
	go s.supervise(ctx, wg)
}

func (s *Service) requireBound() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.bound {
		return domain.ErrClipUnavailable
	}
	s.loadLocked(s.ctx)
	return nil
}

// loadLocked relit le fichier UNE fois par liaison ; s.mu est tenu. Un fichier illisible se journalise et laisse la
// file vide. Un clip « en cours » au fichier est un rendu qu'un arrêt a coupé : il repart en tête de file.
func (s *Service) loadLocked(ctx context.Context) {
	if s.loaded {
		return
	}
	s.loaded = true
	if s.deps.Store == nil {
		return
	}
	snap, err := s.deps.Store.Load(ctx)
	if err != nil {
		slog.WarnContext(ctx, "clips: file illisible, démarrage à vide", "err", err)
		return
	}
	s.warn = snap.WarnBytes
	resumed := 0
	for _, cj := range snap.Jobs {
		if cj.ID == "" || cj.TitleSlug == "" || cj.MatchID == "" {
			slog.WarnContext(ctx, "clips: demande persistée incomplète, écartée", "id", cj.ID, "match_id", cj.MatchID)
			continue
		}
		j := &job{ClipJob: cj}
		switch cj.State {
		case domain.ClipStateRunning:
			j.State, j.verify, resumed = domain.ClipStateQueued, true, resumed+1
			s.jobs = append(s.jobs, j)
		case domain.ClipStateQueued:
			s.jobs = append(s.jobs, j)
		default:
			s.done = append(s.done, j)
		}
	}
	if resumed > 0 || len(s.jobs) > 0 {
		slog.InfoContext(ctx, "clips: reprise de la file", "queued", len(s.jobs), "interrupted", resumed, "done", len(s.done))
	}
}

// persistLocked écrit la file ; s.mu est tenu (petit fichier). Un échec se journalise : la file mémoire reste juste,
// seule la reprise après arrêt en pâtit.
func (s *Service) persistLocked(ctx context.Context) {
	if s.deps.Store == nil {
		return
	}
	all := make([]domain.ClipJob, 0, len(s.jobs)+len(s.done))
	for _, j := range s.jobs {
		all = append(all, j.ClipJob)
	}
	for _, j := range s.done {
		all = append(all, j.ClipJob)
	}
	if err := s.deps.Store.Save(ctx, Snapshot{WarnBytes: s.warn, Jobs: all}); err != nil {
		slog.WarnContext(ctx, "clips: file non écrite, reprise après arrêt compromise", "jobs", len(all), "err", err)
	}
}

// findLocked cherche un clip de la file ou des terminés.
func (s *Service) findLocked(id string) (j *job, active bool) {
	for _, o := range s.jobs {
		if o.ID == id {
			return o, true
		}
	}
	for _, o := range s.done {
		if o.ID == id {
			return o, false
		}
	}
	return nil, false
}

// removeActiveLocked sort un clip de la file en cours / en attente.
func (s *Service) removeActiveLocked(j *job) {
	for i, o := range s.jobs {
		if o == j {
			s.jobs = append(s.jobs[:i], s.jobs[i+1:]...)
			return
		}
	}
}

// removeDoneLocked retire un clip des terminés (une nouvelle demande le remplace).
func (s *Service) removeDoneLocked(id string) {
	for i, o := range s.done {
		if o.ID == id {
			s.done = append(s.done[:i], s.done[i+1:]...)
			return
		}
	}
}

// finishLocked clôt un clip sur l'état donné : sortie de la file, tête des terminés, fichier réécrit.
func (s *Service) finishLocked(ctx context.Context, j *job, state, reason string) {
	s.removeActiveLocked(j)
	s.removeDoneLocked(j.ID)
	now := s.deps.now()
	j.State, j.Reason, j.FinishedAt, j.claim, j.progress = state, reason, &now, "", 0
	s.done = append([]*job{j}, s.done...)
	s.trimDoneLocked()
	s.persistLocked(ctx)
}

// trimDoneLocked borne les échecs et les annulations gardés à [maxDone] : les plus anciens sortent. Un clip prêt ne sort
// jamais : l'interface lit son état « prêt », et il est dans la Galerie ; s.mu est tenu.
func (s *Service) trimDoneLocked() {
	other := 0
	for _, j := range s.done {
		if j.State != domain.ClipStateReady {
			other++
		}
	}
	if other <= maxDone {
		return
	}
	drop := other - maxDone
	kept := make([]*job, 0, len(s.done)-drop)
	for i := len(s.done) - 1; i >= 0; i-- { // du plus ancien au plus récent
		if j := s.done[i]; j.State != domain.ClipStateReady && drop > 0 {
			drop--
			continue
		}
		kept = append(kept, s.done[i])
	}
	slices.Reverse(kept)
	s.done = kept
}

// requeueHeadLocked remet un rendu interrompu en tête de la file : la prise est perdue, la page le saura à sa
// prochaine progression.
func (s *Service) requeueHeadLocked(j *job) {
	s.removeActiveLocked(j)
	j.State, j.claim, j.progress = domain.ClipStateQueued, "", 0
	s.jobs = append([]*job{j}, s.jobs...)
}

// newClaim rend un jeton de prise.
func newClaim() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("clips: crypto/rand en echec: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

// Request met en file les clips des moments demandés.
func (s *Service) Request(ctx context.Context, call port.ClipRequestCall) ([]domain.ClipRequestResult, error) {
	if err := s.requireBound(); err != nil {
		return nil, err
	}
	if len(call.Items) == 0 || len(call.Items) > domain.ClipMaxRequestItems || call.TitleSlug == "" || call.PlayerSlug == "" {
		return nil, domain.ErrClipInvalid
	}
	out := make([]domain.ClipRequestResult, len(call.Items))
	for i, it := range call.Items {
		res, err := s.requestOne(ctx, call, it)
		if err != nil {
			return nil, err
		}
		out[i] = res
	}
	return out, nil
}

// requestOne traite UN moment : garde de participation, doublon, résolution du moment, mise en file. Une erreur
// rendue est celle d'un titre qui ne produit pas de temps forts ([games.ErrCapabilityNotSupported]) : elle vaut pour
// toute la demande.
func (s *Service) requestOne(ctx context.Context, call port.ClipRequestCall, it domain.ClipRequestItem) (domain.ClipRequestResult, error) {
	res := domain.ClipRequestResult{MatchID: it.MatchID, MomentID: it.MomentID}
	if code := s.refusal(ctx, call, it); code != "" {
		res.Error = code
		return res, nil
	}
	id := jobID(call.TitleSlug, it.MatchID, it.MomentID)
	if v, ok := s.activeView(ctx, id); ok {
		res.Job = &v
		return res, nil
	}
	known := s.doneJob(id)
	if known != nil && s.settledByLibrary(ctx, *known, &res) {
		return res, nil
	}
	cj, code, err := s.resolveJob(ctx, call, it, id)
	if err != nil || code != "" {
		res.Error = code
		return res, err
	}
	if (known == nil || known.XUID != cj.XUID) && s.settledByLibrary(ctx, cj, &res) {
		return res, nil
	}
	return s.enqueue(ctx, cj, res), nil
}

// refusal dit pourquoi un moment est refusé avant toute résolution (forme, participation) ; vide : il est accepté.
func (s *Service) refusal(ctx context.Context, call port.ClipRequestCall, it domain.ClipRequestItem) string {
	if !title.IsValidMatchID(it.MatchID) || !validMomentID(it.MomentID) {
		return domain.ClipErrorInvalid
	}
	if s.deps.Participated == nil || s.deps.ResolveMoment == nil {
		return domain.ClipErrorUnavailable
	}
	ok, err := s.deps.Participated(ctx, call.PlayerSlug, it.MatchID)
	if err != nil {
		slog.ErrorContext(ctx, "clips: participation au match illisible", "match_id", it.MatchID, "player", call.PlayerSlug, "err", err)
		return domain.ClipErrorUnavailable
	}
	if !ok {
		return domain.ClipErrorNotParticipant
	}
	return ""
}

// resolveJob résout le moment demandé depuis les temps forts et en fait le clip à mettre en file. Un refus rend son
// code ; l'erreur rendue est celle d'un titre sans temps forts ([games.ErrCapabilityNotSupported]).
func (s *Service) resolveJob(ctx context.Context, call port.ClipRequestCall, it domain.ClipRequestItem, id string) (domain.ClipJob, string, error) {
	m, err := s.deps.ResolveMoment(ctx, call.TitleSlug, call.PlayerSlug, it.MatchID, it.MomentID)
	switch {
	case errors.Is(err, games.ErrCapabilityNotSupported):
		return domain.ClipJob{}, "", err
	case errors.Is(err, domain.ErrClipMomentNotFound):
		return domain.ClipJob{}, domain.ClipErrorMomentNotFound, nil
	case err != nil:
		slog.ErrorContext(ctx, "clips: moment illisible", "match_id", it.MatchID, "moment_id", it.MomentID, "err", err)
		return domain.ClipJob{}, domain.ClipErrorUnavailable, nil
	case !validBounds(m.StartReplayMs, m.EndReplayMs) || m.XUID == "":
		return domain.ClipJob{}, domain.ClipErrorMomentNotFound, nil
	}
	return domain.ClipJob{
		ID: id, TitleSlug: call.TitleSlug, MatchID: it.MatchID, PlayerSlug: call.PlayerSlug, MomentID: it.MomentID,
		XUID: m.XUID, Kind: m.Kind, StartReplayMs: m.StartReplayMs, EndReplayMs: m.EndReplayMs, ActsMs: m.ActsMs, StartMatchMs: m.StartMatchMs,
		FPS: s.deps.fps(), State: domain.ClipStateQueued, RequestedAt: s.deps.now(),
	}, "", nil
}

// insertAtLocked range le clip dans la file et rend son rang (1 = premier). Les clips d'un même match se rendent à la
// suite, pour que la scène du match ne s'ouvre qu'une fois (D-9) : il se range derrière le dernier clip de son match
// (celui qui rend compris), sinon en queue.
func (s *Service) insertAtLocked(j *job) int {
	at := len(s.jobs)
	for i := len(s.jobs) - 1; i >= 0; i-- {
		if o := s.jobs[i]; o.TitleSlug == j.TitleSlug && title.FilmShortMatchID(o.MatchID) == title.FilmShortMatchID(j.MatchID) {
			at = i + 1
			break
		}
	}
	s.jobs = slices.Insert(s.jobs, at, j)
	return at + 1
}

// enqueue ajoute la demande à la file, sauf si une demande identique est entrée entre-temps.
func (s *Service) enqueue(ctx context.Context, cj domain.ClipJob, res domain.ClipRequestResult) domain.ClipRequestResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j, active := s.findLocked(cj.ID); j != nil && active {
		v := s.viewLocked(ctx, j, "")
		res.Job = &v
		return res
	}
	s.removeDoneLocked(cj.ID)
	j := &job{ClipJob: cj, momentTried: true} // le moment vient d'être lu : son instant du match est celui de cj
	pos := s.insertAtLocked(j)
	s.persistLocked(ctx)
	observability.IncCounter(MetricQueued)
	slog.InfoContext(ctx, "clips: clip en file", "id", cj.ID, "title_slug", cj.TitleSlug, "match_id", cj.MatchID,
		"moment_id", cj.MomentID, "player", cj.PlayerSlug, "xuid", cj.XUID, "position", pos)
	v := s.viewLocked(ctx, j, "")
	res.Created, res.Job = true, &v
	return res
}

// Cancel retire un clip de la file ou abandonne son rendu en cours.
func (s *Service) Cancel(ctx context.Context, jobID string) (domain.ClipQueueState, error) {
	if err := s.requireBound(); err != nil {
		return domain.ClipQueueState{}, err
	}
	s.mu.Lock()
	j, active := s.findLocked(jobID)
	switch {
	case j == nil:
		s.mu.Unlock()
		return domain.ClipQueueState{}, domain.ErrClipNotFound
	case !active:
		s.mu.Unlock()
		return domain.ClipQueueState{}, domain.ErrClipNotCancellable
	}
	wasRunning := j.State == domain.ClipStateRunning
	s.finishLocked(ctx, j, domain.ClipStateCancelled, "")
	s.mu.Unlock()
	observability.IncCounter(MetricCancelled)
	slog.InfoContext(ctx, "clips: clip annulé", "id", jobID, "was_running", wasRunning)
	return s.State(ctx)
}

// SetWarnBytes règle le seuil d'avertissement du total occupé par les clips.
func (s *Service) SetWarnBytes(ctx context.Context, bytes int64) (domain.ClipQueueState, error) {
	if err := s.requireBound(); err != nil {
		return domain.ClipQueueState{}, err
	}
	if bytes <= 0 {
		return domain.ClipQueueState{}, domain.ErrClipInvalid
	}
	s.mu.Lock()
	s.warn = bytes
	s.persistLocked(ctx)
	s.mu.Unlock()
	slog.InfoContext(ctx, "clips: seuil d'avertissement réglé", "warn_bytes", bytes)
	return s.State(ctx)
}
