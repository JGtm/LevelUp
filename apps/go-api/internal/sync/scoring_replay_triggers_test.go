package sync

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/filmbacklog"
	"levelup/go-api/internal/sync/historystate"
	"levelup/go-api/internal/sync/scoringreplay"
	"levelup/go-api/internal/sync/skill"
)

// historiqueVuEnEntier range la fin de l'historique du joueur, comme la dernière passe de son rattrapage.
func historiqueVuEnEntier(t *testing.T, playerDB *sql.DB) {
	t.Helper()
	if !historystate.MarkComplete(context.Background(), playerDB, "TestPlayer", domain.HistoryLimit{}) {
		t.Fatal("fin d'historique non rangée")
	}
}

// poserMarqueDatee pose une marque dont la dernière pose date de `at` (une marque laissée par une tranche ancienne).
func poserMarqueDatee(t *testing.T, sharedDB *sql.DB, xuid string, at time.Time) {
	t.Helper()
	poserMarque(t, sharedDB, xuid)
	if _, err := sharedDB.Exec(`UPDATE sync_meta SET value = ? WHERE key = ?`,
		at.UTC().Format(time.RFC3339Nano)+"#1", persist.ScoringReplayMarkKey(xuid)); err != nil {
		t.Fatalf("datation de la marque: %v", err)
	}
}

// Parc de rejeux construit en N tranches : chaque tranche publie des rejeux qui changent des temps de jeu, donc
// repose la marque du joueur. Un seul rejeu complet, au cycle qui vide l'arriéré, et la marque est levée.
func TestRunPendingScoringReplay_ParcDeRejeuxEnTranches_UnSeulRejeu(t *testing.T) {
	filmbacklog.Reset()
	t.Cleanup(filmbacklog.Reset)
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB)
	shared := NewPinnedSharedAccess(sharedDB)

	const tranches = 6
	rejeux := 0
	for i := 1; i <= tranches; i++ {
		poserMarque(t, sharedDB, e.xuid)
		filmbacklog.PublierJoueur(e.titleSlug, e.xuid, filmbacklog.Rejeux, (tranches-i)*20)
		var r domain.PostSyncResult
		rejeux += e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r)
	}
	if rejeux != 1 {
		t.Fatalf("%d rejeux complets sur %d tranches, attendu 1", rejeux, tranches)
	}
	if v := marqueDe(t, sharedDB, e.xuid); v != "" {
		t.Fatalf("marque non levée après le dernier rejeu : %q", v)
	}
}

// Historique construit en N tranches (fin de l'historique vue à la dernière) : un seul rejeu complet.
func TestRunPendingScoringReplay_HistoriqueEnTranches_UnSeulRejeu(t *testing.T) {
	filmbacklog.Reset()
	t.Cleanup(filmbacklog.Reset)
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	shared := NewPinnedSharedAccess(sharedDB)

	const tranches = 4
	rejeux := 0
	for i := 1; i <= tranches; i++ {
		poserMarque(t, sharedDB, e.xuid)
		if i == tranches {
			historiqueVuEnEntier(t, playerDB)
		}
		var r domain.PostSyncResult
		rejeux += e.runPendingScoringReplay(context.Background(), playerDB, nil, shared, &r)
	}
	if rejeux != 1 {
		t.Fatalf("%d rejeux complets sur %d tranches d'historique, attendu 1", rejeux, tranches)
	}
}

// Une marque qui n'a pas été reposée depuis plus que la limite est rejouée même si le parc reste en construction :
// un arriéré qui n'avance plus ne retient pas les notes indéfiniment.
func TestRunPendingScoringReplay_MarqueAncienne_RejoueeMalgreLArriere(t *testing.T) {
	filmbacklog.Reset()
	t.Cleanup(filmbacklog.Reset)
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB)
	filmbacklog.PublierJoueur(e.titleSlug, e.xuid, filmbacklog.Rejeux, 40)
	poserMarqueDatee(t, sharedDB, e.xuid, time.Now().Add(-scoringreplay.StallLimit-time.Minute))

	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 1 {
		t.Fatalf("%d rejeu(x), attendu 1 : la marque a dépassé la limite de report", n)
	}
}

// Joueur neuf (aucune note, aucun état LUSR) : la révision est rangée à son premier post-sync, avant toute note ;
// l'étape 1.585 ne rejoue rien.
func TestInitScoringRevisionAtCreation_JoueurNeuf_AucunRejeu(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"} // titre par défaut : LUSR
	historiqueVuEnEntier(t, playerDB)

	e.initScoringRevisionAtCreation(context.Background(), playerDB, sharedDB)
	if got := revisionRangee(t, playerDB); got != skill.ScoringRevision() {
		t.Fatalf("révision rangée = %q, attendu %q", got, skill.ScoringRevision())
	}
	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 0 {
		t.Fatalf("%d rejeu(x), attendu 0 pour un joueur neuf", n)
	}
}

// Une base qui porte déjà des notes sans révision rangée (calculées par une formule inconnue) n'est pas initialisée :
// elle reste périmée et sera rejouée.
func TestInitScoringRevisionAtCreation_BaseAvecNotes_RestePerimee(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	if _, err := playerDB.Exec(`INSERT INTO player_match_enrichment (match_id, performance_score, stage)
		VALUES ('m-ancien', 61.5, 'perf')`); err != nil {
		t.Fatalf("note existante: %v", err)
	}

	e.initScoringRevisionAtCreation(context.Background(), playerDB, sharedDB)
	if got := revisionRangee(t, playerDB); got != "" {
		t.Fatalf("révision rangée = %q, attendu aucune : des notes existent", got)
	}
	if !e.hasStaleScoringRevision(context.Background(), playerDB) {
		t.Fatal("la base avec notes doit rester périmée")
	}
}

// Une base joueur neuve dont le joueur a déjà un état LUSR dans la base partagée (profil recréé : la purge ne touche
// pas la base partagée) n'est pas initialisée : son filigrane sauterait l'historique, seul un rejeu complet le note.
func TestInitScoringRevisionAtCreation_EtatLUSRPartage_RestePerimee(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	if _, err := sharedDB.Exec(`CREATE TABLE player_skill_state_v2_latest AS
		SELECT '1234567890123456' AS xuid, 'social' AS playlist_group`); err != nil {
		t.Fatalf("état LUSR partagé: %v", err)
	}

	e.initScoringRevisionAtCreation(context.Background(), playerDB, sharedDB)
	if got := revisionRangee(t, playerDB); got != "" {
		t.Fatalf("révision rangée = %q, attendu aucune : un état LUSR existe dans la base partagée", got)
	}
}

// Une révision déjà rangée (même ancienne) n'est jamais réécrite par l'initialisation.
func TestInitScoringRevisionAtCreation_RevisionDejaRangee_Intacte(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456"}
	rangerRevision(t, playerDB, "perf=ancienne;lusr=ancienne")

	e.initScoringRevisionAtCreation(context.Background(), playerDB, sharedDB)
	if got := revisionRangee(t, playerDB); got != "perf=ancienne;lusr=ancienne" {
		t.Fatalf("révision rangée = %q, attendu l'ancienne intacte", got)
	}
}

// L'arriéré de rejeux d'un autre joueur du même titre ne retarde pas le rejeu des notes de celui-ci : le report ne
// lit que l'arriéré du joueur.
func TestRunPendingScoringReplay_ArriereDUnAutreJoueur_NeRetardePas(t *testing.T) {
	filmbacklog.Reset()
	t.Cleanup(filmbacklog.Reset)
	playerDB, sharedDB := basesDeTest(t)
	e := &SyncEngine{gamertag: "TestPlayer", xuid: "1234567890123456", titleSlug: "titre_sans_lusr"}
	historiqueVuEnEntier(t, playerDB)
	filmbacklog.PublierJoueur(e.titleSlug, "6543210987654321", filmbacklog.Rejeux, 40) // un autre joueur du titre
	filmbacklog.Publier(e.titleSlug, filmbacklog.Rejeux, 40)                           // et l'arriéré du titre
	poserMarque(t, sharedDB, e.xuid)

	var r domain.PostSyncResult
	if n := e.runPendingScoringReplay(context.Background(), playerDB, nil, NewPinnedSharedAccess(sharedDB), &r); n != 1 {
		t.Fatalf("%d rejeu(x), attendu 1 : seul l'arriéré du joueur retient son rejeu", n)
	}
}
