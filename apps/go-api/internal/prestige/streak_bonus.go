package prestige

import (
	"context"
	"log/slog"
	"math"
	"time"
)

// streak_bonus.go : bonus de série sur les points de prestige crédités à la réussite d'un objectif, d'un arc
// ou d'un objectif d'escouade.

// StreakMultiplierSource rend le multiplicateur de points des séries d'un joueur sur un titre : 1 sans série en
// cours, sinon le plus grand multiplicateur de ses séries non cassées (streaks.BestMultiplier). userID est
// l'identifiant de joueur des événements de prestige.
type StreakMultiplierSource interface {
	StreakMultiplier(ctx context.Context, userID, titleSlug string) (float64, error)
}

// Préfixes de l'identifiant de source d'un événement de bonus : ils tiennent les identifiants d'objectif,
// d'arc et d'objectif d'escouade dans des espaces séparés, sous la clé d'unicité de EmitEventOnce.
const (
	streakBonusChallenge = "challenge:"
	streakBonusArc       = "arc:"
	streakBonusSquad     = "squad_challenge:"
)

// streakBonusCredit décrit le crédit de base sur lequel porte un bonus de série.
type streakBonusCredit struct {
	UserID    string
	TitleSlug string
	// SourceKey : identifiant de source de l'événement de bonus (préfixe + identifiant de l'objet réussi).
	SourceKey string
	// Base : points du crédit de base déjà écrit.
	Base int
	At   time.Time
}

// creditStreakBonus crédite au joueur, en plus des `Base` points déjà crédités, round(Base × (multiplicateur - 1))
// points dans un événement SourceStreak séparé ; l'événement de base garde son montant. Sans source, sans série
// (multiplicateur 1) ou pour une base nulle, rien n'est écrit. Le bonus est unique par (joueur, titre,
// SourceKey) : un rejeu ne le double pas (PrestigeRepo.EmitEventOnce).
//
// Une lecture de série ou une écriture en échec est journalisée et rend 0 : le crédit de base, déjà écrit,
// n'en dépend jamais. Rend les points de bonus écrits.
func (s *service) creditStreakBonus(ctx context.Context, c streakBonusCredit) int {
	if s.deps.Streaks == nil || c.Base <= 0 {
		return 0
	}
	mult, err := s.deps.Streaks.StreakMultiplier(ctx, c.UserID, c.TitleSlug)
	if err != nil {
		slog.WarnContext(ctx, "prestige: streak bonus — streak unavailable, base credit kept",
			"user_id", c.UserID, "source", c.SourceKey, "err", err)
		return 0
	}
	bonus := int(math.Round(float64(c.Base) * (mult - 1)))
	if bonus <= 0 {
		return 0
	}
	ev := PrestigeEvent{
		ID:         newID("pe"),
		UserID:     c.UserID,
		TitleSlug:  c.TitleSlug,
		SourceType: SourceStreak,
		SourceID:   c.SourceKey,
		PPAmount:   bonus,
		CreatedAt:  c.At,
	}
	written, err := s.deps.Prestige.EmitEventOnce(ctx, ev)
	if err != nil {
		slog.WarnContext(ctx, "prestige: streak bonus — emit event failed, base credit kept",
			"user_id", c.UserID, "source", c.SourceKey, "err", err)
		return 0
	}
	if !written {
		return 0
	}
	slog.InfoContext(ctx, "prestige: streak bonus credited",
		"user_id", c.UserID, "source", c.SourceKey, "base_pp", c.Base, "bonus_pp", bonus, "multiplier", mult)
	return bonus
}
