package sync

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/sync/skill"
)

// rangerRevision pose la révision de formule rangée du joueur, comme le passage de démarrage la range.
func rangerRevision(t *testing.T, playerDB *sql.DB, rev string) {
	t.Helper()
	if err := writeScoringRevision(context.Background(), playerDB, rev); err != nil {
		t.Fatalf("rangement de la révision: %v", err)
	}
}

func revisionRangee(t *testing.T, playerDB *sql.DB) string {
	t.Helper()
	v, err := readScoringRevision(context.Background(), playerDB)
	if err != nil {
		t.Fatalf("lecture de la révision: %v", err)
	}
	return v
}

// Une révision rangée différente (ou absente) est périmée pour un titre qui porte le LUSR ; une révision
// courante ne l'est pas ; un titre sans LUSR n'est jamais concerné.
func TestHasStaleScoringRevision(t *testing.T) {
	playerDB, _ := basesDeTest(t)
	ctx := context.Background()
	lusr := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"} // titre par défaut : LUSR
	sansLUSR := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}

	if !lusr.hasStaleScoringRevision(ctx, playerDB) {
		t.Fatal("aucune révision rangée : attendu périmée")
	}
	rangerRevision(t, playerDB, "perf=ancienne;lusr=ancienne")
	if !lusr.hasStaleScoringRevision(ctx, playerDB) {
		t.Fatal("révision rangée différente : attendu périmée")
	}
	rangerRevision(t, playerDB, skill.ScoringRevision())
	if lusr.hasStaleScoringRevision(ctx, playerDB) {
		t.Fatal("révision courante : attendu à jour")
	}
	rangerRevision(t, playerDB, "perf=ancienne;lusr=ancienne")
	if sansLUSR.hasStaleScoringRevision(ctx, playerDB) {
		t.Fatal("titre sans LUSR : la révision ne déclenche aucun rejeu")
	}
}

// Un rejeu de révision qui échoue (ici le LUSR : sa table d'état manque à la base minimale) ne range pas la
// révision et ne dit pas qu'il a rejoué : le post-sync suivant, ou le démarrage suivant, recommence.
func TestRunPendingScoringReplay_RevisionDifferente_RejeuEnEchec_RevisionNonRangee(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"} // titre par défaut : LUSR rejoué
	const ancienne = "perf=ancienne;lusr=ancienne"
	rangerRevision(t, playerDB, ancienne)
	avant := observability.LoadCounterT(e.titleSlug, CompteurRejeuNotesPublication)
	var r domain.PostSyncResult

	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 0 {
		t.Fatalf("%d rejeu(x) annoncé(s), attendu 0 : le LUSR a échoué", n)
	}
	if got := revisionRangee(t, playerDB); got != ancienne {
		t.Fatalf("révision rangée = %q, attendu %q inchangée", got, ancienne)
	}
	if got := observability.LoadCounterT(e.titleSlug, CompteurRejeuNotesPublication); got != avant {
		t.Fatalf("compteur %d -> %d, attendu inchangé", avant, got)
	}
}

// Une révision à jour et aucune marque : aucun rejeu, la révision rangée ne bouge pas.
func TestRunPendingScoringReplay_RevisionAJourSansMarque_AucunRejeu(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	rangerRevision(t, playerDB, skill.ScoringRevision())
	var r domain.PostSyncResult

	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 0 {
		t.Fatalf("%d rejeu(x), attendu 0 : révision à jour et pas de marque", n)
	}
}

// Sans nouveau match, une révision de formule différente fait tourner le post-sync complet (étape
// `scoring_replay` comprise) : sans cela le chemin léger sauterait l'étape. Une révision à jour garde le
// chemin léger.
func TestRunConditionalPostSync_UneRevisionDifferenteLanceLePostSyncSansNouveauMatch(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"} // titre par défaut : LUSR
	shared := NewPinnedSharedAccess(sharedDB)

	rangerRevision(t, playerDB, skill.ScoringRevision())
	r := e.runConditionalPostSync(context.Background(), playerDB, nil, shared, &mockHaloClient{}, 0, nil)
	if len(r.StepTimings) != 0 {
		t.Fatalf("révision à jour : étapes chronométrées %v, attendu le chemin léger", etapesDuResultat(r))
	}

	rangerRevision(t, playerDB, "perf=ancienne;lusr=ancienne")
	r = e.runConditionalPostSync(context.Background(), playerDB, nil, shared, &mockHaloClient{}, 0, nil)
	if !slices.Contains(etapesDuResultat(r), "scoring_replay") {
		t.Fatalf("révision différente : étapes %v, attendu le post-sync complet avec scoring_replay", etapesDuResultat(r))
	}
}
