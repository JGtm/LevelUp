package ascension

import (
	"context"
	"errors"
	"log/slog"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/weapons"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// MaxWeaponRanges est le nombre maximal d'armes servies par weapon_ranges. Le minimum de frags par arme est
// analysis.WeaponRangeMinMeasured : en dessous, un quartile n'est que l'un des frags de l'échantillon.
const MaxWeaponRanges = 8

// weaponRanges rend la distance des frags du joueur par arme, sur les matchs du périmètre dans la fenêtre.
// Elle exige la capacité de positions par frag ; une lecture en échec est journalisée et laisse la liste
// vide. Les armes sans portée (contact, chute, environnement) ne sont pas des distances d'usage : écartées.
func (s *Service) weaponRanges(ctx context.Context, sc Scope, ids []string, loc i18n.Locale) []domain.AscensionWeaponRange {
	out := []domain.AscensionWeaponRange{}
	if !sc.has(games.CapFilmKillPositions) {
		return out
	}
	kills, err := sc.Dims.PlayerWeaponKills(ctx, port.DimRead{XUID: sc.XUID, MatchIDs: ids})
	if errors.Is(err, games.ErrCapabilityNotSupported) {
		return out
	}
	if err != nil {
		slog.WarnContext(ctx, "ascension: frags a distance mesuree illisibles", "err", err)
		return out
	}
	ranged := make([]analysis.MeasuredKill, 0, len(kills))
	for _, k := range kills {
		if !weapons.IsWithoutRange(k.WeaponKey) {
			ranged = append(ranged, k)
		}
	}
	top := analysis.WeaponKillQuartiles(ranged, analysis.WeaponRangeMinMeasured, MaxWeaponRanges)
	if len(top) == 0 {
		return out
	}
	keys := make([]string, 0, len(top))
	for _, w := range top {
		keys = append(keys, w.WeaponKey)
	}
	labels, err := sc.Dims.WeaponLabels(ctx, keys)
	if err != nil {
		slog.WarnContext(ctx, "ascension: libelles d'armes illisibles, repli sur les cles", "err", err)
	}
	for _, w := range top {
		weapon := domain.AscensionWeapon{Key: w.WeaponKey, Label: labels[w.WeaponKey].Name.PickOptional(loc)}
		if weapon.Label == "" {
			weapon.Label = w.WeaponKey
		}
		if sc.WeaponImage != nil {
			weapon.Image = sc.WeaponImage(w.WeaponKey)
		}
		out = append(out, domain.AscensionWeaponRange{Weapon: weapon, Kills: w.Kills, Median: w.Median, P25: w.P25, P75: w.P75})
	}
	return out
}
