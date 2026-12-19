package wire

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

type countingAscension struct {
	calls    int
	profiles map[string]*domain.AscensionProfile
}

func (c *countingAscension) Profile(_ context.Context, slug, window string, _ time.Time) (*domain.AscensionProfile, error) {
	c.calls++
	return c.profiles[slug], nil
}

func (c *countingAscension) ProfileInScope(ctx context.Context, slug, window, _ string, now time.Time) (*domain.AscensionProfile, error) {
	return c.Profile(ctx, slug, window, now)
}

func pos(v float64) *float64 { return &v }

// Une lecture de profil par membre suivi, aucune pour un membre hors application ; un profil en
// construction n'est pas mesuré.
func TestSquadDimensionsProvider_OneProfileReadPerTrackedMember(t *testing.T) {
	asc := &countingAscension{profiles: map[string]*domain.AscensionProfile{
		"alice": {EnoughData: true, Dimensions: []domain.AscensionDimension{
			{Key: "shooting", Position: pos(70)}, {Key: "survival"}, // survival sans position
		}},
		"bob": {EnoughData: false},
	}}
	players := func() ([]domain.PlayerSummary, error) {
		return []domain.PlayerSummary{{XUID: "1", PlayerSlug: "alice"}, {XUID: "2", PlayerSlug: "bob"}}, nil
	}
	p := NewSquadDimensionsProvider(players, asc)
	got, err := p.MemberDimensions(context.Background(), []string{"1", "2", "3"}, "halo_infinite")
	if err != nil {
		t.Fatal(err)
	}
	if asc.calls != 2 {
		t.Errorf("lectures de profil = %d, want 2 (alice et bob ; l'ami hors application n'en coûte aucune)", asc.calls)
	}
	if len(got) != 1 || got["1"]["shooting"] != 70 {
		t.Errorf("dimensions = %v, want seule alice, Tir 70", got)
	}
	if _, ok := got["1"]["survival"]; ok {
		t.Error("une dimension sans position ne doit pas être servie mesurée")
	}
}
