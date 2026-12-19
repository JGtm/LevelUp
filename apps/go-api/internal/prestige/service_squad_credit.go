package prestige

import (
	"context"
	"log/slog"
)

// service_squad_credit.go — points de prestige à la réussite d'un objectif d'escouade (D-30).

// creditSquadSuccess crédite les points d'un objectif d'escouade réussi (règle : squad_success.go) à chaque
// participant inscrit, par le chemin du crédit d'un objectif personnel (PrestigeRepo.EmitEventOnce, événement
// mono-titre). Le montant est la récompense du palier que le participant a choisi en rejoignant l'objectif
// (héroïque à défaut), avec le multiplicateur d'escouade. Un membre du roster non inscrit n'est pas crédité.
//
// Un seul crédit par (objectif, participant) : l'écriture est conditionnelle (PrestigeRepo.EmitEventOnce), un
// événement `squad_challenge` portant l'identifiant de l'objectif existant pour le membre n'est pas doublé,
// même quand deux synchronisations de membres, chacune avec son propre service, évaluent l'objectif en même
// temps. Un échec d'écriture est loggé et laisse le membre sans événement : la prochaine évaluation le rejoue.
// Des participants illisibles ne permettent pas de décider : rien n'est versé, la prochaine évaluation reprend.
func (s *service) creditSquadSuccess(ctx context.Context, sc SquadChallenge, members []SquadMember, progress []SquadParticipantProgress) []SquadCredit {
	if s.deps.Prestige == nil {
		return nil
	}
	parts, err := s.deps.SquadChallenges.ListParticipants(ctx, sc.ID)
	if err != nil {
		slog.WarnContext(ctx, "prestige: squad credit — participants unavailable, retried at next evaluation",
			"squad_challenge_id", sc.ID, "err", err)
		return nil
	}
	if !squadSucceeded(enrolledFromProgress(parts, members, progress)) {
		return nil
	}
	var credits []SquadCredit
	now := s.deps.Now()
	for _, p := range parts {
		if p.UserID == "" {
			continue
		}
		tier, pp := squadMemberReward(s.deps.Tuning, parts, p.UserID)
		if pp <= 0 {
			continue
		}
		ev := PrestigeEvent{
			ID:         newID("pe"),
			UserID:     p.UserID,
			TitleSlug:  sc.TitleSlug,
			SourceType: SourceSquadChallenge,
			SourceID:   sc.ID,
			PPAmount:   pp,
			Tier:       tier,
			CreatedAt:  now,
		}
		from := s.levelIndex(ctx, p.UserID, sc.TitleSlug)
		written, err := s.deps.Prestige.EmitEventOnce(ctx, ev)
		if err != nil {
			slog.WarnContext(ctx, "prestige: squad credit — emit event failed, retried at next evaluation",
				"squad_challenge_id", sc.ID, "user_id", p.UserID, "err", err)
			continue
		}
		if !written {
			continue // déjà crédité
		}
		slog.InfoContext(ctx, "prestige: squad objective credited",
			"squad_challenge_id", sc.ID, "user_id", p.UserID, "pp", pp, "tier", tier)
		// La série du membre au moment du crédit, pas celle du membre dont la synchronisation évalue.
		bonus := s.creditStreakBonus(ctx, streakBonusCredit{
			UserID: p.UserID, TitleSlug: sc.TitleSlug, SourceKey: streakBonusSquad + sc.ID, Base: pp, At: now,
		})
		credit := SquadCredit{UserID: p.UserID, Xuid: memberXuid(members, p.UserID), SquadChallengeID: sc.ID, PP: pp + bonus, LevelFrom: from, LevelTo: -1}
		if up, err := s.GetUserPrestige(ctx, p.UserID, sc.TitleSlug); err == nil && up.Level != nil {
			credit.LevelTo, credit.TotalPP = up.Level.Index, up.TotalPP
		}
		credits = append(credits, credit)
	}
	return credits
}

// memberXuid rend le xuid du membre d'escouade que désigne userID, "" s'il n'est pas au roster.
func memberXuid(members []SquadMember, userID string) string {
	for _, m := range members {
		if m.UserID == userID {
			return m.Xuid
		}
	}
	return ""
}

// levelIndex lit l'indice du niveau de prestige d'un membre ; -1 quand il n'est pas lu.
func (s *service) levelIndex(ctx context.Context, userID, titleSlug string) int {
	up, err := s.GetUserPrestige(ctx, userID, titleSlug)
	if err != nil || up.Level == nil {
		return -1
	}
	return up.Level.Index
}

// squadMemberReward rend le palier et les points de prestige qu'un membre gagne à la réussite d'un objectif
// d'escouade : le palier choisi en rejoignant l'objectif (héroïque à défaut), avec le multiplicateur
// d'escouade. Source unique du montant, partagée par le crédit réel et par la valeur affichée.
func squadMemberReward(tuning Tuning, parts []SquadChallengeParticipant, userID string) (Tier, int) {
	tier := TierHeroic
	for _, p := range parts {
		if p.UserID == userID && p.ChosenTier.Valid() {
			tier = p.ChosenTier
		}
	}
	return tier, PPForCompletion(tuning, tier, true, DataFull)
}

// squadSettled dit si l'objectif est réglé : chaque participant inscrit l'a réussi et a reçu ses points. Un
// objectif réglé ne change plus (la réussite d'un participant ne se défait pas) : le réévaluer à chaque
// synchronisation relirait les matchs communs pour rien. Tant qu'un participant réussi n'a pas reçu ses
// points (échec d'écriture), l'objectif n'est pas réglé et se rejoue. Une lecture impossible n'est pas un
// règlement.
func (s *service) squadSettled(ctx context.Context, sc SquadChallenge) bool {
	if s.deps.Prestige == nil {
		return false
	}
	parts, err := s.deps.SquadChallenges.ListParticipants(ctx, sc.ID)
	if err != nil || !squadSucceeded(enrolledFromParticipants(parts)) {
		return false
	}
	for _, p := range parts {
		events, err := s.deps.Prestige.ListEvents(ctx, p.UserID, sc.TitleSlug, sc.CreatedAt)
		if err != nil || !hasSquadCredit(events, sc.ID) {
			return false
		}
	}
	return true
}

// hasSquadCredit dit si les événements portent le crédit de cet objectif d'escouade.
func hasSquadCredit(events []PrestigeEvent, squadChallengeID string) bool {
	for _, ev := range events {
		if ev.SourceType == SourceSquadChallenge && ev.SourceID == squadChallengeID {
			return true
		}
	}
	return false
}
