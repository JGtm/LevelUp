package prestige

import (
	"context"
	"testing"
)

// notifService rejoue des résultats d'évaluation et un niveau qui monte entre deux lectures.
type notifService struct {
	*mockService
	outcomes []EvaluationOutcome
	levels   []int // indice de niveau rendu à chaque lecture de GetUserPrestige
	reads    int
}

func (s *notifService) EvaluateForUser(_ context.Context, _, _ string) ([]EvaluationOutcome, error) {
	return s.outcomes, nil
}

func (s *notifService) GetUserPrestige(_ context.Context, _, _ string) (UserPrestige, error) {
	i := s.reads
	if i >= len(s.levels) {
		i = len(s.levels) - 1
	}
	s.reads++
	return UserPrestige{TotalPP: 100 * s.levels[i], Level: &Level{Index: s.levels[i]}}, nil
}

func (s *notifService) GetChallenge(_ context.Context, id string) (Challenge, error) {
	return Challenge{ID: id, Label: "Libellé " + id}, nil
}

func (s *notifService) GetArc(_ context.Context, id string) (Arc, error) {
	return Arc{ID: id, Title: "Arc " + id}, nil
}

type recordingNotifier struct {
	objectives []ObjectiveEvent
	arcs       []ArcEvent
	levels     []LevelEvent
}

func (r *recordingNotifier) ObjectiveSucceeded(_ context.Context, e ObjectiveEvent) {
	r.objectives = append(r.objectives, e)
}
func (r *recordingNotifier) ArcCompleted(_ context.Context, e ArcEvent) { r.arcs = append(r.arcs, e) }
func (r *recordingNotifier) LevelGained(_ context.Context, e LevelEvent) {
	r.levels = append(r.levels, e)
}

// Un objectif passé à « réussi », l'arc qu'il termine et le niveau gagné sont annoncés ; un
// objectif déjà réussi, expiré ou encore actif ne l'est pas.
func TestRunPostSyncHook_AnnonceObjectifArcEtNiveau(t *testing.T) {
	svc := &notifService{
		mockService: &mockService{},
		levels:      []int{2, 3},
		outcomes: []EvaluationOutcome{
			{ChallengeID: "c1", OldStatus: StatusActive, NewStatus: StatusCompleted, PPCredited: 40, ArcCompletedID: "a1", ArcPPCredited: 25},
			{ChallengeID: "c2", OldStatus: StatusActive, NewStatus: StatusExpired},
			{ChallengeID: "c3", OldStatus: StatusActive, NewStatus: StatusActive},
			{ChallengeID: "c4", OldStatus: StatusCompleted, NewStatus: StatusCompleted},
		},
	}
	n := &recordingNotifier{}
	RunPostSyncHook(context.Background(), svc, "u1", "halo_infinite", n)

	if len(n.objectives) != 1 || n.objectives[0] != (ObjectiveEvent{ChallengeID: "c1", Label: "Libellé c1", PP: 40}) {
		t.Errorf("objectifs annoncés = %+v", n.objectives)
	}
	if len(n.arcs) != 1 || n.arcs[0] != (ArcEvent{ArcID: "a1", Title: "Arc a1", PP: 25}) {
		t.Errorf("arcs annoncés = %+v", n.arcs)
	}
	if len(n.levels) != 1 || n.levels[0].From != 2 || n.levels[0].To != 3 {
		t.Errorf("niveaux annoncés = %+v", n.levels)
	}
}

// Sans gain de niveau, aucune annonce de niveau.
func TestRunPostSyncHook_PasDeNiveauSansGain(t *testing.T) {
	svc := &notifService{mockService: &mockService{}, levels: []int{2, 2}}
	n := &recordingNotifier{}
	RunPostSyncHook(context.Background(), svc, "u1", "halo_infinite", n)
	if len(n.levels) != 0 || len(n.objectives) != 0 || len(n.arcs) != 0 {
		t.Errorf("aucune annonce attendue : %+v", n)
	}
}
