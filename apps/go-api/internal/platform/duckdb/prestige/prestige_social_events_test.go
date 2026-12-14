//go:build integration

package prestige

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/prestige"
)

// TestPrestigeSocialRepo_ListEvents_BorneParJoueurTitreEtFenetre : premier lecteur du registre
// prestige_events. La lecture rend ce que chaque événement porte (source, identifiant de la source, points,
// palier, date), du plus récent au plus ancien, bornée par joueur, titre et date de début.
func TestPrestigeSocialRepo_ListEvents_BorneParJoueurTitreEtFenetre(t *testing.T) {
	db := setupPrestigeDB(t, migration.TargetSharedSocial)
	repo := NewPrestigeSocialRepo(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	emit := func(id, user, title, source, sourceID string, pp int, tier prestige.Tier, at time.Time) {
		t.Helper()
		if err := repo.EmitEvent(ctx, prestige.PrestigeEvent{
			ID: id, UserID: user, TitleSlug: title, SourceType: source, SourceID: sourceID,
			PPAmount: pp, Tier: tier, CreatedAt: at,
		}); err != nil {
			t.Fatalf("EmitEvent %s: %v", id, err)
		}
	}
	emit("pe-1", "u1", "halo_infinite", prestige.SourceChallenge, "ch-1", 50, prestige.TierHeroic, now.Add(-48*time.Hour))
	emit("pe-2", "u1", "halo_infinite", prestige.SourceArc, "arc-1", 25, "", now.Add(-24*time.Hour))
	emit("pe-3", "u1", "halo_infinite", prestige.SourceChallenge, "ch-old", 40, prestige.TierNormal, now.Add(-40*24*time.Hour))
	emit("pe-4", "u1", "halo_5", prestige.SourceChallenge, "ch-h5", 90, prestige.TierHeroic, now.Add(-time.Hour))
	emit("pe-5", "u2", "halo_infinite", prestige.SourceChallenge, "ch-u2", 60, prestige.TierHeroic, now.Add(-time.Hour))

	got, err := repo.ListEvents(ctx, "u1", "halo_infinite", now.Add(-7*24*time.Hour))
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("attendu 2 événements (fenêtre, joueur et titre), reçu %d: %+v", len(got), got)
	}
	if got[0].ID != "pe-2" || got[1].ID != "pe-1" {
		t.Errorf("ordre attendu du plus récent au plus ancien: %s, %s", got[0].ID, got[1].ID)
	}
	if got[0].SourceType != prestige.SourceArc || got[0].SourceID != "arc-1" || got[0].PPAmount != 25 || got[0].Tier != "" {
		t.Errorf("événement d'arc: %+v", got[0])
	}
	if got[1].SourceType != prestige.SourceChallenge || got[1].SourceID != "ch-1" || got[1].Tier != prestige.TierHeroic {
		t.Errorf("événement d'objectif: %+v", got[1])
	}
}

// TestPrestigeSocialRepo_EmitEventOnce_ConcurrentSingleWrite : deux appelants simultanés du même crédit
// (joueur, titre, source) n'écrivent qu'un événement et qu'un incrément du total.
func TestPrestigeSocialRepo_EmitEventOnce_ConcurrentSingleWrite(t *testing.T) {
	db := setupPrestigeDB(t, migration.TargetSharedSocial)
	repo := NewPrestigeSocialRepo(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	const callers = 6
	var wg sync.WaitGroup
	var written atomic.Int32
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := repo.EmitEventOnce(ctx, prestige.PrestigeEvent{
				ID: fmt.Sprintf("pe-%d", i), UserID: "u1", TitleSlug: "halo_infinite",
				SourceType: prestige.SourceSquadChallenge, SourceID: "sc-1", PPAmount: 90, Tier: prestige.TierHeroic, CreatedAt: now,
			})
			if err != nil {
				t.Errorf("EmitEventOnce: %v", err)
				return
			}
			if ok {
				written.Add(1)
			}
		}()
	}
	wg.Wait()

	if written.Load() != 1 {
		t.Fatalf("écritures = %d, want 1", written.Load())
	}
	events, err := repo.ListEvents(ctx, "u1", "halo_infinite", now.Add(-time.Hour))
	if err != nil || len(events) != 1 {
		t.Fatalf("événements = %d (err %v), want 1", len(events), err)
	}
	up, err := repo.GetUserPrestige(ctx, "u1", "halo_infinite")
	if err != nil || up.TotalPP != 90 {
		t.Fatalf("total = %d (err %v), want 90", up.TotalPP, err)
	}
	// Une autre source se crédite normalement.
	if ok, err := repo.EmitEventOnce(ctx, prestige.PrestigeEvent{
		ID: "pe-other", UserID: "u1", TitleSlug: "halo_infinite", SourceType: prestige.SourceSquadChallenge,
		SourceID: "sc-2", PPAmount: 10, CreatedAt: now,
	}); err != nil || !ok {
		t.Fatalf("autre source : ok=%v err=%v", ok, err)
	}
}

// TestPrestigeTelemetryRepo_LastReachJudgement : le dernier jugement rangé pour le joueur et le modèle, et
// seulement lui (un autre modèle, un autre joueur ou un autre type d'événement ne comptent pas).
func TestPrestigeTelemetryRepo_LastReachJudgement(t *testing.T) {
	db := setupPrestigeDB(t, migration.TargetPlayer)
	repo := NewPrestigeTelemetryRepo(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	if _, ok, err := repo.LastReachJudgement(ctx, "u1", "tpl-1"); err != nil || ok {
		t.Fatalf("avant tout jugement : ok=%v err=%v", ok, err)
	}
	emit := func(id, user, tpl, kind string, at time.Time) {
		t.Helper()
		if err := repo.Emit(ctx, prestige.PrestigeTelemetry{ID: id, UserID: user, ChallengeID: tpl, EventType: kind, CreatedAt: at}); err != nil {
			t.Fatalf("Emit %s: %v", id, err)
		}
	}
	emit("t1", "u1", "tpl-1", domain.CoachReachKept, now.Add(-2*time.Hour))
	emit("t2", "u1", "tpl-1", domain.CoachReachTooHard, now.Add(-time.Hour))
	emit("t3", "u1", "tpl-2", domain.CoachReachTooEasy, now)
	emit("t4", "u1", "tpl-1", "created", now)
	emit("t5", "u2", "tpl-1", domain.CoachReachTooEasy, now)

	kind, ok, err := repo.LastReachJudgement(ctx, "u1", "tpl-1")
	if err != nil || !ok || kind != domain.CoachReachTooHard {
		t.Fatalf("dernier jugement = %q ok=%v err=%v, attendu %q", kind, ok, err, domain.CoachReachTooHard)
	}
}
