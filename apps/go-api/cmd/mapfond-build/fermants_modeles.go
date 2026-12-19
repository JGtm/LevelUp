package main

// La boîte du modèle des portes, grilles et barrières d'une variante : le calcul du plan par mode les pose
// par leur pivot (une grille se pose par sa charnière) et la brique les lit dans les modules du jeu. L'index
// de ces modules s'ouvre une fois par exécution, à la première carte qui en a besoin.

import (
	"context"
	"log/slog"
	"path/filepath"

	"github.com/JGtm/halo-infinite-map-images/himap"

	"github.com/JGtm/halo-infinite-files-reader/himodule"
	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// modulesFermants est ce que la lecture de la boîte d'un modèle garde ouvert : l'index des modules du jeu et
// le module des définitions Forge.
type modulesFermants struct {
	idx   *himap.ModuleIndex
	forge *himodule.Module
}

// boitesDesFermants rend la boîte du modèle des fermants de `objets` (himap.BoitesDesFermants), nil quand les
// modules du jeu ne s'ouvrent pas : le calcul prend alors le cylindre de la brique, compté dans son bilan,
// et l'échec est journalisé.
func (e *environnement) boitesDesFermants(ctx context.Context, objets []mapvar.Object) map[int32][2][3]float64 {
	if e.fermants == nil {
		m, err := ouvreLesModulesFermants(e.racineJeu)
		if err != nil {
			slog.WarnContext(ctx, "mapfond: modules des fermants illisibles, les portes seront des cylindres", "err", err)
			return nil
		}
		e.fermants = m
	}
	return himap.BoitesDesFermants(ctx, objets, e.fermants.idx, e.fermants.forge)
}

// ouvreLesModulesFermants ouvre les mêmes modules que la cuisson Forge : définitions et géométrie Forge, et
// les modules globaux des deux variantes du jeu.
func ouvreLesModulesFermants(racineJeu string) (*modulesFermants, error) {
	chemins := []string{himap.CheminDefinitionsForge(racineJeu), himap.CheminGeometrieForge(racineJeu)}
	for _, motif := range []string{filepath.Join("pc", "globals", "*.module"), filepath.Join("any", "globals", "*.module")} {
		globaux, err := filepath.Glob(filepath.Join(racineJeu, motif))
		if err != nil {
			return nil, err
		}
		chemins = append(chemins, globaux...)
	}
	idx, err := himap.NewModuleIndex(chemins...)
	if err != nil {
		return nil, err
	}
	forge, err := himodule.Open(himap.CheminDefinitionsForge(racineJeu))
	if err != nil {
		_ = idx.Close()
		return nil, err
	}
	return &modulesFermants{idx: idx, forge: forge}, nil
}

// ferme libère les modules ouverts par boitesDesFermants.
func (e *environnement) ferme(ctx context.Context) {
	if e.fermants == nil {
		return
	}
	if err := e.fermants.idx.Close(); err != nil {
		slog.WarnContext(ctx, "mapfond: fermeture de l'index des modules", "err", err)
	}
	if err := e.fermants.forge.Close(); err != nil {
		slog.WarnContext(ctx, "mapfond: fermeture du module des definitions Forge", "err", err)
	}
	e.fermants = nil
}
