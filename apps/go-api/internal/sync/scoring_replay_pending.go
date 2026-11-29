package sync

// scoring_replay_pending.go — étape 1.585 du post-sync : les notes d'un joueur dont le temps de jeu a changé
// depuis leur calcul sont rejouées UNE fois (ADR 0050).
//
// La publication d'un rejeu et la reprise des durées changent le temps de jeu des joueurs d'un match, parfois
// de plus d'une minute ; les notes de performance et le LUSR se calculent par minute jouée, donc celles déjà
// rangées sont périmées. Le persisteur du coup d'envoi pose alors une marque par joueur concerné
// (`persist.ScoringReplayMarkKey`, dans le `sync_meta` de la base partagée) ; cette étape la lit, rejoue les
// notes du joueur en entier (la même passe que le rejeu d'une exclusion de match) pour TOUTES les marques
// accumulées, puis la lève. Un rejeu en échec ou partiel laisse la marque : le post-sync suivant recommence.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/skill"
)

// CompteurRejeuNotesPublication : joueurs dont les notes ont été rejouées parce qu'un temps de jeu avait changé.
const CompteurRejeuNotesPublication = "scoring_replay_publication_total"

// readScoringReplayMark rend la valeur de la marque du joueur ; vide = aucune marque posée (ou levée).
func readScoringReplayMark(ctx context.Context, sharedDB *sql.DB, xuid string) (string, error) {
	var v sql.NullString
	err := sharedDB.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, persist.ScoringReplayMarkKey(xuid)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(v.String), nil
}

// hasPendingScoringReplay dit si le joueur a une marque posée : le post-sync complet doit alors tourner même
// sans nouveau match.
func hasPendingScoringReplay(ctx context.Context, sharedDB *sql.DB, xuid string) bool {
	v, err := readScoringReplayMark(ctx, sharedDB, xuid)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: marque de rejeu des notes illisible", "xuid", xuid, "err", err)
		return false
	}
	return v != ""
}

// runPendingScoringReplay rejoue les notes du joueur quand sa marque est posée, puis la lève. Rend 1 quand un
// rejeu complet a eu lieu. Les lectures de la base partagée passent par des segments courts : jamais un segment de
// lecture ouvert quand le rejeu demande une rafale d'écriture.
func (e *SyncEngine) runPendingScoringReplay(ctx context.Context, playerDB *sql.DB, shared *SharedAccess, r *domain.PostSyncResult) int {
	ctx = ctxkeys.WithTitleSlug(e.pinTitle(ctx), e.titleSlug)
	var seen string
	e.withSharedRead(ctx, shared, r, "scoring_replay_mark", func(sharedDB *sql.DB) {
		v, err := readScoringReplayMark(ctx, sharedDB, e.xuid)
		if err != nil {
			slog.WarnContext(ctx, "post-sync: marque de rejeu des notes illisible", "gamertag", e.gamertag, "err", err)
			return
		}
		seen = v
	})
	if seen == "" {
		return 0
	}
	slog.InfoContext(ctx, "post-sync: temps de jeu changé depuis le calcul des notes, rejeu complet",
		"gamertag", e.gamertag, "marque_posee_le", seen)

	var perfErr error
	e.withSharedRead(ctx, shared, r, "scoring_replay_perf", func(sharedDB *sql.DB) {
		_, perfErr = batchComputePerformanceScores(ctx, playerDB, sharedDB, e.xuid,
			loadMedalExploitMap(ctx, e.metadataDBPath, sharedDB, e.xuid), true)
	})
	if perfErr != nil {
		slog.WarnContext(ctx, "post-sync: rejeu des notes de performance échoué, marque conservée",
			"gamertag", e.gamertag, "err", perfErr)
		trackFatalErr(r, "scoring replay perf", perfErr)
		return 0
	}
	if slugHasLUSR(e.titleSlug) {
		var failed atomic.Int64
		_, err := RecomputeLUSRCanonicalWithAccess(ctx, playerDB, shared, e.xuid,
			MedalExploitOption(e.metadataDBPath, e.xuid), skill.WithMatchFailureCounter(&failed))
		// Une écriture de note tenue compte comme un match en échec : le rejeu est partiel, la marque reste.
		if n := failed.Load(); n > 0 || err != nil {
			slog.WarnContext(ctx, "post-sync: rejeu du LUSR incomplet, marque conservée",
				"gamertag", e.gamertag, "matchs_en_echec", n, "err", err)
			return 0
		}
	}
	e.clearScoringReplayMark(ctx, shared, seen)
	e.flushReadCaches(ctx)
	observability.IncCounterT(e.titleSlug, CompteurRejeuNotesPublication)
	return 1
}

// clearScoringReplayMark lève la marque dans une rafale d'écriture courte ; un échec est journalisé (la marque
// reste, le rejeu se refera au post-sync suivant).
func (e *SyncEngine) clearScoringReplayMark(ctx context.Context, shared *SharedAccess, seen string) {
	wdb, release, err := shared.Write(ctx, "scoring_replay_mark")
	if err != nil {
		slog.WarnContext(ctx, "post-sync: levée de la marque de rejeu des notes impossible (writer shared), rejeu à refaire",
			"gamertag", e.gamertag, "err", err)
		return
	}
	defer release()
	if err := persist.NewKickoffPersister(wdb).ClearScoringReplay(ctx, e.xuid, seen); err != nil {
		slog.WarnContext(ctx, "post-sync: levée de la marque de rejeu des notes échouée, rejeu à refaire",
			"gamertag", e.gamertag, "err", err)
	}
}
