package profilerepo

import (
	"context"
	"testing"
)

func TestRankedPlaylistCSR_PlaylistClasseeLaPlusJouee(t *testing.T) {
	pdb := dimsEnv(t)
	ctx := context.Background()
	for _, m := range []struct {
		id, playlist string
		ranked       bool
	}{
		{"m1", "pl-a", true}, {"m2", "pl-a", true}, {"m3", "pl-b", true},
		{"m4", "pl-c", false}, {"m5", "pl-c", false}, {"m6", "pl-c", false}, // la plus jouée, mais pas classée
	} {
		dimsSeedMatch(t, pdb, m.id, 1)
		filmExec(t, pdb, `UPDATE match_registry SET playlist_id = ? WHERE match_id = ?`, m.playlist, m.id)
		if m.ranked {
			if _, err := pdb.Player.Exec(ctx, `INSERT INTO match_skill_rank (match_id, rating_type, rating_value, tier, sub_tier, start_time)
				VALUES (?, 'CSR', 1000, 'Platinum', 2, '2026-05-17 12:00:00')`, m.id); err != nil {
				t.Fatalf("msr %s: %v", m.id, err)
			}
		}
	}
	snap := `INSERT INTO player_csr_snapshots (playlist_id, playlist_name, season_id, current_value, current_tier, current_sub_tier, written_at)
		VALUES (?, 'Ranked Arena', 'CsrSeason1-1', ?, ?, ?, ?)`
	for _, s := range []struct {
		pl      string
		value   float64
		tier    string
		sub     int
		written string
	}{
		{"pl-a", 700, "Gold", 3, "2026-05-01 10:00:00"}, // périmé
		{"pl-a", 760, "Gold", 4, "2026-05-10 10:00:00"},
		{"pl-b", 1300, "Diamond", 2, "2026-05-10 10:00:00"},
	} {
		if _, err := pdb.Player.Exec(ctx, snap, s.pl, s.value, s.tier, s.sub, s.written); err != nil {
			t.Fatalf("snapshot: %v", err)
		}
	}

	got, err := New(pdb).RankedPlaylistCSR(ctx, []string{"m1", "m2", "m3", "m4", "m5", "m6"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Matches != 2 || got.Value != 760 || got.Tier != "Gold" || got.SubTier != 4 || got.PlaylistName != "Ranked Arena" {
		t.Fatalf("CSR = %+v, attendu la playlist pl-a (2 matchs classés), dernier instantané Or 4 à 760", got)
	}

	none, err := New(pdb).RankedPlaylistCSR(ctx, []string{"m4", "m5"})
	if err != nil || none != nil {
		t.Fatalf("sans match classé : %+v, %v", none, err)
	}
}
