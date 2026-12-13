package main

// La variante d'une carte native : le fichier `.mvar` de son asset, rapatrié par `mapnav-fetch -fichier map.mvar`
// (nom `<map_id>.mvar`) dans le dépôt de variantes, ou dans le dossier de `-variantes-natives`. Les fichiers
// `<carte>_<dossier>.mvar` que le dépôt portait pour les cartes natives sont vides (0 octet) et ne sont pas lus.
//
// Une carte native du catalogue regroupe plusieurs assets (`aquarius_map` et `aquarius_-_ranked_map` : même
// dossier installé, même fond publié). La variante qui sert le plan par mode est celle qui porte le plus de
// fermants étiquetés par mode : la version classée n'a que les fermants de ses modes, la version non classée
// garde ceux de tous (mesuré : Aquarius classée 0 contre 86, Live Fire 2 contre 66). À égalité, le plus petit
// identifiant d'asset.

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// dossierVariantesNatives rend le dossier des variantes des cartes natives : celui de `-variantes-natives`,
// sinon le dépôt de variantes.
func (e *environnement) dossierVariantesNatives() string {
	if e.variantesNatives != "" {
		return e.variantesNatives
	}
	return filepath.Join(e.repoRoot, himap.DepotVariantesCarte)
}

// varianteDeNative rend la variante qui sert le plan par mode d'une carte native, ou nil quand aucun de ses
// assets n'a de variante lisible (un fichier absent ou vide est le cas nominal d'une carte pas encore
// rapatriée : journalisé, jamais une erreur).
func (e *environnement) varianteDeNative(ctx context.Context, c cible) *mapvar.Variant {
	ids := append([]string(nil), c.idsCatalogue...)
	sort.Strings(ids)
	var meilleure *mapvar.Variant
	meilleurNombre := -1
	for _, id := range ids {
		v, err := e.lisVarianteNative(id)
		if err != nil {
			slog.InfoContext(ctx, "mapfond: variante de carte native non lue, elle ne sert pas le plan par mode",
				"carte", c.cle, "asset", id, "err", err)
			continue
		}
		if n := fermantsEtiquetes(v); n > meilleurNombre {
			meilleure, meilleurNombre = v, n
		}
	}
	return meilleure
}

// lisVarianteNative lit et vérifie la variante de l'asset `id` : le compte d'objets doit être celui du
// catalogue, sans quoi c'est le fichier d'une autre carte.
func (e *environnement) lisVarianteNative(id string) (*mapvar.Variant, error) {
	v, err := e.litVarianteNative(id)
	if err != nil {
		return nil, err
	}
	if err := e.verifieJointureNative(id, v); err != nil {
		return nil, err
	}
	return v, nil
}

// litVarianteNative lit la variante de l'asset `id` sans la confronter au catalogue : un fichier absent ou
// vide rend `os.ErrNotExist`, un fichier que `mapvar` refuse une erreur de variante invalide.
func (e *environnement) litVarianteNative(id string) (*mapvar.Variant, error) {
	chemin := filepath.Join(e.dossierVariantesNatives(), id+".mvar")
	brut, err := os.ReadFile(chemin) //nolint:gosec // entrée d'outillage hors ligne
	if err != nil {
		return nil, err
	}
	if len(brut) == 0 {
		return nil, fmt.Errorf("fichier vide : %w", os.ErrNotExist)
	}
	v, err := mapvar.Parse(brut)
	if err != nil {
		return nil, fmt.Errorf("variante invalide (%s) : %w", filepath.Base(chemin), err)
	}
	return v, nil
}

// verifieJointureNative confronte le compte d'objets de la variante `v` de l'asset `id` à celui du catalogue.
func (e *environnement) verifieJointureNative(id string, v *mapvar.Variant) error {
	entree, err := e.catalogue.Lookup(id)
	if err != nil {
		return err
	}
	if entree.ObjectsN != len(v.Objects) {
		return fmt.Errorf("jointure catalogue<->mvar cassée : %d objets au catalogue, %d dans %s.mvar",
			entree.ObjectsN, len(v.Objects), id)
	}
	return nil
}

// fermantsEtiquetes compte les fermants de la variante qui portent un filtre de mode (hors bloqueurs
// d'équipe, que le calcul ignore).
func fermantsEtiquetes(v *mapvar.Variant) int {
	n := 0
	for _, o := range v.Objects {
		c, ok := o.Closer()
		if !ok || c.Kind == mapvar.CloserTeamBlocker {
			continue
		}
		if include, exclude := o.ModeFilters(); len(include)+len(exclude) > 0 {
			n++
		}
	}
	return n
}
