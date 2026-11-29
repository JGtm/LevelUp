package pool

import (
	"context"
	"sync"
	"testing"
	"time"
)

// gateResolver bloque la résolution des gamertags de `gated` jusqu'à l'ouverture de leur porte : il rend
// observable la fenêtre pendant laquelle un compte est en cours de résolution (connexion, ajout à chaud,
// résolution de fond). Les autres gamertags se résolvent tout de suite.
type gateResolver struct {
	testResolver
	gateMu  sync.Mutex
	gates   map[string]chan struct{}
	entered chan string
}

func newGateResolver() *gateResolver {
	return &gateResolver{
		testResolver: testResolver{resolved: map[string]*ResolvedTokens{}},
		gates:        map[string]chan struct{}{},
		entered:      make(chan string, 16),
	}
}

// arm ferme la porte de gamertag : ses prochaines résolutions attendent open.
func (g *gateResolver) arm(gamertag string) {
	g.gateMu.Lock()
	defer g.gateMu.Unlock()
	g.gates[gamertag] = make(chan struct{})
}

// open laisse passer les résolutions de gamertag en attente.
func (g *gateResolver) open(gamertag string) {
	g.gateMu.Lock()
	defer g.gateMu.Unlock()
	close(g.gates[gamertag])
	delete(g.gates, gamertag)
}

func (g *gateResolver) gateOf(gamertag string) (chan struct{}, bool) {
	g.gateMu.Lock()
	defer g.gateMu.Unlock()
	gate, ok := g.gates[gamertag]
	return gate, ok
}

func (g *gateResolver) Resolve(ctx context.Context, src CredentialSource) (*ResolvedTokens, error) {
	if gate, ok := g.gateOf(src.Gamertag); ok {
		g.entered <- src.Gamertag
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return g.testResolver.Resolve(ctx, src)
}

func (g *gateResolver) waitEntered(t *testing.T, gamertag string) {
	t.Helper()
	select {
	case got := <-g.entered:
		if got != gamertag {
			t.Fatalf("résolution entrée pour %q, attendu %q", got, gamertag)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("la résolution de %q n'a pas démarré", gamertag)
	}
}

// Un retrait de consentement fait pendant la reconnexion d'un compte déjà au pool (ADR 0038) ne doit pas
// être écrasé par la valeur lue AVANT la résolution : le slot reste retenu.
func TestAddOrUpdateSource_RetraitPendantLaReconnexionEstConserve(t *testing.T) {
	resolver := newGateResolver()
	sources := testSlotEnv(3)
	p, err := NewPool(context.Background(), resolver, sources, PoolOptions{PerTokenRPS: 1})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(p.Close)
	src := sources[1] // B, consentant au moment du scan
	resolver.arm("B")

	done := make(chan error, 1)
	go func() { done <- p.AddOrUpdateSource(context.Background(), src) }()
	resolver.waitEntered(t, "B")

	if !p.SetShared(src.XUID, false) {
		t.Fatal("SetShared sur un slot existant doit rendre true")
	}
	resolver.open("B")
	if err := <-done; err != nil {
		t.Fatalf("AddOrUpdateSource: %v", err)
	}

	if !p.IsWithheld("B") {
		t.Fatal("le retrait fait pendant la reconnexion a été écrasé : B est de nouveau servi aux autres")
	}
	if servedBy(t, p, 12)["B"] {
		t.Fatal("B ne doit plus sortir du tour de rôle public après son retrait")
	}
}

// Même fenêtre pour un compte qui n'a pas encore de slot : la décision prise pendant sa première
// résolution compte, même si SetShared n'a trouvé aucun slot à ce moment-là.
func TestAddOrUpdateSource_RetraitPendantLaPremiereResolutionEstConserve(t *testing.T) {
	resolver := newGateResolver()
	p, err := NewPool(context.Background(), resolver, testSlotEnv(2), PoolOptions{PerTokenRPS: 1})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(p.Close)
	src := CredentialSource{Gamertag: "Z", XUID: "xuid-z", RefreshToken: "rt_Z", Source: "test"}
	resolver.arm("Z")

	done := make(chan error, 1)
	go func() { done <- p.AddOrUpdateSource(context.Background(), src) }()
	resolver.waitEntered(t, "Z")

	p.SetShared(src.XUID, false) // aucun slot ni compte à résoudre : la décision doit tout de même être retenue
	resolver.open("Z")
	if err := <-done; err != nil {
		t.Fatalf("AddOrUpdateSource: %v", err)
	}

	if !p.IsWithheld("Z") {
		t.Fatal("le slot créé après le retrait doit être retenu")
	}
}

// Une décision antérieure à l'appel ne doit pas masquer l'état que le scan constate : seul un
// changement fait PENDANT la résolution l'emporte sur la source.
func TestAddOrUpdateSource_DecisionAnterieureNeMasquePasLeScan(t *testing.T) {
	p := sharingPool(t)
	src := testSlotEnv(3)[1] // B

	p.SetShared(src.XUID, false)
	src.PoolExcluded = false // le scan constate un accord rendu
	if err := p.AddOrUpdateSource(context.Background(), src); err != nil {
		t.Fatalf("AddOrUpdateSource: %v", err)
	}
	if p.IsWithheld("B") {
		t.Fatal("la source du scan (accord) doit s'appliquer : la décision de SetShared est antérieure à l'appel")
	}
}

// Le plafond MaxSize tient aussi pendant la résolution de fond : un compte ajouté à chaud pendant que
// le coordinateur résout ne doit pas être suivi d'un slot de plus.
func TestBackgroundFill_PlafondTenuApresUnAjoutAChaud(t *testing.T) {
	resolver := newGateResolver()
	resolver.arm("A")
	sources := testSlotEnv(2) // A, B : le plafond de 1 ne lance que A
	p, err := NewPool(context.Background(), resolver, sources,
		PoolOptions{PerTokenRPS: 1, MaxSize: 1, ResolveInBackground: true})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(p.Close)
	resolver.waitEntered(t, "A")

	hot := CredentialSource{Gamertag: "Hot", XUID: "xuid-hot", RefreshToken: "rt_hot", Source: "test"}
	if err := p.AddOrUpdateSource(context.Background(), hot); err != nil {
		t.Fatalf("AddOrUpdateSource: %v", err)
	}
	resolver.open("A")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if !WaitResolved(ctx, p) {
		t.Fatal("la résolution de fond ne s'est pas terminée")
	}
	if got := p.Size(); got != 1 {
		t.Fatalf("Size = %d, le plafond MaxSize=1 doit tenir pendant le remplissage", got)
	}
}
