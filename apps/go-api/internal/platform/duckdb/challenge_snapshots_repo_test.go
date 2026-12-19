package duckdb

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/migration"
)

func TestChallengeSnapshotsRepo_FinishedChallenges(t *testing.T) {
	ctx := context.Background()
	player := openBattlePassTestDB(t, "player.duckdb", migration.TargetPlayer)
	meta := openBattlePassTestDB(t, "metadata.duckdb", migration.TargetMetadata)

	now := time.Now().UTC().Truncate(time.Second)
	at := func(d time.Duration) time.Time { return now.Add(-d) }
	insert := func(snap time.Time, xuid, path, status string, xp int, title, locale, hash string) {
		t.Helper()
		if _, err := player.Exec(ctx, `
			INSERT INTO challenge_snapshots (snapshot_at, xuid, challenge_path, status, xp_reward, title, locale, state_hash)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, snap, xuid, path, status, xp, title, locale, hash); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	// c1 : vu actif, puis terminé (deux langues) ; puis revu terminé : une seule ligne, à la première capture terminée.
	insert(at(72*time.Hour), "x1", "c1", "Active", 100, "Abattre dix ennemis", "fr", "h1")
	insert(at(48*time.Hour), "x1", "c1", "Completed", 100, "Abattre dix ennemis", "fr", "h2")
	insert(at(48*time.Hour), "x1", "c1", "completed", 100, "Defeat ten enemies", "en", "h3")
	insert(at(24*time.Hour), "x1", "c1", "COMPLETED", 100, "Abattre dix ennemis", "fr", "h4")
	// c2 : toujours actif, absent. c3 : terminé trop tôt pour la fenêtre. c4 : un autre joueur.
	insert(at(24*time.Hour), "x1", "c2", "Active", 50, "En cours", "fr", "h5")
	insert(at(400*24*time.Hour), "x1", "c3", "Completed", 70, "Ancien", "fr", "h6")
	insert(at(24*time.Hour), "x2", "c4", "Completed", 90, "Autre joueur", "fr", "h7")
	// c5 : terminé hier, un seul titre en langue legacy.
	insert(at(12*time.Hour), "x1", "c5", "Completed", 30, "Sans langue", "", "h8")

	repo := NewChallengeSnapshotsRepo(&PlayerDB{Player: player, Metadata: meta, XUID: "x1"})
	got, err := repo.FinishedChallenges(ctx, at(365*24*time.Hour))
	if err != nil {
		t.Fatalf("FinishedChallenges: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d défis, want 2 (c5 et c1) : %+v", len(got), got)
	}
	if got[0].Path != "c5" || got[1].Path != "c1" {
		t.Fatalf("ordre = %s, %s ; want c5 puis c1 (du plus récent au plus ancien)", got[0].Path, got[1].Path)
	}
	c1 := got[1]
	if d := c1.FinishedAt.Sub(at(48 * time.Hour)).Abs(); d > time.Second {
		t.Errorf("FinishedAt = %v, want la première capture terminée (%v)", c1.FinishedAt, at(48*time.Hour))
	}
	if c1.XP != 100 || c1.Titles["fr"] != "Abattre dix ennemis" || c1.Titles["en"] != "Defeat ten enemies" {
		t.Errorf("c1 = %+v, want XP 100 et deux titres", c1)
	}
	if got[0].Titles[""] != "Sans langue" {
		t.Errorf("c5 = %+v, want le titre de la capture sans langue", got[0])
	}
}
