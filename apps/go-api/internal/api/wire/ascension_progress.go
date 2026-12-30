package wire

// ascension_progress.go — les sources de l'onglet Progresser d'Ascension : adaptateurs en lecture seule entre
// le service de l'onglet (internal/service/ascension) et la campagne d'amélioration, le module Prestige et le
// coach. Rien ne s'écrit ici ; les règles (rythme, cible du cap, état d'une étape) vivent dans le service.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/analysis/temporal"
	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
	"levelup/go-api/internal/service/ascension"
)

// progressSeriesMax borne la série lissée du cap : les derniers points seulement.
const progressSeriesMax = 200

// freshFocusAge : âge sous lequel un cap jamais évalué montre son départ comme valeur du jour.
const freshFocusAge = 24 * time.Hour

// NewAscensionProgressService assemble le service de l'onglet Progresser. Le module Prestige
// (`prestigeEnabled` et un bundle) nourrit les objectifs, l'arc et les suggestions ; le cap lit la campagne.
func NewAscensionProgressService(
	reg *ServiceRegistry, campaigns port.CampaignScopeResolver, prestigeEnabled bool,
) *ascension.ProgressService {
	deps := ascension.ProgressDeps{Focus: progressFocusSource{scope: campaigns}}
	if bundle := reg.PrestigeBundle(); prestigeEnabled && bundle != nil {
		deps.Objectives = progressObjectivesSource{svc: bundle.ServiceForPlayer}
		if reg.CoachAdvisorBundle() != nil {
			deps.Objectives = progressObjectivesSource{svc: bundle.ServiceForPlayer, coach: reg.coachAdvisorFor}
			deps.Proposals = progressProposalsSource{resolve: reg.coachAdvisorFor, tuning: bundle.tuning}
		}
	}
	return ascension.NewProgressService(deps)
}

// coachAdvisorFor rend le service du coach d'un joueur et son identifiant (xuid, clé des suggestions) ; nil
// sans coach ou sans service Prestige.
func (r *ServiceRegistry) coachAdvisorFor(ctx context.Context, playerSlug string) (coachadvisor.Service, string, error) {
	pdb, err := r.Resolve()(ctx, playerSlug)
	if err != nil {
		return nil, "", &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: err}
	}
	ab, pb := r.CoachAdvisorBundle(), r.PrestigeBundle()
	if pdb == nil || pdb.Player == nil || ab == nil || pb == nil {
		return nil, "", nil
	}
	svc, err := pb.ServiceForPlayer(ctx, playerSlug)
	if err != nil {
		return nil, pdb.XUID, err
	}
	return ab.ServiceForPlayer(pdb, playerSlug, pb.TemplateRepoForCoach(), svc), pdb.XUID, nil
}

// progressFocusSource lit le cap (campagne active, à défaut la plus récente en pause) et la série lissée de son axe.
type progressFocusSource struct{ scope port.CampaignScopeResolver }

func (s progressFocusSource) Focus(ctx context.Context, playerSlug, titleSlug string, now time.Time) (*port.ProgressFocus, error) {
	sc, err := s.scope(ctx, playerSlug)
	if err != nil {
		return nil, &port.ProgressionError{Kind: port.ProgErrPlayerNotFound, Err: err}
	}
	c, err := campaign.NewService(sc.Repo, sc.Samples).GetFocus(ctx, sc.XUID, titleSlug)
	if errors.Is(err, campaign.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("progress focus: cap: %w", err)
	}
	f := &port.ProgressFocus{
		ID: c.ID, Status: string(c.Status), Axis: c.Axis, StartedAt: c.StartedAt, Current: c.FinalValue(),
	}
	if c.StartMeasured() {
		v := c.SnapshotValue
		f.Start = &v
		if f.Current == nil && now.Sub(c.StartedAt) < freshFocusAge {
			// Cap du jour, pas encore évalué : aucun match évalué depuis le départ, la valeur du jour est
			// celle du départ (même mesure) ; sans cela le bloc affiche « pas de mesure » à côté d'un départ.
			cur := v
			f.Current = &cur
		}
	}
	samples, err := loadFocusSeries(ctx, sc, titleSlug, c, now)
	if err != nil {
		slog.WarnContext(ctx, "ascension progress: série du cap illisible", "player", playerSlug, "err", err)
		return f, nil
	}
	f.Series = smoothedSeries(samples)
	return f, nil
}

// loadFocusSeries lit la série brute du cap. Avec le cache de séries du joueur, une ouverture de l'onglet qui
// suit une autre ne relit rien tant qu'aucune synchronisation n'est passée (ADR 0036, I3) : la variante porte le
// cap, son état et, pour un cap en pause, la borne fixe de sa lecture (un cap actif se lit jusqu'à maintenant).
func loadFocusSeries(ctx context.Context, sc port.CampaignScope, titleSlug string, c campaign.ImprovementCampaign, now time.Time) ([]float64, error) {
	end := seriesEnd(c, now)
	load := func(ctx context.Context) ([]float64, error) {
		return sc.Samples.LoadAxisSamples(ctx, sc.XUID, titleSlug, c.Axis, c.PlaylistGroup, c.StartedAt, end)
	}
	if sc.Series == nil {
		return load(ctx)
	}
	variant := fmt.Sprintf("%s|%s|%s|%s", c.ID, c.Status, c.Axis, c.PlaylistGroup)
	if c.Status == campaign.StatusPaused {
		variant += "|" + end.UTC().Format(time.RFC3339Nano)
	}
	return sc.Series.Load(ctx, variant, load)
}

// seriesEnd borne la lecture de la série : pour un cap en pause, sa dernière évaluation (la valeur courante
// servie est celle-là, la série reste cohérente avec elle) ; sinon maintenant.
func seriesEnd(c campaign.ImprovementCampaign, now time.Time) time.Time {
	if c.Status == campaign.StatusPaused && c.LastEvaluatedAt != nil {
		return *c.LastEvaluatedAt
	}
	return now
}

// smoothedSeries lisse les valeurs de l'axe (même lissage que l'évaluation de la campagne) ; sous trois
// valeurs la série reste vide, le lissage n'a pas de sens.
func smoothedSeries(samples []float64) []float64 {
	if len(samples) < 3 {
		return nil
	}
	out := make([]float64, 0, len(samples))
	for _, v := range temporal.LowessSmooth(samples, campaign.LOWESSAlpha) {
		if math.IsNaN(v) {
			continue
		}
		out = append(out, math.Round(v*100)/100)
	}
	if len(out) > progressSeriesMax {
		out = out[len(out)-progressSeriesMax:]
	}
	return out
}

// progressObjectivesSource lit les objectifs en cours et l'arc en cours dans le module Prestige ; avec `coach`,
// elle pose sur chaque objectif la dimension de la suggestion du coach dont il vient.
type progressObjectivesSource struct {
	svc   func(ctx context.Context, playerSlug string) (prestige.Service, error)
	coach func(ctx context.Context, playerSlug string) (coachadvisor.Service, string, error)
}

var allChallengeStatuses = []prestige.ChallengeStatus{
	prestige.StatusDraft, prestige.StatusActive, prestige.StatusCompleted, prestige.StatusExpired, prestige.StatusAbandoned,
}

func (s progressObjectivesSource) Objectives(ctx context.Context, playerSlug, titleSlug string) (port.ProgressObjectives, error) {
	svc, err := s.svc(ctx, playerSlug)
	if err != nil {
		return port.ProgressObjectives{}, err
	}
	list, err := svc.ListChallenges(ctx, playerSlug, titleSlug, allChallengeStatuses)
	if err != nil {
		return port.ProgressObjectives{}, fmt.Errorf("progress objectives: list challenges: %w", err)
	}
	out := port.ProgressObjectives{}
	var dimensions map[string]string
	for _, c := range list {
		if c.Status != prestige.StatusActive {
			continue
		}
		if dimensions == nil {
			dimensions = s.acceptedDimensions(ctx, playerSlug, titleSlug)
		}
		o := progressObjectiveOf(c)
		o.Dimension = dimensions[c.ID]
		out.Active = append(out.Active, o)
	}
	arcs, err := svc.ListArcs(ctx, playerSlug, titleSlug)
	if err != nil {
		slog.WarnContext(ctx, "ascension progress: arcs illisibles", "player", playerSlug, "err", err)
		return out, nil
	}
	out.Arc = currentArc(arcs, list)
	return out, nil
}

// acceptedDimensions rend, par identifiant d'objectif, la dimension du profil de la suggestion du coach
// acceptée qui l'a créé, déduite de SA MESURE par le catalogue du profil (`playerdims.DimensionOfMeasure`) :
// le champ d'axe d'une suggestion mêle l'ancien radar et les dimensions (« survival » existe dans les deux)
// et n'est pas lu. Une suggestion d'arc, ou sans mesure du catalogue (signal d'une ancienne version,
// mesure retirée), n'a pas de dimension et ne peut pas être la cible du cap. Un coach absent ou illisible
// rend une table vide, après un avertissement : les objectifs se servent, sans cible de cap.
func (s progressObjectivesSource) acceptedDimensions(ctx context.Context, playerSlug, titleSlug string) map[string]string {
	out := map[string]string{}
	if s.coach == nil {
		return out
	}
	svc, userID, err := s.coach(ctx, playerSlug)
	if err != nil {
		slog.WarnContext(ctx, "ascension progress: coach illisible, objectifs sans dimension", "player", playerSlug, "err", err)
		return out
	}
	if svc == nil {
		return out
	}
	accepted, err := svc.ListProposals(ctx, userID, titleSlug, coachadvisor.ProposalAccepted)
	if err != nil {
		slog.WarnContext(ctx, "ascension progress: suggestions acceptées illisibles, objectifs sans dimension", "player", playerSlug, "err", err)
		return out
	}
	for _, p := range accepted {
		if p.Kind != coachadvisor.ProposalKindChallenge || p.ResolvedRef == "" {
			continue
		}
		if m, ok := coachadvisor.MeasureFromParams(p.ReasonParams); ok {
			if dim, ok := playerdims.DimensionOfMeasure(m.Key); ok {
				out[p.ResolvedRef] = string(dim)
			}
		}
	}
	return out
}

// progressObjectiveSource : « arc » pour une étape d'arc, sinon l'origine de l'objectif (« user » par défaut).
func progressObjectiveSource(c prestige.Challenge) string {
	switch {
	case c.ArcID != "":
		return "arc"
	case c.Source == "":
		return prestige.ChallengeSourceUser
	}
	return c.Source
}

func progressObjectiveOf(c prestige.Challenge) port.ProgressObjective {
	return port.ProgressObjective{
		ID: c.ID, Label: c.Label, Source: progressObjectiveSource(c), Tier: string(c.Tier), Points: c.PPReward,
		Value: c.CurrentValue, Target: c.Target, Direction: prestige.MetricDirection(c.Metric),
		CreatedAt: c.CreatedAt, ExpiresAt: c.ExpiresAt,
	}
}

// currentArc choisit l'arc en cours parmi les arcs non terminés : un arc qui a encore une étape à venir ou
// en cours passe avant un arc sans aucune étape (arc libre tout juste créé, à abandonner ou à garnir) ; à
// rang égal, le plus récent. Un arc dont toutes les étapes sont terminées ou abandonnées n'est plus en cours.
// Ses étapes suivent l'ordre de l'arc.
func currentArc(arcs []prestige.Arc, challenges []prestige.Challenge) *port.ProgressArc {
	byArc := map[string][]prestige.Challenge{}
	for _, c := range challenges {
		if c.ArcID != "" {
			byArc[c.ArcID] = append(byArc[c.ArcID], c)
		}
	}
	pick := pickCurrentArc(arcs, byArc)
	if pick == nil {
		return nil
	}
	return progressArcOf(pick, byArc[pick.ID])
}

// pickCurrentArc rend l arc en cours selon la règle de currentArc, nil s il n y en a pas.
func pickCurrentArc(arcs []prestige.Arc, byArc map[string][]prestige.Challenge) *prestige.Arc {
	var pick *prestige.Arc
	pickOpen := false
	for i := range arcs {
		a := &arcs[i]
		open := hasOpenStep(byArc[a.ID])
		if a.CompletedAt != nil || (!open && len(byArc[a.ID]) > 0) {
			continue
		}
		if pick == nil || (open && !pickOpen) || (open == pickOpen && a.CreatedAt.After(pick.CreatedAt)) {
			pick, pickOpen = a, open
		}
	}
	return pick
}

// progressArcOf compose la vue de l arc, ses étapes dans l ordre de l arc.
func progressArcOf(pick *prestige.Arc, steps []prestige.Challenge) *port.ProgressArc {
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].Position < steps[j].Position })
	out := &port.ProgressArc{ID: pick.ID, Label: pick.Title, Steps: make([]port.ProgressArcStep, 0, len(steps))}
	for _, c := range steps {
		out.Steps = append(out.Steps, port.ProgressArcStep{
			Label: c.Label, Position: c.Position, Status: string(c.Status), Value: c.CurrentValue, Target: c.Target,
			Direction: prestige.MetricDirection(c.Metric),
		})
	}
	return out
}

func hasOpenStep(steps []prestige.Challenge) bool {
	for _, c := range steps {
		if c.Status == prestige.StatusActive || c.Status == prestige.StatusDraft {
			return true
		}
	}
	return false
}

// progressProposalsSource lit les suggestions du coach en attente et compose leur motif.
type progressProposalsSource struct {
	resolve func(ctx context.Context, playerSlug string) (coachadvisor.Service, string, error)
	tuning  prestige.Tuning
}

func (s progressProposalsSource) Proposals(ctx context.Context, playerSlug, titleSlug string) ([]domain.AscensionProposal, error) {
	svc, userID, err := s.resolve(ctx, playerSlug)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, nil
	}
	props, err := svc.ListProposals(ctx, userID, titleSlug, coachadvisor.ProposalPending)
	if err != nil {
		return nil, fmt.Errorf("progress proposals: %w", err)
	}
	loc := i18n.FromContext(ctx)
	out := make([]domain.AscensionProposal, 0, len(props))
	for _, p := range props {
		out = append(out, s.proposalOf(ctx, p, loc))
	}
	return out, nil
}

func (s progressProposalsSource) proposalOf(ctx context.Context, p coachadvisor.Proposal, loc i18n.Locale) domain.AscensionProposal {
	out := domain.AscensionProposal{
		ID: p.ID, Tier: string(p.SuggestedTier), Why: coachadvisor.Why(p, loc), Points: s.points(ctx, p),
	}
	if resolved, err := coachadvisor.ResolveProposalParams(p, loc); err == nil {
		var params map[string]any
		if json.Unmarshal([]byte(resolved), &params) == nil {
			label, _ := params[coachadvisor.ReasonParamLabel].(string)
			if p.Kind == coachadvisor.ProposalKindArc {
				label, _ = params[coachadvisor.ReasonParamTitle].(string)
			}
			out.Label = label
		}
	} else {
		slog.WarnContext(ctx, "ascension progress: motif de suggestion illisible", "proposal_id", p.ID, "err", err)
	}
	if key, label, ok := coachadvisor.ObjectiveMeasure(p, loc); ok {
		out.Measure = &domain.AscensionLabeled{Key: key, Label: label}
	} else if m, ok := coachadvisor.MeasureFromParams(p.ReasonParams); ok {
		out.Measure = &domain.AscensionLabeled{Key: m.Key, Label: coachadvisor.MeasureLabel(m.Key, loc)}
	}
	if r, ok := coachadvisor.ReachFromParams(p.ReasonParams); ok {
		out.Reach = &domain.AscensionReach{Hits: r.Hits, Of: r.Of}
	}
	return out
}

// points : les points crédités si la suggestion est acceptée puis réussie ; pour un arc, la somme de ses
// étapes (sans le bonus de fin d'arc, calculé à l'acceptation).
func (s progressProposalsSource) points(ctx context.Context, p coachadvisor.Proposal) int {
	if p.Kind != coachadvisor.ProposalKindArc {
		return prestige.PPForCompletion(s.tuning, p.SuggestedTier, false, prestige.DataFull)
	}
	var steps []struct {
		Tier prestige.Tier `json:"suggested_tier"`
	}
	if err := json.Unmarshal([]byte(p.ChallengesSpec), &steps); err != nil {
		slog.WarnContext(ctx, "ascension progress: étapes d'arc illisibles", "proposal_id", p.ID, "err", err)
		return 0
	}
	total := 0
	for _, st := range steps {
		total += prestige.PPForCompletion(s.tuning, st.Tier, false, prestige.DataFull)
	}
	return total
}
