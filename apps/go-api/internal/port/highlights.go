package port

import (
	"context"
	"errors"
	"time"

	"levelup/go-api/internal/analysis/highlights"
)

// highlights.go — LES TEMPS FORTS D'UN MATCH : ce que le détecteur a repéré dans son rejeu, rangé dans un
// fichier par match à côté de l'artefact (service/highlights).

// ErrHighlightsNotAvailable : le match n'a pas de fichier de temps forts (rejeu absent, titre sans
// détecteur d'un jour, calcul pas encore passé). Un appelant en fait une réponse « pas de temps forts »,
// jamais une panne.
var ErrHighlightsNotAvailable = errors.New("temps forts indisponibles")

// MatchHighlights est le contenu du fichier de temps forts d'un match : tous les joueurs nommés du film,
// chacun avec ses moments.
type MatchHighlights struct {
	SchemaVersion int `json:"schema_version"`
	// DetectorRevision : la révision du détecteur qui l'a produit (highlights.Revision).
	DetectorRevision int    `json:"detector_revision"`
	MatchID          string `json:"match_id"`
	// ArtifactSchemaVersion : la version de schéma de l'artefact de rejeu lu.
	ArtifactSchemaVersion int `json:"artifact_schema_version"`
	FrameIntervalMs       int `json:"frame_interval_ms"`
	// ClockKnown : l'horloge du match est celle du coup d'envoi lu dans le film ; faux = les bornes en
	// millisecondes comptent depuis la première image, sans coup d'envoi.
	ClockKnown bool                       `json:"clock_known"`
	Players    []highlights.PlayerMoments `json:"players"`
}

// HighlightsBackfillReport est le bilan d'un rattrapage du dossier des rejeux.
type HighlightsBackfillReport struct {
	// Listed : les artefacts du dossier ; Computed : fichiers (re)calculés ; Fresh : déjà à la révision
	// courante et plus récents que l'artefact ; Failed : artefacts illisibles ou calcul en échec.
	Listed, Computed, Fresh, Failed int
	Duration                        time.Duration
}

// HighlightsReader lit les temps forts d'un match.
//
// Get rend ErrHighlightsNotAvailable quand le match n'a pas de fichier, et games.ErrCapabilityNotSupported
// quand le titre ne produit pas de temps forts.
type HighlightsReader interface {
	Get(ctx context.Context, matchID string) (MatchHighlights, error)
}

// HighlightsProducer calcule les temps forts. Les deux appels rendent games.ErrCapabilityNotSupported
// quand le titre n'en produit pas.
type HighlightsProducer interface {
	// Compute lit l'artefact rangé d'un match et écrit son fichier de temps forts.
	Compute(ctx context.Context, matchID string) error
	// Backfill (re)calcule, un artefact à la fois, les fichiers absents, d'une autre révision ou plus
	// anciens que leur artefact. Il rend la main quand le contexte est annulé.
	Backfill(ctx context.Context) (HighlightsBackfillReport, error)
}
