package main

// Les points d'apparition de joueur d'une carte, lus dans sa variante et rangés dans son sidecar : le
// rejeu 2D s'en sert pour orienter la goutte d'apparition d'une vie sur l'axe du point où le joueur
// apparaît.
//
// Crédit : le type d'objet « point d'apparition » (`m_type` = 7) et l'axe `m_forward` d'un objet de la
// variante sont lus comme le fait libfilmshell de Den Delimarsky (OpenSpartan, licence MIT). La brique des
// fichiers du jeu expose déjà `Object.Flags` (ce champ `m_type`) et `Object.Forward` : aucune brique n'est
// modifiée.
//
// Seules les cartes Forge (`himap.CartesForge`) ont des points : la variante d'une carte native
// (`<carte>_<dossier>.mvar` du dépôt de variantes) est un fichier vide de 0 octet, que `mapvar.Parse` refuse (20 variantes sur
// 114 du dépôt, toutes natives), et une carte native est laissée sans point.

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// typeObjetApparitionJoueur est la valeur de `Object.Flags` (le `m_type` de libfilmshell) d'un point
// d'apparition de joueur dans une variante de carte. Valeur mesurée : 7 208 objets de ce type dans les 94
// variantes lisibles du dépôt, trois identifiants de type seulement.
const typeObjetApparitionJoueur uint8 = 7

// errVarianteNativeIllisible : la raison pour laquelle une carte native est laissée sans point.
var errVarianteNativeIllisible = fmt.Errorf("variante de carte native illisible par mapvar : %w", os.ErrNotExist)

// Précision d'écriture d'un point : le millimètre pour la position, le centième de degré pour le cap.
const (
	pasPositionApparition = 1000.0
	pasCapApparition      = 100.0
)

// apparitionsDeVariante rend les points d'apparition de joueur d'une variante, dans l'ordre du fichier ;
// nil quand elle n'en a pas. C'est le SEUL endroit qui lit `Flags == typeObjetApparitionJoueur`.
func apparitionsDeVariante(objets []mapvar.Object) []mapfondsidecar.MapBackgroundSpawn {
	var out []mapfondsidecar.MapBackgroundSpawn
	for _, o := range objets {
		if o.Flags != typeObjetApparitionJoueur {
			continue
		}
		out = append(out, mapfondsidecar.MapBackgroundSpawn{
			X: arrondiA(o.Pos.X, pasPositionApparition),
			Y: arrondiA(o.Pos.Y, pasPositionApparition),
			Z: arrondiA(o.Pos.Z, pasPositionApparition),
			H: capApparition(o.Forward),
		})
	}
	return out
}

// capApparition rend le cap de l'axe « avant » en degrés dans [0, 360[ : atan2(Y, X), 0 = +X, 90 = +Y.
// Un cap qui s'arrondit à 360 vaut 0 (même angle).
func capApparition(f mapvar.Vec3) float64 {
	deg := math.Atan2(f.Y, f.X) * 180 / math.Pi
	if deg < 0 {
		deg += 360
	}
	h := arrondiA(deg, pasCapApparition)
	if h >= 360 {
		h = 0
	}
	return h
}

// arrondiA arrondit `v` au pas 1/`facteur` ; un résultat nul ne porte pas de signe (pas de -0 dans le sidecar).
func arrondiA(v, facteur float64) float64 {
	r := math.Round(v*facteur) / facteur
	if r == 0 {
		return 0
	}
	return r
}

// ajouteApparitions pose, dans le sidecar publié de chaque carte Forge retenue, les points d'apparition de
// sa variante. Rien d'autre ne bouge : ni image, ni calage, ni plan, ni relief. Une carte sans sidecar ou
// sans variante est laissée intacte, comme toutes les cartes natives (leur variante n'est pas lisible).
// L'avis (`-avis`) ne décide pas ici : le fond n'est pas touché.
func (e *environnement) ajouteApparitions(ctx context.Context) bilanSeul {
	return e.parcourtLesCartes(ctx, e.ajouteApparitionsForge, e.laisseUneNativeSansApparitions)
}

// ajouteApparitionsForge refait les points d'une carte Forge.
func (e *environnement) ajouteApparitionsForge(ctx context.Context, carte himap.CarteForge, b *bilanSeul) {
	c, _, err := e.cibleForge(carte)
	if err == nil {
		err = e.refaitLesApparitions(ctx, c, b)
	}
	e.noteResultat(ctx, b, carte.MapID, []string{carte.Nom}, err)
}

// laisseUneNativeSansApparitions note une carte native comme laissée intacte : sa variante n'est pas lisible.
func (e *environnement) laisseUneNativeSansApparitions(ctx context.Context, c cible, b *bilanSeul) {
	e.noteResultat(ctx, b, c.cle, c.noms, errVarianteNativeIllisible)
}

// refaitLesApparitions réécrit le sidecar publié de la carte avec les points de `c` (aucun : le champ est
// retiré). Rend une erreur qui satisfait os.ErrNotExist quand le sidecar n'existe pas ; rien n'est écrit.
func (e *environnement) refaitLesApparitions(ctx context.Context, c cible, b *bilanSeul) error {
	chemin := filepath.Join(e.sortieDir, c.cle+".json")
	s, err := mapfondsidecar.Load(chemin)
	if err != nil {
		return err
	}
	s.Spawns = c.apparitions
	if err := mapfondsidecar.Write(chemin, *s); err != nil {
		return err
	}
	b.Bilans = append(b.Bilans, bilanAsset{Cle: c.cle, Noms: c.noms,
		Suivi: suiviFond{Decision: e.decisionFond(c.cle), Action: actionApparitionsSeul}})
	return nil
}

// executeApparitionsSeul lance ajouteApparitions, journalise le bilan, écrit les rapports demandés et rend
// le code de sortie.
func executeApparitionsSeul(ctx context.Context, env *environnement, rapports rapportsDemandes) int {
	return termineUnGesteSeul(ctx, env, rapports, "apparitions seules terminees", env.ajouteApparitions(ctx))
}
