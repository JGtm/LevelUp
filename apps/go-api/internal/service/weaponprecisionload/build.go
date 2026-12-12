package weaponprecisionload

import (
	"context"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Block calcule le bloc « Précision » d'un joueur sur un périmètre ; maxWeapons borne les lignes d'armes
// (0 = sans limite). « Toutes armes » porte son libellé dans la langue de la requête.
func (d *Data) Block(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, maxWeapons int,
) domain.PrecisionBlock {
	b := weaponprecision.BuildBlock(d.Input(xuid, matches), maxWeapons)
	b.Total.Label = AllWeaponsLabel(ctx)
	return b
}

// Series calcule la série de précision des Séries temporelles : la liste des armes, « Toutes armes »
// d'abord (identifiant vide, libellé de la langue de la requête), puis les points de la ligne choisie.
func (d *Data) Series(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, selectedWeaponID string,
) domain.PrecisionSeries {
	in := d.Input(xuid, matches)
	s := weaponprecision.BuildSeries(in, selectedWeaponID)
	total := weaponprecision.BuildBlock(in, 1).Total
	all := domain.PrecisionSeriesWeapon{Label: AllWeaponsLabel(ctx), HeadState: total.Head.State}
	s.Weapons = append([]domain.PrecisionSeriesWeapon{all}, s.Weapons...)
	return s
}

// TrendsRows calcule les lignes de la carte « Précision par arme » de Tendances ; la ligne « Toutes armes »
// porte son libellé dans la langue de la requête.
func (d *Data) TrendsRows(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, opts weaponprecision.TrendsOptions,
) []domain.TrendsWeaponRow {
	rows := weaponprecision.BuildTrendsRows(d.Input(xuid, matches), opts)
	for i := range rows {
		if rows[i].WeaponID == "" {
			rows[i].Label = AllWeaponsLabel(ctx)
		}
	}
	return rows
}

// LoadBlock charge le périmètre et calcule le bloc « Précision » du joueur du filtre. Retourne nil quand le
// chargement est nul (voir Load) ou que le périmètre ne compte aucun match : la page sert alors « pas de
// bloc ».
func LoadBlock(
	ctx context.Context,
	repo port.WeaponAccuracyRepository,
	sc Scope,
	matches []weaponprecision.ScopeMatch,
	maxWeapons int,
) *domain.PrecisionBlock {
	if len(matches) == 0 {
		return nil
	}
	d := Load(ctx, repo, sc)
	if d == nil {
		return nil
	}
	b := d.Block(ctx, "", matches, maxWeapons)
	return &b
}
