// Package duckdb — MatchViewRepo : données pour la vue détail d'un match.
//
// Le code est découpé en fichiers thématiques pour respecter la limite des
// 500 lignes par fichier (CLAUDE.md). Ce fichier contient le type repo, les
// helpers de résolution d'assets et les 2 lectures de base (meta, player stats,
// enrichment) + le sanitize_f64 partagé. Les autres responsabilités vivent
// dans :
//
//   - match_view_repo_options.go         — constructeur, options With*, viewer,
//     sharedRead (déplacé le 2026-09-05, sans changement de logique : l'arrivée
//     de WithBombStats faisait franchir les 500 lignes à ce fichier)
//   - match_view_repo_scoreboard.go      — scoreboard + objective score
//   - match_view_repo_medals.go          — médailles (single + bulk + lookup)
//   - match_view_repo_weapons.go         — armes (single + bulk + lookup helpers)
//   - match_view_repo_neighbors_skill.go — navigation + CSR/LUSR + shared CSRs
//   - match_view_repo_extras.go          — events, KV pairs, encounters, media,
//     expected stats, history avg, assists model
package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/assets/static"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/port"
)

// MatchViewRepo implémente port.MatchViewRepository.
type MatchViewRepo struct {
	pdb  *PlayerDB
	xuid string
	// sharedReader (optionnel) override le SharedReader des lectures shared — câblé au
	// pilote snapshot (lecture decouplee du B-swap, fallback live). nil = comportement
	// historique (pdb.SharedReadDB() = live B-swap). SCOPED a MatchView : seules les
	// lectures shared d'UN match passent par le snapshot ; celles qui agrègent
	// plusieurs matchs lisent le live (historyRead) ; les
	// relations shared non-match-immutables (ex. world_csr_leaderboard) lues par
	// d'autres repos restent sur le live. Media (SharedSocial) + player (ReadDB) idem.
	sharedReader SharedReader
	// modeTax : classification des modes du titre, injectée au wiring pour éviter
	// le couplage platform/duckdb → games/halo_infinite dans le filtrage neighbors
	// (F15-2). Zéro-value = pas de classification (clause ModeCategory omise).
	modeTax analysis.ModeTaxonomy
	// forceLive (scoped requête) : quand true, sharedRead() ignore l'override snapshot
	// et sert le live. Armé par GetMatchMeta lorsqu'un match EXISTE dans le shared live
	// mais est ABSENT du snapshot immuable courant (joué après le dernier cut, ou exclu
	// comme "partial" au moment du cut). Sans ça, la page 404 (meta introuvable) ou
	// s'affiche à moitié vide (scoreboard/events snapshot vides) alors que le live a la
	// donnée complète — cf. bouton « Voir les matchs » dont la liste vient du live.
	// Le repo est instancié PAR REQUÊTE (ServiceRegistry.MatchView) : ce champ n'est
	// jamais partagé entre requêtes, et il est armé (écrit) dans GetMatchMeta AVANT le
	// fan-out parallèle des autres lectures (loadMatchViewDataParallel) — pas de course.
	forceLive bool
	// killSourceClassifier : le traducteur « source de degat du film -> cle du registre
	// d armes » du titre, injecte au cablage (nil pour un titre qui n en fournit pas).
	// Non nil = les armes du match se lisent dans `match_kill_events_latest` plutot que
	// dans `v_weapon_kills` (bascule du 2026-09-01). Aucun `slug ==` : c est la presence
	// du traducteur qui decide, et elle vient d une capability.
	killSourceClassifier port.KillSourceClassifier
	// stripPlaylistCategory : le titre déclare-t-il CapPlaylistCategoryStrip
	// (libellés de playlist préfixés d'une catégorie matchmaking à retirer pour
	// l'affichage) ? Câblé au wiring depuis la CapabilityMap du titre — jamais de
	// slug ==. Zéro-value false = pas de strip (un titre dont les noms officiels
	// n'ont pas de préfixe, ex. Halo 5, garde "Super Fiesta Fête" entier).
	stripPlaylistCategory bool
	// bombStats : le titre déclare-t-il `film.bomb_stats` ? Câblé au wiring depuis la
	// CapabilityMap du titre (jamais un slug). Faux = la SECONDE requête du scoreboard
	// (Q12cBombStats) n'est même pas payée, et aucune colonne d'Assaut n'est exposée — Halo 5
	// n'a pas de décodeur de film, donc rien à lire.
	bombStats bool
	// mapDerivedImages : le titre déclare-t-il `map.derived_images` (grande image de la carte servie par
	// le cache du serveur) ? Câblé au wiring depuis la CapabilityMap du titre, jamais un slug. Faux =
	// MatchMetaRaw.MapHeroURL reste nil et le web retombe sur la miniature.
	mapDerivedImages bool
	// playlistLabelOverrides : table data-driven nom brut -> libelle court, chargee
	// depuis config/titles/{slug}/mappings/playlist_labels.toml (ex. Halo 5
	// "Super Fiesta Fete" -> "Super Fiesta"). nil/vide = no-op. Appliquee APRES le
	// strip eventuel : correction explicite par nom, jamais heuristique.
	playlistLabelOverrides map[string]string
	// viewerSlug : joueur qui REGARDE la page match (session), injecté par requête
	// au wiring. Détermine l'état du cœur des médias de l'onglet Médias (Q24) :
	// `liked` = « liké PAR CE VIEWER ». Distinct du joueur dont on consulte la
	// page. Vide → repli sur ce dernier, cf. viewer().
	viewerSlug string
}

// GetMatchMeta retourne les métadonnées du match (Q13).
// Exécutée sur SharedReader (ADR 0016) — Q13 lit match_registry (shared-only).
//
// Fallback snapshot→live : le reader par défaut de MatchView est le snapshot immuable
// (découplé du B-swap). Un match présent dans le shared LIVE mais absent du snapshot
// courant (joué après le dernier cut, ou exclu comme "partial") renverrait sql.ErrNoRows
// → 404, alors que les surfaces qui lisent le live (filters/timeseries/history, d'où
// vient la liste du bouton « Voir les matchs ») le proposent. On re-tente donc sur le
// live et, en cas de succès, on ARME forceLive pour que TOUTES les lectures shared
// suivantes de cette requête (scoreboard/events/médailles…) viennent aussi du live —
// sinon la page s'afficherait à moitié vide.
func (r *MatchViewRepo) GetMatchMeta(ctx context.Context, matchID string) (*domain.MatchMetaRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	row, err := r.scanMatchMeta(ctx, r.sharedRead(), matchID)
	// Contexte terminé (client parti ou délai de la lecture épuisé) : la lecture live échouerait de
	// même, et ce n'est ni une absence ni un schéma en retard : ni bascule, ni journal, ni compteur.
	// L'erreur remonte telle quelle.
	if err != nil && r.sharedReader != nil && !r.forceLive && ctx.Err() == nil {
		// LA BASCULE COUVRE TOUTE ERREUR DU SNAPSHOT, pas seulement la ligne absente.
		// Un snapshot est un artefact FIGE d'un schema passe : toute colonne ajoutee a
		// Q13 apres son cut le fait echouer en Binder Error jusqu'au cut suivant — vecu
		// le 2026-08-29 (colonnes de manches team_*_rounds_won ajoutees a Q13 le jour
		// meme, snapshot du 27/08 sans elles : 404 « match introuvable » sur TOUS les
		// matchs, l'erreur etant avalee en amont par le mapping not_found du service).
		// Le live, lui, porte toujours le schema courant : c'est la degradation juste.
		if errors.Is(err, sql.ErrNoRows) {
			slog.WarnContext(ctx, "match_view: match absent du snapshot immuable → bascule lecture live",
				"match_id", matchID, "title", r.pdb.TitleSlug)
			observability.IncCounterT(r.pdb.TitleSlug, "match_view_snapshot_miss_live_fallback_total")
		} else {
			// ERREUR et pas Warn : chaque requete de vue de match paiera ce detour
			// jusqu'au prochain cut de snapshot — c'est un signal d'exploitation.
			slog.ErrorContext(ctx, "match_view: requete snapshot en echec (schema en retard ?) → bascule lecture live",
				"match_id", matchID, "title", r.pdb.TitleSlug, "err", err)
			observability.IncCounterT(r.pdb.TitleSlug, "match_view_snapshot_stale_schema_live_fallback_total")
		}
		r.forceLive = true
		row, err = r.scanMatchMeta(ctx, r.pdb.SharedReadDB(), matchID)
	}
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchMeta: %w", NotFound(err))
	}
	// Noms d'asset par langue (asset_translations, assetNameTexts) : une seule requête SQL par
	// asset, source unique de vérité, toutes les langues de config/locales.toml. Le choix de la
	// langue de la requête se fait en aval (Text.Pick / Has).
	if row.MapAssetID != nil {
		row.MapNames = r.assetNames(ctx, assetTypeMap, *row.MapAssetID)
		row.MapImageURL = r.lookupMapImageURL(ctx, *row.MapAssetID)
		// Pas d'image locale curée + version connue → endpoint framework KindMapImage
		// (DiscoveryUGC, lazy + cache). ?v = version requise par DiscoveryUGC. UUIDs
		// URL-safe (pas d'échappement). Le header builder respecte ce MapImageURL.
		if (row.MapImageURL == nil || *row.MapImageURL == "") &&
			row.MapVersionID != nil && *row.MapVersionID != "" {
			u := fmt.Sprintf("/api/v1/assets/maps/%s/%s/image?v=%s",
				r.pdb.TitleSlug, *row.MapAssetID, *row.MapVersionID)
			row.MapImageURL = &u
		}
		if r.mapDerivedImages && row.MapVersionID != nil {
			if u := static.MapHeroURL(r.pdb.TitleSlug, *row.MapAssetID, *row.MapVersionID); u != "" {
				row.MapHeroURL = &u
			}
		}
	}
	if row.PlaylistAssetID != nil {
		row.PlaylistNames = r.assetNames(ctx, assetTypePlaylist, *row.PlaylistAssetID)
		// Libellé d'affichage via le CHOKEPOINT UNIQUE partagé (strip de catégorie
		// title-aware + override data-driven playlist_labels.toml) — même résolution
		// que les tuiles home / sessions / Explorer (analysis.DisplayPlaylistLabel), appliquée à la
		// langue par défaut. Halo 5 « Super Fiesta Fête » → « Super Fiesta » ; Infinite
		// « Arène delta : Héritage » → « Delta : Héritage ». No-op si nom absent.
		if row.PlaylistNames.Has(i18n.Default) {
			disp := analysis.DisplayPlaylistLabel(row.PlaylistNames[i18n.Default], r.stripPlaylistCategory, r.playlistLabelOverrides)
			row.PlaylistNames[i18n.Default] = disp
		}
	}
	r.resolveModeNames(ctx, &row)
	// Fallback mode data-driven (title-agnostic) : quand le titre n'a PAS de pair
	// (ni ID ni nom — cas Halo 5, PairMode nil dans l'adapter) mais porte un
	// game_variant, le mode est résolu via asset_translations type "game_variant"
	// (toutes les langues). Sans ça mode_ui reste vide sur 100 % des
	// matchs H5. N'affecte pas les titres à pair (Infinite : PairAssetID présent →
	// condition fausse, comportement inchangé).
	if row.ModeNames.Empty() &&
		row.PairAssetID == nil && strings.TrimSpace(derefString(row.PairName)) == "" &&
		row.GameVariantAssetID != nil && strings.TrimSpace(*row.GameVariantAssetID) != "" {
		row.ModeNames = r.assetNames(ctx, assetTypeGameVariant, *row.GameVariantAssetID)
	}
	return &row, nil
}

// scanMatchMeta exécute Q13 sur le reader fourni et scanne les 21 colonnes brutes.
// Isolé pour permettre le fallback snapshot→live de GetMatchMeta (on ré-exécute la
// même query sur le live quand le snapshot immuable ne contient pas le match). Renvoie
// l'erreur de Scan telle quelle (sql.ErrNoRows non enveloppé) pour que l'appelant
// puisse la détecter via errors.Is. Le handle shared est relâché à la sortie : la
// résolution d'assets qui suit dans GetMatchMeta n'utilise que la metadata (pas ce
// handle), le release anticipé est donc sûr.
func (r *MatchViewRepo) scanMatchMeta(ctx context.Context, reader SharedReader, matchID string) (domain.MatchMetaRaw, error) {
	var row domain.MatchMetaRaw
	var pairNameFR *string
	sharedDB, release, err := reader.Get(ctx)
	if err != nil {
		return row, fmt.Errorf("shared reader: %w", err)
	}
	defer release()

	err = sharedDB.QueryRowContext(ctx, Q13MatchMeta, matchID).Scan(
		&row.MatchID,
		&row.StartTime,
		&row.DurationSeconds,
		&row.MapName,
		&row.PairName,
		&row.PlaylistName,
		&row.IsFirefight,
		&row.IsRanked,
		&row.MapAssetID,
		&row.GameVariantName,
		&row.PlaylistAssetID,
		&row.Team0Score,
		&row.Team1Score,
		&row.Team0RoundsWon,
		&row.Team1RoundsWon,
		&row.RoundsTotal,
		&pairNameFR,
		&row.PairAssetID,
		&row.GameVariantAssetID,
		&row.T0Ms,
		&row.MapVersionID,
	)
	setTextPtr(&row.PairNames, i18n.LocaleFR, pairNameFR)
	return row, err
}

// assetNames retourne le nom d'un actif dans chaque langue qui en porte un (assetNameTexts). Texte
// vide si la métadonnée DB n'est pas disponible ou si l'asset n'a aucune traduction. Pour les lookups
// d'image qui dépendent du nom EN canonique (l'adapter `AssetURLAdapter` indexe
// `static/maps/{titleSlug}/{name}.{ext}` par nom EN, pas par nom localisé), lire la langue de repli.
func (r *MatchViewRepo) assetNames(ctx context.Context, assetType, assetID string) i18n.Text {
	if r.pdb.Metadata == nil {
		return i18n.Text{}
	}
	return assetNameTexts(ctx, r.pdb.Metadata, assetType, []string{assetID})[assetID]
}

// resolveModeNames pose ModeNames : le libellé du mode dans chaque langue autre que la langue de
// repli, par la même cascade que l'historique (applyMatchHistoryFRTranslations) : nom de la paire
// (asset_translations) → mode_name_tr → analysis.ResolvePairName. pair_name_fr est NULL en DB (non
// écrit par sync) : seul ce chemin produit « Capture du drapeau » au lieu de l'EN normalisé.
func (r *MatchViewRepo) resolveModeNames(ctx context.Context, row *domain.MatchMetaRaw) {
	var pair i18n.Text
	if r.pdb.Metadata != nil && row.PairAssetID != nil {
		pair = r.assetNames(ctx, assetTypePair, *row.PairAssetID)
	}
	row.ModeNames = resolveModeNameTexts(derefString(row.PairName), row.PairNames, pair,
		loadKnownModes(ctx, r.pdb.Metadata),
		func(keys []string) map[i18n.Locale]map[string]string {
			return modeTextsByLocale(ctx, r.pdb.Metadata, keys)
		})
}

// resolveModeNameTexts rend le libellé du mode dans chaque langue autre que la langue de repli : le mode
// canonique extrait du nom brut ou du nom de la paire (rattrapage des variantes non canoniques, « Legacy Slayer BR »
// → « Slayer », appliqué APRÈS NormalizeModeLabel pour préserver les identités de playlist) traduit par mode_name_tr,
// sinon la cascade analysis.ResolvePairName. rawPairName est le pair_name du registre, pairFR la colonne traduite
// du registre, pair les noms de la paire (asset_translations), knownModes les modes canoniques connus et
// loadModes les traductions par langue des clés demandées. Source unique pour la page d'un match et la page
// des tâches du rejeu 3D.
func resolveModeNameTexts(
	rawPairName string, pairFR, pair i18n.Text, knownModes []string,
	loadModes func(keys []string) map[i18n.Locale]map[string]string,
) i18n.Text {
	normRaw := analysis.NormalizeModeLabel(rawPairName)
	type perLocale struct{ asset, extracted string }
	byLocale := map[i18n.Locale]perLocale{}
	keys := map[string]struct{}{}
	for _, l := range i18n.Locales() {
		if l == i18n.Fallback {
			continue
		}
		asset := strings.TrimSpace(pickAcrossChain(l, pair))
		normAsset := analysis.NormalizeModeLabel(asset)
		extracted := analysis.ExtractKnownMode(normRaw, knownModes)
		if extracted == "" {
			extracted = analysis.ExtractKnownMode(normAsset, knownModes)
		}
		byLocale[l] = perLocale{asset: asset, extracted: extracted}
		for _, k := range []string{normRaw, normAsset, extracted} {
			if k != "" {
				keys[k] = struct{}{}
			}
		}
	}
	modes := loadModes(setKeys(keys))

	// Priorité au mode canonique extrait + traduit (variante → mode connu), sinon cascade
	// historique ResolvePairName (modes standards / cas limites).
	var out i18n.Text
	for l, p := range byLocale {
		switch {
		case p.extracted != "" && modes[l][p.extracted] != "":
			out.Set(l, modes[l][p.extracted])
		default:
			if name := analysis.ResolvePairName(rawPairName, pairFR[l], p.asset, modes[l]); name != "" {
				out.Set(l, name)
			}
		}
	}
	return out
}

// lookupMapImageURL retourne l'URL de l'image de map depuis map_images_registry
// par map_id (UUID stable). Pattern identique à home_repo.loadHomeMapImageURLs.
// Nil si map_id absent du registry ou si metadata.duckdb indisponible.
func (r *MatchViewRepo) lookupMapImageURL(ctx context.Context, mapAssetID string) *string {
	if r.pdb.Metadata == nil {
		return nil
	}
	const q = `
		SELECT local_path FROM map_images_registry
		WHERE title_id = ? AND map_id = ?
		  AND TRIM(local_path) != ''
		LIMIT 1`
	rows, err := r.pdb.Metadata.Query(ctx, q, r.pdb.TitleSlug, mapAssetID)
	if err != nil {
		slog.Log(ctx, degradedLookupLevel(ctx, err), "match_view: image de carte indisponible (registre illisible)",
			"map_asset_id", mapAssetID, "title", r.pdb.TitleSlug, "err", err)
		return nil
	}
	defer rows.Close()
	if rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			slog.Log(ctx, degradedLookupLevel(ctx, err), "match_view: image de carte indisponible (ligne illisible)",
				"map_asset_id", mapAssetID, "title", r.pdb.TitleSlug, "err", err)
			return nil
		}
		if path != "" {
			return &path
		}
	}
	if err := rows.Err(); err != nil {
		slog.Log(ctx, degradedLookupLevel(ctx, err), "match_view: image de carte indisponible (itération interrompue)",
			"map_asset_id", mapAssetID, "title", r.pdb.TitleSlug, "err", err)
	}
	return nil
}

// GetPlayerMatchStats retourne les stats du joueur pour ce match (Q17).
// Exécutée sur SharedReader (ADR 0016) — Q17 lit match_participants (shared-only).
//
// Un joueur sans ligne dans le match (il n'y a pas participé : `sql.ErrNoRows`) est une ABSENCE
// constatée, rendue en structure vide. Tout autre échec (lecteur, requête, lecture d'une colonne)
// est une PANNE et remonte.
func (r *MatchViewRepo) GetPlayerMatchStats(ctx context.Context, xuid, matchID string) (*domain.PlayerMatchStatsRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	sharedDB, release, err := r.sharedRead().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetPlayerMatchStats: shared reader: %w", err)
	}
	defer release()

	var s domain.PlayerMatchStatsRaw
	err = sharedDB.QueryRowContext(ctx, Q17PlayerMatchStats, matchID, xuid).Scan(
		&s.OutcomeCode,
		&s.TeamID,
		&s.RankInTeam,
		&s.Kills,
		&s.Deaths,
		&s.Assists,
		&s.KDA,
		&s.Accuracy,
		&s.PersonalScore,
		&s.AvgLifeSeconds,
		&s.TimePlayedSeconds,
		&s.ShotsFired,
		&s.ShotsHit,
		&s.DamageDealt,
		&s.DamageTaken,
		&s.TeamMMR,
		&s.EnemyMMR,
		&s.HeadshotKills,
		&s.MaxKillingSpree,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return &domain.PlayerMatchStatsRaw{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetPlayerMatchStats: %w", err)
	}
	return &s, nil
}

// IsParticipant indique si le joueur (xuid) figure dans match_participants pour
// ce match. Sert au gating "match non-participé" (ADR 0029, Couche B). EXISTS
// léger — ne scanne pas les 31 colonnes de Q17. Exécutée sur SharedReader.
//
// Un REFUS du snapshot n'est pas une preuve : un match joué après le dernier cut (ou
// exclu comme "partial") en est absent alors que le live le porte — même raison que la
// bascule de GetMatchMeta. Refus et erreur du snapshot sont donc revérifiés sur le live ;
// une participation confirmée par le snapshot l'est définitivement (match immuable).
func (r *MatchViewRepo) IsParticipant(ctx context.Context, xuid, matchID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	exists, err := r.queryParticipant(ctx, r.sharedRead(), xuid, matchID)
	if (err != nil || !exists) && r.sharedReader != nil && !r.forceLive && ctx.Err() == nil {
		if err != nil {
			slog.WarnContext(ctx, "match_view: participation illisible dans le snapshot → lecture live",
				"match_id", matchID, "title", r.pdb.TitleSlug, "err", err)
		}
		return r.queryParticipant(ctx, r.pdb.SharedReadDB(), xuid, matchID)
	}
	return exists, err
}

// queryParticipant exécute Q17bIsParticipant sur le reader donné.
func (r *MatchViewRepo) queryParticipant(ctx context.Context, reader SharedReader, xuid, matchID string) (bool, error) {
	sharedDB, release, err := reader.Get(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	var exists bool
	if err := sharedDB.QueryRowContext(ctx, Q17bIsParticipant, matchID, xuid).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// GetMatchEnrichment retourne l'enrichissement pour ce match (Q18). Un match sans ligne
// d'enrichissement (`sql.ErrNoRows`) est une ABSENCE constatée, rendue en structure vide ; tout
// autre échec (vue absente d'une base non migrée comprise) remonte.
func (r *MatchViewRepo) GetMatchEnrichment(ctx context.Context, matchID string) (*domain.MatchEnrichmentRaw, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var e domain.MatchEnrichmentRaw
	rows, err := r.pdb.ReadDB().QueryRowRecovered(ctx, Q18MatchEnrichment, matchID)
	if errors.Is(err, sql.ErrNoRows) {
		return &domain.MatchEnrichmentRaw{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchEnrichment: %w", err)
	}
	defer rows.Close()
	if err := rows.Scan(
		&e.PerformanceScore,
		&e.IsWithFriends,
		&e.IsExcluded,
		&e.DominanceFlag,
	); err != nil {
		return nil, fmt.Errorf("MatchViewRepo.GetMatchEnrichment scan: %w", err)
	}
	return &e, nil
}

// sanitizeF64 remplace les valeurs NaN/Inf par nil. json.Marshal rejette NaN
// et +/-Inf (non représentables en JSON), ce qui provoque un corps HTTP vide
// quand writeJSON ignorait silencieusement l'erreur.
func sanitizeF64(f *float64) *float64 {
	if f == nil || math.IsNaN(*f) || math.IsInf(*f, 0) {
		return nil
	}
	return f
}
