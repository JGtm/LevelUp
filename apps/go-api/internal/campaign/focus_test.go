package campaign

import (
	"context"
	"errors"
	"testing"
	"time"
)

func startFor(t *testing.T, svc *Service, axis string, now time.Time) ImprovementCampaign {
	t.Helper()
	c, err := svc.StartCampaign(context.Background(), StartParams{
		UserID: "u1", TitleSlug: "halo", Axis: axis,
	}, now)
	if err != nil {
		t.Fatalf("start %s: %v", axis, err)
	}
	return c
}

// Démarrer un nouveau cap alors qu'un autre est en pause clôt l'ancien (abandonné) : aucune ligne en pause
// ne reste orpheline.
func TestStartCampaign_ClosesPausedCampaign(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: []float64{50, 52}})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	old := startFor(t, svc, "shooting", now)
	if err := svc.PauseCampaign(context.Background(), old.ID); err != nil {
		t.Fatal(err)
	}
	fresh := startFor(t, svc, "survival", now.Add(time.Hour))
	if got := repo.byID[old.ID]; got.Status != StatusAbandoned || got.EndedAt == nil {
		t.Errorf("ancien cap en pause = %q (fin %v), attendu abandonné avec une date de fin", got.Status, got.EndedAt)
	}
	open, _ := repo.ListOpen(context.Background(), "u1", "halo")
	if len(open) != 1 || open[0].ID != fresh.ID {
		t.Errorf("caps ouverts = %+v, attendu le nouveau seul", open)
	}
}

// Le cap du moment est la campagne active, ou à défaut la campagne en pause la plus récente.
func TestGetFocus_ActiveThenMostRecentPaused(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: []float64{50, 52}})
	ctx := context.Background()
	if _, err := svc.GetFocus(ctx, "u1", "halo"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("sans campagne : %v, attendu ErrNotFound", err)
	}
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	c := startFor(t, svc, "shooting", now)
	if got, err := svc.GetFocus(ctx, "u1", "halo"); err != nil || got.ID != c.ID || got.Status != StatusActive {
		t.Fatalf("cap actif : %+v (err %v)", got, err)
	}
	if err := svc.PauseCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.GetFocus(ctx, "u1", "halo"); err != nil || got.ID != c.ID || got.Status != StatusPaused {
		t.Fatalf("cap en pause : %+v (err %v)", got, err)
	}
	if err := svc.ResumeCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.GetFocus(ctx, "u1", "halo"); err != nil || got.Status != StatusActive {
		t.Fatalf("après reprise : %+v (err %v)", got, err)
	}
	if err := svc.CloseCampaign(ctx, c.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetFocus(ctx, "u1", "halo"); !errors.Is(err, ErrNotFound) {
		t.Errorf("campagne close : %v, attendu ErrNotFound", err)
	}
}
