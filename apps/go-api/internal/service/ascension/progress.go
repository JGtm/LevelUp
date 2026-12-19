package ascension

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

// progress.go — l'onglet Progresser : cap du moment, objectifs en cours, suggestions du coach, arc en cours.
// Le service ne calcule que ce qui se lit entre les blocs (cible du cap, rythme d'un objectif, état d'une
// étape) ; les lectures et le motif des suggestions viennent des sources, déjà dans la langue de la requête.

// ProgressDeps réunit les sources de l'onglet. Toutes sont facultatives : une source absente retire son
// bloc (module Prestige désactivé, coach proactif absent).
type ProgressDeps struct {
	Focus      port.ProgressFocusSource
	Objectives port.ProgressObjectivesSource
	Proposals  port.ProgressProposalsSource
}

// ProgressService assemble l'onglet Progresser d'un joueur en lecture seule.
type ProgressService struct {
	d ProgressDeps
}

var _ port.AscensionProgressService = (*ProgressService)(nil)

// NewProgressService construit le service.
func NewProgressService(d ProgressDeps) *ProgressService { return &ProgressService{d: d} }

// Progress assemble l'onglet à l'instant `now`. Un joueur introuvable échoue ; la lecture d'une source qui
// échoue retire son bloc, après un avertissement au journal : une page partielle vaut mieux qu'une page
// absente.
func (s *ProgressService) Progress(ctx context.Context, playerSlug, titleSlug string, now time.Time) (domain.AscensionProgress, error) {
	now = now.UTC()
	loc := i18n.FromContext(ctx)
	out := domain.AscensionProgress{
		Objectives: []domain.AscensionObjective{},
		Proposals:  []domain.AscensionProposal{},
	}

	var active []port.ProgressObjective
	if s.d.Objectives != nil {
		objs, err := s.d.Objectives.Objectives(ctx, playerSlug, titleSlug)
		if isPlayerNotFound(err) {
			return out, err
		}
		if err != nil {
			slog.WarnContext(ctx, "ascension progress: objectives unavailable", "player", playerSlug, "err", err)
		} else {
			active = objs.Active
			out.Objectives = progressObjectives(objs.Active, now, loc)
			out.Arc = progressArc(objs.Arc)
		}
	}
	if s.d.Focus != nil {
		f, err := s.d.Focus.Focus(ctx, playerSlug, titleSlug, now)
		if isPlayerNotFound(err) {
			return out, err
		}
		if err != nil {
			slog.WarnContext(ctx, "ascension progress: focus unavailable", "player", playerSlug, "err", err)
		} else if f != nil {
			out.Focus = progressFocus(f, active, loc)
		}
	}
	if s.d.Proposals != nil {
		props, err := s.d.Proposals.Proposals(ctx, playerSlug, titleSlug)
		if isPlayerNotFound(err) {
			return out, err
		}
		if err != nil {
			slog.WarnContext(ctx, "ascension progress: proposals unavailable", "player", playerSlug, "err", err)
		} else if len(props) > 0 {
			out.Proposals = props
		}
	}
	return out, nil
}

// progressFocus compose le cap : l'axe est une dimension du profil, avec la clé et le libellé du Profil, et la
// cible est l'objectif en cours que le coach a proposé sur cette dimension (focusTarget).
func progressFocus(f *port.ProgressFocus, active []port.ProgressObjective, loc i18n.Locale) *domain.AscensionFocus {
	out := &domain.AscensionFocus{
		ID: f.ID, Status: f.Status, Axis: domain.AscensionLabeled{Key: f.Axis, Label: dimensionLabel(f.Axis, loc)},
		StartedAt: f.StartedAt, Start: f.Start, Current: f.Current, Series: f.Series, Target: focusTarget(f.Axis, active),
	}
	if out.Series == nil {
		out.Series = []float64{}
	}
	return out
}

// focusTarget rend l'objectif en cours qui porte sur la dimension du cap et qui vient du coach : s'il y en a
// plusieurs, le plus récent ; nil quand aucun ne correspond. Le lien se lit à la volée, il n'est jamais
// rangé : un objectif terminé, abandonné ou expiré cesse d'être la cible sans écriture, et changer de cap
// ne laisse aucun lien à défaire.
func focusTarget(dimension string, active []port.ProgressObjective) *domain.AscensionFocusTarget {
	var pick *port.ProgressObjective
	for i := range active {
		o := &active[i]
		if o.Source != prestige.ChallengeSourceCoach || o.Dimension != dimension {
			continue
		}
		if pick == nil || o.CreatedAt.After(pick.CreatedAt) {
			pick = o
		}
	}
	if pick == nil {
		return nil
	}
	return &domain.AscensionFocusTarget{
		Label: pick.Label, Value: pick.Value, Target: pick.Target, Direction: string(directionOf(pick.Direction)),
	}
}

func progressObjectives(list []port.ProgressObjective, now time.Time, loc i18n.Locale) []domain.AscensionObjective {
	out := make([]domain.AscensionObjective, 0, len(list))
	for _, o := range list {
		out = append(out, domain.AscensionObjective{
			ID: o.ID, Label: o.Label, Source: o.Source, Tier: o.Tier, Points: o.Points,
			Value: o.Value, Target: o.Target, Direction: string(directionOf(o.Direction)), ExpiresAt: o.ExpiresAt,
			Pace: objectivePace(o, now, loc),
		})
	}
	return out
}

// objectivePace situe un objectif : atteint, pas commencé, dans les temps ou en retard (la part de la cible
// atteinte comparée à la part du temps écoulé entre sa création et son échéance), ou sans échéance.
func objectivePace(o port.ProgressObjective, now time.Time, loc i18n.Locale) domain.AscensionPace {
	state := paceState(o, now)
	return domain.AscensionPace{State: state, Label: i18n.Msg(loc, "ascension.progress.pace."+state, nil)}
}

func paceState(o port.ProgressObjective, now time.Time) string {
	dir := directionOf(o.Direction)
	if o.Target > 0 && o.Value > 0 && dir.Reached(o.Value, o.Target) {
		return domain.PaceReached
	}
	if o.Value <= 0 {
		return domain.PaceNotStarted
	}
	if o.ExpiresAt == nil || o.Target <= 0 {
		return domain.PaceOpen
	}
	span := o.ExpiresAt.Sub(o.CreatedAt)
	if span <= 0 {
		return domain.PaceBehind
	}
	elapsed := clampUnit(float64(now.Sub(o.CreatedAt)) / float64(span))
	if dir.Progress(o.Value, o.Target) >= elapsed {
		return domain.PaceOnTrack
	}
	return domain.PaceBehind
}

func progressArc(a *port.ProgressArc) *domain.AscensionArc {
	if a == nil {
		return nil
	}
	out := &domain.AscensionArc{ID: a.ID, Label: a.Label, Steps: make([]domain.AscensionArcStep, 0, len(a.Steps))}
	for _, st := range a.Steps {
		step := domain.AscensionArcStep{Label: st.Label, Position: st.Position}
		switch st.Status {
		case port.ProgressStepCompleted:
			step.Status, step.Progress = domain.ArcStepDone, 1
		case port.ProgressStepActive:
			step.Status = domain.ArcStepCurrent
			step.Progress = clampUnit(directionOf(st.Direction).Progress(st.Value, st.Target))
		case port.ProgressStepExpired, port.ProgressStepAbandoned:
			step.Status = domain.ArcStepMissed
		default:
			step.Status = domain.ArcStepUpcoming
		}
		out.Steps = append(out.Steps, step)
	}
	return out
}

// directionOf rend le sens d'une source qui ne l'a pas posé (valeur vide) : « au moins », le cas général.
func directionOf(d prestige.Direction) prestige.Direction {
	if d.Valid() {
		return d
	}
	return prestige.DirectionAtLeast
}

func clampUnit(x float64) float64 {
	switch {
	case x < 0:
		return 0
	case x > 1:
		return 1
	}
	return x
}

// dimensionLabel rend le libellé d'une dimension du profil dans la langue de la requête, le même que celui du
// Profil (catalogue `ascension.dim.*`) ; une clé qui n'est pas une dimension se sert telle quelle.
func dimensionLabel(key string, loc i18n.Locale) string {
	if !playerdims.IsDimension(key) {
		return key
	}
	return i18n.Msg(loc, "ascension.dim."+key, nil)
}
