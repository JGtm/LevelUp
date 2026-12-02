package domain

import (
	"fmt"
	"strings"
)

// highlights.go — LES TEMPS FORTS TELS QUE L'API LES SERT : un moment par joueur du film, et la liste des
// moments d'un périmètre de matchs (onglet « Temps forts » de Médias).

// HighlightMoment est un temps fort d'un joueur, prêt à afficher : le détecteur
// (analysis/highlights) l'a repéré dans le rejeu du match.
type HighlightMoment struct {
	// ID : l'identité stable du moment, identique d'un recalcul à l'autre tant que son acte d'ancrage ne change
	// pas.
	ID string `json:"id"`
	// Rank : 1 pour le mieux noté du joueur sur ce match.
	Rank int `json:"rank"`
	// Kind : la nature dominante du moment (la clé stable). KindLabel : son libellé dans la langue de la requête.
	Kind      string `json:"kind" enum:"clutch,series,gesture,long_shot,objective,end_of_time,tight_finish,precision"`
	KindLabel string `json:"kind_label"`
	// Score : la note du moment ; elle ne sert qu'à le comparer aux autres moments.
	Score float64 `json:"score"`
	// XUID et Gamertag : le joueur qui réalise le moment. Le gamertag est absent quand l'annuaire du match ne
	// nomme pas ce xuid (l'affichage le masque).
	XUID     string `json:"xuid"`
	Gamertag string `json:"gamertag,omitempty"`
	// StartReplayMs et EndReplayMs : les bornes sur l'axe du rejeu (images du document x pas), en millisecondes.
	StartReplayMs int64 `json:"start_replay_ms"`
	EndReplayMs   int64 `json:"end_replay_ms"`
	// StartMatchMs et EndMatchMs : les mêmes bornes au chrono du match, en millisecondes. Absentes quand le
	// coup d'envoi n'est pas lu dans le film : le chrono du match n'est alors pas connu.
	StartMatchMs *int64 `json:"start_match_ms,omitempty"`
	EndMatchMs   *int64 `json:"end_match_ms,omitempty"`
	// ClipDurationS : la durée proposée d'un clip de ce moment, en secondes entières (les bornes du moment).
	ClipDurationS int `json:"clip_duration_s"`
}

// MatchHighlightsPage est la réponse de GET .../matches/{match_id}/highlights : les temps forts de tous les
// joueurs nommés du film, dans l'ordre du rejeu.
type MatchHighlightsPage struct {
	MatchID string `json:"match_id"`
	// ClockKnown : le chrono du match est lu (les champs `*_match_ms` des moments sont servis).
	ClockKnown bool `json:"clock_known"`
	// FrameIntervalMs : le pas du document de rejeu, en millisecondes (le temps de rejeu d'un moment est son
	// image x ce pas).
	FrameIntervalMs int               `json:"frame_interval_ms"`
	Moments         []HighlightMoment `json:"moments"`
}

// Champs de tri de la liste des temps forts d'un périmètre. Les colonnes du match gardent les identifiants du
// tableau de l'Explorer ; `moment`, `kind`, `player`, `clip_duration` et `score` sont celles du moment.
const (
	HighlightsSortStartTime    = "start_time"
	HighlightsSortMap          = "map_ui"
	HighlightsSortMode         = "mode_ui"
	HighlightsSortOutcome      = "outcome_code"
	HighlightsSortKills        = "kills"
	HighlightsSortDeaths       = "deaths"
	HighlightsSortAssists      = "assists"
	HighlightsSortKDA          = "kda"
	HighlightsSortPerf         = "perf_score"
	HighlightsSortMoment       = "moment"
	HighlightsSortKind         = "kind"
	HighlightsSortPlayer       = "player"
	HighlightsSortClipDuration = "clip_duration"
	HighlightsSortScore        = "score"
)

// HighlightsSortFields : les champs de tri acceptés, dans l'ordre du tableau.
var HighlightsSortFields = []string{
	HighlightsSortStartTime, HighlightsSortMap, HighlightsSortMode, HighlightsSortOutcome,
	HighlightsSortKills, HighlightsSortDeaths, HighlightsSortAssists, HighlightsSortKDA, HighlightsSortPerf,
	HighlightsSortMoment, HighlightsSortKind, HighlightsSortPlayer, HighlightsSortClipDuration, HighlightsSortScore,
}

const (
	// MaxHighlightsPageSize : la plus grande page de la liste des temps forts d'un périmètre.
	MaxHighlightsPageSize = 200
	// DefaultHighlightsPageSize : la page quand la requête n'en demande pas (celle de l'Explorer).
	DefaultHighlightsPageSize = 20
	// MaxHighlightsTeammates : le plus grand nombre de coéquipiers d'une requête.
	MaxHighlightsTeammates = 50
)

// HighlightsScopeQuery est le corps de POST .../pages/highlights/query : le périmètre de matchs, les joueurs
// dont on liste les moments, le tri et la page.
//
// Le périmètre se dit comme à l'Explorer : `filters` (période, sessions, modes et cartes de la cascade ; le même
// objet, complet quand il est présent) et les sessions solo choisies. Tout le corps est facultatif : `{}` liste les
// temps forts du joueur actif sur tout son historique. Les moments listés sont ceux du joueur actif (celui du chemin) et des coéquipiers
// nommés dans `teammate_xuids` ; la liste vide ne garde que le joueur actif.
type HighlightsScopeQuery struct {
	Filters                 FilterContextInput `json:"filters,omitempty"`
	PickedSoloSessionLabels []string           `json:"picked_solo_session_labels,omitempty"`
	TeammateXUIDs           []string           `json:"teammate_xuids,omitempty"`
	Pagination              PaginationRequest  `json:"pagination,omitempty"`
	// SortField : l'un de [HighlightsSortFields] ; vide = start_time. SortDir : asc ou desc ; vide = desc pour
	// start_time, asc pour les autres champs.
	SortField string `json:"sort_field,omitempty"`
	SortDir   string `json:"sort_dir,omitempty" enum:"asc,desc"`
}

// Validate vérifie la cohérence de la requête.
func (q HighlightsScopeQuery) Validate() error {
	if err := q.Filters.Validate(); err != nil {
		return fmt.Errorf("HighlightsScopeQuery.Filters: %w", err)
	}
	if q.Pagination.Page < 0 || q.Pagination.PageSize < 0 {
		return fmt.Errorf("HighlightsScopeQuery: page et page_size doivent être >= 0")
	}
	if q.Pagination.PageSize > MaxHighlightsPageSize {
		return fmt.Errorf("HighlightsScopeQuery: page_size maximal est %d (reçu %d)", MaxHighlightsPageSize, q.Pagination.PageSize)
	}
	if q.SortField != "" && !isHighlightsSortField(q.SortField) {
		return fmt.Errorf("HighlightsScopeQuery: sort_field inconnu %q", q.SortField)
	}
	if q.SortDir != "" && q.SortDir != "asc" && q.SortDir != "desc" {
		return fmt.Errorf("HighlightsScopeQuery: sort_dir doit être asc ou desc (reçu %q)", q.SortDir)
	}
	if len(q.TeammateXUIDs) > MaxHighlightsTeammates {
		return fmt.Errorf("HighlightsScopeQuery: au plus %d coéquipiers (reçu %d)", MaxHighlightsTeammates, len(q.TeammateXUIDs))
	}
	for _, x := range q.TeammateXUIDs {
		if strings.TrimSpace(x) == "" {
			return fmt.Errorf("HighlightsScopeQuery: teammate_xuids contient un xuid vide")
		}
	}
	return nil
}

func isHighlightsSortField(f string) bool {
	for _, known := range HighlightsSortFields {
		if f == known {
			return true
		}
	}
	return false
}

// HighlightsScopeRecord est une ligne de la liste côté service : les colonnes du match telles que la lecture de
// l'Explorer les sert, et le moment.
type HighlightsScopeRecord struct {
	Match  MatchHistoryRow
	Moment HighlightMoment
}

// HighlightsScopeSummary compte ce que le périmètre contient.
type HighlightsScopeSummary struct {
	// TotalMoments : les moments listés, toutes pages. MatchesWithMoments : les matchs qui en portent au moins un.
	TotalMoments       int `json:"total_moments"`
	MatchesWithMoments int `json:"matches_with_moments"`
	// ScopedMatches : les matchs du périmètre (ceux que l'Explorer compterait avec les mêmes filtres).
	ScopedMatches int `json:"scoped_matches"`
	// MatchesAwaitingHighlights : les matchs du périmètre sans fichier de temps forts (rejeu pas encore généré,
	// ou calcul pas encore passé). Ils n'apportent aucun moment.
	MatchesAwaitingHighlights int `json:"matches_awaiting_highlights"`
	// Truncated : le périmètre dépasse la borne de lecture ; les matchs les plus anciens n'ont pas été lus.
	Truncated bool `json:"truncated,omitempty"`
}

// HighlightsScopeSet est ce que la lecture d'un périmètre garde en mémoire (cache de lecture joueur) : toutes
// les lignes, avant tri et pagination, dans l'ordre date décroissante puis moment croissant.
type HighlightsScopeSet struct {
	Records []HighlightsScopeRecord
	Summary HighlightsScopeSummary
}

// HighlightsScopePage est la page rendue par le service.
type HighlightsScopePage struct {
	Summary    HighlightsScopeSummary
	Records    []HighlightsScopeRecord
	Pagination PaginationMeta
}

// HighlightsScopeRow est une ligne servie : le match au format des lignes de l'Explorer, et le moment.
type HighlightsScopeRow struct {
	Match  ExplorerMatchesRow `json:"match"`
	Moment HighlightMoment    `json:"moment"`
}

// HighlightsScopeTable est la table paginée de la liste.
type HighlightsScopeTable struct {
	Items      []HighlightsScopeRow `json:"items"`
	Pagination PaginationMeta       `json:"pagination"`
}

// HighlightsScopeResponse est la réponse de POST .../pages/highlights/query.
type HighlightsScopeResponse struct {
	Summary             HighlightsScopeSummary `json:"summary"`
	Table               HighlightsScopeTable   `json:"table"`
	AvailableSortFields []string               `json:"available_sort_fields"`
}
