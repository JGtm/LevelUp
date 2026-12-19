package duckdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"levelup/go-api/internal/campaign"
)

// campaign_repo.go — accès DuckDB pour ImprovementCampaign (V1 §4.5).
//
// Toutes les méthodes acceptent un context et utilisent timeout court.

// CampaignRepo implémente l'accès stats.duckdb pour les campagnes d'amélioration.
type CampaignRepo struct{ db PlayerReadHandle }

// NewCampaignRepo construit le repo depuis une connexion Player.
func NewCampaignRepo(db *DB) *CampaignRepo { return &CampaignRepo{db: NewPlayerReadHandle(db)} }

const campaignSelectColumns = `
	SELECT
		id, user_id, title_slug, axis, axis_kind, started_at, ended_at,
		status, playlist_group, snapshot_value, snapshot_sample,
		current_value_raw, current_value_lowess, matches_since_start,
		last_evaluated_at, mann_whitney_p, progression_confirmed,
		auto_closure_suggested, COALESCE(auto_closure_reason, '')
	FROM improvement_campaign`

// Insert persiste une nouvelle campagne, sous le verrou d'écriture de la base joueur. Échoue si l'ID existe déjà.
func (r *CampaignRepo) Insert(ctx context.Context, c campaign.ImprovementCampaign) error {
	ctx, release, err := r.acquireWriter(ctx, 5*time.Second)
	if err != nil {
		return fmt.Errorf("CampaignRepo.Insert: lease: %w", err)
	}
	defer release()
	_, err = r.db.ExecRecovered(ctx, `
		INSERT INTO improvement_campaign (
			id, user_id, title_slug, axis, axis_kind, started_at,
			status, playlist_group, snapshot_value, snapshot_sample,
			matches_since_start, progression_confirmed, auto_closure_suggested
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		c.ID, c.UserID, c.TitleSlug, c.Axis, string(c.AxisKind), c.StartedAt,
		string(c.Status), c.PlaylistGroup, c.SnapshotValue, c.SnapshotSample,
		c.MatchesSinceStart, c.ProgressionConfirmed, c.AutoClosureSuggested,
	)
	return err
}

// GetByID lit une campagne par ID.
func (r *CampaignRepo) GetByID(ctx context.Context, id string) (campaign.ImprovementCampaign, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := r.db.QueryRowRecovered(ctx, campaignSelectColumns+" WHERE id = ?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return campaign.ImprovementCampaign{}, campaign.ErrNotFound
	}
	if err != nil {
		return campaign.ImprovementCampaign{}, err
	}
	defer rows.Close()
	return scanCampaign(rows)
}

// GetActive retourne la campagne active du joueur (1 max attendue par titre).
// Retourne ErrNotFound si aucune campagne active.
func (r *CampaignRepo) GetActive(ctx context.Context, userID, titleSlug string) (campaign.ImprovementCampaign, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := r.db.QueryRowRecovered(ctx, campaignSelectColumns+`
		WHERE user_id = ? AND title_slug = ? AND status = 'active'
		ORDER BY started_at DESC LIMIT 1
	`, userID, titleSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return campaign.ImprovementCampaign{}, campaign.ErrNotFound
	}
	if err != nil {
		return campaign.ImprovementCampaign{}, err
	}
	defer rows.Close()
	return scanCampaign(rows)
}

// ListEnded liste les campagnes closes (completed/abandoned) du joueur sur un
// titre, les plus récentes d'abord. Scopé user_id + title_slug ; tri par
// ended_at desc (NULLS LAST par sécurité — une campagne close a normalement un
// ended_at renseigné).
func (r *CampaignRepo) ListEnded(ctx context.Context, userID, titleSlug string) ([]campaign.ImprovementCampaign, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.QueryRecovered(ctx, campaignSelectColumns+`
		WHERE user_id = ? AND title_slug = ?
		  AND status IN ('completed', 'abandoned')
		ORDER BY ended_at DESC NULLS LAST, started_at DESC
	`, userID, titleSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []campaign.ImprovementCampaign
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateStatus change le status (+ ended_at si terminé), sous le verrou d'écriture de la base joueur.
func (r *CampaignRepo) UpdateStatus(ctx context.Context, id string, status campaign.CampaignStatus, endedAt *time.Time) error {
	ctx, release, err := r.acquireWriter(ctx, 3*time.Second)
	if err != nil {
		return fmt.Errorf("CampaignRepo.UpdateStatus: lease: %w", err)
	}
	defer release()
	_, err = r.db.ExecRecovered(ctx, `
		UPDATE improvement_campaign
		SET status = ?, ended_at = ?
		WHERE id = ?
	`, string(status), endedAt, id)
	return err
}

// UpdateEvaluation persiste l'état recalculé après EvaluateCampaign.
func (r *CampaignRepo) UpdateEvaluation(ctx context.Context, id string, eval campaign.Evaluation) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := r.db.ExecRecovered(ctx, `
		UPDATE improvement_campaign
		SET current_value_raw = ?, current_value_lowess = ?,
		    matches_since_start = ?, last_evaluated_at = ?,
		    mann_whitney_p = ?, progression_confirmed = ?,
		    auto_closure_suggested = ?, auto_closure_reason = ?
		WHERE id = ?
	`,
		eval.CurrentRaw, eval.CurrentLOWESS,
		eval.MatchesSinceStart, eval.EvaluatedAt,
		eval.MannWhitneyP, eval.ProgressionConfirmed,
		eval.AutoClosureSuggested, eval.AutoClosureReason,
		id,
	)
	return err
}

// scanCampaign convertit une ligne en ImprovementCampaign. Helper interne.
func scanCampaign(row RowScanner) (campaign.ImprovementCampaign, error) {
	var c campaign.ImprovementCampaign
	var (
		axisKind, status               string
		endedAt, lastEvaluatedAt       sql.NullTime
		currentRaw, currentLOWESS, mwp sql.NullFloat64
		autoReason                     string
	)
	err := row.Scan(
		&c.ID, &c.UserID, &c.TitleSlug, &c.Axis, &axisKind, &c.StartedAt, &endedAt,
		&status, &c.PlaylistGroup, &c.SnapshotValue, &c.SnapshotSample,
		&currentRaw, &currentLOWESS, &c.MatchesSinceStart,
		&lastEvaluatedAt, &mwp, &c.ProgressionConfirmed,
		&c.AutoClosureSuggested, &autoReason,
	)
	if err != nil {
		return c, err
	}
	c.AxisKind = campaign.AxisKind(axisKind)
	c.Status = campaign.CampaignStatus(status)
	if endedAt.Valid {
		t := endedAt.Time
		c.EndedAt = &t
	}
	if lastEvaluatedAt.Valid {
		t := lastEvaluatedAt.Time
		c.LastEvaluatedAt = &t
	}
	if currentRaw.Valid {
		v := currentRaw.Float64
		c.CurrentValueRaw = &v
	}
	if currentLOWESS.Valid {
		v := currentLOWESS.Float64
		c.CurrentValueLOWESS = &v
	}
	if mwp.Valid {
		v := mwp.Float64
		c.MannWhitneyP = &v
	}
	c.AutoClosureReason = strings.TrimSpace(autoReason)
	return c, nil
}
