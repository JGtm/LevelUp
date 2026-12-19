package wire

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

// finalizerBench : une fin composée sur un état d'avant étiqueté, avec ses compteurs.
type finalizerBench struct {
	store  *pendingBefores
	closed int
	ran    []string
}

func (b *finalizerBench) fin(key string, pb pendingBefore, reused bool) port.PostSyncFinalizer {
	return deferringFinalizer(b.store, key, func(context.Context) { b.closed++ }, pb, reused)
}

func (b *finalizerBench) before(label string, at time.Time) pendingBefore {
	return pendingBefore{after: func(context.Context) { b.ran = append(b.ran, label) }, at: at}
}

// Report : la portée se ferme sans nouveautés, l'état d'avant est gardé ; la synchronisation suivante le
// reprend et les nouveautés partent alors, calculées depuis lui.
func TestDeferringFinalizer_ReportPuisReprise(t *testing.T) {
	b := &finalizerBench{store: &pendingBefores{}}
	now := time.Now()
	b.fin("hi/alice", b.before("avant-1", now), false)(port.WithDeltasDeferred(context.Background()))
	if b.closed != 1 || len(b.ran) != 0 {
		t.Fatalf("report : fermetures=%d nouveautés=%v, attendu 1 et aucune", b.closed, b.ran)
	}
	pb, ok := b.store.take(context.Background(), "hi/alice", now.Add(15*time.Minute))
	if !ok {
		t.Fatal("l'état d'avant reporté doit être repris")
	}
	b.fin("hi/alice", pb, true)(context.Background())
	if b.closed != 2 || len(b.ran) != 1 || b.ran[0] != "avant-1" {
		t.Fatalf("reprise : fermetures=%d nouveautés=%v, attendu 2 et [avant-1]", b.closed, b.ran)
	}
	if _, ok := b.store.take(context.Background(), "hi/alice", now); ok {
		t.Fatal("un état d'avant repris puis consommé ne doit plus être gardé")
	}
}

// Échec après une reprise : l'état d'avant repris retourne en garde (les matchs reportés ne sont pas
// perdus) ; échec sur un état neuf : rien n'est gardé, comme avant le report.
func TestDeferringFinalizer_EchecRendLEtatRepris(t *testing.T) {
	b := &finalizerBench{store: &pendingBefores{}}
	now := time.Now()
	b.fin("hi/alice", b.before("neuf", now), false)(port.WithSyncFailed(context.Background()))
	if _, ok := b.store.take(context.Background(), "hi/alice", now); ok {
		t.Fatal("échec sur un état neuf : rien à garder")
	}
	b.fin("hi/alice", b.before("repris", now), true)(port.WithSyncFailed(context.Background()))
	pb, ok := b.store.take(context.Background(), "hi/alice", now)
	if !ok || !pb.at.Equal(now) {
		t.Fatal("échec après reprise : l'état repris doit retourner en garde avec sa date")
	}
	if len(b.ran) != 0 || b.closed != 2 {
		t.Fatalf("échecs : nouveautés=%v fermetures=%d, attendu aucune et 2", b.ran, b.closed)
	}
}

// Un second report garde l'état d'avant le plus ancien ; un état gardé trop vieux n'est pas repris.
func TestPendingBefores_PlusAncienEtAgeMax(t *testing.T) {
	b := &finalizerBench{store: &pendingBefores{}}
	t0 := time.Now()
	b.store.keep(context.Background(), "hi/alice", b.before("ancien", t0))
	b.store.keep(context.Background(), "hi/alice", b.before("recent", t0.Add(time.Hour)))
	pb, ok := b.store.take(context.Background(), "hi/alice", t0.Add(time.Hour))
	if !ok || !pb.at.Equal(t0) {
		t.Fatal("le report suivant doit garder l'état d'avant le plus ancien")
	}
	b.store.keep(context.Background(), "hi/alice", b.before("vieux", t0))
	if _, ok := b.store.take(context.Background(), "hi/alice", t0.Add(pendingBeforeMaxAge+time.Minute)); ok {
		t.Fatal("un état d'avant plus vieux que pendingBeforeMaxAge ne doit pas être repris")
	}
	if _, ok := b.store.take(context.Background(), "hi/alice", t0); ok {
		t.Fatal("l'état trop vieux doit être retiré")
	}
}

// BeforeSync reprend l'état d'avant gardé au lieu d'en prendre un neuf : les nouveautés partent depuis lui.
// Ici le joueur n'est pas résolu (pas de base) : sans état gardé, aucune fin n'est rendue.
func TestBeforeSync_RepriseDeLEtatGarde(t *testing.T) {
	reg := &ServiceRegistry{resolve: func(context.Context, string) (*duckdb.PlayerDB, error) {
		return nil, errors.New("joueur non résolu")
	}}
	runner := NewPostSyncRunner(reg)
	ctx := context.Background()
	if fin := runner.BeforeSync(ctx, "alice"); fin != nil {
		t.Fatal("sans état gardé ni joueur résolu, aucune fin attendue")
	}
	ran := 0
	reg.postSyncPending.keep(ctx, pendingKey(ctx, "alice"),
		pendingBefore{after: func(context.Context) { ran++ }, at: time.Now()})
	fin := runner.BeforeSync(ctx, "alice")
	if fin == nil {
		t.Fatal("l'état gardé doit être repris")
	}
	fin(ctx)
	if ran != 1 {
		t.Fatalf("nouveautés calculées %d fois depuis l'état repris, attendu 1", ran)
	}
}
