//go:build integration

package persist

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"levelup/go-api/internal/domain"
)

// compteurInsertions branche OnMatchInserted le temps du test et rend les appels reçus.
type compteurInsertions struct {
	mu     sync.Mutex
	appels []domain.KickoffObservation
	ids    []string
}

func brancherCompteur(t *testing.T) *compteurInsertions {
	t.Helper()
	c := &compteurInsertions{}
	prev := OnMatchInserted
	OnMatchInserted = func(_ context.Context, _ string, matchID string, k domain.KickoffObservation) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.appels = append(c.appels, k)
		c.ids = append(c.ids, matchID)
	}
	t.Cleanup(func() { OnMatchInserted = prev })
	return c
}

func (c *compteurInsertions) n() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.appels)
}

func batchAvecCoupDEnvoi(matchID string) *MatchBatch {
	b := helperBuildSampleBatch(matchID, "1234567890", "Alice")
	b.Kickoff = &domain.KickoffObservation{Source: "api", Estimate: "ok"}
	return b
}

// Le coup d'envoi se compte à l'insertion réelle de la ligne du registre : un match resoumis (V2, avant
// l'écriture du premier lot) puis ignoré par le persister n'est compté qu'une fois.
func TestSharedPersister_CoupDEnvoiCompteUneFoisSurUneResoumission(t *testing.T) {
	db := openSharedTestDB(t)
	c := brancherCompteur(t)
	p := NewSharedPersister(db)

	for i := 0; i < 2; i++ {
		if err := p.Persist(context.Background(), batchAvecCoupDEnvoi("m-resoumis")); err != nil {
			t.Fatalf("Persist #%d: %v", i, err)
		}
	}

	if c.n() != 1 {
		t.Fatalf("coups d'envoi comptés = %d, attendu 1 (le second lot n'a rien inséré)", c.n())
	}
	if c.appels[0].Source != "api" || c.ids[0] != "m-resoumis" {
		t.Fatalf("appel = %+v sur %q", c.appels[0], c.ids[0])
	}
}

// Un lot relu du journal d'écriture (RecoverPending) porte son coup d'envoi : il est compté comme les autres.
func TestSharedPersister_CoupDEnvoiDUnLotRelaDuJournalCompte(t *testing.T) {
	db := openSharedTestDB(t)
	c := brancherCompteur(t)

	data, err := json.Marshal(batchAvecCoupDEnvoi("m-journal"))
	if err != nil {
		t.Fatal(err)
	}
	var relu MatchBatch
	if err := json.Unmarshal(data, &relu); err != nil {
		t.Fatal(err)
	}
	if err := NewSharedPersister(db).Persist(context.Background(), &relu); err != nil {
		t.Fatalf("Persist: %v", err)
	}

	if c.n() != 1 || c.appels[0].Source != "api" {
		t.Fatalf("appels = %+v, attendu un coup d'envoi api compté", c.appels)
	}
}

// Chemin direct : le compte suit l'insertion du registre, donc l'écriture partagée, même si l'écriture
// joueur échoue ensuite. Un lot sans coup d'envoi ne compte rien.
func TestSharedPersister_CoupDEnvoiCompteDesLEcriturePartagee(t *testing.T) {
	db := openSharedTestDB(t)
	c := brancherCompteur(t)
	p := NewSharedPersister(db)

	if err := p.Persist(context.Background(), batchAvecCoupDEnvoi("m-direct")); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	// L'écriture joueur (PlayerPersister) n'a pas lieu ou échoue : le registre est déjà inséré, le compte est fait.
	if c.n() != 1 {
		t.Fatalf("coups d'envoi comptés = %d, attendu 1 dès l'écriture partagée", c.n())
	}

	sans := helperBuildSampleBatch("m-sans", "1234567890", "Alice") // Kickoff nil
	if err := p.Persist(context.Background(), sans); err != nil {
		t.Fatalf("Persist: %v", err)
	}
	if c.n() != 1 {
		t.Fatalf("un lot sans coup d'envoi a été compté (%d)", c.n())
	}
}
