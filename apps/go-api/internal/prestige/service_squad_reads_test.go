package prestige

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// La liste des matchs communs est lue une fois par fenêtre distincte pour tout l'appel, pas une fois par modèle.
func TestSquadProposals_ReadsCommonMatchesOncePerWindow(t *testing.T) {
	svc, _ := squadReachFixture(5, 20)
	prov := svc.deps.SquadMatches.(*fakeSquadMatchProvider)
	tpl := svc.deps.Templates.(*fakeTemplateRepo)
	tpl.templates = []Template{
		{ID: "t-kills", Metric: "kills", EvalType: EvalCumulative, NormalTarget: 10},
		{ID: "t-assists", Metric: "assists", EvalType: EvalCumulative, NormalTarget: 10},
		{ID: "t-deaths", Metric: "deaths", EvalType: EvalCumulative, NormalTarget: 10},
	}
	got, err := svc.SquadProposals(context.Background(), "sq1", "alice")
	if err != nil || len(got) == 0 {
		t.Fatalf("SquadProposals: %d propositions (err %v)", len(got), err)
	}
	if prov.reads != 1 {
		t.Errorf("lectures des matchs communs = %d, attendu 1 pour trois modèles de même fenêtre", prov.reads)
	}
}

// Un objectif dont tous les inscrits ont réussi et ont reçu leurs points n'est plus réévalué à chaque synchronisation.
func TestSquadEval_SettledObjectiveIsNotReevaluated(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	prov := svc.deps.SquadMatches.(*fakeSquadMatchProvider)
	done := time.Now().UTC()
	scRepo.participants = []SquadChallengeParticipant{
		{UserID: "alice", CompletedAt: &done},
		{UserID: "bob", CompletedAt: &done},
	}
	evaluate(t, svc, "alice") // première évaluation : les points sont versés
	if len(repo.emitted) != 2 {
		t.Fatalf("événements = %d, want 2", len(repo.emitted))
	}
	readsAfterCredit := prov.reads
	evaluate(t, svc, "bob")
	evaluate(t, svc, "alice")
	if prov.reads != readsAfterCredit {
		t.Errorf("lectures de matchs = %d après réussite et crédit, attendu %d (plus de réévaluation)", prov.reads, readsAfterCredit)
	}
	if len(repo.emitted) != 2 {
		t.Errorf("événements = %d, want 2", len(repo.emitted))
	}
}

// Tant qu'un inscrit réussi n'a pas reçu ses points, l'objectif reste évalué (un échec d'écriture se rejoue).
func TestSquadEval_UncreditedObjectiveIsStillEvaluated(t *testing.T) {
	svc, repo, scRepo := creditFixture(true)
	prov := svc.deps.SquadMatches.(*fakeSquadMatchProvider)
	done := time.Now().UTC()
	scRepo.participants = []SquadChallengeParticipant{
		{UserID: "alice", CompletedAt: &done},
		{UserID: "bob", CompletedAt: &done},
	}
	repo.emitErr = fmt.Errorf("base verrouillée")
	evaluate(t, svc, "alice")
	before := prov.reads
	repo.emitErr = nil
	evaluate(t, svc, "alice")
	if prov.reads == before || len(repo.emitted) != 2 {
		t.Errorf("lectures %d -> %d, événements %d : l'objectif non crédité doit être réévalué et crédité", before, prov.reads, len(repo.emitted))
	}
}
