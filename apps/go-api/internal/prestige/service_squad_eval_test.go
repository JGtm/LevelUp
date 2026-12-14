package prestige

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func squadEvalFixture() (*service, *fakeSquadChallengeRepo, *fakeSquadRepo, *fakeTemplateRepo, *fakeSquadMatchProvider) {
	svc, _, _, scRepo, sqRepo, tplRepo := buildFullService()
	prov := &fakeSquadMatchProvider{matches: []SquadMatchMetric{
		{MatchID: "m1", Xuids: []string{xA, xB}, Values: map[string]float64{xA: 6, xB: 2}},
		{MatchID: "m2", Xuids: []string{xA, xB}, Values: map[string]float64{xA: 5, xB: 1}},
	}}
	svc.deps.SquadMatches = prov
	svc.deps.TitleSlug = "halo_infinite"
	scRepo.getResp = SquadChallenge{
		ID: "sc1", SquadID: "sq1", TemplateID: "tpl1", TitleSlug: "halo_infinite",
		TargetPerMember: 10, WindowType: WindowLastNMatches, WindowValue: "5",
		CreatedAt: time.Now().UTC().Add(-time.Hour),
	}
	scRepo.listBySquad = []SquadChallenge{scRepo.getResp}
	tplRepo.templates = []Template{{ID: "tpl1", Metric: "kills", EvalType: EvalCumulative}}
	sqRepo.members = []SquadMember{
		{SquadID: "sq1", Xuid: xA, UserID: "alice", Gamertag: "Alice"},
		{SquadID: "sq1", Xuid: xB, UserID: "bob", Gamertag: "Bob"},
	}
	sqRepo.squadsByUser = []Squad{{ID: "sq1"}}
	return svc, scRepo, sqRepo, tplRepo, prov
}

func TestService_ListSquadChallenges_MembersReadOnly(t *testing.T) {
	svc, scRepo, _, _, prov := squadEvalFixture()
	views, err := svc.ListSquadChallenges(context.Background(), "sq1", "alice")
	if err != nil {
		t.Fatalf("ListSquadChallenges: %v", err)
	}
	if len(views) != 1 || len(views[0].Members) != 2 {
		t.Fatalf("views=%+v, want 1 view with 2 members", views)
	}
	a, b := views[0].Members[0], views[0].Members[1]
	if a.Gamertag != "Alice" || a.Value != 11 || a.Target != 10 || !a.Reached {
		t.Errorf("Alice: %+v, want 11/10 reached", a)
	}
	if b.Gamertag != "Bob" || b.Value != 3 || b.Reached {
		t.Errorf("Bob: %+v, want 3/10 not reached", b)
	}
	if len(scRepo.progressUpdates) != 0 {
		t.Errorf("la lecture ne doit rien écrire, got %d écritures", len(scRepo.progressUpdates))
	}
	if !prov.lastSince.Equal(scRepo.getResp.CreatedAt) {
		t.Errorf("borne since = %v, want created_at %v", prov.lastSince, scRepo.getResp.CreatedAt)
	}
}

func TestService_ListSquadChallenges_ExpiredHasNoMembers(t *testing.T) {
	svc, scRepo, _, _, _ := squadEvalFixture()
	past := time.Now().UTC().Add(-time.Minute)
	scRepo.listBySquad[0].ExpiresAt = &past
	views, err := svc.ListSquadChallenges(context.Background(), "sq1", "alice")
	if err != nil {
		t.Fatalf("ListSquadChallenges: %v", err)
	}
	if !views[0].Expired || len(views[0].Members) != 0 {
		t.Errorf("view=%+v, want expired without members", views[0])
	}
}

func TestService_EvaluateSquadChallengesForUser_PersistsOnlyChanges(t *testing.T) {
	svc, scRepo, _, _, _ := squadEvalFixture()
	if _, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_infinite"); err != nil {
		t.Fatalf("EvaluateSquadChallengesForUser: %v", err)
	}
	if len(scRepo.progressUpdates) != 2 {
		t.Fatalf("progressUpdates=%d, want 2", len(scRepo.progressUpdates))
	}
	for _, u := range scRepo.progressUpdates {
		switch u.UserID {
		case "alice":
			if u.Value != 11 || u.CompletedAt == nil {
				t.Errorf("alice: %+v, want 11 + completed_at", u)
			}
		case "bob":
			if u.Value != 3 || u.CompletedAt != nil {
				t.Errorf("bob: %+v, want 3 without completed_at", u)
			}
		}
	}
	// Seconde passe sur des valeurs déjà rangées : aucune écriture, la date de réussite reste.
	done := time.Now().UTC().Add(-time.Minute)
	scRepo.participants = []SquadChallengeParticipant{
		{UserID: "alice", CurrentValue: 11, CompletedAt: &done},
		{UserID: "bob", CurrentValue: 3},
	}
	scRepo.progressUpdates = nil
	if _, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_infinite"); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if len(scRepo.progressUpdates) != 0 {
		t.Errorf("valeurs inchangées : %d écritures, want 0", len(scRepo.progressUpdates))
	}
}

func TestService_EvaluateSquadChallengesForUser_SkipsExpiredAndOtherTitle(t *testing.T) {
	svc, scRepo, _, _, _ := squadEvalFixture()
	past := time.Now().UTC().Add(-time.Minute)
	scRepo.listBySquad[0].ExpiresAt = &past
	if _, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_infinite"); err != nil {
		t.Fatal(err)
	}
	scRepo.listBySquad[0].ExpiresAt = nil
	if _, err := svc.EvaluateSquadChallengesForUser(context.Background(), "alice", "halo_5"); err != nil {
		t.Fatal(err)
	}
	if len(scRepo.progressUpdates) != 0 {
		t.Errorf("défi expiré ou d'un autre titre évalué : %d écritures", len(scRepo.progressUpdates))
	}
}

func TestService_SquadProposals_OnlyMeasurableAndOnlyWithoutRunningChallenge(t *testing.T) {
	svc, scRepo, _, tplRepo, prov := squadEvalFixture()
	tplRepo.templates = []Template{
		{ID: "t-kills", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 10},
		{ID: "t-support", Metric: "assists", EvalType: EvalCumulative, NormalTarget: 10},
		{ID: "t-unmeasurable", Metric: "no_such_metric", EvalType: EvalCumulative, NormalTarget: 10},
		{ID: "t-threshold", Metric: "kills", EvalType: EvalThreshold, NormalTarget: 10},
	}
	// Cible atteinte 5 fois sur 20 matchs communs : dans les bornes de portée.
	prov.matches = nil
	for i := 0; i < ReachUnits; i++ {
		v := 2.0
		if i < 5 {
			v = 12
		}
		prov.matches = append(prov.matches, SquadMatchMetric{
			MatchID: fmt.Sprintf("m%d", i), StartTime: squadTestDay(i), Xuids: []string{xA, xB}, Values: map[string]float64{xA: v, xB: v},
		})
	}
	prov.unsupported = map[string]bool{"no_such_metric": true}
	svc.deps.SquadProfile = &fakeSquadProfileProvider{values: map[string]SquadDimensionValues{xA: {"shooting": 80, "teamplay": 30}, xB: {"shooting": 70, "teamplay": 30}}}
	svc.deps.DimensionTargets = fakeDimensionTargets

	// Un objectif en cours : aucune suggestion.
	got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
	if err != nil || len(got) != 0 {
		t.Fatalf("objectif en cours : got=%v err=%v, want vide", got, err)
	}

	// Plus d'objectif en cours : suggestions mesurables, axe faible (soutien) en tête.
	scRepo.listBySquad = nil
	got, err = svc.SquadProposals(context.Background(), "sq1", "alice")
	if err != nil {
		t.Fatalf("SquadProposals: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got=%+v, want 2 propositions (métrique non mesurable et seuil écartés)", got)
	}
	if got[0].TemplateID != "t-support" || got[1].TemplateID != "t-kills" {
		t.Errorf("ordre = %s, %s ; want t-support (axe faible) puis t-kills", got[0].TemplateID, got[1].TemplateID)
	}
	if got[0].Points <= 0 || got[0].Why == "" {
		t.Errorf("proposition sans points ou sans raison : %+v", got[0])
	}
	if got[0].Why == got[1].Why {
		t.Errorf("la raison de l'axe faible doit différer de la raison neutre : %q", got[0].Why)
	}

	// Non-membre : refusé.
	if _, err := svc.SquadProposals(context.Background(), "sq1", "outsider"); err == nil {
		t.Error("un non-membre doit être refusé")
	}
}
