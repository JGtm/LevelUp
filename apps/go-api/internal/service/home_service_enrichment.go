// Package service — home_service_enrichment.go : helpers d'enrichissement des
// RecentMatchItem (médailles, citations, frags assistés) et lien rejeu 2D. Extrait de
// home_service.go (refactor god-file, revue 2026-06-02).
package service

import (
	"context"
	"log/slog"
	"sort"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability/timing"
	"levelup/go-api/internal/port"
)

// homeListEnrichers : les enrichissements par tuile, dans l'ordre où ils s'appliquent à une
// liste (citations dérivées AVANT les commendations natives, qui ne remplissent que le slot
// resté vide — TITLE-AGNOSTIC P7). `name` nomme la section chronométrée.
var homeListEnrichers = []struct {
	name   string
	enrich func(context.Context, port.HomeRepository, []domain.RecentMatchItem)
}{
	{"medals", enrichMatchesWithMedals},
	{"citations", enrichMatchesWithCitations},
	{"commendations", enrichMatchesWithCommendations},
	{"assisted_frags", enrichMatchesWithAssistedFrags},
}

// Noms de liste des sections `home_<étape>_<liste>`.
const (
	homeSectionListRecent    = "recent"
	homeSectionListFavorites = "favorites"
)

// enrichTileList enrichit une liste de tuiles par homeListEnrichers. Chaque étape est une section
// chronométrée `home_<étape>_<liste>` : la durée de chaque lecture reste lisible séparément.
func enrichTileList(ctx context.Context, repo port.HomeRepository, items []domain.RecentMatchItem, list string) {
	for _, e := range homeListEnrichers {
		stop := timing.FromContext(ctx).Section("home_" + e.name + "_" + list)
		e.enrich(ctx, repo, items)
		stop()
	}
}

// WithReplay injecte le service de rejeu 2D — même contrat que MatchHistoryService :
// les tuiles de match de l'Accueil portent has_replay pour poser le lien vers la page
// de rejeu. Dégradation gracieuse si nil. Retourne le service (chaînage).
func (s *HomeService) WithReplay(svc port.ReplayService) *HomeService {
	s.replaySvc = svc
	return s
}

// WithReplay3D injecte la lecture de la scène 3D du bureau : les tuiles de match portent has_replay_3d. Sans
// injection, ou hors bureau, aucune tuile ne porte le repère. Retourne le service (chaînage).
func (s *HomeService) WithReplay3D(src port.Replay3DAvailabilitySource) *HomeService {
	s.replay3D = src
	return s
}

// replay3DScene rend la lecture de la scène 3D pour la requête : en mémoire, jamais un accès disque.
func (s *HomeService) replay3DScene() port.Replay3DAvailability {
	if s.replay3D == nil {
		return port.Replay3DAvailability{}
	}
	return s.replay3D()
}

// replayAvailability liste les matchs ayant un artefact de rejeu — UN listing de
// dossier par requête. Service non câblé ou listing en échec (déjà journalisé par le
// service de rejeu) : ensemble vide, les tuiles se servent sans lien plutôt qu'en 500.
func (s *HomeService) replayAvailability(ctx context.Context) port.ReplayAvailability {
	defer timing.FromContext(ctx).Section("home_replay_availability")()
	if s.replaySvc == nil {
		return nil
	}
	set, err := s.replaySvc.AvailableSet(ctx)
	if err != nil {
		return nil
	}
	return set
}

// applyReplayAvailabilityToRecentItems pose HasReplay et HasReplay3D sur les tuiles de match (récents
// + favoris) depuis les ensembles résolus une fois par requête. Ensemble vide/nil = no-op.
func applyReplayAvailabilityToRecentItems(replays port.ReplayAvailability, scene port.Replay3DAvailability, itemLists ...[]domain.RecentMatchItem) {
	if len(replays) == 0 {
		return
	}
	for _, items := range itemLists {
		for i := range items {
			items[i].HasReplay = replays.Has(items[i].MatchID)
			items[i].HasReplay3D = scene.OpensIn3D(items[i].MatchID, items[i].HasReplay)
		}
	}
}

// enrichMatchesWithMedals injecte les TopMedals (max 4, sélection par rareté/count)
// dans chaque RecentMatchItem via un appel batch sur le repo.
func enrichMatchesWithMedals(ctx context.Context, repo port.HomeRepository, items []domain.RecentMatchItem) {
	if len(items) == 0 {
		return
	}
	matchIDs := make([]string, len(items))
	for i, item := range items {
		matchIDs[i] = item.MatchID
	}
	medalsMap, err := repo.LoadMatchMedals(ctx, matchIDs)
	if err != nil || len(medalsMap) == 0 {
		return
	}
	for i, item := range items {
		if all, ok := medalsMap[item.MatchID]; ok {
			items[i].TopMedals = selectTopMedals(all, 4)
		}
	}
}

// enrichMatchesWithAssistedFrags pose AssistedFrags (frags assistés par un coéquipier,
// par tranche) sur chaque tuile dont le film porte l'assistance, via un appel batch sur le
// repo, rapportés aux frags officiels de la tuile (WithOfficialFrags, règle des bases de
// domain/relation_assists.go). Un match absent de la map reste nil : la tuile n'affiche rien.
//
// En erreur : journalisée en WARN puis dégradation (tous les champs restent nil) — la
// tuile n'affiche rien plutôt que de faire tomber la page. Contrairement aux voisins
// (médailles, citations), l'erreur n'est PAS avalée en silence (CLAUDE.md règle 3).
func enrichMatchesWithAssistedFrags(ctx context.Context, repo port.HomeRepository, items []domain.RecentMatchItem) {
	if len(items) == 0 {
		return
	}
	matchIDs := make([]string, len(items))
	for i, item := range items {
		matchIDs[i] = item.MatchID
	}
	byMatch, err := repo.LoadMatchAssistedFrags(ctx, matchIDs)
	if err != nil {
		slog.WarnContext(ctx, "home_assisted_frags_load_failed", "err", err, "matches", len(matchIDs))
		return
	}
	for i, item := range items {
		if a, ok := byMatch[item.MatchID]; ok {
			af := a.WithOfficialFrags(item.Kills)
			items[i].AssistedFrags = &af
		}
	}
}

// medalDifficultyWeight retourne le poids de tri d'une difficulte de medaille.
// Mythic > Legendary > Heroic > Normal (ou vide).
func medalDifficultyWeight(d string) int {
	switch d {
	case "Mythic":
		return 3
	case "Legendary":
		return 2
	case "Heroic":
		return 1
	default:
		return 0
	}
}

// selectTopMedals selectionne au plus n medailles, en privilegiant
// la rarete (Mythic > Legendary > Heroic > Normal) puis le count.
func selectTopMedals(medals []domain.RecentMatchMedal, n int) []domain.RecentMatchMedal {
	if len(medals) == 0 {
		return nil
	}
	sorted := make([]domain.RecentMatchMedal, len(medals))
	copy(sorted, medals)
	sort.Slice(sorted, func(i, j int) bool {
		wi := medalDifficultyWeight(sorted[i].Difficulty)
		wj := medalDifficultyWeight(sorted[j].Difficulty)
		if wi != wj {
			return wi > wj
		}
		return sorted[i].Count > sorted[j].Count
	})
	if len(sorted) <= n {
		return sorted
	}
	return sorted[:n]
}

// maxCitationSnippets est le nombre maximum de citations affichées par MatchCard.
const maxCitationSnippets = 3

// enrichMatchesWithCitations injecte les TopCitations (max 3, filtre citations déjà masterisées)
// dans chaque RecentMatchItem via un appel batch sur le repo.
func enrichMatchesWithCitations(ctx context.Context, repo port.HomeRepository, items []domain.RecentMatchItem) {
	if len(items) == 0 {
		return
	}
	matchIDs := make([]string, len(items))
	for i, item := range items {
		matchIDs[i] = item.MatchID
	}
	citationsMap, err := repo.LoadMatchCitations(ctx, matchIDs)
	if err != nil || len(citationsMap) == 0 {
		return
	}
	for i, item := range items {
		if rows, ok := citationsMap[item.MatchID]; ok && len(rows) > 0 {
			items[i].TopCitations = analysis.BuildCitationSnippets(rows, maxCitationSnippets)
		}
	}
}

// enrichMatchesWithCommendations remplit le slot TopCitations à partir des
// commendations NATIVES par match (Halo 5 : shared.match_commendations) pour les
// items dont TopCitations est encore VIDE après enrichMatchesWithCitations.
//
// DÉCISION TITLE-AGNOSTIC (P7) : plutôt qu'un gating `slug == "halo_5"`, le wiring
// appelle citations PUIS commendations en fallback. Halo Infinite remplit TopCitations
// via le moteur de citations dérivé (LoadMatchCitations) → les commendations natives
// (table vide pour Infinite) sont un no-op. Halo 5 n'a pas de moteur de citations
// (citations.engine = not_exposed) → LoadMatchCitations renvoie vide → les
// commendations natives (commendations.native = supported) alimentent le MÊME slot,
// SANS changement frontend ni OpenAPI (réutilisation de MatchCitationSnippet).
//
// PROGRESSION (S6) : quand la commendation porte des paliers (tier_targets seedés
// depuis levels[].threshold) ET un cumul à vie (progress), on calcule
// ProgressPct/Cumulative/Tier*/IsNewlyMastered EXACTEMENT comme les citations Infinite
// (analysis.ComputeTierProgression, mécanique partagée). Sans paliers/cumul (Meta/Daily,
// ou définition pré-tier_targets), tout reste à zéro → anneau vide, dégradation propre
// confirmée côté CitationProgressRing. Name + ImageURL (icône CDN) + Delta (count gagné)
// suffisent au rendu minimal de la tuile.
func enrichMatchesWithCommendations(ctx context.Context, repo port.HomeRepository, items []domain.RecentMatchItem) {
	if len(items) == 0 {
		return
	}
	// Ne charger que pour les matchs dont TopCitations est encore vide (Infinite a
	// déjà rempli via citations dérivées → on ne réinterroge pas inutilement).
	matchIDs := make([]string, 0, len(items))
	for _, item := range items {
		if len(item.TopCitations) == 0 {
			matchIDs = append(matchIDs, item.MatchID)
		}
	}
	if len(matchIDs) == 0 {
		return
	}
	commMap, err := repo.LoadMatchCommendations(ctx, matchIDs)
	if err != nil || len(commMap) == 0 {
		return
	}
	for i, item := range items {
		if len(items[i].TopCitations) > 0 {
			continue // citations dérivées déjà présentes (Infinite) → ne pas écraser
		}
		rows, ok := commMap[item.MatchID]
		if !ok || len(rows) == 0 {
			continue
		}
		items[i].TopCitations = buildCommendationSnippets(rows, maxCitationSnippets)
	}
}

// buildCommendationSnippets projette des commendations natives par match en
// MatchCitationSnippet (slot réutilisé). Tri count DESC (déjà appliqué par le repo,
// re-trié ici par sûreté), max `limit`. Progrès/tier/masterisé calculés via la même
// mécanique pure que les citations Infinite (analysis.ComputeTierProgression) à partir
// du cumul à vie (Progress) + paliers (TierTargets) + delta du match (Count).
func buildCommendationSnippets(rows []domain.HomeMatchCommendationRaw, limit int) []domain.MatchCitationSnippet {
	if len(rows) == 0 || limit <= 0 {
		return nil
	}
	sorted := make([]domain.HomeMatchCommendationRaw, len(rows))
	copy(sorted, rows)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Count > sorted[j].Count })
	// Masquage des commendations déjà maîtrisées AVANT ce match — parité STRICTE avec
	// les citations Halo Infinite (analysis.BuildCitationSnippets) et la match-view
	// (match_view_canonical_citations). Le filtre AlreadyMastered s'applique AVANT la
	// borne `limit` (sinon une commendation maîtrisée occuperait un slot du top-N et
	// évincerait une commendation valide au-delà de la borne). On ne montre que celles
	// progressées/nouvellement maîtrisées CE match.
	out := make([]domain.MatchCitationSnippet, 0, limit)
	for _, r := range sorted {
		tiers := analysis.ParseTierTargets(r.TierTargets)
		tp := analysis.ComputeTierProgression(r.Progress, r.Count, tiers)
		if tp.AlreadyMastered {
			continue
		}
		var imgURL *string
		if r.IconURL != "" {
			u := r.IconURL
			imgURL = &u
		}
		out = append(out, domain.MatchCitationSnippet{
			Key:             r.ID,
			Name:            r.Name,
			ImageURL:        imgURL,
			Delta:           r.Count,
			ProgressPct:     tp.ProgressPct,
			IsNewlyMastered: tp.IsNewlyMastered,
			Cumulative:      r.Progress,
			TierIndex:       tp.TierIndex,
			TierCount:       tp.TierCount,
			NextTierTarget:  tp.NextTierTarget,
		})
		if len(out) >= limit {
			break // borne appliquée APRÈS le filtre (parité Infinite)
		}
	}
	return out
}

// GetBattlePass retourne les infos Battle Pass (live d'abord, cache DB en fallback).
// Appel live systématique pour garantir des données fraîches au rechargement de page.
// Si le live échoue (tokens absents, API indisponible), le cache DB est retourné.
// Si un PersistSink est configuré et que le live réussit, les données sont persistées
// de manière synchrone avant le retour (garantit que loadTrackSnapshots lit un rang à jour).
