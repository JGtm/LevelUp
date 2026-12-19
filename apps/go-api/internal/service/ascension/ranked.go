package ascension

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

// Échelle de la valeur de CSR : six sous-paliers de 50 points par palier, des paliers de 300 points, Onyx
// à partir de 1 500 (Bronze = 0). Le sous-palier suivant d'un joueur de palier `ord` (1 = Bronze) et de
// sous-palier `sub` entre à (ord-1)*csrTierSpan + sub*csrSubTierSpan ; le premier sous-palier du palier
// suivant, à ord*csrTierSpan.
const (
	csrTierSpan    = 300.0
	csrSubTierSpan = 50.0
	csrSubTiers    = 6
	csrOnyxOrdinal = 6
)

// nextRankedTier rend le prochain sous-palier de CSR dans la playlist classée la plus jouée de la fenêtre.
// Nil sans CSR, au sommet (Onyx), ou quand la valeur contredit le palier annoncé (écart nul ou plus large qu un sous-palier) :
// un écart faux vaut moins qu'aucun écart.
func (s *Service) nextRankedTier(ctx context.Context, sc Scope, windowIDs []string, loc i18n.Locale) *domain.AscensionRankedTier {
	csr, err := sc.Dims.RankedPlaylistCSR(ctx, windowIDs)
	if err != nil {
		slog.WarnContext(ctx, "ascension: CSR classé illisible", "err", err)
		return nil
	}
	if csr == nil {
		return nil
	}
	ord := analysis.CSRTierOrdinal(csr.Tier)
	if ord == 0 || ord >= csrOnyxOrdinal {
		return nil
	}
	nextLower := float64(ord-1)*csrTierSpan + float64(csr.SubTier)*csrSubTierSpan
	if csr.SubTier >= csrSubTiers {
		nextLower = float64(ord) * csrTierSpan
	}
	gap := nextLower - csr.Value
	sub := csr.SubTier
	current, next := analysis.BuildCSRTierLabel(csr.Tier, &sub, loc), analysis.NextSubTierLabel(csr.Tier, sub, loc)
	if gap <= 0 || gap > csrSubTierSpan || current == nil || next == nil {
		return nil
	}
	return &domain.AscensionRankedTier{
		PlaylistLabel: csr.PlaylistName,
		Current:       domain.AscensionTierRef{Label: *current, Value: csr.Value},
		Next:          domain.AscensionTierRef{Label: *next, Value: nextLower},
		Gap:           gap,
	}
}
