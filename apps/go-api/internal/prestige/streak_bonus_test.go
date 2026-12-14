package prestige

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeStreakSource rend un multiplicateur par joueur ; err simule une lecture en panne.
type fakeStreakSource struct {
	mult map[string]float64
	err  error
}

func (f *fakeStreakSource) StreakMultiplier(_ context.Context, userID, _ string) (float64, error) {
	if f.err != nil {
		return 1, f.err
	}
	if m, ok := f.mult[userID]; ok {
		return m, nil
	}
	return 1, nil
}

// completingFixture : un objectif individuel actif qui se complète à l'évaluation (palier héroïque : 75 points).
func completingFixture(src StreakMultiplierSource) (*service, *stubPrestigeRepo) {
	svc, chRepo, _, _, prRepo, bp := buildCoverageService()
	bp.matches = make([]MatchData, 12)
	for i := range bp.matches {
		bp.matches[i] = MatchData{MetricValue: 2.0, StartedAt: time.Now()}
	}
	c := Challenge{
		ID: "ch1", UserID: "u1", TitleSlug: "halo_infinite",
		Metric: "FieldKDA", Target: 1.5, Status: StatusActive,
		EvalType: EvalThreshold, WindowType: WindowSession,
		Tier: TierHeroic, DataTier: DataFull, Mode: ModeLibre,
	}
	chRepo.stored["ch1"] = c
	chRepo.listResult = []Challenge{c}
	svc.deps.Streaks = src
	return svc, prRepo
}

func bonusEvents(events []PrestigeEvent) []PrestigeEvent {
	var out []PrestigeEvent
	for _, e := range events {
		if e.SourceType == SourceStreak {
			out = append(out, e)
		}
	}
	return out
}

func TestStreakBonus_Objective_SeparateEvent(t *testing.T) {
	svc, repo := completingFixture(&fakeStreakSource{mult: map[string]float64{"u1": 1.25}})
	if _, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite"); err != nil {
		t.Fatal(err)
	}
	if n := countBySource(repo.emitted, SourceChallenge); n != 1 {
		t.Fatalf("événements de base = %d, want 1", n)
	}
	base := PPForCompletion(svc.deps.Tuning, TierHeroic, false, DataFull)
	for _, e := range repo.emitted {
		if e.SourceType == SourceChallenge && e.PPAmount != base {
			t.Errorf("base = %d, want %d inchangé", e.PPAmount, base)
		}
	}
	b := bonusEvents(repo.emitted)
	if len(b) != 1 {
		t.Fatalf("événements de bonus = %d, want 1", len(b))
	}
	want := 19 // round(75 * 0.25) = 18.75
	if b[0].PPAmount != want || b[0].UserID != "u1" || b[0].TitleSlug != "halo_infinite" || b[0].SourceID == "" {
		t.Errorf("bonus = %+v, want %d points pour u1", b[0], want)
	}
}

func TestStreakBonus_Objective_NoStreakNoBonus(t *testing.T) {
	svc, repo := completingFixture(&fakeStreakSource{})
	if _, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite"); err != nil {
		t.Fatal(err)
	}
	if len(bonusEvents(repo.emitted)) != 0 || countBySource(repo.emitted, SourceChallenge) != 1 {
		t.Fatalf("sans série : un seul événement attendu, got %+v", repo.emitted)
	}
}

func TestStreakBonus_Objective_BrokenStreakNoBonus(t *testing.T) {
	// Une série cassée rend le multiplicateur 1 (streaks.BestMultiplier) : aucun événement de bonus.
	svc, repo := completingFixture(&fakeStreakSource{mult: map[string]float64{"u1": 1}})
	if _, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite"); err != nil {
		t.Fatal(err)
	}
	if len(bonusEvents(repo.emitted)) != 0 {
		t.Fatalf("série cassée : pas de bonus, got %+v", repo.emitted)
	}
}

func TestStreakBonus_Objective_DoubleEvaluationOneBonus(t *testing.T) {
	svc, repo := completingFixture(&fakeStreakSource{mult: map[string]float64{"u1": 1.25}})
	for i := 0; i < 2; i++ {
		if _, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite"); err != nil {
			t.Fatal(err)
		}
	}
	// Rejeu direct de la complétion : la garantie d'unicité du bonus tient même hors transition de statut.
	c := Challenge{ID: "ch1", UserID: "u1", TitleSlug: "halo_infinite", Tier: TierHeroic, DataTier: DataFull}
	svc.creditCompletion(context.Background(), c, svc.deps.Now(), &EvaluationOutcome{})
	if n := len(bonusEvents(repo.emitted)); n != 1 {
		t.Fatalf("bonus = %d après double évaluation, want 1", n)
	}
}

func TestStreakBonus_Objective_ReadFailureKeepsBase(t *testing.T) {
	svc, repo := completingFixture(&fakeStreakSource{err: errors.New("base illisible")})
	if _, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite"); err != nil {
		t.Fatal(err)
	}
	if countBySource(repo.emitted, SourceChallenge) != 1 || len(bonusEvents(repo.emitted)) != 0 {
		t.Fatalf("panne de lecture : base seule attendue, got %+v", repo.emitted)
	}
}

func TestStreakBonus_Arc_BonusOnArcBonus(t *testing.T) {
	svc, chRepo, arcRepo, _, prRepo, _ := buildCoverageService()
	svc.deps.Streaks = &fakeStreakSource{mult: map[string]float64{"u": 1.5}}
	const arcID = "arc_done"
	arcRepo.stored[arcID] = Arc{ID: arcID, UserID: "u", TitleSlug: "halo_infinite"}
	for _, id := range []string{"c1", "c2", "c3"} {
		chRepo.stored[id] = Challenge{ID: id, ArcID: arcID, Tier: TierHeroic, DataTier: DataFull, Status: StatusCompleted}
	}
	var out EvaluationOutcome
	svc.maybeCompleteArc(context.Background(), arcID, "u", "halo_infinite", svc.deps.Now(), &out)
	if out.ArcPPCredited != 113+57 {
		t.Fatalf("montant annoncé de l'arc = %d, want base + bonus = 170", out.ArcPPCredited)
	}
	b := bonusEvents(prRepo.emitted)
	if len(b) != 1 || b[0].PPAmount != 57 { // round(113 * 0.5) = 56.5 -> 57
		t.Fatalf("bonus de série d'arc = %+v, want un événement de 57", b)
	}
	svc.maybeCompleteArc(context.Background(), arcID, "u", "halo_infinite", svc.deps.Now(), &out)
	if n := len(bonusEvents(prRepo.emitted)); n != 1 {
		t.Fatalf("bonus d'arc rejoué : %d, want 1", n)
	}
}

func TestStreakBonus_Squad_EachMemberOwnStreak(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	svc.deps.Streaks = &fakeStreakSource{mult: map[string]float64{"alice": 1.10, "bob": 1.75}}
	evaluate(t, svc, "alice")
	evaluate(t, svc, "bob")
	base := PPForCompletion(svc.deps.Tuning, TierHeroic, true, DataFull)
	got := map[string]int{}
	for _, e := range bonusEvents(repo.emitted) {
		got[e.UserID] += e.PPAmount
	}
	wantAlice := int(float64(base)*0.10 + 0.5)
	wantBob := int(float64(base)*0.75 + 0.5)
	if got["alice"] != wantAlice || got["bob"] != wantBob || wantAlice == wantBob {
		t.Fatalf("bonus = %v, want alice=%d bob=%d", got, wantAlice, wantBob)
	}
	if n := countBySource(repo.emitted, SourceSquadChallenge); n != 2 {
		t.Errorf("événements de base = %d, want 2", n)
	}
}

func TestStreakBonus_Squad_ReadFailureKeepsBase(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	svc.deps.Streaks = &fakeStreakSource{err: errors.New("base illisible")}
	evaluate(t, svc, "alice")
	if countBySource(repo.emitted, SourceSquadChallenge) != 2 || len(bonusEvents(repo.emitted)) != 0 {
		t.Fatalf("panne de lecture : crédits de base seuls attendus, got %+v", repo.emitted)
	}
}

func TestStreakBonus_Squad_NoDoubleBonus(t *testing.T) {
	svc, repo, _ := creditFixture(true)
	svc.deps.Streaks = &fakeStreakSource{mult: map[string]float64{"alice": 1.25, "bob": 1.25}}
	evaluate(t, svc, "alice")
	evaluate(t, svc, "alice")
	evaluate(t, svc, "bob")
	if n := len(bonusEvents(repo.emitted)); n != 2 {
		t.Fatalf("bonus = %d, want 2 (un par membre)", n)
	}
}

func TestStreakBonus_Objective_AnnouncedAmountIsBasePlusBonus(t *testing.T) {
	svc, _ := completingFixture(&fakeStreakSource{mult: map[string]float64{"u1": 1.25}})
	outcomes, err := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite")
	if err != nil || len(outcomes) != 1 {
		t.Fatalf("outcomes = %+v, err %v", outcomes, err)
	}
	if want := 75 + 19; outcomes[0].PPCredited != want {
		t.Errorf("montant annoncé = %d, want %d (base + bonus)", outcomes[0].PPCredited, want)
	}
}

func TestStreakBonus_Objective_AnnouncedAmountBaseWhenBonusFails(t *testing.T) {
	svc, _ := completingFixture(&fakeStreakSource{err: errors.New("base illisible")})
	outcomes, _ := svc.EvaluateForUser(context.Background(), "u1", "halo_infinite")
	if len(outcomes) != 1 || outcomes[0].PPCredited != 75 {
		t.Errorf("bonus non écrit : montant annoncé = base seule (75), got %+v", outcomes)
	}
}

func TestStreakBonus_Squad_CreditAmountIsBasePlusBonus(t *testing.T) {
	svc, _, _ := creditFixture(true)
	svc.deps.Streaks = &fakeStreakSource{mult: map[string]float64{"alice": 1.10, "bob": 1}}
	credits, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_infinite")
	if err != nil {
		t.Fatal(err)
	}
	base := PPForCompletion(svc.deps.Tuning, TierHeroic, true, DataFull)
	got := map[string]int{}
	for _, c := range credits {
		got[c.UserID] = c.PP
	}
	if got["alice"] != base+int(float64(base)*0.10+0.5) || got["bob"] != base {
		t.Errorf("montants annoncés = %v, base = %d", got, base)
	}
}
