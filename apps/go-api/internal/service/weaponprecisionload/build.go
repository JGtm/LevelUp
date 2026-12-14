package weaponprecisionload

import (
	"context"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// BlockOptions règle ce qu'une page sert du bloc « Précision ».
type BlockOptions struct {
	// MaxWeapons borne les lignes d'armes ; 0 = sans limite.
	MaxWeapons int
	// IncompleteMatches sert la liste des matchs au film incomplet ; seule la note des Sessions la lit.
	IncompleteMatches bool
}

// Block calcule le bloc « Précision » d'un joueur sur un périmètre. « Toutes armes » porte son libellé dans la
// langue de la requête.
func (d *Data) Block(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, opts BlockOptions,
) domain.PrecisionBlock {
	b := weaponprecision.BuildBlock(d.Input(xuid, matches), opts.MaxWeapons)
	b.Total.Label = AllWeaponsLabel(ctx)
	if !opts.IncompleteMatches {
		b.IncompleteMatches = nil
	}
	return b
}

// Series calcule la série de précision des Séries temporelles : la liste des armes, « Toutes armes »
// d'abord (identifiant vide, libellé de la langue de la requête), les rôles, puis les points de la ligne
// choisie (une arme, un rôle ou « Toutes armes »).
func (d *Data) Series(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, choice weaponprecision.SeriesChoice,
) domain.PrecisionSeries {
	in := d.Input(xuid, matches)
	s := weaponprecision.BuildSeries(in, choice)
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

// TrendsZones calcule la carte « Zones touchées » de Tendances pour une arme (weaponID vide = « Toutes armes »).
// La liste « Arme » commence par « Toutes armes » (identifiant vide, libellé de la langue de la requête). Nil
// quand le titre ne sert pas les zones : la carte est alors absente de la réponse.
func (d *Data) TrendsZones(
	ctx context.Context, xuid string, matches []weaponprecision.ScopeMatch, weaponID string,
	opts weaponprecision.TrendsOptions,
) *domain.TrendsWeaponZones {
	if !d.zonesAvailable {
		return nil
	}
	z := weaponprecision.BuildTrendsZones(d.Input(xuid, matches), weaponID, opts)
	all := domain.TrendsZonesWeapon{Label: AllWeaponsLabel(ctx)}
	z.Weapons = append([]domain.TrendsZonesWeapon{all}, z.Weapons...)
	return &z
}

// LoadBlock charge le périmètre et calcule le bloc « Précision » du joueur du filtre. Retourne nil quand le
// chargement est nul (voir Load) ou que le périmètre ne compte aucun match : la page sert alors « pas de
// bloc ».
func LoadBlock(
	ctx context.Context,
	repo port.WeaponAccuracyRepository,
	sc Scope,
	matches []weaponprecision.ScopeMatch,
	opts BlockOptions,
) *domain.PrecisionBlock {
	if len(matches) == 0 {
		return nil
	}
	d := Load(ctx, repo, sc)
	if d == nil {
		return nil
	}
	b := d.Block(ctx, "", matches, opts)
	return &b
}
