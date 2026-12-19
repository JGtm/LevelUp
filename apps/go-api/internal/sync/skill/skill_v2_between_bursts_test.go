package skill

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestLUSRV2Shadow_CessionEntreRafales_MemesEcritures — S.1b. La fonction de WithBetweenBursts est
// appelée une fois entre deux rafales (jamais avant la première ni après la dernière), et la cession
// ne change aucune écriture : états v2 et notes identiques à un cycle sans cession.
func TestLUSRV2Shadow_CessionEntreRafales_MemesEcritures(t *testing.T) {
	withBurstLimits(t, lusrBurstLimits{maxMatches: 2, maxHold: time.Hour, now: time.Now})
	sans, avec := newParityWorld(t), newParityWorld(t)
	for _, w := range []parityWorld{sans, avec} {
		seedShadowFixtures(t, w.shared, parityHistory()...)
		seedShadowFixtures(t, w.shared, parityArrivals()...)
	}
	ctx := context.Background()
	nSans, err := RunLUSRV2ShadowOwnerOnly(ctx, sans.player, &orderTrackingAccess{db: sans.shared}, "owner")
	if err != nil {
		t.Fatalf("sans cession : %v", err)
	}
	acc := &orderTrackingAccess{db: avec.shared}
	var rafalesAvantCession []int
	nAvec, err := RunLUSRV2ShadowOwnerOnly(ctx, avec.player, acc, "owner", WithBetweenBursts(func(context.Context) error {
		acc.mu.Lock()
		rafalesAvantCession = append(rafalesAvantCession, acc.writeCalls)
		acc.mu.Unlock()
		return nil
	}))
	if err != nil {
		t.Fatalf("avec cession : %v", err)
	}
	if nSans != nAvec {
		t.Errorf("matchs traités sans cession %d, avec %d", nSans, nAvec)
	}
	if acc.writeCalls < 3 || len(rafalesAvantCession) != acc.writeCalls-1 {
		t.Fatalf("%d rafale(s), %d cession(s) : attendu plusieurs rafales et une cession entre chaque paire",
			acc.writeCalls, len(rafalesAvantCession))
	}
	for i, n := range rafalesAvantCession {
		if n != i+1 {
			t.Fatalf("cession %d après %d rafale(s), attendu %d (une cession après chaque rafale suivie d'une autre)", i+1, n, i+1)
		}
	}
	requireSameWrites(t, sans, avec, "cession entre deux rafales")
}

// TestLUSRV2Shadow_CessionRefuseeArreteLeCycle — S.1b. Une cession qui échoue (verrou de la base du
// joueur non repris) arrête le cycle comme un contexte annulé : aucune rafale de plus, l'erreur
// remonte, et seuls les matchs de la première rafale sont notés.
func TestLUSRV2Shadow_CessionRefuseeArreteLeCycle(t *testing.T) {
	withBurstLimits(t, lusrBurstLimits{maxMatches: 2, maxHold: time.Hour, now: time.Now})
	w := newParityWorld(t)
	seedShadowFixtures(t, w.shared, parityHistory()...)
	refus := errors.New("verrou de la base du joueur non repris")
	acc := &orderTrackingAccess{db: w.shared}
	n, err := RunLUSRV2ShadowOwnerOnly(context.Background(), w.player, acc, "owner",
		WithBetweenBursts(func(context.Context) error { return refus }))
	if !errors.Is(err, refus) {
		t.Fatalf("cession refusée : err=%v, attendu l'erreur de la cession", err)
	}
	if acc.writeCalls != 1 {
		t.Errorf("cession refusée : %d rafale(s), attendu 1 (aucune après le refus)", acc.writeCalls)
	}
	var notes int
	if err := w.player.QueryRow(`SELECT count(DISTINCT match_id) FROM match_skill_rank`).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if n != 2 || notes != 2 {
		t.Errorf("cession refusée : %d match(s) traité(s), %d match(s) noté(s), attendu 2 et 2 (la première rafale seule)", n, notes)
	}
}

// TestLUSRV2Shadow_MatchAncienInsereEntreDeuxRafales — S.1b, comportement décidé. Un match plus
// ancien que la file, inséré pendant une cession (le rattrapage de l'historique persiste des matchs
// anciens), n'est pas noté par ce rejeu : sa file est fixée avant la première rafale. Il ne l'est
// pas non plus par le cycle incrémental suivant (il est sous le filigrane de son groupe) : c'est un
// trou d'intérieur, que ScanLUSRGaps signale au panneau de suivi et qu'un rejeu complet note. Même
// sort qu'un match ancien inséré juste après un rejeu ; la cession n'en change que la fenêtre.
func TestLUSRV2Shadow_MatchAncienInsereEntreDeuxRafales(t *testing.T) {
	withBurstLimits(t, lusrBurstLimits{maxMatches: 2, maxHold: time.Hour, now: time.Now})
	w := newParityWorld(t)
	seedShadowFixtures(t, w.shared, parityHistory()...)
	ancien := shadowFixture{"ancien_slayer", pairSlayer, fixtureAt(30), seats2v2(2, 14, 8)}
	insere := false
	ctx := context.Background()
	acc := &orderTrackingAccess{db: w.shared}
	if _, err := RunLUSRV2ShadowOwnerOnly(ctx, w.player, acc, "owner", WithBetweenBursts(func(context.Context) error {
		if !insere {
			seedShadowFixtures(t, w.shared, ancien)
			insere = true
		}
		return nil
	})); err != nil {
		t.Fatalf("rejeu : %v", err)
	}
	if !insere {
		t.Fatal("aucune cession : le jeu d'essai doit tenir sur plusieurs rafales")
	}
	if n, err := RunLUSRV2ShadowOwnerOnly(ctx, w.player, acc, "owner"); err != nil || n != 0 {
		t.Fatalf("cycle suivant : %d match(s) traité(s), err=%v ; attendu 0 (match ancien sous le filigrane)", n, err)
	}
	var notes int
	if err := w.player.QueryRow(`SELECT count(*) FROM match_skill_rank WHERE match_id = ?`, ancien.id).Scan(&notes); err != nil {
		t.Fatal(err)
	}
	if notes != 0 {
		t.Fatalf("match ancien noté %d fois, attendu 0", notes)
	}
	rep, err := ScanLUSRGaps(ctx, w.player, w.shared, "owner")
	if err != nil {
		t.Fatalf("ScanLUSRGaps : %v", err)
	}
	for _, g := range rep.Groups {
		for _, m := range g.InteriorGaps {
			if m.MatchID == ancien.id {
				return
			}
		}
	}
	t.Fatalf("le match ancien doit apparaître comme trou d'intérieur au panneau de suivi : %+v", rep.Groups)
}
