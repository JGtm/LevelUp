//go:build integration

// scoring_replay_revision_integration_test.go : l'étape 1.585 du post-sync comme rejeu de révision. Contrat
// prouvé sur de vraies bases (fixture du recalcul de révision) : une révision différente déclenche UN rejeu
// complet, même avec une marque ; la révision n'est rangée qu'après un rejeu complet ; la marque ne se lève
// que si elle n'a pas été reposée pendant le rejeu.
package sync

import (
	"context"
	"database/sql"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/skill"
)

const revisionAncienne = "perf=ancienne;lusr=ancienne"

// accesPartage rend l'accès à la base partagée de la fixture, avec un crochet appelé à chaque rafale d'écriture
// (nil = aucun) : il reçoit le handle d'écriture déjà acquis.
func (f *scoringRevisionFixture) accesPartage(surEcriture func(wdb *sql.DB)) *SharedAccess {
	return NewBurstSharedAccess(
		func(ctx context.Context) (*sql.DB, func(), error) {
			db, release, err := AcquireSharedWriterStandalone(ctx, f.rec.sharedProvider, f.rec.sharedDBPath)
			if err == nil && surEcriture != nil {
				surEcriture(db)
			}
			return db, release, err
		},
		func(ctx context.Context) (*sql.DB, func(), error) {
			return acquireSharedReaderStandalone(ctx, f.rec.sharedProvider, f.rec.sharedDBPath)
		},
		"test_rejeu_revision")
}

func (f *scoringRevisionFixture) moteur() *SyncEngine {
	return &SyncEngine{gamertag: "Tester", xuid: recomputerTestXUID, titleSlug: "halo_infinite"}
}

// avecBaseJoueur ouvre la base joueur le temps de fn (aucun autre accès à la base pendant ce temps).
func (f *scoringRevisionFixture) avecBaseJoueur(t *testing.T, fn func(playerDB *sql.DB)) {
	t.Helper()
	h, err := OpenPlayerDB(f.playerPath)
	if err != nil {
		t.Fatalf("OpenPlayerDB: %v", err)
	}
	defer h.Close()
	fn(h.SQLDb())
}

func (f *scoringRevisionFixture) rangerRevision(t *testing.T, rev string) {
	t.Helper()
	f.avecBaseJoueur(t, func(db *sql.DB) { rangerRevision(t, db, rev) })
}

// rejouer joue l'étape 1.585 du moteur sur la fixture et rend son résultat.
func (f *scoringRevisionFixture) rejouer(t *testing.T, shared *SharedAccess) (n int) {
	t.Helper()
	var r domain.PostSyncResult
	f.avecBaseJoueur(t, func(db *sql.DB) {
		n = f.moteur().runPendingScoringReplay(context.Background(), db, nil, shared, &r)
	})
	return n
}

func (f *scoringRevisionFixture) poserMarque(t *testing.T, shared *SharedAccess) {
	t.Helper()
	wdb, release, err := shared.Write(context.Background(), "test_pose_marque")
	if err != nil {
		t.Fatalf("shared.Write: %v", err)
	}
	defer release()
	poserMarqueSur(t, wdb, recomputerTestXUID)
}

func poserMarqueSur(t *testing.T, wdb *sql.DB, xuid string) {
	t.Helper()
	p := persist.NewKickoffPersister(wdb)
	if err := p.WriteMatch(context.Background(), persist.MatchKickoffWrite{MatchID: "m1", ReplayMarks: []string{xuid}}); err != nil {
		t.Fatalf("pose de la marque: %v", err)
	}
}

func (f *scoringRevisionFixture) marque(t *testing.T, shared *SharedAccess) string {
	t.Helper()
	rdb, release, err := shared.Read(context.Background())
	if err != nil {
		t.Fatalf("shared.Read: %v", err)
	}
	defer release()
	v, err := readScoringReplayMark(context.Background(), rdb, recomputerTestXUID)
	if err != nil {
		t.Fatalf("lecture de la marque: %v", err)
	}
	return v
}

// Révision différente, pas de marque : un rejeu complet, révision rangée.
func TestPostSyncRejeu_RevisionDifferenteSansMarque_UnRejeuEtRevisionRangee(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.rangerRevision(t, revisionAncienne)

	if n := f.rejouer(t, shared); n != 1 {
		t.Fatalf("%d rejeu(x), attendu 1", n)
	}
	if got := f.storedRevision(t); got != skill.ScoringRevision() {
		t.Fatalf("révision rangée = %q, attendu %q", got, skill.ScoringRevision())
	}
	if got := f.count(t, lusrNotesQuery); got != scoringRevisionTestMatches {
		t.Fatalf("%d match(s) notés LUSR, attendu %d", got, scoringRevisionTestMatches)
	}
	if got := f.count(t, perfNotesQuery); got == 0 {
		t.Fatal("aucune note de performance : la passe des notes n'a pas tourné")
	}
	if n := f.rejouer(t, shared); n != 0 {
		t.Fatalf("second passage : %d rejeu(x), attendu 0 (révision à jour)", n)
	}
}

// Révision différente ET marque : UN seul rejeu (autant de lignes de notes qu'un rejeu seul, pas le double),
// révision rangée, marque levée.
func TestPostSyncRejeu_RevisionDifferenteEtMarque_UnSeulRejeu(t *testing.T) {
	temoin := newScoringRevisionFixture(t, identity)
	temoin.rangerRevision(t, revisionAncienne)
	if n := temoin.rejouer(t, temoin.accesPartage(nil)); n != 1 {
		t.Fatalf("témoin : %d rejeu(x), attendu 1", n)
	}
	unRejeu := temoin.count(t, lusrWritesQuery)
	if unRejeu == 0 {
		t.Fatal("aucune ligne écrite par un rejeu : la fixture ne prouve rien")
	}

	f := newScoringRevisionFixture(t, identity)
	shared := f.accesPartage(nil)
	f.rangerRevision(t, revisionAncienne)
	f.poserMarque(t, shared)

	if n := f.rejouer(t, shared); n != 1 {
		t.Fatalf("%d rejeu(x), attendu 1", n)
	}
	if got := f.count(t, lusrWritesQuery); got != unRejeu {
		t.Fatalf("lignes de notes = %d, attendu %d : un seul rejeu, pas un par motif", got, unRejeu)
	}
	if got := f.storedRevision(t); got != skill.ScoringRevision() {
		t.Fatalf("révision rangée = %q, attendu %q", got, skill.ScoringRevision())
	}
	if v := f.marque(t, shared); v != "" {
		t.Fatalf("marque non levée : %q", v)
	}
}

// Rejeu en échec (lecture des lignes d'équipe impossible) : ni la révision ni la marque ne bougent.
func TestPostSyncRejeu_RejeuEnEchec_RevisionNonRangeeEtMarqueGardee(t *testing.T) {
	f := newScoringRevisionFixtureWith(t, identity, breakObjectiveRowsRead(t))
	shared := f.accesPartage(nil)
	f.rangerRevision(t, revisionAncienne)
	f.poserMarque(t, shared)
	avant := f.marque(t, shared)

	if n := f.rejouer(t, shared); n != 0 {
		t.Fatalf("%d rejeu(x) annoncé(s), attendu 0 : le rejeu a échoué", n)
	}
	if got := f.storedRevision(t); got != revisionAncienne {
		t.Fatalf("révision rangée = %q, attendu %q inchangée", got, revisionAncienne)
	}
	if got := f.marque(t, shared); got == "" || got != avant {
		t.Fatalf("marque = %q, attendu %q gardée", got, avant)
	}
}

// Révision à jour, pas de marque : aucun rejeu, aucune ligne écrite.
func TestPostSyncRejeu_RevisionAJourSansMarque_AucunRejeu(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	f.rangerRevision(t, skill.ScoringRevision())

	if n := f.rejouer(t, f.accesPartage(nil)); n != 0 {
		t.Fatalf("%d rejeu(x), attendu 0", n)
	}
	if got := f.count(t, lusrWritesQuery); got != 0 {
		t.Fatalf("%d ligne(s) de notes écrite(s), attendu 0", got)
	}
}

// Marque reposée pendant le rejeu : la révision est rangée, la marque reposée n'est pas levée (levée
// conditionnelle inchangée) et le prochain post-sync rejouera.
func TestPostSyncRejeu_MarqueReposeePendantLeRejeu_RevisionRangeeMarqueGardee(t *testing.T) {
	f := newScoringRevisionFixture(t, identity)
	f.rangerRevision(t, revisionAncienne)
	f.poserMarque(t, f.accesPartage(nil))
	lue := f.marque(t, f.accesPartage(nil))

	reposee := false
	shared := f.accesPartage(func(wdb *sql.DB) {
		// La première rafale d'écriture est celle du rejeu du LUSR : une marque neuve y arrive.
		if !reposee {
			reposee = true
			poserMarqueSur(t, wdb, recomputerTestXUID)
		}
	})
	if n := f.rejouer(t, shared); n != 1 {
		t.Fatalf("%d rejeu(x), attendu 1", n)
	}
	if !reposee {
		t.Fatal("le crochet n'a pas posé de marque pendant le rejeu : le test ne prouve rien")
	}
	if got := f.storedRevision(t); got != skill.ScoringRevision() {
		t.Fatalf("révision rangée = %q, attendu %q", got, skill.ScoringRevision())
	}
	if got := f.marque(t, shared); got == "" || got == lue {
		t.Fatalf("marque = %q (lue au départ : %q), attendu la marque reposée, non levée", got, lue)
	}
}
