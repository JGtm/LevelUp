package duckdb

// coach_tracking_collect.go — le comptage du suivi des propositions du coach sur UNE base joueur (stats.duckdb),
// lecture seule : états des propositions de la période, succès des objectifs créés, et jugements du filtre
// d'atteignabilité rangés dans la télémétrie Prestige (INSERT seul, domain.CoachReach…). Le serveur
// d'administration et l'outil prestige-tuning-analyze appellent cette seule fonction et fusionnent par
// domain.MergeCoachTracking : un comptage, pas deux.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"levelup/go-api/internal/domain"
)

// États enregistrés d'une proposition (coachadvisor.ProposalStatus ; recopiés ici faute d'import de
// progression depuis le stockage, la valeur étant celle de la colonne).
const (
	coachStatusPending    = "pending"
	coachStatusAccepted   = "accepted"
	coachStatusDismissed  = "dismissed"
	coachStatusSuperseded = "superseded"
	coachStatusObsoleted  = "obsoleted"
	coachStatusStale      = "stale"
)

// coachProposalsQuery : une ligne par proposition créée depuis `since` pour le titre ; `succeeded` vaut 1
// pour une proposition acceptée dont l'objectif est terminé (un arc : toutes ses étapes, au moins une).
const coachProposalsQuery = `
	SELECT p.status, p.source_signal, COALESCE(p.reason_params, ''),
	       CASE WHEN p.status = 'accepted' THEN
	         CASE WHEN p.kind = 'arc'
	           THEN (SELECT COALESCE(MIN(CASE WHEN c.status = 'completed' THEN 1 ELSE 0 END), 0)
	                 FROM challenge c WHERE c.arc_id = p.resolved_ref)
	           ELSE (SELECT COALESCE(MAX(CASE WHEN c.status = 'completed' THEN 1 ELSE 0 END), 0)
	                 FROM challenge c WHERE c.id = p.resolved_ref)
	         END
	       ELSE 0 END AS succeeded
	FROM coach_proposal p
	WHERE p.title_slug = ? AND p.created_at >= ?`

// coachReachQuery : les jugements du filtre d'atteignabilité depuis `since`, par type d'événement.
const coachReachQuery = `
	SELECT event_type, COUNT(*) FROM prestige_telemetry
	WHERE event_type IN (?, ?, ?) AND created_at >= ?
	GROUP BY event_type`

// CollectCoachTracking compte le suivi des propositions du coach d'un joueur pour un titre depuis `since`.
// Une base sans la table des propositions ou la télémétrie rend l'erreur de la requête : l'appelant la
// journalise et ignore le joueur.
func CollectCoachTracking(ctx context.Context, db *sql.DB, titleSlug string, since time.Time) (domain.CoachTrackingCounts, error) {
	out := domain.NewCoachTrackingCounts()
	rows, err := db.QueryContext(ctx, coachProposalsQuery, titleSlug, since.UTC())
	if err != nil {
		return out, fmt.Errorf("suivi du coach, propositions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			status, signal, params string
			succeeded              int
		)
		if err := rows.Scan(&status, &signal, &params, &succeeded); err != nil {
			return out, fmt.Errorf("suivi du coach, propositions, scan: %w", err)
		}
		tallyCoachProposal(&out, status, coachRowKey(signal, params), succeeded > 0)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	reach, err := collectCoachReach(ctx, db, since)
	if err != nil {
		return out, err
	}
	out.ReachFilter = reach
	return out, nil
}

// coachRowKey choisit la ligne par mesure d'une proposition : la mesure du profil rangée dans son motif, sinon
// le signal d'origine.
func coachRowKey(signal, reasonParams string) domain.CoachMeasureKey {
	var raw struct {
		MeasureKey string `json:"measure_key"`
	}
	if reasonParams != "" && json.Unmarshal([]byte(reasonParams), &raw) == nil && raw.MeasureKey != "" {
		return domain.CoachMeasureKey{Kind: domain.CoachTrackingKindMeasure, Key: raw.MeasureKey}
	}
	return domain.CoachMeasureKey{Kind: domain.CoachTrackingKindSignal, Key: signal}
}

func tallyCoachProposal(c *domain.CoachTrackingCounts, status string, key domain.CoachMeasureKey, succeeded bool) {
	row := c.ByMeasure[key]
	row.Key, row.Kind = key.Key, key.Kind
	c.Funnel.Proposed++
	row.Proposed++
	switch status {
	case coachStatusPending:
		c.Funnel.Pending++
	case coachStatusAccepted:
		c.Funnel.Accepted++
		row.Accepted++
		if succeeded {
			c.Funnel.Succeeded++
			row.Succeeded++
		}
	case coachStatusDismissed:
		c.Funnel.Ignored++
		row.Ignored++
	case coachStatusStale:
		c.Funnel.Expired++
	case coachStatusSuperseded:
		c.Funnel.Superseded++
	case coachStatusObsoleted:
		c.Funnel.Obsoleted++
	}
	c.ByMeasure[key] = row
}

func collectCoachReach(ctx context.Context, db *sql.DB, since time.Time) (domain.CoachReachFilter, error) {
	var out domain.CoachReachFilter
	rows, err := db.QueryContext(ctx, coachReachQuery,
		domain.CoachReachKept, domain.CoachReachTooEasy, domain.CoachReachTooHard, since.UTC())
	if err != nil {
		return out, fmt.Errorf("suivi du coach, filtre d'atteignabilité: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			kind string
			n    int
		)
		if err := rows.Scan(&kind, &n); err != nil {
			return out, fmt.Errorf("suivi du coach, filtre d'atteignabilité, scan: %w", err)
		}
		switch kind {
		case domain.CoachReachKept:
			out.Kept = n
		case domain.CoachReachTooEasy:
			out.TooEasy = n
		case domain.CoachReachTooHard:
			out.TooHard = n
		}
		out.Candidates += n
	}
	return out, rows.Err()
}
