//go:build integration

package prestige

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/prestige"
)

// Un objectif et un arc rangés sous le xuid reviennent au joueur ; les siens ne bougent pas ; un second passage
// ne reprend rien.
func TestOwnerRepair_Adopt(t *testing.T) {
	db := setupPrestigeDB(t, migration.TargetPlayer)
	ctx := context.Background()
	const xuid, slug, title = "2533274800000001", "Joueur", "halo_infinite"
	challenges, arcs := NewPrestigeChallengeRepo(db), NewPrestigeArcRepo(db)
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	for id, owner := range map[string]string{"ch_coach": xuid, "ch_user": slug} {
		if err := challenges.Create(ctx, prestige.Challenge{
			ID: id, UserID: owner, TitleSlug: title, Metric: "kda", Target: 1, WindowType: prestige.WindowSession,
			Cadence: prestige.CadenceDaily, EvalType: prestige.EvalThreshold, Mode: prestige.ModePilote,
			Status: prestige.StatusActive, CreatedAt: now,
		}); err != nil {
			t.Fatalf("Create %s: %v", id, err)
		}
	}
	if err := arcs.Create(ctx, prestige.Arc{ID: "arc_coach", UserID: xuid, TitleSlug: title, Title: "Arc", CreatedAt: now}); err != nil {
		t.Fatalf("Create arc: %v", err)
	}

	repair := NewOwnerRepair(db)
	if n, err := repair.Adopt(ctx, xuid, slug); err != nil || n != 2 {
		t.Fatalf("Adopt = %d, %v ; attendu 2 lignes reprises", n, err)
	}
	if list, err := challenges.List(ctx, prestige.ChallengeFilter{UserID: slug, TitleSlug: title}); err != nil || len(list) != 2 {
		t.Errorf("objectifs du joueur = %d, %v ; attendu 2", len(list), err)
	}
	if list, err := arcs.ListByUser(ctx, slug, title); err != nil || len(list) != 1 {
		t.Errorf("arcs du joueur = %d, %v ; attendu 1", len(list), err)
	}
	if n, err := repair.Adopt(ctx, xuid, slug); err != nil || n != 0 {
		t.Errorf("second passage = %d, %v ; attendu 0", n, err)
	}
	if n, err := repair.Adopt(ctx, "", slug); err != nil || n != 0 {
		t.Errorf("sans xuid = %d, %v ; attendu 0", n, err)
	}
}

// Un modèle fabriqué par le coach porte des ratios : il n'est jamais proposé au joueur.
func TestPrestigeTemplateRepo_Suggest_ExcludesCoachSynthesized(t *testing.T) {
	repo := NewPrestigeTemplateRepo(setupPrestigeDB(t, migration.TargetMetadata))
	ctx := context.Background()
	base := prestige.Template{
		TitleSlug: "halo_infinite", Metric: "damage_per_kill", WindowType: prestige.WindowLastNMatches, WindowValue: "10",
		Cadence: prestige.CadenceDaily, EvalType: prestige.EvalThreshold, HeroicTarget: 0.8,
	}
	coach, catalog := base, base
	coach.ID, coach.Source = "syn_1", prestige.TemplateSourceCoachSynthesized
	catalog.ID, catalog.Source = "tpl_1", "catalog"
	for _, tpl := range []prestige.Template{coach, catalog} {
		if err := repo.UpsertOne(ctx, tpl); err != nil {
			t.Fatalf("UpsertOne %s: %v", tpl.ID, err)
		}
	}
	got, err := repo.Suggest(ctx, "halo_infinite", nil, 10)
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	if len(got) != 1 || got[0].ID != "tpl_1" {
		t.Errorf("Suggest = %+v ; attendu le seul modèle du catalogue", got)
	}
}
