package livesync

// postscore.go — hook post-score de la synchronisation en direct Halo 5 : enrichissement par joueur, LUSR
// incrémental, ratings par match et progression des nouveaux matchs.
//
// Écritures de la base du joueur : chaque phase qui l'écrit tient son verrou d'écriture (ADR 0013,
// playerhold) le temps de ses seules écritures, et le rend entre deux phases. La phase qui note le LUSR prend aussi le
// tour de travail long du joueur : elle attend la fin d'un rejeu complet de ses notes ; les ratings n'attendent que le
// verrou, au plus dblease.PlayerLeaseTimeout. Le réseau (carnage de chaque nouveau match) se fait HORS de ce verrou : les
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
	// lusr rejoue le LUSR incrémental ; nil : runLUSR. Les tests y posent un rejeu à rafales choisies.
	lusr lusrRunner
}

// lusrRunner rejoue le LUSR incrémental sur l'accès partagé donné ; between est appelée entre deux rafales
// d'écriture (cession du verrou du joueur).
type lusrRunner func(ctx context.Context, playerDB *sql.DB, shared *syncpkg.SharedAccess, between func(context.Context) error) error

// runLUSR : LUSR incrémental owner-only (gated capability via registre boot + env LUSR_V2 posés au boot serveur).
func (p postScore) runLUSR(ctx context.Context, playerDB *sql.DB, shared *syncpkg.SharedAccess, between func(context.Context) error) error {
	_, err := syncpkg.RunLUSRV2ShadowOwnerOnly(ctx, playerDB, shared, p.xuid,
		syncpkg.MedalExploitOption(p.metadataPath, p.xuid), skill.WithBetweenBursts(between))
	return err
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

// refusedHold journalise et nomme une phase dont la tenue de la base du joueur est refusée.
func (p postScore) refusedHold(ctx context.Context, step string, err error) error {
	slog.WarnContext(ctx, "h5 post-score: verrou de la base joueur indisponible — phase non écrite",
		"gamertag", p.gamertag, "step", step, "err", err)
	return fmt.Errorf("h5 post-score %s: %w", step, err)
}

// enrichAndScore écrit l'enrichissement par joueur puis le LUSR incrémental, sous le verrou du joueur puis
// la base partagée en rafales (aucun appel réseau). Entre deux rafales d'écriture du LUSR le verrou est rendu : un
// écrivain court passe.
func (p postScore) enrichAndScore(ctx context.Context, playerDB *sql.DB) error {
	hold, err := playerhold.Acquire(ctx, p.playerPath, postScoreLabel+"_enrichment")
	if err != nil {
		return p.refusedHold(ctx, "enrichment", err)
	}
	defer hold.Release()
	// L'écrivain partagé tenu ne sert qu'à l'enrichissement et est rendu avant le LUSR : celui-ci prend et
	// rend la base partagée à chaque rafale, le verrou du joueur étant repris AVANT chacune (jamais le
	// verrou du joueur en tenant la base partagée).
	if err := p.backfillEnrichment(ctx, playerDB); err != nil {
		return err
	}
	between := func(ctx context.Context) error {
		hold.Yield(ctx, "lusr_between_bursts")
		return hold.Resume(ctx, "lusr_burst")
	}
	bursts := syncpkg.NewBurstSharedAccess(func(ctx context.Context) (*sql.DB, func(), error) {
		return syncpkg.AcquireSharedWriterStandalone(ctx, p.sharedProvider, p.sharedPath)
	}, nil, postScoreLabel)
	run := p.lusr
	if run == nil {
		run = p.runLUSR
	}
	if lerr := run(ctx, playerDB, bursts, between); lerr != nil {
		slog.WarnContext(ctx, "h5 post-score: LUSR incrémental échoué (non bloquant)",
			"gamertag", p.gamertag, "err", lerr)
	}
	return nil
}

// backfillEnrichment écrit l'enrichissement par joueur sous l'écrivain partagé, rendu au retour.
func (p postScore) backfillEnrichment(ctx context.Context, playerDB *sql.DB) error {
	shared, release, err := syncpkg.AcquireSharedWriterStandalone(ctx, p.sharedProvider, p.sharedPath)
	if err != nil {
		return fmt.Errorf("acquire shared: %w", err)
	}
	defer release()
	_, err = syncpkg.BackfillEnrichmentFromShared(ctx, playerDB, shared, enrichmentBackfillPlayerFor(ctx, p.cfg, p.xuid), false)
	return err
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
	hold, err := playerhold.AcquireWrite(ctx, p.playerPath, postScoreLabel+"_ratings", dblease.PlayerLeaseTimeout)
	if err != nil {
		return p.refusedHold(ctx, "ratings", err)
	}
	defer hold.Release()
	if sum := ratings.Persist(ctx, playerDB, p.gamertag); sum.CSRWritten > 0 || sum.SRWritten > 0 {
		slog.InfoContext(ctx, "h5 post-score: ratings par match écrits",
			"gamertag", p.gamertag, "csr", sum.CSRWritten, "sr", sum.SRWritten)
	}
	return nil
}
