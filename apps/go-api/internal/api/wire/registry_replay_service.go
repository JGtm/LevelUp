// Package wire — registry_replay_service.go : construction du service de rejeu 2D.
//
// Sorti de registry_pages.go (fichier au-delà du seuil de 500 lignes, dette gelée) au lot
// B-C7 du backlog 2026-09-26.
package wire

import (
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service"
)

// replayServiceFor construit le service de rejeu d'un joueur — UN SEUL endroit, partagé par
// l'endpoint /replay et la Match View (qui n'en appelle qu'IsAvailable). Deux constructions
// divergentes, ce serait une Match View qui annonce un rejeu que l'endpoint ne sert pas.
//
// La résolution de carte (fond de carte) lit le registre partagé et les traductions d'assets ;
// elle est passée au service, jamais reconstruite ailleurs.
func (r *ServiceRegistry) replayServiceFor(pdb *duckdb.PlayerDB) port.ReplayService {
	maps := duckdb.NewReplayMapRepo(pdb.SharedReadDB(), pdb.Metadata)
	// La source de dégât d'une destruction de véhicule se traduit par l'adapter d'assets du titre,
	// celui qui nomme l'arme des lignes d'élimination de la Match View. Titre sans adapter : nil.
	var icons port.KillSourceIconResolver
	if a := r.assetURLFor(pdb.TitleSlug); a != nil {
		icons = a
	}
	// Le nom anglais d'une médaille du film se résout par la lecture qui nomme les médailles du fil de la page du
	// match, qui ne touche que la base de métadonnées ; textes et rareté sont ceux des autres pages.
	medalNames := duckdb.NewMatchViewRepo(pdb, pdb.XUID)
	return replayServiceFrom(r.cfg, pdb.TitleSlug, maps, service.WithReplayKillSourceIcons(icons),
		service.WithReplayCapabilities(r.capabilitiesForPDB(pdb)),
		service.WithReplayMedals(medalNames, duckdb.NewMedalDefinitionsRepo(pdb)))
}

// replayServiceFrom : la construction elle-même, sans base, pour qu'un test l'exerce telle
// que la production l'appelle.
//
// DEUX RACINES (lot B-C7). Les DONNÉES VERSIONNÉES (fonds de carte, catalogues de référence,
// mappings, libellés, zones, règles de tiers) se lisent à la racine du dépôt, en démo comme
// ailleurs. Les ARTEFACTS se lisent hors démo dans le cache du dépôt ; en DÉMO, ce sont les
// rejeux FIGÉS de la disposition démo (title.DemoLayout.ReplayArtifactsDir), servis avec les
// joueurs réels masqués (décisions D-1/D-2 du plan des recommandations du 2026-10-09).
func replayServiceFrom(cfg *config.AppConfig, titleSlug string, maps port.ReplayMapNameRepo,
	opts ...service.ReplayOption) port.ReplayService {
	root := cfg.RepoRoot
	labels := NewReplayLabelSource(root)
	// L'image « Vue 3D » des cartes (rendue par la scène 3D du poste) ne se range, et son image locale ne se sert, que
	// sous la capacité du bureau : l'hébergé n'a ni la scène ni le dossier. L'image publiée avec le fond se sert partout.
	if cfg.Capabilities.UseGameInstall {
		opts = append(opts, service.WithReplayMapVue3D())
	}
	if cfg.DemoMode {
		return service.NewDemoReplayService(titleSlug, root, cfg.DemoLayout(), maps, labels, opts...)
	}
	return service.NewReplayService(titleSlug, root, maps, labels, opts...)
}

// replayLabels rend la source des catalogues de libellés du rejeu, lus sous la racine du dépôt.
func (r *ServiceRegistry) replayLabels() port.ReplayLabelSource {
	return NewReplayLabelSource(r.cfg.RepoRoot)
}

// DemoReplayAllowlist rend, en DÉMO, la liste blanche des rejeux figés que la garde des routes
// de rejeu consulte (handlers.ReplayGate) ; nil hors démo, où la garde est sans effet.
func (r *ServiceRegistry) DemoReplayAllowlist() *service.DemoReplayAllowlist {
	if r.cfg == nil || !r.cfg.DemoMode {
		return nil
	}
	return service.NewDemoReplayAllowlist(r.cfg.DemoLayout())
}
