//go:build integration

// Package duckdb — campaign_repo_test.go : tests de CampaignRepo.
package duckdb

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/campaign"
)

// TestCampaignRepo_ListEnded vérifie le filtre closes (completed/abandoned),
// le scope user_id+title_slug et le tri ended_at desc.
func TestCampaignRepo_ListEnded(t *testing.T) {
	pdb := newTestPlayerDB(t)
	ctx := context.Background()
	if _, err := pdb.Player.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS improvement_campaign (
			id VARCHAR PRIMARY KEY, user_id VARCHAR NOT NULL, title_slug VARCHAR NOT NULL,
			axis VARCHAR NOT NULL, axis_kind VARCHAR NOT NULL,
			started_at TIMESTAMP NOT NULL, ended_at TIMESTAMP,
			status VARCHAR NOT NULL DEFAULT 'active', playlist_group VARCHAR NOT NULL DEFAULT 'all',
			snapshot_value DOUBLE NOT NULL, snapshot_sample INTEGER NOT NULL DEFAULT 0,
			current_value_raw DOUBLE, current_value_lowess DOUBLE,
			matches_since_start INTEGER NOT NULL DEFAULT 0, last_evaluated_at TIMESTAMP,
			mann_whitney_p DOUBLE, progression_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
			auto_closure_suggested BOOLEAN NOT NULL DEFAULT FALSE, auto_closure_reason VARCHAR
		)`); err != nil {
		t.Fatalf("create improvement_campaign: %v", err)
	}

	repo := NewCampaignRepo(pdb.Player)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mk := func(id, title string, snap float64) campaign.ImprovementCampaign {
		return campaign.ImprovementCampaign{
			ID: id, UserID: "u1", TitleSlug: title, Axis: "shooting",
			AxisKind: campaign.AxisKindDimension, StartedAt: base, Status: campaign.StatusActive,
			PlaylistGroup: "all", SnapshotValue: snap,
		}
	}
	seed := []campaign.ImprovementCampaign{
		mk("c_completed_old", "halo_infinite", 1.0),
		mk("c_abandoned_new", "halo_infinite", 2.0),
		mk("c_active", "halo_infinite", 3.0),
		mk("c_other_title", "halo_5", 4.0),
	}
	for _, c := range seed {
		if err := repo.Insert(ctx, c); err != nil {
			t.Fatalf("insert %s: %v", c.ID, err)
		}
	}
	t1 := base.AddDate(0, 0, 10)
	t2 := base.AddDate(0, 0, 20) // plus récent
	if err := repo.UpdateStatus(ctx, "c_completed_old", campaign.StatusCompleted, &t1); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, "c_abandoned_new", campaign.StatusAbandoned, &t2); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, "c_other_title", campaign.StatusCompleted, &t2); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ListEnded(ctx, "u1", "halo_infinite")
	if err != nil {
		t.Fatalf("ListEnded: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("attendu 2 campagnes closes (scope halo_infinite), obtenu %d : %+v", len(got), got)
	}
	// Tri ended_at desc : l'abandonnée (t2) avant la complétée (t1).
	if got[0].ID != "c_abandoned_new" || got[1].ID != "c_completed_old" {
		t.Errorf("ordre attendu [c_abandoned_new, c_completed_old], obtenu [%s, %s]", got[0].ID, got[1].ID)
	}
}
