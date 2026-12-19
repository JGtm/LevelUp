package sync

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/skill"
)

// basesDeTest rend une base joueur et une base partagée en mémoire ; la base partagée porte `sync_meta`, que ses
// migrations créent en production et que le schéma minimal de test ne crée pas.
func basesDeTest(t *testing.T) (playerDB, sharedDB *sql.DB) {
	t.Helper()
	playerDB, sharedDB = newInMemoryDBs(t)
	if _, err := sharedDB.Exec(`CREATE TABLE IF NOT EXISTS sync_meta (
		key VARCHAR PRIMARY KEY, value VARCHAR, updated_at TIMESTAMP)`); err != nil {
		t.Fatalf("sync_meta: %v", err)
	}
	return playerDB, sharedDB
}

func marqueDe(t *testing.T, db *sql.DB, xuid string) string {
	t.Helper()
	v, err := readScoringReplayMark(context.Background(), db, xuid)
	if err != nil {
		t.Fatalf("lecture de la marque: %v", err)
	}
	return v
}

func poserMarque(t *testing.T, db *sql.DB, xuid string) {
	t.Helper()
	// La marque se pose comme le persisteur du coup d'envoi la pose : dans la transaction d'un match.
	p := persist.NewKickoffPersister(db)
	if err := p.WriteMatch(context.Background(), persist.MatchKickoffWrite{MatchID: "m1", ReplayMarks: []string{xuid}}); err != nil {
		t.Fatalf("pose de la marque: %v", err)
	}
}

// Sans marque, l'étape ne rejoue rien ; avec une marque, elle rejoue les notes du joueur puis la lève.
func TestRunPendingScoringReplay_RejoueUneFoisPuisLeveLaMarque(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	// Un titre sans LUSR : seules les notes de performance se rejouent (le LUSR a son propre test d'échec).
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB) // parc construit : la marque se rejoue sans report
	shared := NewPinnedSharedAccess(sharedDB)
	var r domain.PostSyncResult

	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r); n != 0 {
		t.Fatalf("sans marque : %d rejeu(x), attendu 0", n)
	}

	poserMarque(t, sharedDB, e.xuid)
	if marqueDe(t, sharedDB, e.xuid) == "" {
		t.Fatal("la marque n'est pas posée")
	}
	if !hasPendingScoringReplay(context.Background(), sharedDB, e.xuid) {
		t.Fatal("hasPendingScoringReplay : marque posée non vue")
	}
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r); n != 1 {
		t.Fatalf("avec marque : %d rejeu(x), attendu 1", n)
	}
	if v := marqueDe(t, sharedDB, e.xuid); v != "" {
		t.Fatalf("marque non levée après le rejeu : %q", v)
	}
	if hasPendingScoringReplay(context.Background(), sharedDB, e.xuid) {
		t.Fatal("hasPendingScoringReplay : marque levée encore vue")
	}
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r); n != 0 {
		t.Fatalf("second passage : %d rejeu(x), attendu 0 (une seule fois)", n)
	}
}

// La marque d'un autre joueur n'est ni lue ni levée.
func TestRunPendingScoringReplay_NeLitQueLaMarqueDuJoueur(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	rangerRevision(t, playerDB, skill.ScoringRevision()) // la révision à jour ne déclenche aucun rejeu
	poserMarque(t, sharedDB, "9999999999999999")
	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 0 {
		t.Fatalf("%d rejeu(x), attendu 0 : la marque est celle d'un autre joueur", n)
	}
	if marqueDe(t, sharedDB, "9999999999999999") == "" {
		t.Fatal("la marque de l'autre joueur a été levée")
	}
}

// Une marque reposée pendant le rejeu (valeur différente de celle lue) n'est pas levée.
func TestClearScoringReplay_NeLevePasUneMarqueReposee(t *testing.T) {
	_, sharedDB := basesDeTest(t)
	xuid := "1234567890123456"
	poserMarque(t, sharedDB, xuid)
	lue := marqueDe(t, sharedDB, xuid)
	// Reposée aussitôt, sans attendre : la valeur change à chaque pose.
	poserMarque(t, sharedDB, xuid)
	if marqueDe(t, sharedDB, xuid) == lue {
		t.Fatal("la marque reposée porte la même valeur : une levée avec la valeur lue ne se distinguerait pas")
	}
	if err := persist.NewKickoffPersister(sharedDB).ClearScoringReplay(context.Background(), xuid, lue); err != nil {
		t.Fatalf("ClearScoringReplay: %v", err)
	}
	if marqueDe(t, sharedDB, xuid) == "" {
		t.Fatal("la marque reposée a été levée avec la valeur périmée")
	}
}

// Un rejeu qui échoue (ici le LUSR : sa table d'état manque à la base minimale) laisse la marque : le post-sync
// suivant recommence, et l'étape ne dit pas qu'elle a rejoué.
func TestRunPendingScoringReplay_ConserveLaMarqueSiLeRejeuEchoue(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"} // titre par défaut : LUSR rejoué
	// Parc construit : le rejeu est tenté, pas reporté.
	historiqueVuEnEntier(t, playerDB)
	poserMarque(t, sharedDB, e.xuid)
	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 0 {
		t.Fatalf("%d rejeu(x) annoncé(s), attendu 0 : le LUSR a échoué", n)
	}
	if marqueDe(t, sharedDB, e.xuid) == "" {
		t.Fatal("la marque a été levée alors que le rejeu a échoué")
	}
}

// Si le segment de lecture du rejeu de performance est refusé (la closure ne tourne pas), la performance n'a pas
// été rejouée : la marque reste, le rejeu n'est pas annoncé et le compteur ne bouge pas.
func TestRunPendingScoringReplay_SegmentDeLectureRefuse_MarqueConservee(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB) // parc construit : le rejeu est tenté, pas reporté
	poserMarque(t, sharedDB, e.xuid)

	lectures := 0
	shared := NewBurstSharedAccess(
		func(context.Context) (*sql.DB, func(), error) { return sharedDB, func() {}, nil },
		func(context.Context) (*sql.DB, func(), error) {
			lectures++
			if lectures >= 2 { // la lecture de la marque passe, celle du rejeu de performance est refusée
				return nil, nil, errors.New("lecteur indisponible")
			}
			return sharedDB, func() {}, nil
		}, "test")
	avant := observability.LoadCounterT(e.titleSlug, CompteurRejeuNotesPublication)
	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r); n != 0 {
		t.Fatalf("%d rejeu(x) annoncé(s), attendu 0 : la performance n'a pas été rejouée", n)
	}
	if marqueDe(t, sharedDB, e.xuid) == "" {
		t.Fatal("la marque a été levée sans rejeu de la performance")
	}
	if got := observability.LoadCounterT(e.titleSlug, CompteurRejeuNotesPublication); got != avant {
		t.Fatalf("compteur %d -> %d, attendu inchangé", avant, got)
	}
}

// Sans nouveau match, une marque « notes à rejouer » fait quand même tourner le post-sync complet (étape
// `scoring_replay` comprise) ; sans marque, le chemin léger ne chronomètre aucune étape.
func TestRunConditionalPostSync_UneMarqueLanceLePostSyncSansNouveauMatch(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB) // parc construit : la marque se rejoue sans report
	shared := NewPinnedSharedAccess(sharedDB)

	// Sans marque : chemin léger, aucune étape du pipeline.
	r := e.runConditionalPostSync(context.Background(), playerDB, nil, shared, &mockHaloClient{}, 0, nil)
	if len(r.StepTimings) != 0 {
		t.Fatalf("sans marque : étapes chronométrées %v, attendu le chemin léger", etapesDuResultat(r))
	}

	poserMarque(t, sharedDB, e.xuid)
	r = e.runConditionalPostSync(context.Background(), playerDB, nil, shared, &mockHaloClient{}, 0, nil)
	if !slices.Contains(etapesDuResultat(r), "scoring_replay") {
		t.Fatalf("avec une marque : étapes %v, attendu le post-sync complet avec scoring_replay", etapesDuResultat(r))
	}
	if v := marqueDe(t, sharedDB, e.xuid); v != "" {
		t.Fatalf("la marque n'a pas été levée par le post-sync : %q", v)
	}
}
