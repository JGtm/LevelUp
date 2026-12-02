package port

import (
	"context"
	"errors"
	"time"

	"levelup/go-api/internal/analysis/highlights"
	"levelup/go-api/internal/domain"
)

// highlights.go — LES TEMPS FORTS D'UN MATCH : ce que le détecteur a repéré dans son rejeu, rangé dans un
// fichier par match à côté de l'artefact (service/highlights).

// ErrHighlightsNotAvailable : le match n'a pas de fichier de temps forts (rejeu absent, titre sans
// détecteur d'un jour, calcul pas encore passé). Un appelant en fait une réponse « pas de temps forts »,
// jamais une panne.
var ErrHighlightsNotAvailable = errors.New("temps forts indisponibles")

// MatchHighlights est le contenu du fichier de temps forts d'un match : tous les joueurs nommés du film (la lecture n'en sert que le joueur de la page et ses amis, service/highlights.Audience),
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

// MatchHighlightsService sert les temps forts d'un match à l'API : ceux du joueur de la page et de ses amis, les libellés
// dans la langue de la requête, les gamertags résolus.
//
// GetMatchHighlights rend games.ErrCapabilityNotSupported quand le titre ne produit pas de temps forts et
// ErrHighlightsNotAvailable quand le match n'a pas de fichier.
type MatchHighlightsService interface {
	GetMatchHighlights(ctx context.Context, matchID string) (domain.MatchHighlightsPage, error)
}

// HighlightsScopeService liste les temps forts des matchs d'un périmètre (onglet « Temps forts » de Médias).
//
// QueryScope rend games.ErrCapabilityNotSupported quand le titre ne produit pas de temps forts. Un périmètre
// sans match, ou sans moment, rend une page vide, jamais une erreur.
type HighlightsScopeService interface {
	QueryScope(ctx context.Context, q domain.HighlightsScopeQuery) (domain.HighlightsScopePage, error)
}

// HighlightsScopeCache garde, par joueur suivi et par périmètre, les lignes d'une liste de temps forts : la
// construction relit tous les fichiers du périmètre, les pages suivantes et les tris ne la refont pas. Les
// entrées d'un joueur sont retirées avec celles de ses autres lectures (PlayerReadCacheInvalidator, appelé en
// fin de synchronisation).
type HighlightsScopeCache interface {
	// Load rend une copie des lignes gardées pour `variant`, ou les construit par `build`. `build` rend
	// `degraded` vrai quand le résultat est incomplet (un fichier illisible) : il est alors servi mais jamais
	// gardé.
	Load(ctx context.Context, variant string,
		build func(context.Context) (set domain.HighlightsScopeSet, degraded bool, err error)) (domain.HighlightsScopeSet, error)
}
