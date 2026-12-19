package prestige

import (
	"context"
	"testing"
)

// La proposition porte la règle du modèle ; rejouée telle quelle à la création, elle crée l'objectif.
func TestSquadProposals_CarryRuleAndCreateRoundTrip(t *testing.T) {
	svc, scRepo := squadReachFixture(5, 20)
	tplRepo := svc.deps.Templates.(*fakeTemplateRepo)
	tplRepo.templates[0].WindowType = WindowSession
	tplRepo.templates[0].WindowValue = "3"

	got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
	if err != nil || len(got) != 1 {
		t.Fatalf("propositions=%v err=%v, want 1", got, err)
	}
	p := got[0]
	if p.EvalType != EvalCumulative || p.WindowType != WindowSession || p.WindowValue != "3" || p.TargetPerMember != 10 {
		t.Fatalf("règle de la proposition = %+v", p)
	}

	sc, err := svc.CreateSquadChallenge(context.Background(), CreateSquadChallengeRequest{
		SquadID: "sq1", TemplateID: p.TemplateID, TitleSlug: "halo_infinite", Mode: SquadCollective,
		EvalType: p.EvalType, WindowType: p.WindowType, WindowValue: p.WindowValue,
		TargetPerMember: p.TargetPerMember, CreatedBy: "alice",
	})
	if err != nil {
		t.Fatalf("création depuis la proposition: %v", err)
	}
	if len(scRepo.createdChallenges) != 1 || scRepo.createdChallenges[0].ID != sc.ID || sc.TargetPerMember != 10 {
		t.Errorf("objectif non créé comme proposé: %+v", scRepo.createdChallenges)
	}
}

// Les points d'un objectif lu sont ceux du crédit réel : palier choisi par le lecteur, héroïque à défaut.
func TestListSquadChallenges_PointsMatchCredit(t *testing.T) {
	svc, scRepo, _, _, _ := squadEvalFixture()
	scRepo.participants = []SquadChallengeParticipant{{SquadChallengeID: "sc1", UserID: "bob", ChosenTier: TierLegendary}}

	for user, tier := range map[string]Tier{"alice": TierHeroic, "bob": TierLegendary} {
		views, err := svc.ListSquadChallenges(context.Background(), "sq1", user)
		if err != nil || len(views) != 1 {
			t.Fatalf("%s: views=%v err=%v", user, views, err)
		}
		want := PPForCompletion(svc.deps.Tuning, tier, true, DataFull)
		if want <= 0 || views[0].Points != want {
			t.Errorf("%s: points=%d, want %d (palier %s)", user, views[0].Points, want, tier)
		}
	}
}
