// Package ascension assemble les pages de la section Ascension : ce fichier et ses voisins `journey_*.go`
// portent l'onglet Parcours.
package ascension

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/progression/streaks"
)

const (
	// JourneyDefaultLimit est le nombre d'événements servis quand la requête n'en demande pas.
	JourneyDefaultLimit = 50
	// JourneyMaxLimit borne le nombre d'événements qu'une requête peut demander.
	JourneyMaxLimit = 200
	// journeyCalendarDays : jours du calendrier d'activité, treize semaines.
	journeyCalendarDays = 91
	// journeyRecordHistoryLimit borne la lecture des records battus ; le journal n'en sert que la fenêtre.
	journeyRecordHistoryLimit = 200
)

// JourneyDeps réunit les sources du parcours. Progression, Activity et Rating sont obligatoires ; les autres
// sont facultatives : une source absente retire du parcours le bloc ou le genre d'événement qu'elle nourrit
// (module Prestige désactivé, titre sans paliers de note...).
type JourneyDeps struct {
	Progression port.ProgressionService
	Activity    port.JourneyActivitySource
	Rating      port.JourneyRatingSource
	Objectives  port.JourneyObjectivesSource
	Prestige    port.JourneyPrestigeSource
	Tiers       port.JourneyTierSource
	Milestones  port.JourneyMilestoneSource
	// GameChallenges : défis officiels du jeu terminés (genre « defi » et bilan hebdomadaire).
	GameChallenges port.JourneyGameChallengeSource
	// Levels : niveaux de prestige gagnés (genre « niveau »).
	Levels port.JourneyLevelSource
	// Campaigns : caps clos ou abandonnés (genre « cap »), lus par le port des campagnes ; seule Ended est lue.
	Campaigns port.CampaignService
}

// JourneyService assemble le parcours d'un joueur en lecture seule.
type JourneyService struct {
	d JourneyDeps
}

var _ port.AscensionJourneyService = (*JourneyService)(nil)

// NewJourneyService construit le service.
func NewJourneyService(d JourneyDeps) *JourneyService {
	return &JourneyService{d: d}
}

// Journey assemble le parcours du joueur à l'instant `now`. Un joueur introuvable échoue ; la lecture d'une
// source qui échoue retire son bloc de la réponse, après un avertissement au journal : une page de parcours
// partielle vaut mieux qu'une page absente.
func (s *JourneyService) Journey(
	ctx context.Context, playerSlug, titleSlug string, q port.AscensionJourneyQuery, now time.Time,
) (domain.AscensionJourney, error) {
	now = now.UTC()
	loc := i18n.FromContext(ctx)
	eventsSince := now.AddDate(-1, 0, 0)

	out := domain.AscensionJourney{
		RatingYear:     []domain.AscensionJourneyPoint{},
		Events:         []domain.AscensionJourneyEvent{},
		RatingMarks:    []domain.AscensionJourneyEvent{},
		Records:        []domain.AscensionJourneyRecord{},
		Calendar:       []domain.ActivityDay{},
		Streaks:        []domain.AscensionJourneyStreak{},
		NextMilestones: []domain.AscensionJourneyMilestone{},
		GameChallenges: []domain.AscensionJourneyGameWeek{},
	}

	// Les séries sont lues d'abord : c'est la première lecture du joueur, elle dit s'il existe.
	streakList, err := s.d.Progression.Streaks(ctx, playerSlug, titleSlug)
	if isPlayerNotFound(err) {
		return out, err
	}
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: streaks unavailable", "player", playerSlug, "err", err)
	}
	// Une série que la dernière synchronisation a laissée active mais que le joueur a cessé d'alimenter est rompue
	// à la date courante, pas seulement à la prochaine évaluation.
	streakList = breakStaleStreaks(streakList, now)

	var events []domain.AscensionJourneyEvent
	events = append(events, journeyStreakEvents(streakList, eventsSince, loc)...)

	calendarStart := now.AddDate(0, 0, -journeyCalendarDays)
	out.Streaks = journeyCalendarStreaks(streakList, calendarStart, now)

	recordEvents := s.recordsBlock(ctx, &out, playerSlug, titleSlug, eventsSince, loc)
	events = append(events, recordEvents...)
	events = append(events, s.milestonesBlock(ctx, &out, playerSlug, titleSlug, eventsSince, loc)...)
	events = append(events, s.objectivesEvents(ctx, playerSlug, titleSlug, eventsSince, loc)...)
	events = append(events, s.tierEvents(ctx, playerSlug, eventsSince, loc)...)
	events = append(events, s.levelEvents(ctx, playerSlug, eventsSince, loc)...)
	events = append(events, s.capEvents(ctx, playerSlug, titleSlug, eventsSince, loc)...)
	events = append(events, s.gameChallengesBlock(ctx, &out, playerSlug, eventsSince, now, loc)...)

	s.calendarBlock(ctx, &out, playerSlug, calendarStart, now)
	s.ratingBlock(ctx, &out, playerSlug, eventsSince, now)
	var prestigeEvents []domain.AscensionJourneyEvent
	out.Prestige, prestigeEvents = s.prestigeBlock(ctx, playerSlug, titleSlug, streaks.BestMultiplier(streakList), now, eventsSince, loc)
	events = append(events, prestigeEvents...)

	// Les repères de la courbe de note sont pris avant le filtre et la limite du journal.
	marks := filterJourneyKinds(events, journeyRatingMarkKinds)
	sortJourneyEvents(marks)
	if len(marks) > 0 {
		out.RatingMarks = marks
	}
	events = filterJourneyKinds(events, q.Kinds)
	sortJourneyEvents(events)
	if limit := journeyLimit(q.Limit); len(events) > limit {
		events = events[:limit]
	}
	if len(events) > 0 {
		out.Events = events
	}
	return out, nil
}

// journeyLimit borne la limite demandée : défaut quand elle est absente, plafond sinon.
func journeyLimit(requested int) int {
	switch {
	case requested <= 0:
		return JourneyDefaultLimit
	case requested > JourneyMaxLimit:
		return JourneyMaxLimit
	default:
		return requested
	}
}

// isPlayerNotFound dit si l'échec est celui d'un joueur introuvable.
func isPlayerNotFound(err error) bool {
	var pe *port.ProgressionError
	return errors.As(err, &pe) && pe.Kind == port.ProgErrPlayerNotFound
}

// recordsBlock remplit les records du parcours et rend les événements des records battus.
func (s *JourneyService) recordsBlock(
	ctx context.Context, out *domain.AscensionJourney, playerSlug, titleSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	recs, err := s.d.Progression.Records(ctx, playerSlug, titleSlug, journeyRecordHistoryLimit)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: records unavailable", "player", playerSlug, "err", err)
		return nil
	}
	out.Records = journeyRecords(recs.PersonalBests, loc)
	return journeyRecordEvents(ctx, recs.History, since, loc)
}

// milestonesBlock remplit les prochains jalons du parcours et rend les événements des jalons obtenus.
func (s *JourneyService) milestonesBlock(
	ctx context.Context, out *domain.AscensionJourney, playerSlug, titleSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	list, err := s.d.Progression.Milestones(ctx, playerSlug, titleSlug)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: milestones unavailable", "player", playerSlug, "err", err)
		return nil
	}
	if s.d.Milestones != nil {
		values, verr := s.d.Milestones.MilestoneValues(ctx, playerSlug)
		if verr != nil {
			slog.WarnContext(ctx, "ascension journey: milestone values unavailable", "player", playerSlug, "err", verr)
		} else {
			out.NextMilestones = journeyNextMilestones(list, values, loc)
		}
	}
	return journeyMilestoneEvents(list, since, loc)
}

// objectivesEvents rend les événements des objectifs et des arcs terminés.
func (s *JourneyService) objectivesEvents(
	ctx context.Context, playerSlug, titleSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	if s.d.Objectives == nil {
		return nil
	}
	objs, arcs, err := s.d.Objectives.FinishedObjectives(ctx, playerSlug, titleSlug, since)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: objectives unavailable", "player", playerSlug, "err", err)
		return nil
	}
	return append(journeyObjectiveEvents(objs, loc), journeyArcEvents(arcs, loc)...)
}

// tierEvents rend les événements des paliers de note gagnés.
func (s *JourneyService) tierEvents(
	ctx context.Context, playerSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	if s.d.Tiers == nil {
		return nil
	}
	gains, err := s.d.Tiers.TierGains(ctx, playerSlug, since)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: tier gains unavailable", "player", playerSlug, "err", err)
		return nil
	}
	return journeyTierEvents(gains, loc)
}

// calendarBlock remplit le calendrier d'activité de la fenêtre : les jours où le joueur a joué.
func (s *JourneyService) calendarBlock(
	ctx context.Context, out *domain.AscensionJourney, playerSlug string, since, until time.Time,
) {
	matches, err := s.d.Activity.MatchDays(ctx, playerSlug, since, until)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: activity calendar unavailable", "player", playerSlug, "err", err)
		return
	}
	if days := journeyActivityDays(matches); len(days) > 0 {
		out.Calendar = days
	}
}

// ratingBlock remplit la note LUSR lissée des douze derniers mois.
func (s *JourneyService) ratingBlock(
	ctx context.Context, out *domain.AscensionJourney, playerSlug string, since, until time.Time,
) {
	points, err := s.d.Rating.RatingPoints(ctx, playerSlug, since, until)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: rating unavailable", "player", playerSlug, "err", err)
		return
	}
	out.RatingYear = journeyRatingYear(points)
}

// prestigeBlock rend le bloc Prestige, avec `bonus` le meilleur multiplicateur de série ; il reste absent sans source Prestige ou si sa lecture échoue. Les
// événements de points sont lus depuis `eventsSince` (la fenêtre du journal, plus longue que celle de la série
// hebdomadaire, que journeyWeeklyPoints borne elle-même) : les réussites d'objectifs d'escouade en tirent leurs
// événements du journal, car elles ne figurent dans la base d'aucun joueur.
func (s *JourneyService) prestigeBlock(
	ctx context.Context, playerSlug, titleSlug string, bonus float64, now, eventsSince time.Time, loc i18n.Locale,
) (*domain.AscensionJourneyPrestige, []domain.AscensionJourneyEvent) {
	if s.d.Prestige == nil {
		return nil, nil
	}
	state, err := s.d.Prestige.PrestigeState(ctx, playerSlug, titleSlug, eventsSince)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: prestige unavailable", "player", playerSlug, "err", err)
		return nil, nil
	}
	friends, ferr := s.d.Prestige.FriendsPoints(ctx, playerSlug, titleSlug)
	if ferr != nil {
		slog.WarnContext(ctx, "ascension journey: friends prestige unavailable", "player", playerSlug, "err", ferr)
	}
	return journeyPrestigeBlock(state, friends, bonus, now), journeySquadObjectiveEvents(state.Events, loc)
}

// levelEvents rend les événements des niveaux de prestige gagnés.
func (s *JourneyService) levelEvents(
	ctx context.Context, playerSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	if s.d.Levels == nil {
		return nil
	}
	gains, err := s.d.Levels.LevelGains(ctx, playerSlug, since)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: level gains unavailable", "player", playerSlug, "err", err)
		return nil
	}
	return journeyLevelEvents(gains, loc)
}
