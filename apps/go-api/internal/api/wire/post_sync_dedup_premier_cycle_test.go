//go:build integration

// post_sync_dedup_premier_cycle_test.go — premier cycle de synchronisation automatique qui émet les
// nouveautés d'un joueur dont la progression n'a jamais tourné : le plafond borne ce qui s'affiche,
// et les dédups (24 h pour les événements, 30 jours pour les nudges d'état) lisent aussi les lignes
// rangées sous la synthèse, si bien que le cycle suivant n'émet rien de nouveau.
//
// Tout est réel sauf le jeu de données : service de notifications, portée et plafond, dépôt DuckDB de
// shared_social avec son persister (transaction et CHECKPOINT), pipeline de progression, delta de palier.

package wire

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
)

// stateNudges : catégories soumises à la fenêtre de 30 jours (coach.DedupWindowFor).
var stateNudges = map[notifications.Category]bool{
	notifications.CategoryRecordNearMiss:    true,
	notifications.CategoryMilestoneNearMiss: true,
	notifications.CategoryLUSRTierApproach:  true,
	notifications.CategoryThresholdCrossed:  true,
	notifications.CategoryTrendConsolidate:  true,
}

type notifRows struct {
	all      []notifications.Notification
	shown    int // non lues, hors synthèse
	absorbed int // lues, hors synthèse
	digests  []notifications.Notification
}

func listNotifRows(t *testing.T, repo *duckdb.NotificationsRepo) notifRows {
	t.Helper()
	lr, err := repo.List(context.Background(), notifications.ListFilter{Limit: 500})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	r := notifRows{all: lr.Items}
	for _, n := range lr.Items {
		switch {
		case n.Category == notifications.CategorySyncDigest:
			r.digests = append(r.digests, n)
		case n.ReadAt != nil:
			r.absorbed++
		default:
			r.shown++
		}
	}
	return r
}

func TestNouveautes_PremierCycle_PlafondPuisDedupSurLesLignesRangees(t *testing.T) {
	env := setupProgressionEnv(t)
	ctx := context.Background()
	now := time.Now().UTC()
	seedMatches(t, env, now, 15)
	seedMilestoneCatalog(t, env)
	// Comme en production (ADR 0022) : écritures de shared_social par le persister.
	env.pdb.SocialPersister = persist.NewSharedSocialPersister(env.pdb.SharedSocial.SQLDb())
	repo := duckdb.NewNotificationsRepo(env.pdb)
	svc := notifications.NewService(repo)

	before := &PlayerSnapshot{SkillTierByPlaylist: map[string]string{"ranked-arena": "csr|Diamond|3"}}
	after := &PlayerSnapshot{SkillTierByPlaylist: map[string]string{"ranked-arena": "csr|Onyx|0"}}

	// cycle : la fin d'une synchronisation (delta de palier + progression) dans une portée.
	cycle := func(at time.Time) ProgressionResult {
		end := notifications.OpenSyncScope(ctx, svc, parcoursScope(testTitle, testGT))
		defer end(ctx)
		emitSkillTierDeltas(ctx, svc, testGT, before, after, PostSyncDeltaOptions{
			RecentSkillTiers: loadRecentSkillTierNotifs(ctx, env.pdb), Now: at, TitleSlug: testTitle,
		})
		res, err := EvaluateProgressionAfterSync(ctx, env.pdb, testTitle,
			BuildPlayerProgressionDeps(env.pdb, svc, noCampaignSamples{}), at)
		if err != nil {
			t.Fatalf("EvaluateProgressionAfterSync: %v", err)
		}
		return res
	}

	// Premier cycle : tout l'arriéré d'un coup, trois lignes affichées et une synthèse pour le reste.
	r1 := cycle(now)
	first := listNotifRows(t, repo)
	emitted := r1.AlertsEmitted + 1 // + le palier
	if emitted <= notifications.MaxNotificationsPerSync {
		t.Fatalf("le jeu de données doit dépasser le plafond pour l'éprouver : %d émission(s)", emitted)
	}
	if first.shown != notifications.MaxNotificationsPerSync || len(first.digests) != 1 ||
		first.absorbed != emitted-notifications.MaxNotificationsPerSync {
		t.Fatalf("premier cycle : affichées %d, rangées %d, synthèses %d pour %d émissions",
			first.shown, first.absorbed, len(first.digests), emitted)
	}
	var digestParams map[string]any
	if err := json.Unmarshal(first.digests[0].Params, &digestParams); err != nil {
		t.Fatalf("paramètres de la synthèse: %v", err)
	}
	if got, _ := digestParams["count"].(float64); int(got) != first.absorbed {
		t.Errorf("la synthèse annonce %v autres nouveautés, %d rangées", digestParams["count"], first.absorbed)
	}

	cats := map[notifications.Category]int{}
	for _, n := range first.all {
		cats[n.Category]++
	}
	t.Logf("premier cycle : %d émissions, affichées %d, rangées %d, par catégorie %v", emitted, first.shown, first.absorbed, cats)

	// Une heure plus tard, mêmes données : dédup 24 h (palier, événements) et 30 jours (nudges), y compris
	// sur les lignes rangées sous la synthèse. Rien de neuf, pas de nouvelle synthèse.
	r2 := cycle(now.Add(time.Hour))
	second := listNotifRows(t, repo)
	if r2.AlertsEmitted != 0 || len(second.all) != len(first.all) {
		t.Fatalf("second cycle : %d alerte(s) émise(s), %d ligne(s) au lieu de %d (déduplication en défaut)",
			r2.AlertsEmitted, len(second.all), len(first.all))
	}
	// Le nudge rangé sous la synthèse est régénéré par le coach : c'est la dédup qui le retient.
	if r2.AlertsDeduped == 0 {
		t.Errorf("second cycle : aucune alerte retenue par la dédup (générées %d) ; le cas n'est pas éprouvé",
			r2.AlertsGenerated)
	}

	// Vingt-cinq heures plus tard : les nudges d'état restent tenus par leur fenêtre de 30 jours.
	cycle(now.Add(25 * time.Hour))
	nudges := 0
	for _, n := range listNotifRows(t, repo).all {
		if stateNudges[n.Category] {
			nudges++
		}
	}
	firstNudges := 0
	for _, n := range first.all {
		if stateNudges[n.Category] {
			firstNudges++
		}
	}
	if nudges != firstNudges {
		t.Errorf("nudges d'état après 25 h : %d, attendu %d (fenêtre de 30 jours)", nudges, firstNudges)
	}
}
