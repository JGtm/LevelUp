package prestige

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"levelup/go-api/internal/i18n"
)

// squadProposalCount borne le nombre de défis suggérés à une escouade.
const squadProposalCount = 3

// SquadProposals suggère des défis à une escouade qui n'a plus d'objectif en cours : les modèles du
// pool d'escouade (mêmes règles d'éligibilité que RefreshSquadPool) dont la métrique est mesurable
// par le fournisseur de matchs d'escouade, orientés vers l'axe le plus faible de l'escouade. Rend
// une liste vide quand un objectif est encore en cours. Lecture seule, sans tirage aléatoire :
// deux appels sur les mêmes données rendent les mêmes suggestions. requestedBy doit être membre-user.
func (s *service) SquadProposals(ctx context.Context, squadID, requestedBy string) ([]SquadProposal, error) {
	if squadID == "" {
		return nil, fmt.Errorf("%w: squad_id requis", ErrInvalidInput)
	}
	members, err := s.membersIfMember(ctx, squadID, requestedBy)
	if err != nil {
		return nil, err
	}
	if s.deps.SquadMatches == nil || s.deps.Templates == nil || s.deps.TitleSlug == "" {
		return []SquadProposal{}, nil
	}
	running, err := s.squadHasRunningChallenge(ctx, squadID)
	if err != nil {
		return nil, err
	}
	if running {
		return []SquadProposal{}, nil
	}
	all, err := s.deps.Templates.ListByTitle(ctx, s.deps.TitleSlug)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	eligible, _ := squadEligibleTemplates(all)
	measurable, reaches := s.measurableSquadTemplates(ctx, members, eligible)
	orient := s.squadOrientation(ctx, members, s.deps.TitleSlug)
	out := s.buildSquadProposals(ctx, measurable, reaches, orient)
	slog.DebugContext(ctx, "prestige: squad proposals built",
		"squad_id", squadID, "eligible", len(eligible), "measurable", len(measurable), "proposals", len(out))
	return out, nil
}

// measurableSquadTemplates garde les modèles que le fournisseur de matchs d'escouade sait mesurer et dont la
// preuve d'atteignabilité est acceptable, avec cette preuve par identifiant de modèle.
func (s *service) measurableSquadTemplates(ctx context.Context, members []SquadMember, eligible []Template) ([]Template, map[string]SquadReach) {
	measurable := make([]Template, 0, len(eligible))
	reaches := make(map[string]SquadReach, len(eligible))
	supported := make([]Template, 0, len(eligible))
	for _, t := range eligible {
		if s.deps.SquadMatches.SupportsMetric(t.Metric) {
			supported = append(supported, t)
		}
	}
	common := s.readCommonMatches(ctx, members, supported)
	for _, t := range supported {
		if r, ok := s.squadReachable(ctx, members, t, common[reachLimit(t)][t.Metric]); ok {
			measurable = append(measurable, t)
			reaches[t.ID] = r
		}
	}
	return measurable, reaches
}

// buildSquadProposals oriente les modèles mesurables vers l'axe le plus faible, en garde les premiers et
// compose les suggestions dans la langue de la requête.
func (s *service) buildSquadProposals(
	ctx context.Context, measurable []Template, reaches map[string]SquadReach, orient SquadOrientation,
) []SquadProposal {
	metrics, components := s.dimensionTargets(orient.Axis)
	biased := BiasTemplatesByDimension(measurable, metrics, components)
	if len(biased) > squadProposalCount {
		biased = biased[:squadProposalCount]
	}
	loc := i18n.FromContext(ctx)
	points := PPForCompletion(s.deps.Tuning, TierHeroic, true, DataFull)
	out := make([]SquadProposal, 0, len(biased))
	for _, t := range LocalizeTemplates(biased, loc) {
		out = append(out, SquadProposal{
			TemplateID:      t.ID,
			Label:           t.Label,
			Why:             squadProposalWhy(loc, templateServesDimension(t, metrics, components), orient),
			Points:          points,
			Reach:           reaches[t.ID],
			EvalType:        t.EvalType,
			WindowType:      t.WindowType,
			WindowValue:     t.WindowValue,
			TargetPerMember: t.NormalTarget,
		})
	}
	return out
}

// squadReachable mesure la preuve d'atteignabilité du modèle pour l'escouade (D-19, mêmes bornes que le
// coach personnel : prestige.Reach) et dit si la suggestion peut être émise. Un modèle cumulatif se juge
// par session commune (D-32, règle dans squad_reach_session.go) ; un autre modèle se juge par match joué
// par tout le roster, sur les ReachUnits plus récents : un coup au but est un match où CHAQUE membre
// atteint la cible par membre que l'acceptation crée (cible normale du modèle). Avec moins d'unités que
// ReachUnits, la preuve porte sur celles qui existent (Reach.Acceptable applique la proportion). Sans
// preuve (lecture impossible), pas de suggestion.
func (s *service) squadReachable(ctx context.Context, members []SquadMember, t Template, matches commonMatches) (SquadReach, bool) {
	roster := rosterXUIDs(members)
	cumulative := t.EvalType == EvalCumulative
	if !matches.read {
		slog.WarnContext(ctx, "prestige: squad reach measure failed, proposal skipped",
			"template_id", t.ID, "metric", t.Metric)
		return SquadReach{}, false
	}
	matchList := matches.list
	var out SquadReach
	if cumulative {
		out = SquadReach{Reach: squadSessionReach(roster, matchList, t, s.deps.Now()), Unit: ReachPerSession}
	} else {
		out = SquadReach{Reach: squadMatchReach(roster, matchList, t), Unit: ReachPerMatch}
	}
	if !out.Acceptable() {
		slog.DebugContext(ctx, "prestige: squad target out of reach bounds, proposal skipped",
			"template_id", t.ID, "metric", t.Metric, "unit", out.Unit, "hits", out.Hits, "of", out.Of)
		return out, false
	}
	return out, true
}

// commonMatches : les matchs communs mesurés pour un modèle ; read est faux quand la lecture a échoué.
type commonMatches struct {
	list []SquadMatchMetric
	read bool
}

// reachLimit : le nombre de matchs communs que juge un modèle (une fenêtre par valeur).
func reachLimit(t Template) int {
	if t.EvalType == EvalCumulative {
		return squadReachMatchLimit
	}
	return ReachUnits
}

// readCommonMatches lit la liste des matchs communs UNE fois par fenêtre distincte pour tous les modèles de
// l'appel, et mesure chaque métrique sur elle : fenêtre -> métrique -> matchs. Une lecture en échec est
// journalisée et laisse les modèles de la fenêtre sans preuve (pas de suggestion).
func (s *service) readCommonMatches(ctx context.Context, members []SquadMember, templates []Template) map[int]map[string]commonMatches {
	metricsByLimit := map[int][]string{}
	seen := map[string]bool{}
	for _, t := range templates {
		limit := reachLimit(t)
		if key := fmt.Sprintf("%d|%s", limit, t.Metric); !seen[key] {
			seen[key] = true
			metricsByLimit[limit] = append(metricsByLimit[limit], t.Metric)
		}
	}
	roster := rosterXUIDs(members)
	out := make(map[int]map[string]commonMatches, len(metricsByLimit))
	for limit, metrics := range metricsByLimit {
		byMetric, err := s.deps.SquadMatches.SquadMatchMetricsFor(ctx, roster, s.deps.TitleSlug, metrics, limit, time.Time{})
		if err != nil {
			slog.WarnContext(ctx, "prestige: squad common matches read failed", "err", err, "limit", limit)
		}
		out[limit] = make(map[string]commonMatches, len(metrics))
		for _, m := range metrics {
			out[limit][m] = commonMatches{list: byMetric[m], read: err == nil}
		}
	}
	return out
}

// squadMatchReach juge le modèle par match commun : les ReachUnits plus récents.
func squadMatchReach(roster []string, matches []SquadMatchMetric, t Template) Reach {
	if len(matches) > ReachUnits {
		matches = matches[:ReachUnits]
	}
	r := Reach{Of: len(matches)}
	for _, m := range matches {
		if squadMatchReached(roster, m, t.NormalTarget) {
			r.Hits++
		}
	}
	return r
}

// squadMatchReached : chaque membre du roster atteint la cible sur ce match (une valeur absente est un échec).
func squadMatchReached(roster []string, m SquadMatchMetric, target float64) bool {
	for _, x := range roster {
		v, ok := m.Values[x]
		if !ok || v < target {
			return false
		}
	}
	return true
}

// squadHasRunningChallenge dit si l'escouade a un défi non archivé, non expiré et non réussi (règle :
// squad_success.go, lue sur la réussite rangée des inscrits).
func (s *service) squadHasRunningChallenge(ctx context.Context, squadID string) (bool, error) {
	challenges, err := s.deps.SquadChallenges.ListBySquad(ctx, squadID)
	if err != nil {
		return false, fmt.Errorf("list squad challenges: %w", err)
	}
	now := s.deps.Now()
	for _, c := range challenges {
		if c.ExpiresAt != nil && c.ExpiresAt.Before(now) {
			continue
		}
		parts, err := s.deps.SquadChallenges.ListParticipants(ctx, c.ID)
		if err != nil {
			return false, fmt.Errorf("list participants: %w", err)
		}
		if !squadSucceeded(enrolledFromParticipants(parts)) {
			return true, nil
		}
	}
	return false, nil
}

// squadProposalWhy écrit la raison d'une suggestion : la dimension et la valeur de l'escouade quand le défi la
// fait progresser, une phrase neutre sinon.
func squadProposalWhy(loc i18n.Locale, serves bool, orient SquadOrientation) string {
	if weak, ok := orient.WeakDimension(); ok && serves {
		return i18n.Msg(loc, "prestige.squad.proposal.why.axis", i18n.Params{
			"axis":  weak.Label,
			"value": fmt.Sprintf("%.0f", *weak.Value),
		})
	}
	return i18n.Msg(loc, "prestige.squad.proposal.why.default", nil)
}
