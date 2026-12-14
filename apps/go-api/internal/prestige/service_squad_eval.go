package prestige

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// squadProgressFor calcule, SANS rien écrire, la progression de chaque membre
// du roster sur un défi d'escouade : métrique du template, roster, coéquipiers
// connus (no-overlap), matchs comptants, agrégation cumulative. Source unique du
// calcul, partagée par la lecture de la liste des défis et par l'évaluation
// écrivante après sync.
func (s *service) squadProgressFor(ctx context.Context, sc SquadChallenge) ([]SquadMember, []SquadParticipantProgress, error) {
	if s.deps.SquadMatches == nil {
		return nil, nil, fmt.Errorf("%w: provider de matchs d'escouade indisponible", ErrInvalidInput)
	}
	metric, err := s.squadChallengeMetric(ctx, sc)
	if err != nil {
		return nil, nil, err
	}
	members, err := s.deps.Squads.ListMembers(ctx, sc.SquadID)
	if err != nil {
		return nil, nil, fmt.Errorf("list members: %w", err)
	}
	roster := rosterXUIDs(members)
	if len(roster) == 0 {
		return nil, nil, fmt.Errorf("%w: escouade sans membre", ErrInvalidInput)
	}
	other := s.otherKnownTeammates(ctx, sc.SquadID, members, roster)
	limit := squadWindowLimit(sc.WindowType, sc.WindowValue)
	// Borne basse temporelle : jamais avant created_at, resserrée par la fenêtre
	// pour rolling_days.
	since := squadEvalSince(sc, s.deps.Now())
	matches, err := s.deps.SquadMatches.SquadMatchMetrics(ctx, roster, sc.TitleSlug, metric, limit, since)
	if err != nil {
		return nil, nil, fmt.Errorf("squad match metrics: %w", err)
	}
	return members, AggregateSquadProgress(roster, other, matches, sc.TargetPerMember), nil
}

// squadMemberViews projette la progression calculée sur les membres de
// l'escouade, dans l'ordre du roster.
func squadMemberViews(members []SquadMember, progress []SquadParticipantProgress, parts []SquadChallengeParticipant, target float64) []SquadMemberProgress {
	enrolled := make(map[string]bool, len(parts))
	for _, p := range parts {
		enrolled[p.UserID] = true
	}
	byXUID := make(map[string]SquadParticipantProgress, len(progress))
	for _, p := range progress {
		byXUID[p.Xuid] = p
	}
	out := make([]SquadMemberProgress, 0, len(members))
	for _, m := range members {
		if m.Xuid == "" {
			continue
		}
		p := byXUID[m.Xuid]
		out = append(out, SquadMemberProgress{
			Gamertag: m.Gamertag,
			Value:    p.Value,
			Target:   target,
			Reached:  target > 0 && p.Value >= target,
			Enrolled: m.UserID != "" && enrolled[m.UserID],
		})
	}
	return out
}

// EvaluateSquadChallengesForUser évalue et persiste les défis d'escouade en
// cours des escouades d'un joueur. Appelée après la sync d'un membre (hook
// Prestige post-sync), sans garde d'acteur : c'est le système qui agit. Les
// défis expirés ne sont plus évalués. Best-effort par défi : une erreur est
// loggée et n'arrête pas les autres.
func (s *service) EvaluateSquadChallengesForUser(ctx context.Context, userID, titleSlug string) ([]SquadCredit, error) {
	if userID == "" {
		return nil, fmt.Errorf("%w: user_id requis", ErrInvalidInput)
	}
	if s.deps.SquadMatches == nil || s.deps.Squads == nil || s.deps.SquadChallenges == nil {
		return nil, nil
	}
	squads, err := s.deps.Squads.ListSquadsForUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list squads: %w", err)
	}
	var credits []SquadCredit
	now := s.deps.Now()
	evaluated := 0
	for _, sq := range squads {
		c, n := s.evaluateSquad(ctx, sq.ID, titleSlug, now)
		credits = append(credits, c...)
		evaluated += n
	}
	slog.InfoContext(ctx, "prestige: squad challenges evaluated after sync",
		"user_id", userID, "title_slug", titleSlug, "squads", len(squads), "evaluated", evaluated)
	return credits, nil
}

// persistSquadProgress écrit la progression des membres-users (ceux ayant un
// user_id, donc une ligne squad_challenge_participant). Les amis hors-app ont
// compté pour le no-overlap mais ne sont pas persistés. Une ligne dont la
// valeur et l'état de réussite n'ont pas changé n'est pas réécrite (l'écriture
// est append-only : sans cela chaque sync ajouterait une ligne par membre), et
// la date de réussite déjà posée est conservée.
func (s *service) persistSquadProgress(ctx context.Context, squadChallengeID string, members []SquadMember, progress []SquadParticipantProgress) {
	userIDByXUID := make(map[string]string, len(members))
	for _, m := range members {
		if m.UserID != "" {
			userIDByXUID[m.Xuid] = m.UserID
		}
	}
	current := s.currentSquadParticipants(ctx, squadChallengeID)
	for _, p := range progress {
		userID := userIDByXUID[p.Xuid]
		if userID == "" {
			continue
		}
		prev, known := current[userID]
		completedAt := s.squadCompletedAt(prev, p)
		if known && prev.CurrentValue == p.Value && (prev.CompletedAt == nil) == (completedAt == nil) {
			continue
		}
		if err := s.deps.SquadChallenges.UpdateParticipantProgress(ctx, squadChallengeID, userID, p.Value, completedAt); err != nil {
			slog.WarnContext(ctx, "prestige: update squad progress failed",
				"squad_challenge_id", squadChallengeID, "user_id", userID, "err", err)
		}
	}
}

// evaluateSquad évalue les défis en cours d'une escouade pour le titre et rend les crédits et le nombre de
// défis évalués. Une lecture ou une évaluation en échec est journalisée et ne touche pas les autres défis.
func (s *service) evaluateSquad(ctx context.Context, squadID, titleSlug string, now time.Time) ([]SquadCredit, int) {
	list, err := s.deps.SquadChallenges.ListBySquad(ctx, squadID)
	if err != nil {
		slog.WarnContext(ctx, "prestige: squad challenges unavailable for post-sync evaluation",
			"squad_id", squadID, "err", err)
		return nil, 0
	}
	var credits []SquadCredit
	evaluated := 0
	for _, sc := range list {
		if sc.TitleSlug != titleSlug || (sc.ExpiresAt != nil && sc.ExpiresAt.Before(now)) {
			continue
		}
		if s.squadSettled(ctx, sc) {
			continue
		}
		members, progress, err := s.squadProgressFor(ctx, sc)
		if err != nil {
			slog.WarnContext(ctx, "prestige: squad challenge evaluation failed",
				"squad_challenge_id", sc.ID, "err", err)
			continue
		}
		s.persistSquadProgress(ctx, sc.ID, members, progress)
		credits = append(credits, s.creditSquadSuccess(ctx, sc, members, progress)...)
		evaluated++
	}
	return credits, evaluated
}

// currentSquadParticipants rend les lignes de participants du défi par user_id ; une lecture en échec est
// journalisée et rend une table vide (la progression est alors écrite sans comparaison).
func (s *service) currentSquadParticipants(ctx context.Context, squadChallengeID string) map[string]SquadChallengeParticipant {
	current := map[string]SquadChallengeParticipant{}
	parts, err := s.deps.SquadChallenges.ListParticipants(ctx, squadChallengeID)
	if err != nil {
		slog.WarnContext(ctx, "prestige: squad participants unavailable, progress written unconditionally",
			"squad_challenge_id", squadChallengeID, "err", err)
	}
	for _, p := range parts {
		current[p.UserID] = p
	}
	return current
}

// squadCompletedAt rend la date de réussite d'un participant : celle déjà posée est conservée, une réussite
// neuve prend l'heure courante, un participant qui n'a pas réussi n'en a pas.
func (s *service) squadCompletedAt(prev SquadChallengeParticipant, p SquadParticipantProgress) *time.Time {
	if !p.Completed {
		return nil
	}
	if prev.CompletedAt != nil {
		return prev.CompletedAt
	}
	now := s.deps.Now()
	return &now
}
