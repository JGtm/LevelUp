package main

// Les points d'apparition d'une carte native : lus dans les variantes de ses assets, rapatriées par
// `mapnav-fetch -fichier map.mvar` (`<map_id>.mvar`, voir variantes_natives.go), et rangés dans le sidecar du fond
// comme ceux d'une carte Forge. Le repère est le même (mètres du jeu, sans projection) : l'axe et la position d'un
// point se lisent comme pour une carte Forge, et le calage publié du sidecar les place.
//
// Une carte native regroupe plusieurs assets (versions classée et non classée, variantes de mode) dont les points
// diffèrent. La règle est celle que la mesure a retenue sur les rejeux du poste (voir l'ADR 0048) : la variante qui
// porte le plus de fermants étiquetés par mode sert de base (c'est celle du plan par mode), et les points des autres
// variantes qui ne sont pas à moins de 2 m d'un point déjà gardé la complètent.

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"
	"sort"
	"strings"

	"levelup/go-api/internal/mapfondsidecar"
)

// rayonMemePointApparition : sous cette distance (mètres, hauteur comprise), deux points sont le même point. C'est le
// rayon de rattachement d'une vie à un point que le rejeu utilise (`SPAWN_ATTACH_RADIUS_M`).
const rayonMemePointApparition = 2.0

// apparitionsNativesRefusees : les cartes natives dont les points ont été mesurés faux, avec le motif. Une carte
// listée reste sans point. L'entrée porte la date de la mesure ; la retirer quand une nouvelle mesure la contredit.
var apparitionsNativesRefusees = map[string]string{
	"forest": "points mesurés faux le 2026-12-13 : 12 points, 4 % des vies rattachées à un point, cap médian écarté de 64° (ADR 0048)",
}

// varianteNativeLue : une variante lisible d'un asset de la carte, avec ses points et son compte de fermants étiquetés.
type varianteNativeLue struct {
	id       string
	fermants int
	points   []mapfondsidecar.MapBackgroundSpawn
}

// ajouteApparitionsNative pose, dans le sidecar publié d'une carte native, les points de ses variantes. Une carte
// sans variante lisible, ou refusée, est laissée intacte avec sa raison dans le bilan.
func (e *environnement) ajouteApparitionsNative(ctx context.Context, c cible, b *bilanSeul) {
	pts, err := e.apparitionsDeNative(ctx, c)
	if err == nil {
		c.apparitions = pts
		err = e.refaitLesApparitions(ctx, c, b)
	}
	e.noteResultat(ctx, b, c.cle, c.noms, err)
}

// apparitionsDeCuisson rend les points que la cuisson d'une carte native écrit au sidecar : ceux de ses variantes, ou
// aucun quand la carte n'en a pas de lisible (une recuisson sans eux retirerait ceux que `-apparitions-seul` a posés).
func (e *environnement) apparitionsDeCuisson(ctx context.Context, c cible) []mapfondsidecar.MapBackgroundSpawn {
	pts, err := e.apparitionsDeNative(ctx, c)
	if err != nil {
		slog.InfoContext(ctx, "mapfond: carte native cuite sans point d'apparition", "carte", c.cle, "err", err)
		return nil
	}
	return pts
}

// apparitionsDeNative rend les points de la carte native `c`. Une erreur qui satisfait os.ErrNotExist dit pourquoi la
// carte reste sans point (carte refusée, ou aucune variante lisible : chaque asset est nommé avec sa raison).
func (e *environnement) apparitionsDeNative(ctx context.Context, c cible) ([]mapfondsidecar.MapBackgroundSpawn, error) {
	if motif, refusee := apparitionsNativesRefusees[c.cle]; refusee {
		return nil, fmt.Errorf("points d'apparition refusés pour %s, %s : %w", c.cle, motif, os.ErrNotExist)
	}
	lues, raisons := e.lisVariantesDeNative(ctx, c)
	if len(lues) == 0 {
		return nil, fmt.Errorf("%w : aucune variante lisible (%s)", errVarianteNativeIllisible, strings.Join(raisons, " ; "))
	}
	return choisitApparitionsNatives(lues), nil
}

// lisVariantesDeNative lit les variantes des assets de `c` ; rend celles qui se lisent et, pour les autres, la raison
// par asset (journalisée aussi). Le compte d'objets du catalogue ne décide pas ici : le fichier est celui de l'asset
// par son nom, et une version plus récente de la carte garde ses points d'apparition (mesuré sur six assets).
func (e *environnement) lisVariantesDeNative(ctx context.Context, c cible) ([]varianteNativeLue, []string) {
	ids := append([]string(nil), c.idsCatalogue...)
	sort.Strings(ids)
	var lues []varianteNativeLue
	var raisons []string
	for _, id := range ids {
		v, err := e.litVarianteNative(id)
		if err != nil {
			slog.InfoContext(ctx, "mapfond: variante de carte native non lue, elle ne donne pas de point d'apparition",
				"carte", c.cle, "asset", id, "err", err)
			raisons = append(raisons, id+" : "+err.Error())
			continue
		}
		if err := e.verifieJointureNative(id, v); err != nil {
			slog.InfoContext(ctx, "mapfond: variante de carte native d'une autre version que le catalogue, points lus quand même",
				"carte", c.cle, "asset", id, "err", err)
		}
		lues = append(lues, varianteNativeLue{id: id, fermants: fermantsEtiquetes(v), points: apparitionsDeVariante(v.Objects)})
	}
	return lues, raisons
}

// choisitApparitionsNatives applique la règle des variantes : base = la plus riche en fermants étiquetés (puis la plus
// fournie en points, puis le plus petit identifiant), complétée des points des autres variantes, dans le même ordre,
// qui ne sont pas à moins de rayonMemePointApparition d'un point déjà gardé. nil sans point.
func choisitApparitionsNatives(variantes []varianteNativeLue) []mapfondsidecar.MapBackgroundSpawn {
	tri := append([]varianteNativeLue(nil), variantes...)
	sort.SliceStable(tri, func(i, j int) bool {
		a, b := tri[i], tri[j]
		if a.fermants != b.fermants {
			return a.fermants > b.fermants
		}
		if len(a.points) != len(b.points) {
			return len(a.points) > len(b.points)
		}
		return a.id < b.id
	})
	var gardes []mapfondsidecar.MapBackgroundSpawn
	for i, v := range tri {
		for _, p := range v.points {
			if i == 0 || !aUnPointProche(gardes, p) {
				gardes = append(gardes, p)
			}
		}
	}
	return gardes
}

// aUnPointProche dit si un point de `gardes` est à moins de rayonMemePointApparition de `p`, hauteur comprise.
func aUnPointProche(gardes []mapfondsidecar.MapBackgroundSpawn, p mapfondsidecar.MapBackgroundSpawn) bool {
	for _, g := range gardes {
		if math.Hypot(math.Hypot(g.X-p.X, g.Y-p.Y), g.Z-p.Z) < rayonMemePointApparition {
			return true
		}
	}
	return false
}
