package wire

import (
	"context"
	"testing"

	"levelup/go-api/internal/port"
)

// TestClosingFinalizer_EchecNeEmetAucunDelta : sur une sync échouée seule la portée se ferme ; sur un
// succès les deltas partent puis la portée se ferme ; elle se ferme aussi si les deltas paniquent.
func TestClosingFinalizer_EchecNeEmetAucunDelta(t *testing.T) {
	var deltas, closed int
	fin := closingFinalizer(func(context.Context) { closed++ }, func(context.Context) { deltas++ })

	fin(port.WithSyncFailed(context.Background()))
	if deltas != 0 || closed != 1 {
		t.Fatalf("échec : deltas=%d fermetures=%d, attendu 0 et 1", deltas, closed)
	}
	fin(context.Background())
	if deltas != 1 || closed != 2 {
		t.Fatalf("succès : deltas=%d fermetures=%d, attendu 1 et 2", deltas, closed)
	}
}

func TestClosingFinalizer_PaniqueDesDeltasFermeLaPortee(t *testing.T) {
	closed := 0
	fin := closingFinalizer(func(context.Context) { closed++ }, func(context.Context) { panic("boom") })
	func() {
		defer func() { _ = recover() }()
		fin(context.Background())
	}()
	if closed != 1 {
		t.Fatalf("fermetures=%d, la portée doit se fermer malgré la panique", closed)
	}
}
