// services_match.go : interfaces des services d'un match (vue match, timeline d'events, noms des joueurs,
// exclusion, recalcul après exclusion, favoris).

package port

import (
	"context"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"

	"github.com/JGtm/halo-infinite-film-decoder/objectiveevent"
	"github.com/JGtm/halo-infinite-film-decoder/playerposition"
)

// MatchViewService construit la vue détaillée d'un match.
type MatchViewService interface {
	GetMatchView(ctx context.Context, matchID string) (domain.MatchViewResponse, error)
	GetMatchNeighbors(ctx context.Context, matchID string) (domain.MatchNeighbors, error)
	// GetMatchNeighborsFiltered : variante paramétrable Phase 2b. spec=nil/vide
	// → comportement chronologie globale identique à GetMatchNeighbors.
	GetMatchNeighborsFiltered(ctx context.Context, matchID string, spec *domain.MatchFilterSpec) (domain.MatchNeighbors, error)
	// GetObjectiveEvents retourne les events objectif v3 (timeline mode-agnostique)
	// d'un match. Retourne games.ErrCapabilityNotSupported si le titre n'a pas la
	// capability (repo non câblé ou tables absentes).
	GetObjectiveEvents(ctx context.Context, matchID string) ([]objectiveevent.Event, error)
	// GetMatchPositions retourne les positions joueurs keyframe v3 (match-level,
	// §N) d'un match. Retourne games.ErrCapabilityNotSupported si le titre n'a pas
	// la capability (repo non câblé ou table absente).
	GetMatchPositions(ctx context.Context, matchID string) ([]playerposition.PlayerPosition, error)
	// GetReplayContext retourne ce que la page de rejeu lit d'un match (en-tête, lignes du
	// tableau de score, événements du fil, médias), chaque morceau égal à son homologue de
	// GetMatchView, sans les chargements des autres onglets. Mêmes erreurs que GetMatchView.
	GetReplayContext(ctx context.Context, matchID string) (domain.MatchReplayContext, error)
}

// MatchEventsService construit la timeline canonique d'events d'un match
// (kill-feed / timeline, chargée on-demand), avec résolution des gamertags via
// le chokepoint canonique. Capability-gated : retourne games.ErrCapabilityNotSupported
// si le titre n'expose pas de timeline d'events (le handler dégrade en 503).
type MatchEventsService interface {
	GetMatchEvents(ctx context.Context, matchID string, opts canonical.MatchEventOptions) (*canonical.MatchEventTimeline, error)
}

// GamertagResolver résout un set BORNÉ de xuid → gamertag, les xuids d'un MATCH (matchID) : la
// cascade de la vue canonique des noms, lue par l'annuaire du match en portée base (lot A du plan
// perf « lectures par périmètre », ADR 0036 I1). Seuls les xuids que la cascade NOMME (bot,
// alias, participant, kill-feed) sont dans la map ; les autres en sont ABSENTS — le caller laisse
// l'identité sans gamertag et le rendu applique le masquage (front displayPlayerName, même
// libellé qu'analysis.MaskedXuidLabel). Implémenté par duckdb.GamertagRepo.
type GamertagResolver interface {
	ResolveGamertags(ctx context.Context, matchID string, xuids []string) (map[string]string, error)
}

// MatchExclusionService gère le marquage des matchs non pertinents.
type MatchExclusionService interface {
	// SetExclusion marque ou démarque un match comme non pertinent.
	// Retourne ErrRankedMatchNotExcludable si excluded=true sur un match classé.
	// Retourne ErrMatchNotFound si le match_id n'existe pas dans shared.match_registry.
	// Rend la main dès l'état enregistré : les notes du joueur se recalculent en tâche de fond.
	SetExclusion(ctx context.Context, matchID string, excluded bool) error
	// ScoresRecomputing dit si les notes du joueur sont en cours de recalcul.
	ScoresRecomputing() bool
}

// MatchRecomputer relance les batches perf_score + LUSR pour propager l'effet
// d'une (dé)exclusion manuelle. Implémenté par sync.MatchRecomputer.
type MatchRecomputer interface {
	// RecomputeAfterExclusion lance en tâche de fond le recalcul du perf_score et du LUSR
	// du joueur, sans l'attendre ; un échec est journalisé et laisse les notes « à rejouer ».
	// matchID est conservé pour les logs uniquement (le filtrage se fait via le flag
	// is_excluded déjà persisté en DB).
	RecomputeAfterExclusion(ctx context.Context, matchID string)
	// RecomputeRunning dit si un recalcul du joueur est en cours.
	RecomputeRunning() bool
	// RecomputePending dit si le dernier recalcul du joueur a échoué.
	RecomputePending() bool
}

// SocialService gère les interactions sociales (favoris de matchs).
type SocialService interface {
	ToggleMatchFavorite(ctx context.Context, req domain.MatchFavoriteRequest) error
}
