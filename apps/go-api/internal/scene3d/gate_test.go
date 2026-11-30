package scene3d

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testPoll = 5 * time.Millisecond

type acquired struct {
	release func()
	err     error
}

// newTestGate rend un verrou sur dir qui sonde vite, pour que les attentes des tests restent courtes.
func newTestGate(t *testing.T, dir string) *Gate {
	t.Helper()
	g, err := NewGate(dir)
	if err != nil {
		t.Fatalf("NewGate : %v", err)
	}
	g.poll = testPoll
	return g
}

// acquireAsync lance Acquire et rend le canal de son résultat.
func acquireAsync(ctx context.Context, g *Gate, key string) <-chan acquired {
	out := make(chan acquired, 1)
	go func() {
		release, err := g.Acquire(ctx, key)
		out <- acquired{release: release, err: err}
	}()
	return out
}

// notYet échoue si l'acquisition aboutit pendant un court délai.
func notYet(t *testing.T, ch <-chan acquired, msg string) {
	t.Helper()
	select {
	case a := <-ch:
		t.Fatalf("%s (erreur : %v)", msg, a.err)
	case <-time.After(60 * testPoll):
	}
}

// within attend le résultat d'une acquisition, avec un délai large contre un blocage.
func within(t *testing.T, ch <-chan acquired, msg string) acquired {
	t.Helper()
	select {
	case a := <-ch:
		return a
	case <-time.After(5 * time.Second):
		t.Fatalf("%s : délai dépassé", msg)
		return acquired{}
	}
}

// Deux verrous sur le même dossier (le cas de deux processus, qui ne partagent que les fichiers) : un seul
// obtient la clé ; l'autre attend, et l'obtient dès la libération.
func TestGate_UnSeulObtientLaCleLAutreAttendPuisLAObtient(t *testing.T) {
	dir := t.TempDir()
	g1, g2 := newTestGate(t, dir), newTestGate(t, dir)
	ctx := context.Background()

	release1, err := g1.Acquire(ctx, "weapons")
	if err != nil {
		t.Fatalf("Acquire g1 : %v", err)
	}
	if _, ok := g2.TryAcquire("weapons"); ok {
		t.Fatal("TryAcquire de g2 : la clé tenue par g1 ne doit pas se prendre")
	}
	second := acquireAsync(ctx, g2, "weapons")
	notYet(t, second, "g2 a obtenu la clé tenue par g1")

	release1()
	a := within(t, second, "g2 attendait la libération")
	if a.err != nil {
		t.Fatalf("Acquire g2 : %v", a.err)
	}
	if _, ok := g1.TryAcquire("weapons"); ok {
		t.Error("g2 tient la clé : g1 ne doit pas la prendre")
	}
	a.release()
	release3, ok := g1.TryAcquire("weapons")
	if !ok {
		t.Fatal("la clé est libre après g2 : TryAcquire doit réussir")
	}
	release3()
}

// Le contexte qui se termine pendant l'attente rend son erreur, sans garder la clé.
func TestGate_AnnulationPendantLAttente(t *testing.T) {
	dir := t.TempDir()
	holder, waiter := newTestGate(t, dir), newTestGate(t, dir)
	release, err := holder.Acquire(context.Background(), "ekur")
	if err != nil {
		t.Fatalf("Acquire : %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch := acquireAsync(ctx, waiter, "ekur")
	notYet(t, ch, "l'attente n'aurait pas dû aboutir")
	cancel()
	if a := within(t, ch, "annulation"); !errors.Is(a.err, context.Canceled) {
		t.Fatalf("attendu context.Canceled, obtenu %v", a.err)
	}

	release()
	r, ok := waiter.TryAcquire("ekur")
	if !ok {
		t.Fatal("une attente annulée ne doit garder ni le verrou en mémoire ni celui du noyau")
	}
	r()
}

// Dans un même processus, la deuxième acquisition d'une clé attend la première (verrou en mémoire), et un
// contexte qui se termine pendant l'attente n'obtient rien.
func TestGate_MemoireDansUnMemeProcessus(t *testing.T) {
	g := newTestGate(t, t.TempDir())
	release, err := g.Acquire(context.Background(), "ranks")
	if err != nil {
		t.Fatalf("Acquire : %v", err)
	}
	if _, ok := g.TryAcquire("ranks"); ok {
		t.Fatal("TryAcquire sur une clé tenue dans le processus doit refuser")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*testPoll)
	defer cancel()
	if _, err := g.Acquire(ctx, "ranks"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("attendu context.DeadlineExceeded, obtenu %v", err)
	}

	second := acquireAsync(context.Background(), g, "ranks")
	notYet(t, second, "la clé tenue a été donnée deux fois")
	release()
	a := within(t, second, "libération")
	if a.err != nil {
		t.Fatalf("Acquire : %v", a.err)
	}
	a.release()
}

// Libérer deux fois ne libère pas la clé d'un autre détenteur.
func TestGate_LiberationIdempotente(t *testing.T) {
	dir := t.TempDir()
	g1, g2 := newTestGate(t, dir), newTestGate(t, dir)
	first, ok := g1.TryAcquire("hud-icons")
	if !ok {
		t.Fatal("TryAcquire g1")
	}
	first()
	second, ok := g2.TryAcquire("hud-icons")
	if !ok {
		t.Fatal("TryAcquire g2 après libération")
	}
	first() // deuxième appel : sans effet
	if _, ok := g1.TryAcquire("hud-icons"); ok {
		t.Fatal("le second appel de release de g1 a rendu la clé que g2 tient")
	}
	second()
}

// Les clés de la scène portent « : » et « . » ; chacune a son fichier, au nom sûr, et deux clés distinctes ne
// s'excluent pas.
func TestGate_ClesAvecDeuxPointsEtPoint(t *testing.T) {
	dir := t.TempDir()
	g := newTestGate(t, dir)
	keys := []string{
		"variant:00000000-0000-4000-8000-000000000001",
		"variant:00000000-0000-4000-8000-000000000001.high",
		"recode:00000000-0000-4000-8000-000000000001",
		"Map.Key.high",
		"map.key.high", // la casse seule distingue : fichiers distincts même sous Windows
		"variant-textures",
	}
	var releases []func()
	for _, k := range keys {
		r, ok := g.TryAcquire(k)
		if !ok {
			t.Fatalf("TryAcquire(%q) doit réussir : les autres clés sont tenues", k)
		}
		releases = append(releases, r)
	}
	entries, err := os.ReadDir(filepath.Join(dir, lockDirName))
	if err != nil {
		t.Fatalf("ReadDir : %v", err)
	}
	if len(entries) != len(keys) {
		t.Errorf("%d fichiers de verrou pour %d clés", len(entries), len(keys))
	}
	for _, e := range entries {
		if strings.ContainsAny(e.Name(), ":*?\"<>|/\\") {
			t.Errorf("nom de fichier non sûr sous Windows : %q", e.Name())
		}
	}
	if gateFileName(keys[0]) != gateFileName(keys[0]) || gateFileName(keys[0]) == gateFileName(keys[1]) {
		t.Error("le nom doit être stable pour une clé et distinct entre deux clés")
	}
	for _, r := range releases {
		r()
	}
}

// Une clé très longue donne un nom borné.
func TestGateFileName_Borne(t *testing.T) {
	name := gateFileName(strings.Repeat("x", 500))
	if len(name) > 100 {
		t.Errorf("nom de %d caractères", len(name))
	}
}
