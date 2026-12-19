package importstore

import (
	"context"
	"database/sql"
	"errors"
	gosync "sync"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/playerhold"
)

// postImportLabel étiquette les writers pris par le recalcul d'après-import.
const postImportLabel = "openspartan_post_import"

// PostImportStore ouvre la base du joueur pour le recalcul d'après-import OpenSpartan.
type PostImportStore struct {
	provider sharedprovider.Provider
}

var _ port.OpenSpartanPostImportStore = (*PostImportStore)(nil)

// NewPostImportStore lie le recalcul au fournisseur de la base partagée (nil : repli sur le bail
// applicatif et l'ouverture directe, comme sync.AcquireSharedWriterStandalone).
func NewPostImportStore(provider sharedprovider.Provider) *PostImportStore {
	return &PostImportStore{provider: provider}
}

// Open ouvre la base du joueur par le cache de processus de sync.OpenPlayerDB (schéma appliqué, base
// créée si absente).
func (s *PostImportStore) Open(_ context.Context, paths port.OpenSpartanPostImportPaths) (port.OpenSpartanPostImportSession, error) {
	handle, err := sync.OpenPlayerDB(paths.Player)
	if err != nil {
		return nil, err
	}
	return &postImportSession{provider: s.provider, paths: paths, closeFn: handle.Close, player: handle.SQLDb()}, nil
}

// postImportSession : les étapes de recalcul d'un joueur, sur sa base ouverte.
type postImportSession struct {
	provider sharedprovider.Provider
	paths    port.OpenSpartanPostImportPaths
	closeFn  func() error
	player   *sql.DB
}

// Close ferme la base du joueur.
func (s *postImportSession) Close() error { return s.closeFn() }

// acquireShared prend le writer partagé d'une étape ; un échec porte le nom de l'étape suivi de _acquire.
func (s *postImportSession) acquireShared(ctx context.Context, stage string) (*sql.DB, func(), error) {
	db, release, err := sync.AcquireSharedWriterStandalone(ctxkeys.WithDBWriterLabel(ctx, postImportLabel), s.provider, s.paths.Shared)
	if err != nil {
		return nil, nil, &port.OpenSpartanStageError{Stage: stage + "_acquire", Err: err}
	}
	return db, release, nil
}

// holdPlayerWrite prend le verrou d'écriture de la base du joueur pour une étape, attendu au plus
// dblease.PlayerLeaseTimeout : l'étape ne reste pas bloquée derrière un autre écrivain, elle échoue et
// l'échec est rangé dans le résultat. Le verrou se prend AVANT toute base partagée (ordre du rejeu LUSR), et
// l'étape le rend à sa fin : un autre écrivain passe entre deux étapes. Un échec porte le nom de l'étape
// suivi de _acquire.
func (s *postImportSession) holdPlayerWrite(ctx context.Context, stage string) (*playerhold.Hold, error) {
	hold, err := playerhold.AcquireWrite(ctx, s.paths.Player, postImportLabel+"_"+stage, dblease.PlayerLeaseTimeout)
	if err != nil {
		return nil, &port.OpenSpartanStageError{Stage: stage + "_acquire", Err: err}
	}
	return hold, nil
}

// PrimeEnrichment amorce la ligne de base des matchs importés par le persister d'enrichissement.
func (s *postImportSession) PrimeEnrichment(ctx context.Context, matchIDs []string) ([]port.OpenSpartanEnrichmentFailure, error) {
	hold, err := s.holdPlayerWrite(ctx, "prime_enrichment")
	if err != nil {
		return nil, err
	}
	defer hold.Release()
	_, failures, err := persist.NewPostSyncEnrichmentPersister(s.player).PrimeBaseline(ctx, matchIDs)
	if err != nil {
		return nil, err
	}
	out := make([]port.OpenSpartanEnrichmentFailure, 0, len(failures))
	for _, f := range failures {
		out = append(out, port.OpenSpartanEnrichmentFailure{MatchID: f.MatchID, Err: f.Err})
	}
	return out, nil
}

// ProjectCSR projette shared.match_csrs (écrit à l'import depuis RankRecap) vers player.match_skill_rank.
func (s *postImportSession) ProjectCSR(ctx context.Context, xuid string) (int, error) {
	hold, err := s.holdPlayerWrite(ctx, "csr")
	if err != nil {
		return 0, err
	}
	defer hold.Release()
	shared, release, err := s.acquireShared(ctx, "csr")
	if err != nil {
		return 0, err
	}
	defer release()
	return sync.BackfillCSRFromShared(ctx, shared, s.player, xuid)
}

// RecomputeLUSR rejoue le LUSR v2 du joueur sur tout son historique ; les composantes de performance (dont
// medal_exploit) se lisent dans la metadata du titre des bases.
//
// Tenue de la base du joueur (tour de travail long + verrou) prise AVANT l'écrivain partagé et gardée
// tout le rejeu : aucun autre travail long qui prend le tour (post-sync, exclusion) ne s'intercale.
// L'écrivain partagé est tenu tout le rejeu, céder le verrou du joueur entre les rafales ne laisserait
// passer personne.
func (s *postImportSession) RecomputeLUSR(ctx context.Context, xuid string) (int, error) {
	hold, err := playerhold.Acquire(ctx, s.paths.Player, "openspartan_post_import_lusr")
	if err != nil {
		return 0, &port.OpenSpartanStageError{Stage: "lusr_acquire", Err: err}
	}
	defer hold.Release()
	shared, release, err := s.acquireShared(ctx, "lusr")
	if err != nil {
		return 0, err
	}
	defer release()
	return sync.RecomputeLUSRCanonicalForPlayer(ctx, s.player, shared, xuid,
		sync.MedalExploitOption(s.paths.Metadata, xuid))
}

// ComputePerfScores calcule les notes de performance du joueur. Le verrou du joueur n'est tenu que pour la
// rafale d'écriture finale : la lecture de l'historique et le calcul se font sans lui (sync.ComputePerformanceScoresEntreRafales).
func (s *postImportSession) ComputePerfScores(ctx context.Context, xuid string, force bool) (int, error) {
	hold, err := s.holdPlayerWrite(ctx, "perf_scores")
	if err != nil {
		return 0, err
	}
	defer hold.Release()
	n, err := sync.ComputePerformanceScoresEntreRafales(ctx, sync.PerfScoresEntreRafales{
		Provider: s.provider, SharedPath: s.paths.Shared, PlayerDB: s.player, Hold: hold, Xuid: xuid, Force: force,
	})
	var lecture *sync.ErreurLectureShared
	if errors.As(err, &lecture) {
		return 0, &port.OpenSpartanStageError{Stage: "perf_scores_acquire", Err: err}
	}
	return n, err
}

// BackfillCitations recalcule les citations des matchs donnés, une rafale d'écriture par match : le verrou du
// joueur est rendu pendant la lecture et le calcul, repris pour écrire un match, puis rendu
// (sync.BackfillMatchCitationsEntreRafales). shared_pve est ouvert en lecture seule et passé au pipeline pour que
// les citations pve_stat (Firefight) soient calculées ; absent, l'étape est dégradée.
func (s *postImportSession) BackfillCitations(ctx context.Context, xuid string, matchIDs []string) error {
	hold, err := s.holdPlayerWrite(ctx, "citations")
	if err != nil {
		return err
	}
	defer hold.Release()
	// Ordre de prise : verrou du joueur (tenu), puis metadata. La metadata ne sert qu'à lire les règles : le lot la
	// rend avant de rendre le verrou du joueur, qu'il ne reprend ensuite que pour écrire.
	meta, releaseMeta, err := sync.AcquireMetadataWriterStandalone(ctx, s.paths.Metadata)
	if err != nil {
		return &port.OpenSpartanStageError{Stage: "open_metadata", Err: err}
	}
	rendreMeta := gosync.OnceFunc(releaseMeta)
	defer rendreMeta()
	pve := sync.OpenPveReadForCitations(ctx, s.paths.PVE)
	defer pve.Close()
	return sync.BackfillMatchCitationsEntreRafales(ctx, sync.CitationsEntreRafales{
		MetadataDB: meta, PlayerDB: s.player, Provider: s.provider, SharedPath: s.paths.Shared,
		PVE: pve, Xuid: xuid, MatchIDs: matchIDs, Hold: hold, ApresRegles: rendreMeta,
	})
}
