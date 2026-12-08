package main

// La sélection des cartes, la cuisson et l'écriture des assets.
//
// SÉLECTION — pourquoi le regroupement. Le catalogue d'objectifs porte 37 entrées pour 33
// modules, et plusieurs entrées désignent le MÊME dossier de l'installation : `aquarius_map` et
// `aquarius_-_ranked_map` sont la même carte, jouée en deux playlists. Publier un asset par
// entrée écraserait deux fois le même fichier avec deux jeux d'ancres différents. On regroupe
// donc par dossier installé, et on prend l'UNION des ancres : plus d'ancres, c'est un cadre
// plus juste et un niveau de jeu mieux estimé.

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-film-decoder/replay"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/hinavmesh"
	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// sourceCuisson documente la chaîne dans chaque sidecar.
const sourceCuisson = "cmd/mapfond-build (internal/himap, triangles du maillage de rendu)"

// ancresDesObjectifs rend la position monde de chaque objectif : les ancres qui cadrent une carte,
// déduisent son niveau de jeu et servent à la juger. C'est le SEUL endroit où un objectif devient une
// ancre (`TestAncresConstruitesEnUnSeulPoint`).
func ancresDesObjectifs(objectifs []mapvar.Objective) [][3]float64 {
	out := make([][3]float64, 0, len(objectifs))
	for _, o := range objectifs {
		out = append(out, [3]float64{o.Pos.X, o.Pos.Y, o.Pos.Z})
	}
	return out
}

// cible est une carte à cuire : un dossier de module installé et les entrées de catalogue qui
// s'y rattachent.
type cible struct {
	cle         string
	chemin      string
	sources     []string
	noms        []string
	ancres      [][3]float64
	ancreConnue map[[3]float64]bool
	// maillage et sourcePlan : le maillage de navigation dont le plan des murs est tiré à la
	// publication (nil sans maillage), et son origine pour `plan.source`.
	maillage   *hinavmesh.Maillage
	sourcePlan string
	// apparitions : les points d'apparition de joueur de la variante de la carte (nil sans variante
	// lisible : cartes natives), écrits au sidecar par la cuisson comme par `-apparitions-seul`.
	apparitions []mapfondsidecar.MapBackgroundSpawn
	// idsCatalogue : les assets du catalogue d'objectifs que cette carte native regroupe (les variantes classée et non
	// classée d'une même carte) ; vide pour une carte Forge.
	idsCatalogue []string
	// variante : la variante de la carte, dont le plan par mode tire ses fermants ; nil sans variante lisible.
	variante *mapvar.Variant
}

// ajouteNom ajoute un nom affiche s'il est non vide et pas deja present.
func (c *cible) ajouteNom(nom string) {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return
	}
	for _, n := range c.noms {
		if strings.EqualFold(n, nom) {
			return
		}
	}
	c.noms = append(c.noms, nom)
}

// bilanAsset est le résultat publié pour une carte.
type bilanAsset struct {
	Cle       string
	Noms      []string
	Bilan     himap.BilanCuisson
	LargeurPx int
	HauteurPx int
	OctetsPNG int64
	Err       error
	// NonCuisinable : le module ne porte aucun tag sbsp, donc aucune géométrie à projeter. Ce
	// n'est pas un échec : le compter comme tel rendrait le code de sortie rouge à chaque
	// exécution, donc illisible.
	//
	// `live_fire` (sgh_interlock) en était l'exemple de référence — il ne l'est PLUS depuis le
	// 2026-08-27 : sa géométrie vit dans `common-rtx-new.module` et son réglage
	// `moduleGeometrie` l'y envoie. Un module sans sbsp qui atterrit ici est donc désormais une
	// carte dont on n'a pas encore trouvé où la géométrie est rangée, pas une fatalité.
	NonCuisinable bool
	// Suivi : ce que la cuisson a décidé et mesuré pour le rapport de recuisson.
	Suivi suiviFond
}

// ciblesNatives regroupe les entrées du catalogue par dossier de module installé.
func (e *environnement) ciblesNatives() []cible {
	ids := make([]string, 0, len(e.catalogue.Maps))
	for id := range e.catalogue.Maps {
		ids = append(ids, id)
	}
	sort.Strings(ids) // l'ordre d'une map Go n'est pas un ordre : sans ça le rapport bouge
	par := map[string]*cible{}
	var ordre []string
	for _, id := range ids {
		entree := e.catalogue.Maps[id]
		chemin, ok := e.resoutModule(entree.Module)
		if !ok {
			// Signalé, jamais supposé absent : plusieurs cartes du catalogue ne sont pas
			// installées localement, et les confondre avec une chaîne cassée ferait passer
			// une absence pour un échec.
			e.noteNonInstalle(entree.Module)
			continue
		}
		cle := filepath.Base(filepath.Dir(chemin))
		if !e.retenue(cle) {
			continue
		}
		// Une carte FORGE se resout bien vers un dossier — celui de son CANEVAS — mais ce
		// dossier ne porte aucune geometrie : elle appartient à la passe Forge, pas à celle-ci.
		if himap.EstCanevasForge(cle) {
			continue
		}
		c, deja := par[cle]
		if !deja {
			c = &cible{cle: cle, chemin: chemin, ancreConnue: map[[3]float64]bool{}}
			par[cle], ordre = c, append(ordre, cle)
		}
		c.idsCatalogue = append(c.idsCatalogue, id)
		c.sources = append(c.sources, entree.Module)
		c.ajouteNom(entree.PublicName)
		// LE NOM AFFICHE, sans lequel l'asset n'est pas identifiable. `public_name` est VIDE
		// pour 35 des 37 entrees du catalogue d'objectifs — l'utilisateur a signale au gate
		// visuel qu'il ne reconnaissait pas `sgh_blueprint` ni `fo08_wetland`. Deux sources
		// DECLAREES le donnent, et on ne l'invente pas :
		//   1. le nom de module du catalogue prefixe souvent le module installe
		//      (`recharge_sgh_blueprint` -> Recharge, `prism_sgh_crystalcaves` -> Prism) ;
		//   2. `map_quant_bounds.json` porte le lien nom affiche -> module (aquarius, bazaar...).
		if prefixe := strings.TrimSuffix(entree.Module, "_"+cle); prefixe != entree.Module {
			c.ajouteNom(prefixe)
		}
		for _, n := range e.nomsAffiches[cle] {
			c.ajouteNom(n)
		}
		// Ancres DÉDUPLIQUÉES par position : deux entrées de la même carte (classée et non
		// classée) partagent la plupart de leurs objectifs. Les compter deux fois pèserait sur
		// la médiane qui donne le niveau de jeu — un doublon n'est pas une mesure de plus.
		for _, a := range ancresDesObjectifs(entree.Objectives) {
			if !c.ancreConnue[a] {
				c.ancreConnue[a] = true
				c.ancres = append(c.ancres, a)
			}
		}
	}
	out := make([]cible, 0, len(ordre))
	for _, cle := range ordre {
		out = append(out, *par[cle])
	}
	return out
}

// publie écrit le PNG et son sidecar de calage.
func (e *environnement) publie(ctx context.Context, c cible, rendu *himap.Rendu, b himap.BilanCuisson) bilanAsset {
	ba := bilanAsset{Cle: c.cle, Noms: c.noms, Bilan: b}
	if err := e.verifieLeMaillageAvantPublication(ctx, c.cle, c.maillage); err != nil {
		ba.Err = err
		slog.ErrorContext(ctx, "mapfond: carte non publiee", "err", err, "carte", c.cle)
		return ba
	}
	img := himap.FondPNG(rendu, rendu.NX, rendu.NY, nil, e.styleDe(c.cle))
	// LE CADRE PUBLIÉ EST CELUI DE LA MATIÈRE, pas celui de la grille : la coquille de mort a
	// effacé hors frontière et personne ne recalculait le cadre après elle (cadre_utile.go).
	rogne, ok := himap.CadreUtile(img, rendu.Cell)
	if !ok {
		slog.WarnContext(ctx, "fond entierement vide — publie sans rognage", "carte", c.cle)
	} else if rogne != img.Bounds() {
		slog.InfoContext(ctx, "mapfond: cadre rogne sur la matiere", "carte", c.cle,
			"avant", fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy()),
			"apres", fmt.Sprintf("%dx%d", rogne.Dx(), rogne.Dy()))
	}
	img = extraitSousImage(img, rogne)
	cal := calageDuFond(rendu, rogne)
	ba.LargeurPx, ba.HauteurPx = img.Bounds().Dx(), img.Bounds().Dy()
	cheminPNG := filepath.Join(e.sortieDir, c.cle+".png")
	octets, err := ecritPNG(cheminPNG, img)
	if err != nil {
		ba.Err = err
		slog.ErrorContext(ctx, "écriture PNG", "err", err, "path", cheminPNG)
		return ba
	}
	ba.OctetsPNG = octets
	pf := e.planDeCible(ctx, c, b, img, cal)
	rf := reliefDeCible(ctx, c.cle, entreesDeCible(c, rendu, img, cal, pf))
	ba.Suivi = suiviFond{Decision: e.decisionFond(c.cle), Action: actionRecuite, Plan: pf, PartRognee: partRognee(b, img)}
	if err := e.ecritSidecar(ctx, c, b, cal, annexesFond{Plan: pf, Relief: rf}); err != nil {
		ba.Err = err
		slog.ErrorContext(ctx, "écriture sidecar", "err", err, "carte", c.cle)
		return ba
	}
	slog.InfoContext(ctx, "fond de carte figé", "carte", c.cle, "noms", strings.Join(c.noms, ", "),
		"px", fmt.Sprintf("%dx%d", ba.LargeurPx, ba.HauteurPx), "grille", fmt.Sprintf("%dx%d", rendu.NX, rendu.NY),
		"octets", octets,
		"ancres", fmt.Sprintf("%d/%d", b.AncresAvecSol, b.AncresDansLeCadre),
		"path", cheminPNG)
	return ba
}

// ecritPNG encode l'image et rend le poids du fichier écrit.
func ecritPNG(chemin string, img image.Image) (int64, error) {
	f, err := os.Create(chemin) //nolint:gosec // asset versionné, chemin résolu par PathResolver
	if err != nil {
		return 0, err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	st, err := os.Stat(chemin)
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// annexesFond est ce qui se publie avec un fond sans en être le fond : son plan des murs et son relief
// (nil : la carte n'en a pas).
type annexesFond struct {
	Plan   *planFond
	Relief *reliefFond
}

// ecritSidecar écrit le calage et les stats à côté du PNG, plan des murs, image plan et relief compris ; l'image « Vue 3D »
// publiée est reprise ou retirée selon le calage (vue3d_garde.go).
// `cal` est le calage du PNG publié, rogné à la matière : l'origine suit le rognage, l'échelle non
// (cadre_utile.go).
func (e *environnement) ecritSidecar(ctx context.Context, c cible, b himap.BilanCuisson, cal himap.CalageFond, a annexesFond) error {
	meta := mapfondsidecar.MapBackground{MapBackground: replay.MapBackground{
		SchemaVersion: replay.MapBackgroundSchemaVersion,
		Module:        c.cle,
		MapNames:      append(append([]string{}, c.noms...), c.sources...),
		Image:         c.cle + ".png",
		Source:        sourceCuisson,
		GeneratedAt:   time.Now().UTC(),
		Style:         string(e.styleDe(c.cle)),
		Calibration: replay.MapBackgroundCalibration{
			MetersPerPixel: cal.MetresParPixel, OriginX: cal.OrigineX, OriginY: cal.OrigineY,
			WidthPx: cal.Largeur, HeightPx: cal.Hauteur, Convention: himap.ConventionCalage,
		},
		Stats:        statsDeBilan(b),
		Degradations: sansCheminAbsolu(b.Degradations, e.racineJeu, e.repoRoot),
	}, Spawns: c.apparitions}
	poseLePlan(ctx, e.sortieDir, c.cle, a.Plan, &meta)
	poseLePlanParModeDeLaCuisson(ctx, e.sortieDir, c.cle, a.Plan, &meta)
	poseLeRelief(ctx, e.sortieDir, c.cle, a.Relief, &meta)
	chemin := filepath.Join(e.sortieDir, c.cle+".json")
	perimee := reprendLaVue3D(ctx, chemin, &meta)
	if err := mapfondsidecar.Write(chemin, meta); err != nil {
		return err
	}
	supprimeLaVue3DPerimee(ctx, e.sortieDir, perimee)
	return nil
}

func statsDeBilan(b himap.BilanCuisson) replay.MapBackgroundStats {
	s := replay.MapBackgroundStats{
		Anchors: b.Ancres, AnchorsInFrame: b.AncresDansLeCadre, AnchorsWithGround: b.AncresAvecSol,
		InstancesDrawn: b.Dessinees, InstancesScenery: b.EcarteesDecor,
		PlayLevelZ:      b.NiveauDeJeu,
		BoundaryApplied: b.FrontiereAppliquee, BoundaryPlanes: b.PlansFrontiere,
		BoundaryCellsCleared: b.CellulesEffacees,
		WaterVolumes:         b.VolumesEau, WaterCells: b.CellulesEau,
		CoveredShare: b.TauxCouverture, Covered: b.CarteCouverte,
		CellsSubstituted:  b.CellulesSubstituees,
		CellsClipped:      b.CellulesEcretees,
		CellsAssumedFloor: b.CellulesSolSuppose,
		ForgeObjects:      b.ObjetsForge, ForgeObjectsDrawn: b.ObjetsDessines,
		ForgeObjectsWithoutModel: b.ObjetsSansModele, ForgeDeathVolumes: b.VolumesDeMort,
	}
	// L'écart médian est ABSENT quand aucune ancre n'a trouvé de sol : publier un zéro le
	// ferait passer pour une mesure parfaite.
	if b.AncresAvecSol > 0 {
		ecart := b.EcartMedianAncre
		s.AnchorMedianGapM = &ecart
	}
	return s
}

// extraitSousImage rend une image RGBA autonome bornee a `r`, origine ramenee a (0,0).
//
// `SubImage` partagerait le tableau de pixels et garderait des bornes decalees : l'encodeur PNG
// les respecte, mais tout ce qui lit `Bounds().Min` ensuite doit y penser. Une copie coute une
// fois, a la cuisson, et supprime le piege.
func extraitSousImage(src *image.RGBA, r image.Rectangle) *image.RGBA {
	if r == src.Bounds() {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
	return dst
}

// moduleDeCuisson rend le module d'ou tirer la geometrie de cette carte : le sien, sauf
// reglage explicite (cf. reglageCarte.ModuleGeometrie — le cas de Live Fire).
func (e *environnement) moduleDeCuisson(c cible) string {
	if p := e.moduleGeometrieDe(c.cle); p != "" {
		return p
	}
	return c.chemin
}
