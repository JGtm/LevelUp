package campaign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/analysis/temporal"
)

// service.go — orchestrateur des campagnes d'amélioration.
//
// Une instance Service prend une Repo (interface pour mockabilité) +
// SampleProvider (lecture des valeurs de la dimension pour calcul snapshot/courant).
//
// Les méthodes Start/Pause/Close/Abandon sont des transitions d'état pures
// (1 UPDATE SQL). Evaluate recompute LOWESS + MWU + heuristique R5.

// ErrNotFound — campagne inconnue.
var ErrNotFound = errors.New("campaign: not found")

// ErrInvalidStatus — transition d'état non autorisée (ex: Pause sur Completed).
var ErrInvalidStatus = errors.New("campaign: invalid status transition")

// ErrInvalidAxis — l'axe demandé n'est pas une des six dimensions du profil.
var ErrInvalidAxis = errors.New("campaign: invalid axis")

// ErrNoMeasure — la dimension demandée n'a aucune mesure pour ce joueur sur ce titre et ce périmètre (aucun match
// mesuré dans la fenêtre de départ) : un cap sur elle n'aurait ni point de départ ni évolution à suivre.
var ErrNoMeasure = errors.New("campaign: dimension without measure")

// ErrInvalidScope — le périmètre demandé n'est ni « all », ni « ranked », ni « social ».
var ErrInvalidScope = errors.New("campaign: invalid playlist group")

// Repo abstrait l'accès stats.duckdb (testabilité).
type Repo interface {
	Insert(ctx context.Context, c ImprovementCampaign) error
	GetByID(ctx context.Context, id string) (ImprovementCampaign, error)
	GetActive(ctx context.Context, userID, titleSlug string) (ImprovementCampaign, error)
	// ListEnded liste les campagnes closes (completed/abandoned) d'un joueur sur
	// un titre, les plus récentes d'abord (tri par ended_at desc). Sert la
	// surface « Historique » de l'onglet Réalisations (Lot C).
	ListEnded(ctx context.Context, userID, titleSlug string) ([]ImprovementCampaign, error)
	UpdateStatus(ctx context.Context, id string, status CampaignStatus, endedAt *time.Time) error
	UpdateEvaluation(ctx context.Context, id string, eval Evaluation) error
	// ListOpen liste les campagnes en cours (active ou paused) d'un joueur sur un titre.
	ListOpen(ctx context.Context, userID, titleSlug string) ([]ImprovementCampaign, error)
	// RestartMeasure remplace le point de départ d'une campagne en cours et remet son évaluation à
	// vide (cf. MeasureStart). Sans effet sur une campagne close.
	RestartMeasure(ctx context.Context, id string, start MeasureStart) error
}

// SampleProvider charge les valeurs par match d'une dimension du profil pour un intervalle.
type SampleProvider interface {
	// LoadAxisSamples retourne les valeurs (chronologiquement asc) de la dimension `axis` pour les matchs du
	// joueur dans la fenêtre, sur le périmètre `playlistGroup` (« all », « ranked » ou « social »). Un match
	// où la dimension n'est pas mesurée n'a pas de valeur.
	LoadAxisSamples(
		ctx context.Context,
		userID, titleSlug, axis, playlistGroup string,
		since, until time.Time,
	) ([]float64, error)
}

// Evaluation porte le résultat pur du calcul (sans I/O).
type Evaluation struct {
	CurrentRaw           sql.NullFloat64
	CurrentLOWESS        sql.NullFloat64
	MatchesSinceStart    int
	EvaluatedAt          time.Time
	MannWhitneyP         sql.NullFloat64
	ProgressionConfirmed bool
	AutoClosureSuggested bool
	AutoClosureReason    string
}

// Service orchestre les opérations sur les campagnes.
type Service struct {
	repo    Repo
	samples SampleProvider
}

// NewService construit le service.
func NewService(repo Repo, samples SampleProvider) *Service {
	return &Service{repo: repo, samples: samples}
}

// StartParams sont les paramètres de StartCampaign.
type StartParams struct {
	UserID        string
	TitleSlug     string
	Axis          string // clé d'une dimension du profil (playerdims.DimensionKey)
	PlaylistGroup string // "" → "all" ; sinon « ranked » ou « social »
}

// StartCampaign crée une nouvelle campagne après snapshot des 100 derniers
// matchs du joueur sur l'axe ciblé. Une seule campagne ouverte à la fois : le cap ouvert (actif ou en pause) est
// abandonné par le même appel.
func (s *Service) StartCampaign(ctx context.Context, p StartParams, now time.Time) (ImprovementCampaign, error) {
	if !playerdims.IsDimension(p.Axis) {
		return ImprovementCampaign{}, ErrInvalidAxis
	}
	if p.PlaylistGroup == "" {
		p.PlaylistGroup = string(playerdims.DefaultScope)
	}
	if _, ok := playerdims.ParseScope(p.PlaylistGroup); !ok {
		return ImprovementCampaign{}, ErrInvalidScope
	}
	// Snapshot : moyenne des 100 derniers matchs avant 'now' sur la playlist.
	samples, err := s.loadStartSamples(ctx, p, now)
	if err != nil {
		return ImprovementCampaign{}, fmt.Errorf("load snapshot samples: %w", err)
	}
	if len(samples) == 0 {
		return ImprovementCampaign{}, ErrNoMeasure
	}
	snapshot, sample := mean(samples), len(samples)
	// Le cap ouvert que le nouveau remplace (actif ou en pause) est clos (abandonné) dans la même opération, par
	// le même chemin d'écriture que AbandonCampaign : changer de cap tient en un seul appel, et aucune ligne
	// ouverte ne reste orpheline. La mesure est faite avant, pour qu'un échec ou une dimension sans mesure n'abandonne rien.
	if err := s.abandonOpen(ctx, p.UserID, p.TitleSlug, now); err != nil {
		return ImprovementCampaign{}, err
	}

	c := ImprovementCampaign{
		ID:             uuid.NewString(),
		UserID:         p.UserID,
		TitleSlug:      p.TitleSlug,
		Axis:           p.Axis,
		AxisKind:       AxisKindDimension,
		StartedAt:      now,
		Status:         StatusActive,
		PlaylistGroup:  p.PlaylistGroup,
		SnapshotValue:  snapshot,
		SnapshotSample: sample,
	}
	if err := s.repo.Insert(ctx, c); err != nil {
		return ImprovementCampaign{}, fmt.Errorf("insert: %w", err)
	}
	slog.InfoContext(ctx, "campaign: started",
		"campaign_id", c.ID, "user_id", c.UserID, "title_slug", c.TitleSlug,
		"axis", c.Axis, "playlist_group", c.PlaylistGroup,
		"snapshot_value", snapshot, "snapshot_sample", sample,
	)
	return c, nil
}

// GetFocus retourne le cap du moment : la campagne active, à défaut la campagne en pause la plus récente.
// ErrNotFound sans campagne ouverte. Une campagne en pause garde les valeurs
// que sa dernière évaluation a rangées : seules les campagnes actives sont réévaluées.
func (s *Service) GetFocus(ctx context.Context, userID, titleSlug string) (ImprovementCampaign, error) {
	c, err := s.repo.GetActive(ctx, userID, titleSlug)
	if errors.Is(err, ErrNotFound) {
		open, lerr := s.repo.ListOpen(ctx, userID, titleSlug)
		if lerr != nil {
			return ImprovementCampaign{}, lerr
		}
		found := false
		for _, o := range open { // les plus récentes d'abord
			if o.Status == StatusPaused {
				c, found = o, true
				break
			}
		}
		if !found {
			return ImprovementCampaign{}, ErrNotFound
		}
	} else if err != nil {
		return c, err
	}
	return c, nil
}

// abandonOpen clôt (abandonne) les campagnes ouvertes, actives ou en pause, du joueur sur le titre.
func (s *Service) abandonOpen(ctx context.Context, userID, titleSlug string, now time.Time) error {
	open, err := s.repo.ListOpen(ctx, userID, titleSlug)
	if err != nil {
		return fmt.Errorf("list open campaigns: %w", err)
	}
	for _, o := range open {
		if err := s.repo.UpdateStatus(ctx, o.ID, StatusAbandoned, &now); err != nil {
			return fmt.Errorf("abandon open campaign %s: %w", o.ID, err)
		}
	}
	return nil
}

// ListEnded retourne les campagnes closes (completed/abandoned) du joueur, les
// plus récentes d'abord. Lecture seule (pas d'hydratation des défis liés : la
// surface historique n'en a pas besoin).
func (s *Service) ListEnded(ctx context.Context, userID, titleSlug string) ([]ImprovementCampaign, error) {
	return s.repo.ListEnded(ctx, userID, titleSlug)
}

// PauseCampaign passe une campagne active en paused.
func (s *Service) PauseCampaign(ctx context.Context, id string) error {
	return s.transition(ctx, id, StatusActive, StatusPaused, nil)
}

// ResumeCampaign passe une campagne paused en active.
func (s *Service) ResumeCampaign(ctx context.Context, id string) error {
	return s.transition(ctx, id, StatusPaused, StatusActive, nil)
}

// CloseCampaign clôt une campagne (active ou paused) avec un endedAt.
func (s *Service) CloseCampaign(ctx context.Context, id string, now time.Time) error {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if c.IsEnded() {
		return ErrInvalidStatus
	}
	return s.repo.UpdateStatus(ctx, id, StatusCompleted, &now)
}

// EvaluateActive recompute LOWESS + MWU pour la campagne active du joueur.
// No-op (et nil error) si pas de campagne active. Idempotent : peut être
// appelé depuis le hook post-sync à chaque match ingéré.
func (s *Service) EvaluateActive(ctx context.Context, userID, titleSlug string, now time.Time) error {
	c, err := s.repo.GetActive(ctx, userID, titleSlug)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	return s.Evaluate(ctx, c, now)
}

// Evaluate recompute current+LOWESS+MWU+R5 pour une campagne donnée et persiste.
func (s *Service) Evaluate(ctx context.Context, c ImprovementCampaign, now time.Time) error {
	if !c.IsActive() {
		return nil
	}
	pre, post, err := s.loadCampaignSnapshots(ctx, c, now)
	if err != nil {
		// Pas d'évaluation sur des échantillons illisibles : en écrire une vide effacerait la précédente.
		return err
	}

	eval := Evaluation{
		MatchesSinceStart: len(post),
		EvaluatedAt:       now,
	}
	applyCampaignAggregateStats(&eval, post)
	applyCampaignMannWhitney(ctx, &eval, c, pre, post)
	s.applyCampaignAutoClosureRules(ctx, &eval, c, now)
	if eval.AutoClosureSuggested {
		slog.InfoContext(ctx, "campaign: auto-closure suggested",
			"campaign_id", c.ID, "axis", c.Axis, "reason", eval.AutoClosureReason,
		)
	}
	return s.repo.UpdateEvaluation(ctx, c.ID, eval)
}

// loadCampaignSnapshots charge pre (fenêtre de départ, cf. loadStartSamples) + post (depuis StartedAt).
// Une population « avant » illisible dégrade l'évaluation (pas de test de progression) ; une population
// « depuis le départ » illisible est une erreur : l'évaluation ne se calcule pas sans elle.
func (s *Service) loadCampaignSnapshots(
	ctx context.Context, c ImprovementCampaign, now time.Time,
) (pre, post []float64, err error) {
	pre, err = s.loadStartSamples(ctx, c.startParams(), c.StartedAt)
	if err != nil {
		slog.WarnContext(ctx, "campaign: échantillons de départ illisibles (évaluation sans test de progression)",
			"campaign_id", c.ID, "axis", c.Axis, "err", err)
	}
	post, err = s.samples.LoadAxisSamples(ctx, c.UserID, c.TitleSlug, c.Axis, c.PlaylistGroup, c.StartedAt, now)
	if err != nil {
		slog.ErrorContext(ctx, "campaign: échantillons depuis le départ illisibles (évaluation abandonnée)",
			"campaign_id", c.ID, "axis", c.Axis, "err", err)
		return nil, nil, fmt.Errorf("échantillons depuis le départ: %w", err)
	}
	return pre, post, nil
}

// Fenêtre qui fonde le point de départ d'une campagne : les startSampleCap derniers échantillons de
// l'axe parmi les startWindowDays jours qui précèdent le départ.
const (
	startWindowDays = 180
	startSampleCap  = 100
)

// loadStartSamples charge, chronologiquement, les échantillons de l'axe de `p` qui fondent le point de
// départ d'une campagne démarrée à `startedAt` : fenêtre élargie de startWindowDays jours, plafonnée
// aux startSampleCap derniers. Définition unique du départ : StartCampaign (valeur de départ),
// l'évaluation (population « avant » du test de progression) et le recalage d'un départ mesuré
// avec une ancienne mesure de l'axe la lisent ici.
func (s *Service) loadStartSamples(ctx context.Context, p StartParams, startedAt time.Time) ([]float64, error) {
	since := startedAt.AddDate(0, 0, -startWindowDays)
	samples, err := s.samples.LoadAxisSamples(ctx, p.UserID, p.TitleSlug, p.Axis, p.PlaylistGroup, since, startedAt)
	if err != nil {
		return nil, err
	}
	if len(samples) > startSampleCap {
		samples = samples[len(samples)-startSampleCap:]
	}
	return samples, nil
}

// applyCampaignAggregateStats renseigne CurrentRaw + CurrentLOWESS depuis post.
func applyCampaignAggregateStats(eval *Evaluation, post []float64) {
	if len(post) > 0 {
		raw := mean(post)
		eval.CurrentRaw = sql.NullFloat64{Float64: roundTo(raw, 2), Valid: true}
	}
	if len(post) >= 3 {
		sm := temporal.LowessSmooth(post, LOWESSAlpha)
		if last := lastValid(sm); !math.IsNaN(last) {
			eval.CurrentLOWESS = sql.NullFloat64{Float64: roundTo(last, 2), Valid: true}
		}
	}
}

// applyCampaignMannWhitney calcule le test MWU + flag ProgressionConfirmed.
func applyCampaignMannWhitney(ctx context.Context, eval *Evaluation, c ImprovementCampaign, pre, post []float64) {
	if len(post) < MinMatchesForMannWhitney || len(pre) < 3 {
		return
	}
	_, p := MannWhitneyU(pre, post)
	eval.MannWhitneyP = sql.NullFloat64{Float64: p, Valid: true}
	eval.ProgressionConfirmed = p < MannWhitneyThreshold
	if eval.ProgressionConfirmed {
		slog.InfoContext(ctx, "campaign: progression confirmed",
			"campaign_id", c.ID, "axis", c.Axis, "p_value", p,
			"matches_post", len(post), "matches_pre", len(pre),
		)
	}
}

// applyCampaignAutoClosureRules applique la règle R5 : plateau de PlateauWindowDays jours sans variation de
// plus de PlateauMaxDelta points sur la courbe lissée.
func (s *Service) applyCampaignAutoClosureRules(
	ctx context.Context, eval *Evaluation, c ImprovementCampaign, now time.Time,
) {
	if eval.ProgressionConfirmed {
		return
	}
	// Plateau : mesuré contre un départ chiffré seulement (un départ non mesuré n'est pas une référence).
	if c.StartMeasured() && now.Sub(c.StartedAt) > PlateauWindowDays*24*time.Hour && eval.CurrentLOWESS.Valid {
		delta := math.Abs(eval.CurrentLOWESS.Float64 - c.SnapshotValue)
		if delta < PlateauMaxDelta {
			eval.AutoClosureSuggested = true
			eval.AutoClosureReason = "plateau_60d"
		}
	}
}

// transition applique un changement de status si le current matche `from`.
func (s *Service) transition(ctx context.Context, id string, from, to CampaignStatus, endedAt *time.Time) error {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if c.Status != from {
		return ErrInvalidStatus
	}
	return s.repo.UpdateStatus(ctx, id, to, endedAt)
}

// ─── Helpers ────────────────────────────────────────────────────────────────

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var s float64
	for _, v := range xs {
		s += v
	}
	return s / float64(len(xs))
}

func roundTo(v float64, decimals int) float64 {
	m := math.Pow10(decimals)
	return math.Round(v*m) / m
}

func lastValid(xs []float64) float64 {
	for i := len(xs) - 1; i >= 0; i-- {
		if !math.IsNaN(xs[i]) {
			return xs[i]
		}
	}
	return math.NaN()
}
