package prestige

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Un objectif rattaché à un arc exige un arc existant, du même joueur et du même titre, non terminé.

func arcGuardRequest(arcID string, position int) CreateChallengeRequest {
	return CreateChallengeRequest{
		UserID: "u1", TitleSlug: "halo_infinite", ArcID: arcID, Position: position,
		Metric: "FieldKDA", Target: 1.5,
		WindowType: WindowSession, WindowValue: "3", Cadence: CadenceFree, EvalType: EvalThreshold, Mode: ModeLibre,
	}
}

func TestCreateChallenge_ArcRefuse(t *testing.T) {
	done := time.Now().Add(-time.Hour)
	cases := map[string]Arc{
		"arc d'un autre joueur": {ID: "arc_x", UserID: "u2", TitleSlug: "halo_infinite"},
		"arc d'un autre titre":  {ID: "arc_x", UserID: "u1", TitleSlug: "halo_5"},
		"arc clos":              {ID: "arc_x", UserID: "u1", TitleSlug: "halo_infinite", CompletedAt: &done},
	}
	for name, arc := range cases {
		t.Run(name, func(t *testing.T) {
			svc, chRepo, arcRepo, _, _, _ := buildCoverageService()
			arcRepo.stored[arc.ID] = arc
			_, err := svc.CreateChallenge(context.Background(), arcGuardRequest(arc.ID, 0))
			if !errors.Is(err, ErrArcNotOpen) {
				t.Fatalf("err = %v, want ErrArcNotOpen", err)
			}
			if len(chRepo.stored) != 0 {
				t.Errorf("un objectif a été créé malgré le refus")
			}
		})
	}
}

func TestCreateChallenge_ArcInconnu(t *testing.T) {
	svc, chRepo, _, _, _, _ := buildCoverageService()
	_, err := svc.CreateChallenge(context.Background(), arcGuardRequest("arc_absent", 0))
	if !errors.Is(err, ErrArcNotOpen) {
		t.Fatalf("err = %v, want ErrArcNotOpen", err)
	}
	if len(chRepo.stored) != 0 {
		t.Errorf("un objectif a été créé malgré le refus")
	}
}

func TestCreateChallenge_ArcPanneDeLecture(t *testing.T) {
	svc, _, arcRepo, _, _, _ := buildCoverageService()
	boom := errors.New("disque")
	arcRepo.getErr = boom
	_, err := svc.CreateChallenge(context.Background(), arcGuardRequest("arc_x", 0))
	if !errors.Is(err, boom) || errors.Is(err, ErrArcNotOpen) {
		t.Fatalf("err = %v, want la panne de lecture, pas un refus d'arc", err)
	}
}

func TestCreateChallenge_ArcOuvertAccepte(t *testing.T) {
	svc, chRepo, arcRepo, _, _, _ := buildCoverageService()
	arcRepo.stored["arc_ok"] = Arc{ID: "arc_ok", UserID: "u1", TitleSlug: "halo_infinite"}
	c, err := svc.CreateChallenge(context.Background(), arcGuardRequest("arc_ok", 2))
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if c.ArcID != "arc_ok" || c.Position != 2 || len(chRepo.stored) != 1 {
		t.Errorf("challenge = %+v, stored = %d", c, len(chRepo.stored))
	}
}

func TestCreateChallenge_PositionNegativeRefusee(t *testing.T) {
	svc, _, arcRepo, _, _, _ := buildCoverageService()
	arcRepo.stored["arc_ok"] = Arc{ID: "arc_ok", UserID: "u1", TitleSlug: "halo_infinite"}
	_, err := svc.CreateChallenge(context.Background(), arcGuardRequest("arc_ok", -1))
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}
