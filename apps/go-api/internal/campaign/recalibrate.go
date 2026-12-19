package campaign

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// recalibrate.go — le démarrage rend les campagnes en cours cohérentes avec la mesure courante des
// dimensions : les caps d'une ancienne version (axes d'un radar abandonné) sont clos, et le départ des caps
// sur une dimension est recalé quand la mesure a changé.

// MeasureRev est la révision de la mesure d'une dimension (échantillons par match de
// SampleProvider.LoadAxisSamples). Contrat : toute modification de cette mesure (catalogue des mesures,
// calcul de la position par match) change la constante dans le MÊME commit. Un joueur dont la révision
// rangée (SyncMetaMeasureRev) diffère voit, au premier démarrage qui suit, les caps d'une ancienne version
// clos et le départ de ses caps en cours recalé avec la mesure courante (Service.ApplyMeasureRev) : sans
// quoi le départ et le suivi ne seraient plus comparables. La révision détecte un changement de valeur, pas
// de logique : changer de mesure sans changer la constante ne recale rien.
const MeasureRev = "dimensions-2026-12-14"

// SyncMetaMeasureRev est la clé de `sync_meta` qui porte, par joueur, la dernière valeur de MeasureRev dont
// l'application a réussi.
const SyncMetaMeasureRev = "campaign_measure_rev"

// MeasureStart est le nouveau point de départ d'une campagne en cours (Repo.RestartMeasure).
type MeasureStart struct {
	SnapshotValue     float64
	SnapshotSample    int
	MatchesSinceStart int
}

// RevisionStore range la révision de mesure d'un joueur (sync_meta de sa base).
type RevisionStore interface {
	// Stored rend la révision rangée, "" si aucune.
	Stored(ctx context.Context) (string, error)
	// Store range la révision, sous le verrou d'écriture de la base du joueur.
	Store(ctx context.Context, rev string) error
}

// ApplyMeasureRev met les campagnes en cours du joueur d'accord avec la mesure courante quand la
// révision rangée diffère de MeasureRev, puis range la révision ; rend le nombre de campagnes touchées
// (closes ou recalées). Une révision à jour ne touche à rien.
//
// La révision n'est rangée qu'après le succès de TOUTES les campagnes : un échec laisse l'ancienne valeur et
// le prochain démarrage retente (idempotent : une campagne déjà close ne l'est plus à relire, une campagne
// déjà recalée l'est à l'identique, son évaluation repart à vide).
func (s *Service) ApplyMeasureRev(
	ctx context.Context, store RevisionStore, userID, titleSlug string, now time.Time,
) (int, error) {
	stored, err := store.Stored(ctx)
	if err != nil {
		return 0, fmt.Errorf("campaign: lecture de la révision de mesure: %w", err)
	}
	if stored == MeasureRev {
		return 0, nil
	}
	n, err := s.alignOpenCampaigns(ctx, userID, titleSlug, now)
	if err != nil {
		return n, err
	}
	if err := store.Store(ctx, MeasureRev); err != nil {
		return n, fmt.Errorf("campaign: rangement de la révision de mesure: %w", err)
	}
	return n, nil
}

// alignOpenCampaigns clôt (abandonne) chaque campagne en cours (active ou paused) d'une ancienne version et
// recale le départ de chaque campagne en cours sur une dimension ; les campagnes closes ne bougent pas. Un
// échec est journalisé et n'arrête pas les autres campagnes ; l'erreur rendue les rassemble.
func (s *Service) alignOpenCampaigns(
	ctx context.Context, userID, titleSlug string, now time.Time,
) (int, error) {
	open, err := s.repo.ListOpen(ctx, userID, titleSlug)
	if err != nil {
		return 0, fmt.Errorf("campaign: liste des campagnes en cours: %w", err)
	}
	var errs []error
	touched := 0
	for _, c := range open {
		var err error
		if c.IsLegacy() {
			err = s.retireLegacy(ctx, c, now)
		} else {
			err = s.recalibrateStart(ctx, c, now)
		}
		if err != nil {
			slog.ErrorContext(ctx, "campaign: mise en accord avec la mesure échouée",
				"campaign_id", c.ID, "user_id", c.UserID, "title_slug", c.TitleSlug, "axis", c.Axis, "err", err)
			errs = append(errs, fmt.Errorf("campagne %s: %w", c.ID, err))
			continue
		}
		touched++
	}
	return touched, errors.Join(errs...)
}

// retireLegacy abandonne un cap d'une ancienne version : son axe n'est plus une dimension du profil et sa
// valeur de départ n'est pas sur l'échelle des dimensions. Il reste à l'historique, clos.
func (s *Service) retireLegacy(ctx context.Context, c ImprovementCampaign, now time.Time) error {
	if err := s.repo.UpdateStatus(ctx, c.ID, StatusAbandoned, &now); err != nil {
		return fmt.Errorf("clôture: %w", err)
	}
	slog.InfoContext(ctx, "campaign: cap d'une ancienne version clos",
		"campaign_id", c.ID, "user_id", c.UserID, "title_slug", c.TitleSlug, "axis", c.Axis, "axis_kind", c.AxisKind)
	return nil
}

// recalibrateStart recalcule le départ de `c` sur la fenêtre de son démarrage (loadStartSamples, comme
// StartCampaign), recompte les matchs depuis le départ comme l'évaluation et remet l'évaluation à vide :
// la valeur courante, le test de progression et la suggestion de clôture se recalculent à la prochaine
// évaluation, sur la mesure courante. Une fenêtre sans aucun match mesuré donne un départ non mesuré
// (SnapshotSample = 0, cf. ImprovementCampaign.StartMeasured) : écrit tel quel, jamais présenté comme un 0.
func (s *Service) recalibrateStart(ctx context.Context, c ImprovementCampaign, now time.Time) error {
	samples, err := s.loadStartSamples(ctx, c.startParams(), c.StartedAt)
	if err != nil {
		return fmt.Errorf("échantillons de départ: %w", err)
	}
	post, err := s.samples.LoadAxisSamples(ctx, c.UserID, c.TitleSlug, c.Axis, c.PlaylistGroup, c.StartedAt, now)
	if err != nil {
		return fmt.Errorf("échantillons depuis le départ: %w", err)
	}
	start := MeasureStart{SnapshotValue: mean(samples), SnapshotSample: len(samples), MatchesSinceStart: len(post)}
	if err := s.repo.RestartMeasure(ctx, c.ID, start); err != nil {
		return fmt.Errorf("écriture: %w", err)
	}
	slog.InfoContext(ctx, "campaign: départ recalé sur la mesure courante de la dimension",
		"campaign_id", c.ID, "user_id", c.UserID, "title_slug", c.TitleSlug, "axis", c.Axis, "status", c.Status,
		"old_snapshot_value", c.SnapshotValue, "old_snapshot_sample", c.SnapshotSample,
		"snapshot_value", start.SnapshotValue, "snapshot_sample", start.SnapshotSample,
		"matches_since_start", start.MatchesSinceStart)
	return nil
}
