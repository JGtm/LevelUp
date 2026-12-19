package playerhold

import (
	"context"
	"log/slog"
	"path/filepath"
	gosync "sync"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
)

// journalCapture garde les enregistrements de niveau avertissement et au-delà.
type journalCapture struct {
	mu   gosync.Mutex
	recs []slog.Record
}

func (j *journalCapture) Enabled(_ context.Context, l slog.Level) bool { return l >= slog.LevelWarn }
func (j *journalCapture) Handle(_ context.Context, r slog.Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.recs = append(j.recs, r.Clone())
	return nil
}
func (j *journalCapture) WithAttrs([]slog.Attr) slog.Handler { return j }
func (j *journalCapture) WithGroup(string) slog.Handler      { return j }

// avertissements rend, par message, les attributs des avertissements capturés.
func (j *journalCapture) avertissements(msg string) []map[string]slog.Value {
	j.mu.Lock()
	defer j.mu.Unlock()
	var out []map[string]slog.Value
	for _, r := range j.recs {
		if r.Message != msg || r.Level != slog.LevelWarn {
			continue
		}
		attrs := map[string]slog.Value{}
		r.Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value; return true })
		out = append(out, attrs)
	}
	return out
}

// capturerJournal installe un journal de capture et un seuil d'attente abaissé pour le test.
func capturerJournal(t *testing.T, seuil time.Duration) *journalCapture {
	t.Helper()
	j := &journalCapture{}
	avant, seuilAvant := slog.Default(), seuilAttente
	slog.SetDefault(slog.New(j))
	seuilAttente = seuil
	t.Cleanup(func() { slog.SetDefault(avant); seuilAttente = seuilAvant })
	return j
}

const msgAttenteLongue = "tenue de la base joueur : attente longue"

// TestAcquire_AttenteLongueAverti — S.1. Un travail long qui attend sa tenue au-delà du seuil
// (verrou tenu par un écrivain court) produit UN avertissement qui dit qui attend, combien de temps,
// et que la tenue a été prise ; une prise immédiate n'en produit aucun.
func TestAcquire_AttenteLongueAverti(t *testing.T) {
	j := capturerJournal(t, 50*time.Millisecond)
	path := filepath.Join(t.TempDir(), "stats.duckdb")

	immediate, err := Acquire(context.Background(), path, "sans_attente")
	if err != nil {
		t.Fatal(err)
	}
	immediate.Release()
	if got := j.avertissements(msgAttenteLongue); len(got) != 0 {
		t.Fatalf("prise immédiate : %d avertissement(s), attendu 0", len(got))
	}

	court, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	go func() { time.Sleep(150 * time.Millisecond); court.Release() }()
	hold, err := Acquire(context.Background(), path, "recalcul_essai")
	if err != nil {
		t.Fatal(err)
	}
	hold.Release()

	got := j.avertissements(msgAttenteLongue)
	if len(got) != 1 {
		t.Fatalf("attente longue : %d avertissement(s), attendu 1", len(got))
	}
	a := got[0]
	if a["qui"].String() != "recalcul_essai" || !a["prise"].Bool() || a["path"].String() != path {
		t.Errorf("attributs : qui=%v prise=%v path=%v", a["qui"], a["prise"], a["path"])
	}
	if ms := a["attente_ms"].Int64(); ms < 100 {
		t.Errorf("attente_ms=%d, attendu au moins 100", ms)
	}
	if ms := a["attente_verrou_ms"].Int64(); ms < 100 {
		t.Errorf("attente_verrou_ms=%d, attendu au moins 100 (le verrou était tenu, pas le tour)", ms)
	}
}

// TestAcquire_AttenteRefuseeAverti — une attente longue qui finit en refus (contexte expiré) est
// aussi avertie, avec prise=false.
func TestAcquire_AttenteRefuseeAverti(t *testing.T) {
	j := capturerJournal(t, 20*time.Millisecond)
	path := filepath.Join(t.TempDir(), "stats.duckdb")
	tenant, err := Acquire(context.Background(), path, "tenant")
	if err != nil {
		t.Fatal(err)
	}
	defer tenant.Release()
	ctx, annuler := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer annuler()
	if _, err := Acquire(ctx, path, "en_retard"); err == nil {
		t.Fatal("tour tenu ailleurs et contexte expiré : la prise doit échouer")
	}
	got := j.avertissements(msgAttenteLongue)
	if len(got) != 1 || got[0]["qui"].String() != "en_retard" || got[0]["prise"].Bool() {
		t.Fatalf("refus après attente longue : avertissements %v, attendu un seul, qui=en_retard, prise=false", got)
	}
}
