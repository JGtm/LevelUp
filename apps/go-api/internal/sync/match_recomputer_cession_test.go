package sync

import (
	"context"
	"path/filepath"
	"reflect"
	gosync "sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
)

// lentProvider : chaque prise de l'écrivain partagé tient `delai` de plus, pour simuler un long
// recalcul (rafales de 2 s en production). `rafale` se ferme à la deuxième prise : la sentinelle
// de remise à zéro est posée, la première rafale du rejeu commence. À chaque prise, un essai
// unique sur le verrou de `joueur` compte dans `sansVerrou` les rafales commencées alors que
// personne ne tenait ce verrou : le rejeu écrit la base du joueur dans ses rafales, sous le verrou.
type lentProvider struct {
	sharedprovider.Provider
	delai      time.Duration
	joueur     string
	prises     atomic.Int32
	sansVerrou atomic.Int32
	rafale     chan struct{}
	once       gosync.Once
}

func (p *lentProvider) AcquireWriter(ctx context.Context) (*sharedprovider.WriterHandle, error) {
	h, err := p.Provider.AcquireWriter(ctx)
	if err != nil {
		return nil, err
	}
	if p.prises.Add(1) == 2 {
		p.once.Do(func() { close(p.rafale) })
	}
	if w, err := dblease.AcquireWriter(nil, p.joueur, dblease.KindPlayer, 0); err == nil {
		w.Release()
		p.sansVerrou.Add(1)
	}
	time.Sleep(p.delai)
	return h, nil
}

// notesLUSR rend, triées, les notes LUSR et les huit composantes de la base joueur (sans horloge
// d'écriture) : deux rejeux du même historique doivent les rendre identiques.
func notesLUSR(t *testing.T, playerPath string) []string {
	t.Helper()
	h, err := OpenPlayerDB(playerPath)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var out []string
	for _, q := range []string{
		`SELECT match_id || '|' || rating_type || '|' || CAST(rating_value AS VARCHAR) || '|' || CAST(rating_deviation AS VARCHAR)
		 FROM match_skill_rank_latest WHERE rating_type = 'LUSR' ORDER BY match_id`,
		`SELECT match_id || '|' || component_name || '|' || CAST(value AS VARCHAR) || '|' || CAST(weight AS VARCHAR)
		 FROM lusr_component_history_latest ORDER BY match_id, component_name`,
	} {
		rows, err := h.SQLDb().Query(q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestMatchRecomputer_EcrivainCourtPasseEntreDeuxRafales — S.1b. Pendant un long recalcul des notes
// (quatre rafales tenues chacune au moins 1,5 s), un écrivain court de la base du joueur arrivé au
// début de la première rafale obtient le verrou dans son délai (dblease.PlayerLeaseTimeout, celui de
// sync_meta, de l'accueil et du passe de combat) et écrit ; la persistance des matchs (base partagée
// puis verrou du joueur) passe aussi. Le recalcul se termine sans erreur et ses notes (LUSR et huit
// composantes) sont identiques à celles d'un second rejeu sans écrivain concurrent.
func TestMatchRecomputer_EcrivainCourtPasseEntreDeuxRafales(t *testing.T) {
	dir := t.TempDir()
	sharedPath := filepath.Join(dir, "shared_matches_v2.duckdb")
	playerPath := filepath.Join(dir, "player", "stats.duckdb")
	seedLUSRShared(t, sharedPath, 151) // rafales de 50 : 50, 50, 50, 1
	seedLUSRPlayer(t, playerPath)
	base, err := sharedprovider.New(sharedPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = base.Close() })
	lent := &lentProvider{Provider: base, delai: 1500 * time.Millisecond, joueur: playerPath, rafale: make(chan struct{})}
	rec := NewMatchRecomputer(playerPath, sharedPath, "", recomputerTestXUID, "Tester", lent)

	fini := make(chan error, 1)
	go func() { fini <- rec.RecomputeAfterExclusion(context.Background(), "m") }()
	select {
	case <-lent.rafale:
	case <-time.After(60 * time.Second):
		t.Fatal("le recalcul n'a pas atteint sa première rafale")
	}

	debut := time.Now()
	court, err := dblease.AcquireWriter(nil, playerPath, dblease.KindPlayer, dblease.PlayerLeaseTimeout)
	if err != nil {
		t.Fatalf("écrivain court : verrou non obtenu dans son délai pendant le recalcul : %v", err)
	}
	attente := time.Since(debut)
	h, err := OpenPlayerDB(playerPath)
	if err != nil {
		court.Release()
		t.Fatal(err)
	}
	_, werr := h.SQLDb().Exec(`CREATE TABLE IF NOT EXISTS essai_ecrivain_court (t TIMESTAMP); INSERT INTO essai_ecrivain_court VALUES (now())`)
	_ = h.Close()
	court.Release()
	if werr != nil {
		t.Fatalf("écrivain court : écriture : %v", werr)
	}
	persisterPendantLeRecalcul(t, base, sharedPath, playerPath)

	if err := <-fini; err != nil {
		t.Fatalf("recalcul : %v", err)
	}
	if lent.prises.Load() < 5 {
		t.Fatalf("%d prise(s) de l'écrivain partagé, attendu au moins 5 (remise à zéro et quatre rafales)", lent.prises.Load())
	}
	if n := lent.sansVerrou.Load(); n > 0 {
		t.Fatalf("%d rafale(s) commencée(s) sans le verrou de la base du joueur", n)
	}
	t.Logf("écrivain court servi en %v pendant le recalcul", attente)
	premier := notesLUSR(t, playerPath)
	if len(premier) == 0 {
		t.Fatal("aucune note écrite")
	}
	lent.delai = 0
	if err := rec.RecomputeAfterExclusion(context.Background(), "m"); err != nil {
		t.Fatalf("second rejeu : %v", err)
	}
	if second := notesLUSR(t, playerPath); !reflect.DeepEqual(premier, second) {
		t.Fatalf("notes du rejeu cédé différentes d'un rejeu sans écrivain concurrent (%d contre %d lignes)", len(premier), len(second))
	}
	if n := lent.sansVerrou.Load(); n > 0 {
		t.Fatalf("second rejeu : %d rafale(s) commencée(s) sans le verrou de la base du joueur", n)
	}
}

// persisterPendantLeRecalcul imite CombinedPersister.Persist : écrivain partagé, rendu, puis verrou
// du joueur sous un contexte de 30 s. L'attente du verrou du joueur reste sous
// dblease.PlayerLeaseTimeout : le recalcul le rend à la fin de sa rafale en cours.
func persisterPendantLeRecalcul(t *testing.T, p sharedprovider.Provider, sharedPath, playerPath string) {
	t.Helper()
	_, rendrePartagee, err := AcquireSharedWriterStandalone(context.Background(), p, sharedPath)
	if err != nil {
		t.Fatalf("persistance : base partagée : %v", err)
	}
	rendrePartagee()
	debut := time.Now()
	ctx, annuler := context.WithTimeout(context.Background(), 30*time.Second)
	defer annuler()
	rendre, err := dblease.AcquireLeaseCtx(ctx, playerPath)
	if err != nil {
		t.Fatalf("persistance : verrou du joueur : %v", err)
	}
	rendre()
	if d := time.Since(debut); d > dblease.PlayerLeaseTimeout {
		t.Errorf("persistance : verrou du joueur obtenu en %v pendant le recalcul, attendu moins de %v", d, dblease.PlayerLeaseTimeout)
	}
}
