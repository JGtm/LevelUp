//go:build integration

package duckdb

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

// Le suivi lit les états réellement rangés : une base temporaire migrée, jamais data/.
func TestCollectCoachTracking_EtatsSuccesEtFiltre(t *testing.T) {
	pdb := newFreshMigratedPlayerDB(t)
	db := pdb.Player.SQLDb()
	now := time.Now().UTC()
	old := now.AddDate(0, 0, -200)

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("seed: %v\n%s", err, q)
		}
	}
	prop := func(id, kind, status, signal, params, ref string, at time.Time) {
		exec(`INSERT INTO coach_proposal (id, user_id, title_slug, kind, source_signal, origin, status, created_at, reason_params, resolved_ref)
		      VALUES (?, 'x1', 'halo_infinite', ?, ?, 'profile', ?, ?, ?, ?)`, id, kind, signal, status, at, params, ref)
	}
	chal := func(id, arc, status string) {
		exec(`INSERT INTO challenge (id, user_id, title_slug, arc_id, metric, target, window_type, status)
		      VALUES (?, 'x1', 'halo_infinite', NULLIF(?, ''), 'kda', 1, 'last_n_matches', ?)`, id, arc, status)
	}
	prop("p1", "challenge", "accepted", "profile", `{"measure_key":"mvp_share"}`, "c1", now)
	prop("p2", "challenge", "accepted", "profile", `{"measure_key":"mvp_share"}`, "c2", now)
	prop("p3", "challenge", "dismissed", "profile", `{"measure_key":"mvp_share"}`, "", now)
	prop("p4", "challenge", "stale", "lowess_soft_negative", ``, "", now)
	prop("p5", "arc", "accepted", "lowess_soft_negative", ``, "arc1", now)
	prop("p6", "challenge", "pending", "lowess_soft_negative", ``, "", now)
	prop("p7", "challenge", "dismissed", "lowess_soft_negative", ``, "", old) // hors période
	chal("c1", "", "completed")
	chal("c2", "", "active")
	chal("a1", "arc1", "completed")
	chal("a2", "arc1", "active") // une étape non terminée : l'arc n'a pas réussi

	for i, ev := range []string{domain.CoachReachKept, domain.CoachReachKept, domain.CoachReachTooHard, domain.CoachReachTooEasy} {
		exec(`INSERT INTO prestige_telemetry (id, user_id, event_type, created_at) VALUES (?, 'x1', ?, ?)`,
			string(rune('a'+i)), ev, now)
	}
	exec(`INSERT INTO prestige_telemetry (id, user_id, event_type, created_at) VALUES ('old', 'x1', ?, ?)`, domain.CoachReachTooHard, old)

	got, err := CollectCoachTracking(context.Background(), db, "halo_infinite", now.AddDate(0, 0, -90))
	if err != nil {
		t.Fatal(err)
	}
	f := got.Funnel
	want := domain.CoachFunnel{Proposed: 6, Accepted: 3, Ignored: 1, Expired: 1, Pending: 1, Succeeded: 1}
	if f != want {
		t.Fatalf("entonnoir = %+v, attendu %+v", f, want)
	}
	m := got.ByMeasure[domain.CoachMeasureKey{Kind: domain.CoachTrackingKindMeasure, Key: "mvp_share"}]
	if m.Proposed != 3 || m.Accepted != 2 || m.Ignored != 1 || m.Succeeded != 1 {
		t.Fatalf("mvp_share = %+v", m)
	}
	if s := got.ByMeasure[domain.CoachMeasureKey{Kind: domain.CoachTrackingKindSignal, Key: "lowess_soft_negative"}]; s.Proposed != 3 || s.Succeeded != 0 {
		t.Fatalf("signal weakness = %+v", s)
	}
	if got.ReachFilter != (domain.CoachReachFilter{Candidates: 4, Kept: 2, TooEasy: 1, TooHard: 1}) {
		t.Fatalf("filtre = %+v", got.ReachFilter)
	}
}

func TestMergeCoachTracking_Additionne(t *testing.T) {
	a := domain.NewCoachTrackingCounts()
	tallyCoachProposal(&a, coachStatusAccepted, domain.CoachMeasureKey{Kind: "measure", Key: "k"}, true)
	b := domain.NewCoachTrackingCounts()
	tallyCoachProposal(&b, coachStatusDismissed, domain.CoachMeasureKey{Kind: "measure", Key: "k"}, false)
	m := domain.MergeCoachTracking(a, b)
	if m.Funnel.Proposed != 2 || m.Funnel.Succeeded != 1 || m.ByMeasure[domain.CoachMeasureKey{Kind: "measure", Key: "k"}].Ignored != 1 {
		t.Fatalf("fusion = %+v", m)
	}
}
