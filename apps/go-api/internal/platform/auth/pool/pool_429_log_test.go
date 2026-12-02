package pool

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer est un tampon sûr en concurrence : le pool journalise depuis ses propres goroutines (boucle de
// fond), pendant que le test lit.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// linesWith rend les lignes écrites qui contiennent motif.
func (b *syncBuffer) linesWith(motif string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, l := range strings.Split(b.buf.String(), "\n") {
		if strings.Contains(l, motif) {
			out = append(out, l)
		}
	}
	return out
}

func (b *syncBuffer) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

const motif429 = "pool: token rate-limité (429)"

// Un 429 absorbé par la mise à l'écart d'un token est un INFO compté ; une pause plus longue que
// perToken429WarnCooldown reste un WARN. Le test ne lit que les lignes du 429 : le journal par défaut est
// partagé avec les goroutines de fond des autres pools du paquet (leurs avertissements ne le concernent pas).
func TestPoolOn429ForToken_NiveauSelonLaDuree(t *testing.T) {
	var buf syncBuffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	sources := testSlotEnv(3)
	resolver := &testResolver{resolved: make(map[string]*ResolvedTokens)}
	p, err := NewPool(context.Background(), resolver, sources, PoolOptions{MaxSize: 0, PerTokenRPS: 1})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer p.Close()
	avant := perToken429Absorbed.Value()

	p.On429ForToken("A", 5*time.Second)
	court := buf.linesWith(motif429)
	if len(court) != 1 || !strings.Contains(court[0], "level=INFO") {
		t.Errorf("un 429 court devrait être un INFO unique :\n%s", strings.Join(court, "\n"))
	}

	buf.reset()
	p.On429ForToken("B", perToken429WarnCooldown+time.Second)
	long := buf.linesWith(motif429)
	if len(long) != 1 || !strings.Contains(long[0], "level=WARN") {
		t.Errorf("une pause longue devrait rester un WARN :\n%s", strings.Join(long, "\n"))
	}
	if got := perToken429Absorbed.Value() - avant; got != 2 {
		t.Errorf("compteur des 429 absorbés +%d, attendu +2", got)
	}
}
