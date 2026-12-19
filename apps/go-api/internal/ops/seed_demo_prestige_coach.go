package ops

// seed_demo_prestige_coach.go : le suivi du coach de la démo. Le coach propose des objectifs ; la démo en
// garde l'historique (acceptés puis réussis ou non, ignorés, remplacés, en attente) et les jugements du
// filtre d'atteignabilité, pour que le suivi d'administration (entonnoir, filtre) ait de quoi compter.
// Écritures en INSERT pur sur la base joueur démo, fraîche et non partagée.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/prestige"
)

// demoCoachMeasures : mesures du profil citées par les propositions démo, tournant d'une ligne à l'autre.
var demoCoachMeasures = []string{
	playerdims.MeasureAccuracy, playerdims.MeasureFirstBloodBalance, playerdims.MeasureAssists,
	playerdims.MeasureDamagePerKill, playerdims.MeasureLifeDuration,
}

// demoCoachReachCounts : jugements du filtre d'atteignabilité rangés dans la télémétrie.
var demoCoachReachCounts = []struct {
	kind string
	n    int
}{
	{domain.CoachReachKept, 9}, {domain.CoachReachTooEasy, 4}, {domain.CoachReachTooHard, 3},
}

// demoStatusPending : état d une proposition en attente, sans date de résolution.
const demoStatusPending = "pending"

// demoOtherStatuses : issues des propositions qui ne viennent pas d un objectif du plan.
var demoOtherStatuses = []string{"dismissed", "dismissed", "dismissed", "superseded", "stale", demoStatusPending, demoStatusPending}

// demoCoachProposal est une ligne à écrire dans coach_proposal.
type demoCoachProposal struct {
	status, ref string
	created     time.Time
	resolved    *time.Time
}

// demoCoachProposals dérive les propositions des objectifs du plan (un objectif créé depuis le coach est
// une proposition acceptée, réussie ou non selon son état) et y ajoute les autres issues possibles.
func demoCoachProposals(plan demoPrestigePlan) []demoCoachProposal {
	out := make([]demoCoachProposal, 0, len(plan.Challenges)+len(demoOtherStatuses))
	for _, c := range plan.Challenges {
		created := c.CreatedAt.Add(-24 * time.Hour)
		resolved := c.CreatedAt
		out = append(out, demoCoachProposal{status: "accepted", ref: c.ID, created: created, resolved: &resolved})
	}
	for i, status := range demoOtherStatuses {
		created := plan.Anchor.Add(-time.Duration(2+i*3) * 24 * time.Hour)
		p := demoCoachProposal{status: status, created: created}
		if status != demoStatusPending {
			r := created.Add(36 * time.Hour)
			p.resolved = &r
		}
		out = append(out, p)
	}
	return out
}

// insertDemoCoachProposals écrit les propositions et les jugements du filtre d'atteignabilité. Retourne le
// nombre de propositions.
func insertDemoCoachProposals(ctx context.Context, db *sql.DB, plan demoPrestigePlan) (int, error) {
	proposals := demoCoachProposals(plan)
	for i, p := range proposals {
		measure := demoCoachMeasures[i%len(demoCoachMeasures)]
		params, err := json.Marshal(demoCoachReasonParams(plan, i, measure))
		if err != nil {
			return i, err
		}
		var expires any
		if p.status == demoStatusPending {
			expires = plan.Anchor.Add(7 * 24 * time.Hour)
		}
		var resolvedRef any
		if p.ref != "" {
			resolvedRef = p.ref
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO coach_proposal (id, user_id, title_slug, kind, template_id, suggested_tier, source_signal,
				source_metric, strength, origin, reason_params, status, created_at, expires_at, resolved_at, resolved_ref)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			fmt.Sprintf("demo-coach-%02d", i+1), plan.XUID, plan.TitleSlug, "challenge", demoCoachTemplateID(plan, i),
			string(prestige.TierNormal), "profile_to_improve", measure, 0.6+float64(i%4)/10, "coach", string(params), p.status,
			p.created, expires, p.resolved, resolvedRef); err != nil {
			return i, err
		}
	}
	n := 0
	for _, r := range demoCoachReachCounts {
		for j := 0; j < r.n; j++ {
			at := plan.Anchor.Add(-time.Duration(1+n) * 6 * time.Hour)
			if _, err := db.ExecContext(ctx, `
				INSERT INTO prestige_telemetry (id, user_id, challenge_id, event_type, palier, mode, cadence, eval_type, created_at)
				VALUES (?,?,?,?,?,?,?,?,?)`,
				fmt.Sprintf("demo-reach-%03d", n), plan.UserID, "", r.kind, string(prestige.TierNormal),
				string(prestige.ModeLibre), string(prestige.CadenceWeekly), string(prestige.EvalThreshold), at); err != nil {
				return len(proposals), err
			}
			n++
		}
	}
	return len(proposals), nil
}

// demoCoachTemplateID rend le modèle du catalogue sur lequel repose la proposition i : celui d'un objectif du
// plan (une proposition acceptée est l'origine de l'objectif créé), à défaut nil.
func demoCoachTemplateID(plan demoPrestigePlan, i int) any {
	if len(plan.Challenges) == 0 {
		return nil
	}
	if id := plan.Challenges[i%len(plan.Challenges)].TemplateID; id != "" {
		return id
	}
	return nil
}

// demoCoachReasonParams compose le motif stocké d'une proposition, comme le coach le fait à la génération :
// libellé dans chaque langue, mesure du profil (valeur, référence, position) et preuve de portée.
func demoCoachReasonParams(plan demoPrestigePlan, i int, measure string) map[string]any {
	label := "Objectif du coach"
	metric := measure
	if len(plan.Challenges) > 0 {
		c := plan.Challenges[i%len(plan.Challenges)]
		label, metric = c.Label, c.Metric
	}
	params := map[string]any{
		"metric":           metric,
		"signal_kind":      "profile_to_improve",
		"signal_metric":    metric,
		"measure_key":      measure,
		"measure_unit":     "fraction",
		"measure_value":    0.41 + float64(i%5)/100,
		"measure_position": 28.0 + float64(i%6),
		"measure_kind":     "level",
		"reach_hits":       5 + i%4,
		"reach_of":         20,
	}
	for _, l := range i18n.Locales() {
		params[i18n.ParamKey("label", l)] = label
	}
	return params
}
