package prestige

import (
	"testing"
	"time"
)

func atMostChallenge() Challenge {
	return Challenge{
		Status: StatusActive, Metric: "teammate_distance", Target: 12,
		WindowType: WindowSession, WindowValue: "3", EvalType: EvalThreshold,
	}
}

// Une cible « au plus » est atteinte quand la moyenne de la fenêtre passe sous la cible.
func TestEvaluateThreshold_AuPlus_AtteinteSousLaCible(t *testing.T) {
	res := EvaluateThreshold(DefaultTuning(), atMostChallenge(),
		[]MatchSample{{MetricValue: 10}, {MetricValue: 12}, {MetricValue: 11}}, time.Now())
	if !res.StatusChanged || res.NewStatus != StatusCompleted || res.Reason != EvalReasonTargetReached {
		t.Fatalf("moyenne 11 sous la cible 12 : %+v", res)
	}
}

func TestEvaluateThreshold_AuPlus_AuDessusDeLaCibleContinue(t *testing.T) {
	res := EvaluateThreshold(DefaultTuning(), atMostChallenge(),
		[]MatchSample{{MetricValue: 20}, {MetricValue: 14}}, time.Now())
	if res.StatusChanged || res.Reason != EvalReasonProgress || res.NewValue != 17 {
		t.Fatalf("moyenne 17 au-dessus de la cible 12 : %+v", res)
	}
}

// Sans aucun match mesuré, la moyenne vaut zéro : elle ne doit pas tenir une cible « au plus ».
func TestEvaluateThreshold_AuPlus_SansMatchPasAtteinte(t *testing.T) {
	res := EvaluateThreshold(DefaultTuning(), atMostChallenge(), nil, time.Now())
	if res.StatusChanged || res.Reason != EvalReasonInsufficient {
		t.Fatalf("fenêtre vide : %+v", res)
	}
}

// À l'échéance, une fenêtre vide expire ; une moyenne sous la cible réussit.
func TestEvaluateThreshold_AuPlus_Echeance(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	c := atMostChallenge()
	c.ExpiresAt = &past
	if res := EvaluateThreshold(DefaultTuning(), c, nil, now); res.NewStatus != StatusExpired {
		t.Errorf("échéance sans match : %+v", res)
	}
	if res := EvaluateThreshold(DefaultTuning(), c, []MatchSample{{MetricValue: 9}}, now); res.NewStatus != StatusCompleted {
		t.Errorf("échéance sous la cible : %+v", res)
	}
	if res := EvaluateThreshold(DefaultTuning(), c, []MatchSample{{MetricValue: 30}}, now); res.NewStatus != StatusExpired {
		t.Errorf("échéance au-dessus de la cible : %+v", res)
	}
}
