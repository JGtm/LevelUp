package main

// Le plan par mode d'une carte : ce que les fermants de sa variante (portes, grilles, barrières, bloqueurs de
// joueur étiquetés par mode) retirent du plan commun selon le mode joué, et l'image plan de chaque famille de
// mode dont le plan diffère du commun. Un seul calcul pour la cuisson et pour `-plan-seul`.
//
// Le calcul est celui de la brique des cartes (`himap.CalculePlanParMode`, principe d'OpenSpartan Cartographer,
// Den, licence MIT) ; ce fichier le nourrit (la variante de la carte, la boîte du modèle des portes lue dans
// les modules Forge, la part permise de la carte) et en habille le résultat pour le sidecar. Le choix du
// radical d'un mode joué n'est pas ici : il appartient au serveur, qui lit la table du titre.

import (
	"context"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/hinavmesh"
	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// Précision d'écriture du plan par mode : le centième de m2 pour une aire, le dix-millième pour une part, le
// centimètre pour une position.
const (
	pasAireModes     = 100.0
	pasPartModes     = 10000.0
	pasPositionModes = 100.0
)

// planModesFond est le plan par mode d'une carte : ce que le sidecar porte (`Modes`, sans les noms d'image,
// que `poseLePlanParMode` pose au moment d'écrire) et l'image de chaque famille qui diffère du plan commun.
type planModesFond struct {
	Modes  *mapfondsidecar.MapBackgroundPlanModes
	Images map[string]*image.RGBA
}

// calculePlanParMode calcule le plan par mode d'une carte : `m` son maillage, `garde` les faces du plan
// commun (nil : toutes), `v` sa variante, `cal` le cadre du fond publié, `boites` la boîte du modèle des
// portes (nil : cylindre de la brique), `partMax` la part du plan commun qu'une famille peut retirer (0 : celle
// de la brique). Nil, sans erreur, sans variante : la carte n'a que le plan commun.
func calculePlanParMode(ctx context.Context, m *hinavmesh.Maillage, garde []bool, v *mapvar.Variant,
	cal himap.CalageFond, boites map[int32][2][3]float64, partMax float64) (*planModesFond, error) {
	if m == nil || v == nil {
		return nil, nil
	}
	p, err := himap.CalculePlanParMode(ctx, m, garde, v, himap.OptionsPlanParMode{BoitesDesModeles: boites, PartMax: partMax})
	if err != nil {
		return nil, fmt.Errorf("plan par mode : %w", err)
	}
	pm := &planModesFond{
		Modes:  &mapfondsidecar.MapBackgroundPlanModes{Degradation: p.Bilan.Degradation},
		Images: map[string]*image.RGBA{},
	}
	retraits := map[string]himap.RetraitFamille{}
	for _, f := range p.Familles {
		retraits[f.Famille] = f
	}
	for _, b := range p.Bilan.Familles {
		famille := mapfondsidecar.MapBackgroundPlanFamily{Family: b.Famille, Status: b.Statut}
		if !mapfondsidecar.FamilleSure(b.Famille) {
			return nil, fmt.Errorf("plan par mode : nom de famille %q refuse", b.Famille)
		}
		if r, ok := retraits[b.Famille]; ok {
			famille.AreaM2, famille.Share = arrondiA(r.Aire, pasAireModes), arrondiA(r.Part, pasPartModes)
			famille.Regions = regionsDuSidecar(r.Regions)
			img, err := himap.PlanPNG(m, r.Garde(m, garde), cal)
			if err != nil {
				return nil, fmt.Errorf("image plan de la famille %s : %w", b.Famille, err)
			}
			pm.Images[b.Famille] = img
		} else if b.Statut == himap.StatutFamilleRefusee {
			famille.AreaM2, famille.Share = arrondiA(b.AireRetiree, pasAireModes), arrondiA(b.Part, pasPartModes)
		}
		pm.Modes.Families = append(pm.Modes.Families, famille)
	}
	return pm, nil
}

// regionsDuSidecar convertit les régions retirées de la brique en celles du sidecar : l'aire, le centre et les
// raisons, sans les faces ni le contour (le plan de la famille est son image).
func regionsDuSidecar(regions []himap.RegionRetiree) []mapfondsidecar.MapBackgroundPlanRegion {
	out := make([]mapfondsidecar.MapBackgroundPlanRegion, 0, len(regions))
	for _, r := range regions {
		reg := mapfondsidecar.MapBackgroundPlanRegion{
			AreaM2: arrondiA(r.Aire, pasAireModes),
			Center: [2]float64{arrondiA(r.Centre[0], pasPositionModes), arrondiA(r.Centre[1], pasPositionModes)},
		}
		for _, ra := range r.Raisons {
			reg.Reasons = append(reg.Reasons, mapfondsidecar.MapBackgroundPlanReason{
				Object: ra.Objet, Name: ra.Nom, Kind: string(ra.Genre), Tags: ra.Etiquettes,
				Position: [3]float64{arrondiA(ra.Position[0], pasPositionModes), arrondiA(ra.Position[1], pasPositionModes),
					arrondiA(ra.Position[2], pasPositionModes)},
			})
		}
		out = append(out, reg)
	}
	return out
}

// poseLePlanParMode écrit l'image de chaque famille qui diffère du plan commun (`<cle>.plan.<famille>.png`),
// pose le plan par mode et les noms de ces images dans le sidecar `s`, et retire les images de famille que le
// sidecar ne nomme plus (une famille qui ne diffère plus, une carte sans plan par mode). Une image impossible à
// écrire est journalisée : la famille reste sans image, donc au plan commun (`ImageDuRadical` ne rend que des noms d image non vides).
func poseLePlanParMode(ctx context.Context, dir, cle string, pm *planModesFond, s *mapfondsidecar.MapBackground) {
	s.PlanModes = nil
	gardees := map[string]bool{}
	if pm != nil {
		s.PlanModes = pm.Modes
		for i, f := range pm.Modes.Families {
			img, ok := pm.Images[f.Family]
			if !ok {
				continue
			}
			nom := mapfondsidecar.NomImagePlanFamille(cle, f.Family, ".png")
			if _, err := ecritPNG(filepath.Join(dir, nom), img); err != nil {
				slog.ErrorContext(ctx, "mapfond: image plan de famille impossible, la famille garde le plan commun",
					"err", err, "carte", cle, "famille", f.Family)
				continue
			}
			pm.Modes.Families[i].Image = nom
			gardees[nom] = true
		}
	}
	retireLesImagesDeFamilleNonNommees(ctx, dir, cle, gardees)
}

// retireLesImagesDeFamilleNonNommees supprime les images plan de famille de la carte `cle` que le sidecar
// ne nomme plus, quelle que soit leur extension (`.png` écrite par la cuisson, `.webp` convertie).
func retireLesImagesDeFamilleNonNommees(ctx context.Context, dir, cle string, gardees map[string]bool) {
	fichiers, err := filepath.Glob(filepath.Join(dir, cle+".plan.*"))
	if err != nil {
		slog.WarnContext(ctx, "mapfond: images de famille non listees", "err", err, "carte", cle)
		return
	}
	for _, f := range fichiers {
		nom := filepath.Base(f)
		c, _, ok := mapfondsidecar.CleEtFamilleDeImagePlanFamille(nom)
		if !ok || c != cle || gardees[nom] {
			continue
		}
		if err := os.Remove(f); err != nil {
			slog.WarnContext(ctx, "mapfond: image de famille perimee non retiree", "err", err, "carte", cle, "fichier", nom)
			continue
		}
		slog.InfoContext(ctx, "mapfond: image de famille perimee retiree", "carte", cle, "fichier", nom)
	}
}

// resumeDuPlanParMode rend, pour le rapport, une ligne par famille évaluée : « famille statut aire (part) ».
func resumeDuPlanParMode(pm *mapfondsidecar.MapBackgroundPlanModes) string {
	if pm == nil {
		return "-"
	}
	if pm.Degradation != "" {
		return pm.Degradation
	}
	var out string
	for i, f := range pm.Families {
		if i > 0 {
			out += " ; "
		}
		out += f.Family + " " + f.Status
		if f.AreaM2 > 0 {
			out += fmt.Sprintf(" %.1f m2 (%.1f %%) %d regions", f.AreaM2, 100*f.Share, len(f.Regions))
		}
	}
	return out
}

// planParModeDe calcule le plan par mode de la carte `cle` : les fermants de la variante `v` sur le maillage
// `m`, dans le plan commun `garde`, au cadre `cal`. Nil, sans erreur, sans variante.
func (e *environnement) planParModeDe(ctx context.Context, cle string, m *hinavmesh.Maillage, garde []bool,
	v *mapvar.Variant, cal himap.CalageFond) (*planModesFond, error) {
	if v == nil {
		return nil, nil
	}
	boites := e.boitesDesFermants(ctx, v.Objects)
	return calculePlanParMode(ctx, m, garde, v, cal, boites, valeurDe(e, cle, levierPartRetraitMax))
}

// planParModeOuNil est la forme de la cuisson complète : un plan par mode impossible est journalisé et la carte
// est publiée sans lui, avec son plan commun, comme un plan impossible l'est pour le plan commun.
func (e *environnement) planParModeOuNil(ctx context.Context, c cible, pf *planFond, cal himap.CalageFond) *planModesFond {
	pm, err := e.planParModeDe(ctx, c.cle, c.maillage, pf.Retenues.Garde, c.variante, cal)
	if err != nil {
		slog.ErrorContext(ctx, "mapfond: plan par mode impossible, carte publiee avec son plan commun", "err", err, "carte", c.cle)
		return nil
	}
	if c.variante == nil {
		slog.InfoContext(ctx, "mapfond: aucune variante lisible, pas de plan par mode", "carte", c.cle)
	}
	return pm
}

// poseLePlanParModeDeLaCuisson pose le plan par mode d'une carte cuite : celui de son plan (nil : aucun, et les
// images de famille d'une cuisson précédente sont retirées). Sans plan commun, pas de plan par mode.
func poseLePlanParModeDeLaCuisson(ctx context.Context, dir, cle string, pf *planFond, s *mapfondsidecar.MapBackground) {
	var pm *planModesFond
	if pf != nil && s.Plan != nil {
		pm = pf.ParMode
	}
	poseLePlanParMode(ctx, dir, cle, pm, s)
}

// poseLePlanParModeSeul est la forme de `-plan-seul` : le plan par mode se refait quand la carte a une variante
// lisible ; sans elle, celui du sidecar publié reste tel qu'il est (le refaire le ferait disparaître).
func (e *environnement) poseLePlanParModeSeul(ctx context.Context, c carteDuPlan, pf *planFond, cal himap.CalageFond,
	s *mapfondsidecar.MapBackground) error {
	if c.variante == nil {
		slog.InfoContext(ctx, "mapfond: aucune variante lisible, le plan par mode publie est laisse tel quel", "carte", c.cle)
		return nil
	}
	pm, err := e.planParModeDe(ctx, c.cle, c.maillage, pf.Retenues.Garde, c.variante, cal)
	if err != nil {
		return err
	}
	poseLePlanParMode(ctx, e.sortieDir, c.cle, pm, s)
	return nil
}

// varianteForgeOuNil rend la variante d'une carte Forge, nil quand elle ne se lit pas : `-plan-seul` n'exige que
// le maillage, et laisse alors le plan par mode du sidecar tel quel. Le motif est journalisé.
func (e *environnement) varianteForgeOuNil(ctx context.Context, carte himap.CarteForge) *mapvar.Variant {
	c, _, err := e.cibleForge(carte)
	if err != nil {
		slog.WarnContext(ctx, "mapfond: variante de carte Forge illisible, pas de plan par mode", "err", err, "carte", carte.MapID)
		return nil
	}
	return c.variante
}
