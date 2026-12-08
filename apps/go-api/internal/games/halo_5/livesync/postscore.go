package livesync

// postscore.go — hook post-score de la synchronisation en direct Halo 5 : enrichissement par joueur, LUSR
// incrémental, ratings par match et progression des nouveaux matchs.
//
// Écritures de la base du joueur : chaque phase qui l'écrit tient son verrou d'écriture (ADR 0013,
// playerhold.AcquireWrite, attente bornée par dblease.PlayerLeaseTimeout) le temps de ses seules écritures,
// et le rend entre deux phases. Le réseau (carnage de chaque nouveau match) se fait HORS de ce verrou : les
// ratings se rassemblent d'abord (CollectPerMatchRatings), puis s'écrivent sous le verrou. Le verrou du
// joueur se prend AVANT la base partagée, comme le rejeu des notes (aucune attente croisée).

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/ctxkeys"
	halo5 "levelup/go-api/internal/games/halo_5"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/skill"
)

// postScoreLabel étiquette les writers pris par le post-score.
const postScoreLabel = "h5_livesync_postscore"

// postScore porte les chemins et l'identité du joueur dont on traite les nouveaux matchs.
type postScore struct {
	cfg            *config.AppConfig
	sharedProvider sharedprovider.Provider
	sharedPath     string
	playerPath     string
	metadataPath   string
	gamertag       string
	xuid           string
}

// run enchaîne les phases. Un échec de la première (verrou du joueur refusé, enrichissement) arrête le
// post-score, comme avant ; l'échec de l'écriture des ratings est rendu après la progression.
func (p postScore) run(ctx context.Context, src halo5.CaptureSource, inserted []string) error {
	runCtx := ctxkeys.WithDBWriterLabel(ctxkeys.WithTitleSlug(ctx, halo5.TitleSlug), postScoreLabel)
	playerHandle, err := syncpkg.OpenPlayerDB(p.playerPath)
	if err != nil {
		return fmt.Errorf("open player DB: %w", err)
	}
	defer playerHandle.Close()
	playerDB := playerHandle.SQLDb()

	if err := p.enrichAndScore(runCtx, playerDB); err != nil {
		return err
	}
	ratings := p.collectRatings(runCtx, src, inserted)
	ratingsErr := p.persistRatings(runCtx, playerDB, ratings)

	// Progression V2 (streaks/records/milestones/coach) title-agnostic, via le hook injecté au boot
	// (cfg.ProgressionAfterSync = api.BuildProgressionAfterSyncHook). Best-effort. nil en CLI/tests :
	// ignoré. playerSlug = gamertag pour h5.
	if p.cfg.ProgressionAfterSync != nil {
		p.cfg.ProgressionAfterSync(runCtx, halo5.TitleSlug, p.gamertag)
	}
	return ratingsErr
}

// holdPlayer prend le verrou d'écriture de la base du joueur pour une phase.
func (p postScore) holdPlayer(ctx context.Context, step string) (*playerhold.Hold, error) {
	hold, err := playerhold.AcquireWrite(ctx, p.playerPath, postScoreLabel+"_"+step, dblease.PlayerLeaseTimeout)
	if err != nil {
		slog.WarnContext(ctx, "h5 post-score: verrou de la base joueur indisponible — phase non écrite",
			"gamertag", p.gamertag, "step", step, "err", err)
		return nil, fmt.Errorf("h5 post-score %s: %w", step, err)
	}
	return hold, nil
}

// enrichAndScore écrit l'enrichissement par joueur puis le LUSR incrémental, sous le verrou du joueur puis
// la base partagée (aucun appel réseau). Entre deux rafales d'écriture du LUSR le verrou est rendu : un
// écrivain court passe.
func (p postScore) enrichAndScore(ctx context.Context, playerDB *sql.DB) error {
	hold, err := p.holdPlayer(ctx, "enrichment")
	if err != nil {
		return err
	}
	defer hold.Release()
	shared, release, err := syncpkg.AcquireSharedWriterStandalone(ctx, p.sharedProvider, p.sharedPath)
	if err != nil {
		return fmt.Errorf("acquire shared: %w", err)
	}
	defer release()
	backfillPlayer := enrichmentBackfillPlayerFor(ctx, p.cfg, p.xuid)
	if _, err := syncpkg.BackfillEnrichmentFromShared(ctx, playerDB, shared, backfillPlayer, false); err != nil {
		return err
	}
	// LUSR incrémental owner-only (gated capability via registre boot + env LUSR_V2 posés au boot
	// serveur). Best-effort.
	between := skill.WithBetweenBursts(func(ctx context.Context) error {
		hold.Yield(ctx, "lusr_between_bursts")
		return hold.Resume(ctx, "lusr_burst")
	})
	if _, lerr := syncpkg.RunLUSRV2ShadowOwnerOnly(ctx, playerDB, syncpkg.NewPinnedSharedAccess(shared), p.xuid,
		syncpkg.MedalExploitOption(p.metadataPath, p.xuid), between); lerr != nil {
		slog.WarnContext(ctx, "h5 post-score: LUSR incrémental échoué (non bloquant)",
			"gamertag", p.gamertag, "err", lerr)
	}
	return nil
}

// collectRatings rassemble le CSR et le rang SR des nouveaux matchs : un fetch du carnage par match
// (réseau), sans tenir le verrou du joueur ; la base partagée n'est tenue que pour lire le registre.
// Étape 0 attribution : détenteur identifié « réseau sous writer » (la base partagée).
func (p postScore) collectRatings(ctx context.Context, src carnageGetter, inserted []string) PerMatchRatings {
	shared, release, err := syncpkg.AcquireSharedWriterStandalone(ctx, p.sharedProvider, p.sharedPath)
	if err != nil {
		slog.WarnContext(ctx, "h5 post-score: base partagée indisponible — ratings par match non collectés",
			"gamertag", p.gamertag, "matches", len(inserted), "err", err)
		return PerMatchRatings{}
	}
	defer release()
	return CollectPerMatchRatings(ctx, src, shared, p.gamertag, p.xuid, inserted)
}

// persistRatings écrit les ratings rassemblés sous le verrou du joueur (rien à écrire : aucune prise).
func (p postScore) persistRatings(ctx context.Context, playerDB *sql.DB, ratings PerMatchRatings) error {
	if len(ratings.rows) == 0 {
		logPerMatchRatings(ctx, p.gamertag, ratings.summary)
		return nil
	}
	hold, err := p.holdPlayer(ctx, "ratings")
	if err != nil {
		return err
	}
	defer hold.Release()
	if sum := ratings.Persist(ctx, playerDB, p.gamertag); sum.CSRWritten > 0 || sum.SRWritten > 0 {
		slog.InfoContext(ctx, "h5 post-score: ratings par match écrits",
			"gamertag", p.gamertag, "csr", sum.CSRWritten, "sr", sum.SRWritten)
	}
	return nil
}
