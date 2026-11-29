// Package api — registry_actions.go : runners des actions correctives du
// dashboard monitoring (backfill registry names, traductions metadata,
// convergence joueur).
//
// Toutes in-process (JAMAIS de spawn de CLI — conflit DuckDB mono-process).
// Single-flight par action lourde : mutex TryLock → erreur "déjà en cours"
// (pattern hlsSweepMu). Écriture shared via SharedProvider.AcquireWriter
// (sérialisée dblease avec les syncs, timeout court → le front réessaie).
package wire

import (
	"context"
	"errors"
	"fmt"
	"os"
	gosync "sync"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/platform/adminstate"
	"levelup/go-api/internal/platform/duckdb"
	sync_pkg "levelup/go-api/internal/sync"
)

// ErrActionBusy : une exécution de la même action est déjà en vol (409).
var ErrActionBusy = errors.New("action déjà en cours")

// ErrSyncInFlight : le joueur est déjà en cours de sync via une autre source
// (watcher/HTTP/scheduler) — l'action de convergence cède (re-tenter après).
var ErrSyncInFlight = errors.New("sync déjà en vol pour ce joueur")

// registryNamesMu sérialise le backfill registry names (single-flight).
var registryNamesMu gosync.Mutex

// catalogRefreshMu sérialise le refresh catalog (single-flight).
var catalogRefreshMu gosync.Mutex

// lyingBitsResetMu sérialise le reset des bits menteurs (single-flight).
var lyingBitsResetMu gosync.Mutex

// acquireWriterTimeout borne l'attente du writer shared (un sync long tient
// le lease — on rend la main au front plutôt que de pendre la requête).
const acquireWriterTimeout = 60 * time.Second

// RunRegistryNamesBackfill fait converger les noms d'assets de match_registry (NULL ou égaux à
// l'identifiant) vers metadata.asset_translations — sync.BackfillRegistryNames, la mécanique
// du balayage périodique et de `levelup backfill-registry-names`. dryRun → même planification
// sur une lecture shared, aucune écriture.
func (r *ServiceRegistry) RunRegistryNamesBackfill(ctx context.Context, titleSlug string, dryRun bool) (res domain.RegistryNamesBackfillResult, err error) {
	res = domain.RegistryNamesBackfillResult{DryRun: dryRun}
	if dryRun {
		h, hErr := r.dataQualityHandles(ctx, titleSlug)
		if hErr != nil {
			return res, hErr
		}
		defer h.Close()
		stats, bErr := sync_pkg.BackfillRegistryNames(ctx, h.Shared, h.Meta,
			sync_pkg.RegistryNamesOptions{DryRun: true})
		if bErr != nil {
			return res, bErr
		}
		return registryNamesToDomain(stats), nil
	}

	if !registryNamesMu.TryLock() {
		return res, ErrActionBusy
	}
	defer registryNamesMu.Unlock()
	// C2 : journal de l'exécution réelle (scan à blanc et rejet single-flight NON
	// journalisés — placés avant ce defer). err = erreur finale nommée.
	defer func() { r.journalAction(ctx, adminstate.ActionRegistryNames, err) }()

	stats, err := r.convergeRegistryNames(ctx, titleSlug, "admin_registry_names")
	if err != nil {
		return res, err
	}
	res = registryNamesToDomain(stats)

	monitoringLog.InfoContext(ctx, "admin_actions: backfill registry names terminé",
		"title", titleSlug, "total_fixed", res.TotalFixed)
	observability.IncCounter("admin_action_registry_names_total")
	return res, nil
}

// RunLyingBitsReset clear les bits backfill_completed menteurs de
// match_registry (events/weapons posés mais tables vides) + le flag
// events_loaded menteur. Débloque le heal events/weapons au prochain sync.
// dryRun → COUNT seul en RO (shared cache), aucun UPDATE.
func (r *ServiceRegistry) RunLyingBitsReset(ctx context.Context, titleSlug string, dryRun bool) (res domain.LyingBitsResetResult, err error) {
	res = domain.LyingBitsResetResult{DryRun: dryRun}

	if dryRun {
		h, dErr := r.dataQualityHandles(ctx, titleSlug)
		if dErr != nil {
			return res, dErr
		}
		defer h.Close()
		opsRes, rErr := ops.ResetLyingBits(ctx, h.Shared, true)
		if rErr != nil {
			return res, rErr
		}
		return lyingBitsToDomain(opsRes), nil
	}

	if !lyingBitsResetMu.TryLock() {
		return res, ErrActionBusy
	}
	defer lyingBitsResetMu.Unlock()
	// C2 : journal de l'exécution réelle (scan à blanc / single-flight non
	// journalisés — placés avant ce defer). err = erreur finale nommée.
	defer func() { r.journalAction(ctx, adminstate.ActionLyingBitsReset, err) }()

	if r.cfg.SharedProvider == nil {
		return res, fmt.Errorf("shared provider non câblé (mode legacy) — reset indisponible")
	}
	acquireCtx, cancel := context.WithTimeout(ctx, acquireWriterTimeout)
	defer cancel()
	writer, err := r.cfg.SharedProvider.AcquireWriter(ctxkeys.WithDBWriterLabel(acquireCtx, "admin_lying_bits_reset"))
	if err != nil {
		return res, fmt.Errorf("acquisition writer shared (sync en cours ?): %w", err)
	}
	defer writer.Release()

	opsRes, err := ops.ResetLyingBits(ctx, writer.DB(), false)
	if err != nil {
		return res, err
	}
	res = lyingBitsToDomain(opsRes)
	monitoringLog.InfoContext(ctx, "admin_actions: reset lying bits terminé",
		"title", titleSlug, "events", res.EventsBitsCleared,
		"weapons", res.WeaponsBitsCleared, "events_loaded", res.EventsLoadedCleared)
	observability.IncCounter("admin_action_lying_bits_reset_total")
	return res, nil
}

// lyingBitsToDomain mappe le résultat ops vers le DTO API.
func lyingBitsToDomain(o ops.LyingBitsResetResult) domain.LyingBitsResetResult {
	return domain.LyingBitsResetResult{
		DryRun:              o.DryRun,
		EventsBitsCleared:   o.EventsBitsCleared,
		WeaponsBitsCleared:  o.WeaponsBitsCleared,
		EventsLoadedCleared: o.EventsLoadedCleared,
		Total:               o.Total(),
	}
}

// ResolveModeTranslation upserte mode_name_tr pour un mode, une ligne par langue de req.Names
// (clé = code de langue, valeur de `lang` identique). La clé du mode est normalisée par
// NormalizeModeLabel (idempotent si déjà normalisée).
func (r *ServiceRegistry) ResolveModeTranslation(ctx context.Context, titleSlug string, req domain.ModeTranslationRequest) (domain.ResolveResult, error) {
	out := domain.ResolveResult{}
	normalized := analysis.NormalizeModeLabel(req.ModeKey)
	if normalized == "" {
		return out, fmt.Errorf("mode_key vide après normalisation")
	}
	writes := translationWrites(req.Names, func(l i18n.Locale) string { return string(l) })
	if len(writes) == 0 {
		return out, fmt.Errorf("au moins un nom dans une langue connue est requis")
	}
	metaDB, closeMeta, err := r.metadataRWHandle(titleSlug)
	if err != nil {
		return out, err
	}
	defer closeMeta()

	for _, w := range writes {
		action, err := ops.UpsertModeTranslation(ctx, metaDB.SQLDb(), normalized, w.lang, w.name)
		if err != nil {
			return out, err
		}
		out.Action = mergeResolveAction(out.Action, action)
	}
	out.ModeKey = normalized
	monitoringLog.InfoContext(ctx, "admin_actions: traduction mode écrite",
		"title", titleSlug, "mode_key", normalized, "action", out.Action, "langs", len(writes))
	observability.IncCounter("admin_action_mode_translation_total")
	return out, nil
}

// langName est une écriture de traduction : la valeur de `lang` de la table cible et le nom.
type langName struct{ lang, name string }

// translationWrites range les noms saisis dans l'ordre de config/locales.toml (écriture
// déterministe) et traduit chaque langue en valeur de `lang` de la table cible. Une clé qui n'est
// pas une langue connue est ignorée : le handler l'a déjà refusée.
func translationWrites(names map[string]string, langOf func(i18n.Locale) string) []langName {
	var writes []langName
	for _, l := range i18n.Locales() {
		if name := names[string(l)]; name != "" {
			writes = append(writes, langName{langOf(l), name})
		}
	}
	return writes
}

// mergeResolveAction cumule l'action de plusieurs langues : « created » dès qu'une ligne a été
// créée, « updated » si toutes existaient.
func mergeResolveAction(acc, next string) string {
	if acc == ops.ResolveActionCreated || next == ops.ResolveActionCreated {
		return ops.ResolveActionCreated
	}
	return next
}

// validAssetKinds : asset_type acceptés par translations/asset (alignés sur
// asset_translations + BackfillRegistryNames).
var validAssetKinds = map[string]struct{}{
	games.AssetKindPlaylist:    {},
	games.AssetKindMap:         {},
	games.AssetKindPair:        {},
	games.AssetKindGameVariant: {},
}

// ResolveAssetTranslation upserte asset_translations pour un asset, une ligne par langue de
// req.Names, sous la première étiquette Halo de la langue (`fr-FR`, `en-US`). C'est la résolution
// effective d'un asset UUID inconnu : la chaîne d'affichage et le backfill registry names lisent
// cette table.
func (r *ServiceRegistry) ResolveAssetTranslation(ctx context.Context, titleSlug string, req domain.AssetTranslationRequest) (domain.ResolveResult, error) {
	out := domain.ResolveResult{}
	if _, ok := validAssetKinds[req.AssetKind]; !ok {
		return out, fmt.Errorf("asset_kind invalide %q (playlist|map|pair|game_variant)", req.AssetKind)
	}
	writes := translationWrites(req.Names, func(l i18n.Locale) string { return i18n.HaloTags(l)[0] })
	if len(writes) == 0 {
		return out, fmt.Errorf("au moins un nom dans une langue connue est requis")
	}
	metaDB, closeMeta, err := r.metadataRWHandle(titleSlug)
	if err != nil {
		return out, err
	}
	defer closeMeta()

	for _, w := range writes {
		action, err := ops.UpsertAssetTranslation(ctx, metaDB.SQLDb(), req.AssetKind, req.AssetID, w.lang, w.name)
		if err != nil {
			return out, err
		}
		out.Action = mergeResolveAction(out.Action, action)
		out.Langs = append(out.Langs, w.lang)
	}
	monitoringLog.InfoContext(ctx, "admin_actions: traduction asset écrite",
		"title", titleSlug, "asset_kind", req.AssetKind, "asset_id", req.AssetID, "langs", out.Langs)
	observability.IncCounter("admin_action_asset_translation_total")
	return out, nil
}

// RunCatalogRefresh seed les tables catalog metadata depuis match_registry
// (zéro réseau — le drain DiscoveryUGC reste CLI-only). Résout les playlists
// « hors catalogue » de la page Qualité données.
func (r *ServiceRegistry) RunCatalogRefresh(ctx context.Context, titleSlug string) (out domain.CatalogRefreshResult, err error) {
	out = domain.CatalogRefreshResult{}
	if !catalogRefreshMu.TryLock() {
		return out, ErrActionBusy
	}
	defer catalogRefreshMu.Unlock()
	// C2 : journal de l'exécution réelle (single-flight non journalisé — placé
	// avant ce defer). err = erreur finale nommée.
	defer func() { r.journalAction(ctx, adminstate.ActionCatalogRefresh, err) }()

	h, err := r.dataQualityHandles(ctx, titleSlug)
	if err != nil {
		return out, err
	}
	defer h.Close()
	if h.Meta == nil {
		return out, fmt.Errorf("metadata indisponible pour %s", titleSlug)
	}

	res, err := ops.CatalogRefreshFromRegistry(ctx, h.Meta, h.Shared, titleSlug)
	if err != nil {
		return out, err
	}
	out.Playlists, out.Pairs, out.Maps, out.GameVariants = res.Playlists, res.Pairs, res.Maps, res.GameVariants
	monitoringLog.InfoContext(ctx, "admin_actions: catalog refresh terminé",
		"title", titleSlug, "playlists", out.Playlists, "pairs", out.Pairs,
		"maps", out.Maps, "game_variants", out.GameVariants)
	observability.IncCounter("admin_action_catalog_refresh_total")
	return out, nil
}

// metadataRWHandle ouvre metadata en RW partagé (ref-count, jamais de second
// sql.Open concurrent). closeMeta décrémente — à defer.
func (r *ServiceRegistry) metadataRWHandle(titleSlug string) (*duckdb.DB, func(), error) {
	metaPath := r.cfg.PathResolver().MetadataDBPath(titleSlug)
	if _, err := os.Stat(metaPath); err != nil {
		return nil, nil, fmt.Errorf("metadata absente pour %s: %w", titleSlug, err)
	}
	metaDB, err := duckdb.OpenReadWriteShared(metaPath)
	if err != nil {
		return nil, nil, fmt.Errorf("open metadata: %w", err)
	}
	return metaDB, func() { _ = metaDB.Close() }, nil //nolint:errcheck // ref-count
}

// RunPlayerConvergence relance un RunDelta complet pour un joueur (la
// convergence est intrinsèque au cycle : post-sync déclenché via
// hasConvergenceBacklog même à 0 insert). Claim du SyncGate AVANT le travail
// — ErrSyncInFlight si une autre source sync déjà ce joueur.
func (r *ServiceRegistry) RunPlayerConvergence(ctx context.Context, titleSlug, playerSlug string) (map[string]any, error) {
	if r.autoSyncScheduler == nil {
		return nil, fmt.Errorf("scheduler auto-sync non câblé")
	}
	players, err := r.cfg.LoadPlayers(titleSlug)
	if err != nil {
		return nil, err
	}
	var gamertag, xuid string
	for _, p := range players {
		if p.PlayerSlug == playerSlug || p.Gamertag == playerSlug {
			gamertag, xuid = p.Gamertag, p.XUID
			break
		}
	}
	if gamertag == "" || xuid == "" {
		return nil, fmt.Errorf("joueur inconnu %q pour %s", playerSlug, titleSlug)
	}

	release, ok := r.autoSyncScheduler.Gate().TryClaimT(titleSlug, gamertag)
	if !ok {
		return nil, ErrSyncInFlight
	}
	defer release()

	// MT-11 / PMT-3 : porter le titre dans le ctx pour que BuildEngine écrive
	// dans les DB du bon titre (le moteur lit ctxkeys.TitleSlug).
	ctx = ctxkeys.WithTitleSlug(ctx, titleSlug)
	engine := r.autoSyncScheduler.BuildEngine(ctx, gamertag, xuid)
	syncRes, err := engine.RunDelta(ctx, domain.DefaultSyncOptions())
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"gamertag":         gamertag,
		"matches_inserted": syncRes.MatchesInserted,
		"matches_skipped":  syncRes.MatchesSkipped,
		"status":           syncRes.Status(),
		"error_count":      len(syncRes.Errors),
	}
	if syncRes.PostSync != nil {
		result["post_sync"] = *syncRes.PostSync
	}
	monitoringLog.InfoContext(ctx, "admin_actions: convergence joueur terminée",
		"title", titleSlug, "gamertag", gamertag,
		"inserted", syncRes.MatchesInserted, "status", syncRes.Status())
	observability.IncCounter("admin_action_player_convergence_total")
	return result, nil
}

// initialSyncMaxMatchesCap / initialSyncDefaultMaxMatches bornent le re-import
// initial admin — mêmes bornes que POST /sync/initial (1..2000, défaut 200).
const (
	initialSyncMaxMatchesCap     = 2000
	initialSyncDefaultMaxMatches = 200
)

// resolveInitialMaxMatches borne le plafond de matchs du re-import initial :
// valeur demandée > défaut profil (initial_max_matches) > 200, clampée
// [1, initialSyncMaxMatchesCap]. Aligné sur service.SyncJobService.StartInitialSync.
func resolveInitialMaxMatches(requested, profileDefault int) int {
	m := requested
	if m <= 0 {
		m = profileDefault
	}
	if m <= 0 {
		m = initialSyncDefaultMaxMatches
	}
	if m > initialSyncMaxMatchesCap {
		m = initialSyncMaxMatchesCap
	}
	if m < 1 {
		m = 1
	}
	return m
}

// RunPlayerInitialSync relance un re-import complet (RunFull, plafonné) pour un
// joueur — miroir de RunPlayerConvergence : même résolution joueur + claim du
// SyncGate, mais RunFull (tout l'historique jusqu'au plafond, sans arrêt au
// premier match connu du delta) au lieu de RunDelta. ErrSyncInFlight si une
// autre source sync déjà ce joueur. maxMatches <= 0 → défaut profil puis 200.
//
// Le re-import RESPECTE la limite d'historique du joueur (« depuis le », « N derniers matchs ») : le moteur
// vient de BuildEngine, qui lui pose la limite de la fiche du profil. Pour remonter plus loin, le joueur
// élargit sa limite (Réglages › Synchronisation) ; ce chemin n'en a pas de réglage propre.
func (r *ServiceRegistry) RunPlayerInitialSync(ctx context.Context, titleSlug, playerSlug string, maxMatches int) (map[string]any, error) {
	if r.autoSyncScheduler == nil {
		return nil, fmt.Errorf("scheduler auto-sync non câblé")
	}
	players, err := r.cfg.LoadPlayers(titleSlug)
	if err != nil {
		return nil, err
	}
	var gamertag, xuid string
	var profileMax int
	for _, p := range players {
		if p.PlayerSlug == playerSlug || p.Gamertag == playerSlug {
			gamertag, xuid, profileMax = p.Gamertag, p.XUID, p.InitialMaxMatches
			break
		}
	}
	if gamertag == "" || xuid == "" {
		return nil, fmt.Errorf("joueur inconnu %q pour %s", playerSlug, titleSlug)
	}

	release, ok := r.autoSyncScheduler.Gate().TryClaimT(titleSlug, gamertag)
	if !ok {
		return nil, ErrSyncInFlight
	}
	defer release()

	// MT-11 / PMT-3 : porter le titre dans le ctx pour que BuildEngine écrive
	// dans les DB du bon titre (identique à RunPlayerConvergence).
	ctx = ctxkeys.WithTitleSlug(ctx, titleSlug)
	engine := r.autoSyncScheduler.BuildEngine(ctx, gamertag, xuid)
	opts := domain.DefaultSyncOptions()
	opts.MaxMatches = resolveInitialMaxMatches(maxMatches, profileMax)
	syncRes, err := engine.RunFull(ctx, opts)
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"gamertag":         gamertag,
		"matches_inserted": syncRes.MatchesInserted,
		"matches_skipped":  syncRes.MatchesSkipped,
		"status":           syncRes.Status(),
		"error_count":      len(syncRes.Errors),
		"max_matches":      opts.MaxMatches,
	}
	if syncRes.PostSync != nil {
		result["post_sync"] = *syncRes.PostSync
	}
	monitoringLog.InfoContext(ctx, "admin_actions: sync initiale joueur terminée",
		"title", titleSlug, "gamertag", gamertag, "inserted", syncRes.MatchesInserted,
		"max_matches", opts.MaxMatches, "status", syncRes.Status())
	observability.IncCounter("admin_action_player_initial_sync_total")
	return result, nil
}

// registryNamesToDomain projette les compteurs de convergence vers le contrat admin.
func registryNamesToDomain(stats sync_pkg.BackfillRegistryStats) domain.RegistryNamesBackfillResult {
	return domain.RegistryNamesBackfillResult{
		DryRun:           stats.DryRun,
		PlaylistsScanned: stats.PlaylistsScanned, PlaylistsFixed: stats.PlaylistsFixed,
		MapsScanned: stats.MapsScanned, MapsFixed: stats.MapsFixed,
		PairsScanned: stats.PairsScanned, PairsFixed: stats.PairsFixed,
		VariantsScanned: stats.VariantsScanned, VariantsFixed: stats.VariantsFixed,
		TotalFixed: stats.Total(),
	}
}
