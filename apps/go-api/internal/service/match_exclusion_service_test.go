package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

// mockExclusionRepo implements port.MatchExclusionRepository.
type mockExclusionRepo struct {
	excluded map[string]bool
	registry map[string]domain.MatchRegistryInfo
	sets     int // nombre d'écritures du flag
}

func (m *mockExclusionRepo) SetExclusion(_ context.Context, matchID string, excl bool) (bool, error) {
	if m.excluded[matchID] == excl {
		return false, nil
	}
	m.sets++
	m.excluded[matchID] = excl
	return true, nil
}

func (m *mockExclusionRepo) GetMatchRegistryInfo(_ context.Context, matchID string) (domain.MatchRegistryInfo, error) {
	info, ok := m.registry[matchID]
	if !ok {
		return domain.MatchRegistryInfo{}, domain.ErrMatchNotFound
	}
	return info, nil
}

// mockRecomputer compte les appels au recompute pour assertions.
type mockRecomputer struct {
	calls   int
	lastID  string
	running bool
	pending bool
}

func (m *mockRecomputer) RecomputeAfterExclusion(_ context.Context, matchID string) {
	m.calls++
	m.lastID = matchID
}

func (m *mockRecomputer) RecomputeRunning() bool { return m.running }

func (m *mockRecomputer) RecomputePending() bool { return m.pending }

func newSvc(t *testing.T) (*MatchExclusionService, *mockExclusionRepo, *mockRecomputer) {
	t.Helper()
	repo := &mockExclusionRepo{
		excluded: make(map[string]bool),
		registry: map[string]domain.MatchRegistryInfo{
			"m1":          {MatchID: "m1", IsRanked: false},
			"m2":          {MatchID: "m2", IsRanked: false},
			"m_ranked":    {MatchID: "m_ranked", IsRanked: true},
			"m_firefight": {MatchID: "m_firefight", IsRanked: false, IsFirefight: true},
		},
	}
	rec := &mockRecomputer{}
	return NewMatchExclusionService(repo, rec), repo, rec
}

func TestMatchExclusionService_SetAndUnset(t *testing.T) {
	svc, repo, rec := newSvc(t)
	if err := svc.SetExclusion(context.Background(), "m1", true); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetExclusion(context.Background(), "m2", true); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetExclusion(context.Background(), "m2", false); err != nil {
		t.Fatal(err)
	}
	if !repo.excluded["m1"] || repo.excluded["m2"] {
		t.Fatalf("expected only m1 excluded, got %v", repo.excluded)
	}
	if rec.calls != 3 {
		t.Fatalf("expected 3 recompute calls (m1 set, m2 set, m2 unset), got %d", rec.calls)
	}
}

func TestMatchExclusionService_RankedRefused(t *testing.T) {
	svc, repo, rec := newSvc(t)
	err := svc.SetExclusion(context.Background(), "m_ranked", true)
	if !errors.Is(err, domain.ErrRankedMatchNotExcludable) {
		t.Fatalf("expected ErrRankedMatchNotExcludable, got %v", err)
	}
	if repo.excluded["m_ranked"] {
		t.Fatal("ranked match should not have been excluded")
	}
	if rec.calls != 0 {
		t.Fatalf("recompute should not run on refused exclusion, got %d calls", rec.calls)
	}
}

func TestMatchExclusionService_RankedReactivationAllowed(t *testing.T) {
	svc, _, _ := newSvc(t)
	// Réactiver (excluded=false) un match classé reste autorisé.
	if err := svc.SetExclusion(context.Background(), "m_ranked", false); err != nil {
		t.Fatalf("ranked reactivation should be allowed, got %v", err)
	}
}

func TestMatchExclusionService_MatchNotFound(t *testing.T) {
	svc, _, _ := newSvc(t)
	err := svc.SetExclusion(context.Background(), "ghost", true)
	if !errors.Is(err, domain.ErrMatchNotFound) {
		t.Fatalf("expected ErrMatchNotFound, got %v", err)
	}
}

// L'état du recalcul est celui du recomputer ; sans recomputer, rien ne tourne.
func TestMatchExclusionService_ScoresRecomputing(t *testing.T) {
	svc, _, rec := newSvc(t)
	if svc.ScoresRecomputing() {
		t.Fatal("aucun recalcul en cours : ScoresRecomputing doit être faux")
	}
	rec.running = true
	if !svc.ScoresRecomputing() {
		t.Fatal("recalcul en cours : ScoresRecomputing doit être vrai")
	}
	if NewMatchExclusionService(&mockExclusionRepo{}, nil).ScoresRecomputing() {
		t.Fatal("sans recomputer : ScoresRecomputing doit être faux")
	}
}

func TestMatchExclusionService_RecomputeReceivesMatchID(t *testing.T) {
	svc, _, rec := newSvc(t)
	if err := svc.SetExclusion(context.Background(), "m2", true); err != nil {
		t.Fatal(err)
	}
	if rec.lastID != "m2" {
		t.Fatalf("recomputer should receive matchID m2, got %q", rec.lastID)
	}
}

func TestMatchExclusionService_FirefightExcludable(t *testing.T) {
	// Un match Firefight n'est PAS classé : il doit pouvoir être exclu (les seuls
	// matchs protégés sont les ranked CSR).
	svc, repo, rec := newSvc(t)
	if err := svc.SetExclusion(context.Background(), "m_firefight", true); err != nil {
		t.Fatalf("firefight should be excludable, got %v", err)
	}
	if !repo.excluded["m_firefight"] {
		t.Fatal("firefight match should be flagged excluded")
	}
	if rec.calls != 1 {
		t.Fatalf("recomputer should run on firefight exclusion, got %d calls", rec.calls)
	}
}

func TestMatchExclusionService_RecomputerNil(t *testing.T) {
	repo := &mockExclusionRepo{
		excluded: make(map[string]bool),
		registry: map[string]domain.MatchRegistryInfo{
			"m1": {MatchID: "m1"},
		},
	}
	svc := NewMatchExclusionService(repo, nil)
	if err := svc.SetExclusion(context.Background(), "m1", true); err != nil {
		t.Fatalf("nil recomputer should not break the call, got %v", err)
	}
	if !repo.excluded["m1"] {
		t.Fatal("flag should still be set with nil recomputer")
	}
}

// Une exclusion identique à l'état courant ne change rien : aucune écriture du flag (la
// table est append-only), aucun recalcul de l'historique.
func TestMatchExclusionService_UnchangedStateIsANoOp(t *testing.T) {
	svc, repo, rec := newSvc(t)
	ctx := context.Background()

	// Démarquer un match jamais exclu : sans effet.
	if err := svc.SetExclusion(ctx, "m1", false); err != nil {
		t.Fatal(err)
	}
	if repo.sets != 0 || rec.calls != 0 {
		t.Fatalf("m1 jamais exclu puis démarqué : écritures=%d recalculs=%d, attendu 0/0", repo.sets, rec.calls)
	}

	// Exclure puis ré-exclure le même match : une seule écriture, un seul recalcul.
	for range 5 {
		if err := svc.SetExclusion(ctx, "m1", true); err != nil {
			t.Fatal(err)
		}
	}
	if repo.sets != 1 || rec.calls != 1 {
		t.Fatalf("5 exclusions identiques : écritures=%d recalculs=%d, attendu 1/1", repo.sets, rec.calls)
	}

	// Un vrai changement d'état recalcule.
	if err := svc.SetExclusion(ctx, "m1", false); err != nil {
		t.Fatal(err)
	}
	if repo.sets != 2 || rec.calls != 2 {
		t.Fatalf("démarquage effectif : écritures=%d recalculs=%d, attendu 2/2", repo.sets, rec.calls)
	}
}

// Un match classé déjà non exclu reste refusé à l'exclusion (la garde passe avant le no-op).
func TestMatchExclusionService_RankedStillRefusedBeforeNoOpCheck(t *testing.T) {
	svc, repo, _ := newSvc(t)
	repo.excluded["m_ranked"] = true // état hérité incohérent
	if err := svc.SetExclusion(context.Background(), "m_ranked", true); !errors.Is(err, domain.ErrRankedMatchNotExcludable) {
		t.Fatalf("err = %v, attendu ErrRankedMatchNotExcludable", err)
	}
}

// Après un recalcul en échec, la même demande répétée recalcule (l'état est déjà posé :
// aucune seconde écriture) au lieu d'être tenue pour un no-op qui laisserait l'historique
// périmé. Le recalcul réussi, elle est de nouveau un no-op.
func TestMatchExclusionService_RetryAfterFailedRecomputeRecomputes(t *testing.T) {
	svc, repo, rec := newSvc(t)
	ctx := context.Background()
	for i, step := range []struct {
		pending bool
		calls   int
	}{{false, 1}, {true, 2}, {false, 2}} {
		rec.pending = step.pending
		if err := svc.SetExclusion(ctx, "m1", true); err != nil {
			t.Fatal(err)
		}
		if rec.calls != step.calls || repo.sets != 1 {
			t.Fatalf("demande %d : recalculs=%d écritures=%d, attendu %d/1", i+1, rec.calls, repo.sets, step.calls)
		}
	}
}
