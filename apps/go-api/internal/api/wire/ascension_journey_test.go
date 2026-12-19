package wire

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
)

func TestTierGainOf_LitLesParametresDeLaNotification(t *testing.T) {
	at := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	params, _ := json.Marshal(map[string]any{
		"playlist_group": "ranked", "rating_type": "csr", "tier": "Platinum", "sub_tier": 3,
	})
	gain, ok := tierGainOf(context.Background(), notifications.Notification{ID: 42, CreatedAt: at, Params: params})
	if !ok {
		t.Fatal("notification lisible attendue")
	}
	if gain.ID != "42" || gain.Tier != "Platinum" || gain.SubTier != 3 || gain.RatingType != "csr" ||
		gain.PlaylistGroup != "ranked" || !gain.At.Equal(at) {
		t.Errorf("gain: %+v", gain)
	}
}

func TestTierGainOf_ParametresIllisiblesOuSansPalierSontEcartes(t *testing.T) {
	for name, params := range map[string]json.RawMessage{
		"vide":      nil,
		"illisible": json.RawMessage(`{"tier":`),
		"sans tier": json.RawMessage(`{"sub_tier":2}`),
	} {
		if _, ok := tierGainOf(context.Background(), notifications.Notification{ID: 1, Params: params}); ok {
			t.Errorf("%s: la notification ne doit pas entrer au parcours", name)
		}
	}
}

func TestFinishOf_DatePropreAChaqueStatut(t *testing.T) {
	d := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		c      prestige.Challenge
		status string
	}{
		{prestige.Challenge{Status: prestige.StatusCompleted, CompletedAt: &d}, port.JourneyObjectiveCompleted},
		{prestige.Challenge{Status: prestige.StatusExpired, ExpiredAt: &d}, port.JourneyObjectiveExpired},
		{prestige.Challenge{Status: prestige.StatusAbandoned, AbandonedAt: &d}, port.JourneyObjectiveAbandoned},
	}
	for _, tc := range cases {
		at, status := finishOf(tc.c)
		if at == nil || !at.Equal(d) || status != tc.status {
			t.Errorf("%s: %v %q", tc.c.Status, at, status)
		}
	}
	if at, _ := finishOf(prestige.Challenge{Status: prestige.StatusCompleted}); at != nil {
		t.Error("un objectif réussi sans date n'a pas de date de fin")
	}
	if at, status := finishOf(prestige.Challenge{Status: prestige.StatusActive}); at != nil || status != "" {
		t.Error("un objectif actif n'est pas terminé")
	}
}

func TestTrackedSlugsByGamertag_ExclutSoiAuthOnlyEtSansGamertag(t *testing.T) {
	got := trackedSlugsByGamertag([]domain.PlayerSummary{
		{PlayerSlug: "jg", Gamertag: "JGtm"},
		{PlayerSlug: "ami", Gamertag: "Ami Un"},
		{PlayerSlug: "tok", Gamertag: "Jetons", AuthOnly: true},
		{PlayerSlug: "nogt"},
	}, "jg")
	if len(got) != 1 || got["ami un"] != "ami" {
		t.Errorf("profils suivis: %v", got)
	}
}
