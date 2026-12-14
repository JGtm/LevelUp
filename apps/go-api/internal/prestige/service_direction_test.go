package prestige

import (
	"context"
	"errors"
	"testing"
)

func TestStretchFor_Sens(t *testing.T) {
	if got := StretchFor("teammate_distance", 8, 10); got != 1.25 {
		t.Errorf("au plus : cible 8 sur baseline 10 = %v, attendu 1.25", got)
	}
	if got := StretchFor("teammate_distance", 12, 10); got >= 1 {
		t.Errorf("au plus : cible au-dessus de la baseline = %v, attendu < 1 (trop facile)", got)
	}
	if got := StretchFor("teammate_distance", 8, 0); got != 0 {
		t.Errorf("au plus sans baseline = %v, attendu 0", got)
	}
	if got := StretchFor("kills", 15, 10); got != 1.5 {
		t.Errorf("au moins : 15 sur 10 = %v, attendu 1.5", got)
	}
}

func atMostRequest(target float64, eval EvalType) CreateChallengeRequest {
	return CreateChallengeRequest{
		UserID: "u1", TitleSlug: "halo_infinite", Metric: "teammate_distance", Target: target,
		WindowType: WindowSession, WindowValue: "3", Cadence: CadenceWeekly, EvalType: eval, Mode: ModeLibre,
	}
}

// Une cible « au plus » plus basse que la baseline est un effort ; plus haute, elle est trop facile.
func TestCreateChallenge_AuPlus(t *testing.T) {
	svc := buildServiceForQuotaTests(&fakeChallengeRepo{})
	if _, err := svc.CreateChallenge(context.Background(), atMostRequest(0.7, EvalThreshold)); err != nil {
		t.Fatalf("cible 0.7 sous la baseline 1.0 : %v", err)
	}
	if _, err := svc.CreateChallenge(context.Background(), atMostRequest(1.5, EvalThreshold)); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("cible 1.5 au-dessus de la baseline : erreur %v, attendu ErrInvalidInput (trop facile)", err)
	}
	if _, err := svc.CreateChallenge(context.Background(), atMostRequest(0.7, EvalCumulative)); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("cible au plus cumulée : erreur %v, attendu ErrInvalidInput", err)
	}
}
