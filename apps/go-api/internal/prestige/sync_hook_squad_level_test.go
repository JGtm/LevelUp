package prestige

import (
	"context"
	"testing"
)

// squadLevelService : le niveau du joueur synchronisé monte quand l'évaluation d'escouade crédite des points
// (état, pas lectures comptées) ; les crédits rendus incluent un autre membre.
type squadLevelService struct {
	*mockService
	level   int
	credits []SquadCredit
}

func (s *squadLevelService) EvaluateForUser(_ context.Context, _, _ string) ([]EvaluationOutcome, error) {
	return nil, nil
}

func (s *squadLevelService) GetUserPrestige(_ context.Context, _, _ string) (UserPrestige, error) {
	return UserPrestige{TotalPP: 100 * s.level, Level: &Level{Index: s.level}}, nil
}

func (s *squadLevelService) EvaluateSquadChallengesForUser(_ context.Context, _, _ string) ([]SquadCredit, error) {
	s.level = 3 // le crédit d'escouade fait monter le joueur synchronisé
	return s.credits, nil
}

type memberRecordingNotifier struct {
	recordingNotifier
	members map[string][]LevelEvent
	xuids   map[string]string
}

func (r *memberRecordingNotifier) MemberLevelGained(_ context.Context, userID, xuid string, e LevelEvent) {
	if r.xuids == nil {
		r.xuids = map[string]string{}
	}
	r.xuids[userID] = xuid
	if r.members == nil {
		r.members = map[string][]LevelEvent{}
	}
	r.members[userID] = append(r.members[userID], e)
}

// Le niveau gagné grâce aux points d'escouade du joueur synchronisé est annoncé : la comparaison se fait après
// tous les crédits de la synchronisation.
func TestRunPostSyncHook_AnnonceLeNiveauGagneParLEscouade(t *testing.T) {
	svc := &squadLevelService{mockService: &mockService{}, level: 2}
	n := &memberRecordingNotifier{}
	RunPostSyncHook(context.Background(), svc, "u1", "halo_infinite", n)
	if len(n.levels) != 1 || n.levels[0].From != 2 || n.levels[0].To != 3 {
		t.Fatalf("niveaux annoncés = %+v, attendu 2 -> 3", n.levels)
	}
}

// Chaque autre membre crédité qui gagne un niveau reçoit sa notification ; un membre sans gain, ou dont le niveau
// n'est pas lu, n'en reçoit pas ; le joueur synchronisé n'est pas annoncé deux fois.
func TestRunPostSyncHook_AnnonceLeNiveauDesAutresMembres(t *testing.T) {
	svc := &squadLevelService{mockService: &mockService{}, level: 2, credits: []SquadCredit{
		{UserID: "u1", LevelFrom: 2, LevelTo: 3, TotalPP: 300},
		{UserID: "u2", Xuid: "x2", LevelFrom: 4, LevelTo: 5, TotalPP: 500},
		{UserID: "u3", LevelFrom: 4, LevelTo: 4, TotalPP: 400},
		{UserID: "u4", LevelFrom: -1, LevelTo: 6, TotalPP: 600},
	}}
	n := &memberRecordingNotifier{}
	RunPostSyncHook(context.Background(), svc, "u1", "halo_infinite", n)
	if len(n.levels) != 1 {
		t.Errorf("joueur synchronisé annoncé %d fois, attendu 1", len(n.levels))
	}
	if got := n.members["u2"]; len(got) != 1 || got[0] != (LevelEvent{From: 4, To: 5, TotalPP: 500}) {
		t.Errorf("annonce de u2 = %+v", got)
	}
	if n.xuids["u2"] != "x2" {
		t.Errorf("xuid transmis = %q, attendu x2", n.xuids["u2"])
	}
	if len(n.members) != 1 {
		t.Errorf("membres annoncés = %+v, attendu u2 seul", n.members)
	}
}
