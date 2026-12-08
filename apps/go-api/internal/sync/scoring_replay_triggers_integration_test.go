//go:build integration

// scoring_replay_triggers_integration_test.go : sur de vraies bases (fixture du recalcul de révision), le
// rejeu de démarrage et le premier cycle ne se doublent pas, et un match ancien rangé pendant un rejeu des notes
// finit noté par un seul rejeu complet.
package sync

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/sync/playerhold"
	"levelup/go-api/internal/sync/skill"
)

// avecHistoriqueVu range la fin de l'historique du joueur de la fixture : le parc est construit, une marque se
// rejoue sans report.
func (f *scoringRevisionFixture) avecHistoriqueVu(t *testing.T) {
	t.Helper()
	f.avecBaseJoueur(t, func(db *sql.DB) { historiqueVuEnEntier(t, db) })
}

// Démarrage puis premier cycle : le rattrapage du coup d'envoi a posé la marque du joueur avant le passage de
// démarrage, qui rejoue ses notes (révision différente). Le post-sync du premier cycle ne rejoue pas une seconde
// fois : le rejeu de démarrage a couvert la marque qu'il a lue.
func TestDemarragePuisPremierCycle_UnSeulRejeu(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.avecHistoriqueVu(t)
	f.rangerRevision(t, revisionAncienne)
	f.poserMarque(t, shared)

	applied, err := f.rec.ApplyScoringRevision(context.Background(), skill.ScoringRevision())
	if err != nil || !applied {
		t.Fatalf("passage de démarrage : applied=%v err=%v, attendu true, nil", applied, err)
	}
	ecrites := f.count(t, lusrWritesQuery)
	if v := f.marque(t, shared); v != "" {
		t.Errorf("marque %q encore posée après le rejeu de démarrage", v)
	}
	if n := f.rejouer(t, shared); n != 0 {
		t.Fatalf("post-sync du premier cycle : %d rejeu(x), attendu 0 (démarrage + premier cycle = 1)", n)
	}
	if got := f.count(t, lusrWritesQuery); got != ecrites {
		t.Fatalf("lignes de notes %d puis %d : le premier cycle a rejoué", ecrites, got)
	}
}

// Le cycle du joueur passe avant le passage de démarrage : le passage a lu une révision différente, puis attend le
// tour de la base du joueur, que le post-sync tient ; ce post-sync range la révision. Le passage relit la révision
// sous le tour et ne rejoue pas une seconde fois.
func TestDemarrage_PostSyncPasseAvant_PasDeSecondRejeu(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	f.rangerRevision(t, revisionAncienne)
	ecrites := f.count(t, lusrWritesQuery)

	postSync, err := playerhold.Acquire(context.Background(), f.playerPath, "post_sync_essai")
	if err != nil {
		t.Fatalf("tour du post-sync : %v", err)
	}
	type issue struct {
		applied bool
		err     error
	}
	fin := make(chan issue, 1)
	go func() {
		applied, err := f.rec.ApplyScoringRevision(context.Background(), skill.ScoringRevision())
		fin <- issue{applied, err}
	}()
	// Le passage lit la révision (différente) puis attend le tour.
	time.Sleep(500 * time.Millisecond)
	select {
	case got := <-fin:
		t.Fatalf("le passage n'a pas attendu le tour du post-sync : %+v", got)
	default:
	}
	// Le post-sync rejoue et range la révision sous son tour (ici : la révision seule, le rejeu est hors sujet).
	f.avecBaseJoueur(t, func(db *sql.DB) { rangerRevision(t, db, skill.ScoringRevision()) })
	postSync.Release()

	got := <-fin
	if got.err != nil || got.applied {
		t.Fatalf("passage après le post-sync : applied=%v err=%v, attendu false, nil", got.applied, got.err)
	}
	if n := f.count(t, lusrWritesQuery); n != ecrites {
		t.Fatalf("lignes de notes %d puis %d : le passage a rejoué une révision déjà rangée", ecrites, n)
	}
}

// insererMatchAncien range dans la base partagée un match social 4v4 du joueur de test, joué AVANT tous ceux de la
// fixture (comme une tranche d'historique, ou un match rangé pendant un rejeu des notes), et rend son identifiant.
func (f *scoringRevisionFixture) insererMatchAncien(t *testing.T, shared *SharedAccess) string {
	t.Helper()
	wdb, release, err := shared.Write(context.Background(), "test_match_ancien")
	if err != nil {
		t.Fatalf("shared.Write: %v", err)
	}
	defer release()
	mid := "00000000-0000-0000-0000-0000000000a0"
	start := time.Date(2024, 12, 31, 12, 0, 0, 0, time.UTC)
	if _, err := wdb.Exec(`INSERT INTO match_registry
		(match_id, start_time, start_time_utc, playlist_name, pair_name, is_ranked, is_firefight, duration_seconds)
		VALUES (?, ?, ?, 'Quick Play', 'pair:Slayer', FALSE, FALSE, 600)`, mid, start, start); err != nil {
		t.Fatalf("registre: %v", err)
	}
	for j := range 8 {
		xuid, outcome, kills, deaths := recomputerTestXUID, 2, 16, 5
		if j > 0 {
			xuid, outcome, kills, deaths = fmt.Sprintf("opponent_%d", j), 3, 7+j, 12+j
		}
		if _, err := wdb.Exec(`INSERT INTO match_participants
			(match_id, xuid, outcome, kills, deaths, assists, kills_expected, deaths_expected,
			 damage_dealt, damage_taken, accuracy, team_id)
			VALUES (?, ?, ?, ?, ?, 3, ?, ?, ?, ?, 0.55, ?)`,
			mid, xuid, outcome, kills, deaths, float64(kills)*0.9, float64(deaths)*0.9,
			float64(kills)*200.0, float64(deaths)*200.0, j%2); err != nil {
			t.Fatalf("participants: %v", err)
		}
	}
	return mid
}

// noterIncrementalement joue ce que le cycle fait des matchs qu'il a rangés : la marque des matchs anciens, au rangement,
// puis la passe LUSR incrémentale du post-sync (étape 2).
func (f *scoringRevisionFixture) noterIncrementalement(t *testing.T, shared *SharedAccess, inseres []string) {
	t.Helper()
	ctx := ctxkeys.WithTitleSlug(context.Background(), "halo_infinite")
	f.avecBaseJoueur(t, func(db *sql.DB) {
		var r domain.PostSyncResult
		f.moteur().markScoringReplayForInserted(ctx, db, shared, inseres)
		f.moteur().runSkillRatingSteps(ctx, db, nil, shared, &r)
	})
}

// Match ancien rangé pendant un rejeu des notes, sous le filigrane que ce rejeu a posé : la passe incrémentale du
// post-sync qui l'a rangé le saute, puis pose la marque ; l'étape 1.585 le note par UN rejeu complet, et le cycle
// suivant ne rejoue plus rien.
func TestMatchAncienSousLeFiligrane_NoteParUnSeulRejeu(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.avecHistoriqueVu(t)
	f.rangerRevision(t, skill.ScoringRevision())
	f.noterIncrementalement(t, shared, nil) // les 12 matchs de la fixture, filigrane au dernier
	if got := f.count(t, lusrNotesQuery); got != scoringRevisionTestMatches {
		t.Fatalf("%d notes LUSR avant l'insertion, attendu %d", got, scoringRevisionTestMatches)
	}

	ancien := f.insererMatchAncien(t, shared)
	f.noterIncrementalement(t, shared, []string{ancien})
	if got := f.count(t, lusrNotesQuery); got != scoringRevisionTestMatches {
		t.Fatalf("%d notes LUSR après la passe incrémentale, attendu %d (le match ancien est sous le filigrane)",
			got, scoringRevisionTestMatches)
	}
	if v := f.marque(t, shared); v == "" {
		t.Fatal("aucune marque posée pour le match ancien resté sans note")
	}

	if n := f.rejouer(t, shared); n != 1 {
		t.Fatalf("%d rejeu(x) complet(s), attendu 1", n)
	}
	if got := f.count(t, lusrNotesQuery); got != scoringRevisionTestMatches+1 {
		t.Fatalf("%d notes LUSR après le rejeu, attendu %d (match ancien noté)", got, scoringRevisionTestMatches+1)
	}
	if n := f.rejouer(t, shared); n != 0 {
		t.Fatalf("cycle suivant : %d rejeu(x), attendu 0", n)
	}
}

// Le même match ancien ET une marque de publication (temps de jeu changé au même cycle) : UN rejeu complet, pas un
// par motif.
func TestMatchAncienEtPublication_UnSeulRejeu(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.avecHistoriqueVu(t)
	f.rangerRevision(t, skill.ScoringRevision())
	f.noterIncrementalement(t, shared, nil)
	ancien := f.insererMatchAncien(t, shared)
	f.noterIncrementalement(t, shared, []string{ancien})
	f.poserMarque(t, shared) // publication d'un rejeu au même cycle

	if n := f.rejouer(t, shared); n != 1 {
		t.Fatalf("%d rejeu(x) complet(s), attendu 1", n)
	}
	if n := f.rejouer(t, shared); n != 0 {
		t.Fatalf("cycle suivant : %d rejeu(x), attendu 0", n)
	}
	if got := f.count(t, lusrNotesQuery); got != scoringRevisionTestMatches+1 {
		t.Fatalf("%d notes LUSR, attendu %d", got, scoringRevisionTestMatches+1)
	}
}

// Un match rangé au-dessus du filigrane (le cas courant : le match qui vient d'être joué) est noté par la passe
// incrémentale et ne pose aucune marque.
func TestMatchRecentAuDessusDuFiligrane_AucuneMarque(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.rangerRevision(t, skill.ScoringRevision())
	f.noterIncrementalement(t, shared, []string{"00000000-0000-0000-0000-000000000012"})
	if v := f.marque(t, shared); v != "" {
		t.Fatalf("marque %q posée pour des matchs notés par la passe incrémentale", v)
	}
}
