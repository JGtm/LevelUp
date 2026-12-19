package persist

import (
	"testing"
	"time"
)

// L'instant de pose se relit dans la valeur d'une marque ; une valeur sans instant lisible rend faux.
func TestScoringReplayMarkPosedAt(t *testing.T) {
	at := time.Date(2026, 12, 6, 12, 30, 0, 123, time.UTC)
	got, ok := ScoringReplayMarkPosedAt(at.Format(time.RFC3339Nano) + "#42")
	if !ok || !got.Equal(at) {
		t.Fatalf("instant = %v (%v), attendu %v", got, ok, at)
	}
	for _, v := range []string{"", "#3", "pas-une-date#1"} {
		if _, ok := ScoringReplayMarkPosedAt(v); ok {
			t.Errorf("%q : instant lu, attendu aucun", v)
		}
	}
}
