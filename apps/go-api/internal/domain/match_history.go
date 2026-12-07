// Package domain — types de l'historique des parties.
package domain

import (
	"fmt"
	"time"

	"levelup/go-api/internal/i18n"
)

// MatchHistoryRawRow est le type de transfert entre platform/duckdb et les services.
type MatchHistoryRawRow struct {
	MatchID   string
	StartTime *time.Time
	// MapName : nom de la carte par langue (en : nom brut du registre ; fr : libellé canonique, repli sur le brut).
	MapName i18n.Text
	// MapFilterNames : noms par langue de la carte de BASE quand la carte est une variante (« Thunderhead »
	// pour « Du lourd sur Thunderhead »), nil sinon. Seul le filtre de cartes le lit (clé = le nom de la
	// langue par défaut, libellé = celui de la langue de la requête), l'affichage reste MapName.
	MapFilterNames i18n.Text
	PairName       i18n.Text
	// PlaylistName : en = nom EN brut (pour comparer EN==FR et déclencher la traduction) ; fr = FR si dispo (COALESCE), sinon EN.
	PlaylistName i18n.Text
	MapID        *string // UUID asset, clé de lookup asset_translations
	PairID       *string // UUID asset
	PlaylistID   *string // UUID asset
	// GameVariant* : source de mode ALTERNATIVE au pair_name. Halo 5 n'a pas de
	// pair_name (PairMode nil au mapping) ; son mode vient du GameBaseVariantId
	// (game_variant_id). Le nom EN/registry est souvent NULL → résolu depuis
	// metadata.asset_translations (asset_type='game_variant'). Sert de FALLBACK au
	// mode_ui quand le pair est absent (cf. analysis.modeLabels, parité home).
	GameVariantID      *string
	GameVariantName    i18n.Text // en : registry ou asset_translations, souvent vide en H5 ; fr : résolu depuis asset_translations
	SeasonID           *string   // ex. "CsrSeason13-1" — utilisé pour résoudre le threshold de placement CSR (5 ou 10 selon saison)
	IsFirefight        bool
	IsRanked           bool
	SessionID          *string
	SessionLabel       *string
	IsWithFriends      bool
	Outcome            int
	TeamMMR            *float64
	EnemyMMR           *float64
	Kills              int
	Deaths             int
	Assists            int
	KDA                *float64
	Accuracy           *float64
	PersonalScore      *int
	AverageLifeSeconds *float64
	TimePlayedSeconds  *int
	DurationSeconds    *int // r.duration_seconds (v_match_full) — nil si absent ; socle « Durée totale » (DEC-DURATION)
	// GameplaySeconds : durée de JEU du match (durée du registre moins le coup d'envoi,
	// sqlfrag.SQLGameplayDurationMs). DISTINCTE de DurationSeconds (durée de session,
	// countdown/écrans inclus). Chargée par un merge best-effort (cf. duckdb/gameplay_seconds.go) ;
	// nil = non exploitable → aucun flag « Prolongation ».
	GameplaySeconds  *int
	IsExcluded       bool
	PerformanceScore *float64
	SkillTier        string  // nom canonique anglais du palier ("Diamond"), clé de filtre ; le libellé d'une langue se déduit du code
	SkillRatingType  *string // "LUSR" | "CSR"
	// SkillStoredLabel : colonne `tier_label` TELLE QU'ÉCRITE (langue du moment de l'écriture : « Or VI »,
	// « Diamond 4 », « Placement (4 restants) »). Jamais servie : elle ne sert qu'à lire le nombre de
	// matchs restants d'un placement (domain.ParsePlacementRemaining). Le libellé servi se déduit du code
	// (SkillTier + SubTier) dans la langue de la requête : analysis.SkillTierDisplayLabel.
	SkillStoredLabel *string
	// PlaylistGroup / RatingValue / RatingDelta : colonnes match_skill_rank_latest
	// exposées pour le module « Classement » du briefing, segmenté PAR CHAÎNE
	// (rating_type, playlist_group) — DEC-RANK-BE. PlaylistGroup = "ranked" pour CSR
	// (chaîne unique, csr_writes.go), une des 4 chaînes LUSR (arena_slayer/
	// arena_objectif/btb/chaos) sinon. RatingValue = points CSR / mu LUSR ;
	// RatingDelta = variation per-match (déjà per-chaîne au sync, skill_v2_canonical.go).
	// Tous nil hors match rangé.
	PlaylistGroup *string
	RatingValue   *float64
	RatingDelta   *float64
	// SubTier : sous-palier 1..6 (nil pour Onyx / non rangé), depuis
	// match_skill_rank_latest.sub_tier. Sert au « Pic rang » du socle : classement des
	// paliers par (analysis.CSRTierOrdinal(tier EN), sub_tier) — DEC-PEAK.
	SubTier *int
	// PlacementDone/PlacementTotal : progression dans la phase de placement.
	// CSR : lu du SkillTierLabel de placement (ParsePlacementRemaining) + threshold via csr_placement_thresholds.
	// LUSR : 10 plus anciens matchs sans LUSR par chaîne (arena_slayer/arena_objectif/btb/chaos).
	// Tous deux nil si le match n'est pas en placement.
	PlacementDone  *int
	PlacementTotal *int
	// PerfPlacementDone/PerfPlacementTotal : placement de la chaîne de PERFORMANCE
	// (perf_score), DISTINCT du placement LUSR/CSR ci-dessus. Renseignés quand la
	// chaîne perf du match (GetPerformanceChain) compte ≤ MinMatchesPerChainForRelative
	// matchs perf-éligibles (outcome != DNF, non exclus) → aucun perf_score possible.
	// Done = nombre de matchs éligibles de la chaîne (identique pour tous les matchs
	// de la chaîne), Total = seuil. Indépendant de l'état LUSR/CSR (un LUSR peut
	// exister sans perf_score : chaîne perf < 10). Cf. match_history_placement.go.
	PerfPlacementDone  *int
	PerfPlacementTotal *int
	MyTeamScore        *int // score de l'équipe du joueur (depuis team_id)
	EnemyTeamScore     *int // score de l'équipe adverse
	// MyRoundsWon / EnemyRoundsWon / RoundsTotal : les MANCHES du match, du point de vue
	// du joueur. Sur une variante déclarée dans regulation.toml [rounds_decide], ce sont
	// elles qui disent le résultat — le score en points y est un cumul qui peut donner la
	// victoire au perdant. Nil = inconnu → l'affichage garde les points.
	MyRoundsWon    *int
	EnemyRoundsWon *int
	RoundsTotal    *int
	// DominanceFlag : 0=none, 1=domination, 2=humiliation, 3=remontada,
	// 4=débandade, 5=contre-remontada (cf. canonical.DominanceFlag).
	// Peuplé par sync.BackfillDominanceFlags via engine.RunBackfillComebackBadges.
	DominanceFlag int
}

// PaginationRequest représente les paramètres de pagination d'une requête.
type PaginationRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// PaginationMeta représente les métadonnées de pagination dans une réponse.
type PaginationMeta struct {
	Total    int  `json:"total"`
	Page     int  `json:"page"`
	PageSize int  `json:"page_size"`
	HasNext  bool `json:"has_next"`
	HasPrev  bool `json:"has_prev"`
}

// MatchHistoryRow représente une ligne dans la table historique des parties.
type MatchHistoryRow struct {
	MatchID        string    `json:"match_id"`
	StartTime      time.Time `json:"start_time"`
	StartTimeLabel string    `json:"start_time_label"`
	OutcomeCode    int       `json:"outcome_code"`
	// Outcome : clé canonique d'issue (win|loss|tie|dnf, MT-06) ; vide si non mappée. Le
	// web localise via useOutcomeLabel — jamais de texte servi ici.
	Outcome    string `json:"outcome,omitempty" enum:"win,loss,tie,dnf"`
	ScoreLabel string `json:"score_label"`
	// ScoreKind dit CE QUE porte ScoreLabel : "points" (score du mode rendu par l'API) ou
	// "rounds" (manches gagnées). Alimente l'infobulle d'en-tête de colonne, qui explique
	// que la colonne montre les manches quand le mode s'y joue. Vide = pas de score.
	ScoreKind                string   `json:"score_kind,omitempty"`
	MapUI                    *string  `json:"map_ui"`
	ModeUI                   *string  `json:"mode_ui"`
	PlaylistLabel            *string  `json:"playlist_label"`
	MapThumbURL              *string  `json:"map_thumb_url,omitempty"` // vignette de la carte (route /thumb) ; nil sans la capability map.derived_images
	TeamMMR                  *float64 `json:"team_mmr"`
	EnemyMMR                 *float64 `json:"enemy_mmr"`
	DeltaMMR                 *float64 `json:"delta_mmr"`
	WinRateHist              *float64 `json:"win_rate_hist"`
	WinRateHistTotal         *int     `json:"win_rate_hist_total"`
	PerformanceScoreRelative *int     `json:"performance_score_relative"`
	PerfTier                 int      `json:"perf_tier,omitempty"` // 1-5 ; 0 si score absent
	KDA                      *float64 `json:"kda,omitempty"`
	Kills                    int      `json:"kills,omitempty"`
	Deaths                   int      `json:"deaths,omitempty"`
	Assists                  int      `json:"assists,omitempty"`
	SkillTierLabel           *string  `json:"skill_tier_label,omitempty"`  // "Diamant IV" ou nil
	SkillRatingType          *string  `json:"skill_rating_type,omitempty"` // "CSR" | "LUSR" | nil
	// SkillRankImageURL : URL de l'image du badge de palier, résolue par
	// l'adaptateur d'assets du TITRE (analysis.SkillBadgeURL + résolveur injecté).
	// Nil quand le titre n'expose pas de badge, que le palier est en placement ou
	// inconnu → le front retombe sur SkillTierLabel (texte localisé).
	SkillRankImageURL *string `json:"skill_rank_image_url,omitempty"`
	// PersonalScore : score personnel du joueur sur le match (match_participants.
	// personal_score). Distinct de ScoreLabel qui porte le score d'ÉQUIPE "X - Y".
	// Nil quand le titre/le match ne le fournit pas.
	PersonalScore *int `json:"personal_score,omitempty"`
	// PlacementDone/PlacementTotal : phase de placement (X/Y).
	// CSR : remaining lu du libellé de placement (ParsePlacementRemaining) + threshold csr_placement_thresholds.
	// LUSR : rang chronologique parmi les 10 plus anciens matchs sans LUSR de la chaîne.
	// Consommé aussi par ExplorerMatchesTable (front) pour le badge « En placement »
	// des colonnes Perf/ΔPerf/Note quand PerformanceScoreRelative/SkillRatingType
	// sont nil pour la même raison (V72-32, cf. ExplorerMatchesRow.PlacementDone).
	PlacementDone  *int `json:"placement_done,omitempty"`
	PlacementTotal *int `json:"placement_total,omitempty"`
	// PerfPlacementDone/PerfPlacementTotal : placement de la chaîne de PERFORMANCE
	// (colonnes Perf/ΔPerf du front), distinct de PlacementDone/Total (colonne Note).
	// Nil hors placement perf. Voir MatchHistoryRawRow.PerfPlacementDone.
	PerfPlacementDone  *int   `json:"perf_placement_done,omitempty"`
	PerfPlacementTotal *int   `json:"perf_placement_total,omitempty"`
	AverageLifeMMSS    string `json:"average_life_mmss"`
	DurationSeconds    *int   `json:"duration_seconds,omitempty"`
	// IsOvertime / OvertimeSeconds : match parti en PROLONGATION + dépassement
	// réel du temps réglementaire en secondes (cf. analysis.ComputeOvertime).
	// Faux/0 quand le titre n'a pas de table réglementaire, que la variante y est
	// inconnue ou que la durée n'est pas estimable — dégradation sûre.
	IsOvertime      bool   `json:"is_overtime,omitempty"`
	OvertimeSeconds int    `json:"overtime_seconds,omitempty"`
	MatchURL        string `json:"match_url"`
	// HasReplay : un artefact de rejeu 2D existe pour ce match — la ligne peut donc
	// porter un lien vers la page de rejeu. Résolu en UN listing de dossier par requête
	// (port.ReplayAvailability), jamais un accès disque par ligne. Faux/absent quand le
	// titre n'a pas de rejeu construit : le front n'affiche alors rien (pas de lien mort).
	HasReplay bool `json:"has_replay,omitempty"`
	// HasReplay3D : la ligne ouvre le rejeu en 3D (rejeu 2D présent et rejeu 3D prêt dans la scène 3D du
	// bureau). Absent hors bureau ou « Rejeu 3D » inactif.
	HasReplay3D         bool   `json:"has_replay_3d,omitempty"`
	IsExcluded          bool   `json:"is_excluded"`
	IsWithFriends       bool   `json:"is_with_friends"`
	ExperienceTypeLabel string `json:"experience_type_label,omitempty"`
	// DominanceFlag : 0=none, 1=domination, 2=humiliation, 3=remontada,
	// 4=débandade, 5=contre-remontada. Le front résout le label via
	// narrative.dominance.* (manifest match_view) et affiche "-" pour 0.
	DominanceFlag int `json:"dominance_flag,omitempty"`
	MatchPlacementFields
}

// MatchPlacementFields : la place du joueur au tableau des scores final et son titre de fin de match.
// Lus pour les seules lignes de la page servie. Absents quand le joueur n'est pas au tableau.
type MatchPlacementFields struct {
	// LobbyRank : place du joueur au tableau des scores (rang de l'API, 1 = premier).
	LobbyRank *int `json:"lobby_rank,omitempty"`
	// LobbySize : nombre de lignes du tableau des scores de la page du match (bots compris, fantômes
	// écartés). Distinct de la taille de lobby de la ligne de session, qui compte les présents à la fin.
	LobbySize *int `json:"lobby_size,omitempty"`
	// FinalRole : titre de fin de match du joueur, celui du badge de la page du match. Absent : aucun.
	FinalRole string `json:"final_role,omitempty" enum:"mvp,lvp"`
}

// MatchHistoryQuerySummary est le résumé de la requête historique.
type MatchHistoryQuerySummary struct {
	TotalMatchesScoped     int     `json:"total_matches_scoped"`
	TotalMatchesUnfiltered int     `json:"total_matches_unfiltered"`
	PeriodLabel            *string `json:"period_label"`
	ActiveFilterMode       string  `json:"active_filter_mode"`
	// Options disponibles pour les filtres Explorer (valeurs distinctes triées).
	// AvailableExperienceTypes : LABEL localisé (locale de requête), VALUE FR
	// canonique = clé de filtre intacte (GH6-1, miroir GH5-2 Omnibar).
	AvailableExperienceTypes []LabelValue `json:"available_experience_types,omitempty"`
	// AvailablePlaylists / AvailableMaps / AvailableModes : LABEL dans la langue de la requête, VALUE = le nom
	// de la langue par défaut, clé de filtre (`playlists`, `maps`, `modes`) indépendante de la langue.
	AvailablePlaylists []LabelValue `json:"available_playlists,omitempty"`
	AvailableMaps      []LabelValue `json:"available_maps,omitempty"`
	AvailableModes     []LabelValue `json:"available_modes,omitempty"`
	// Options Explorer-spécifiques avec count cascade-aware (sémantique OR au sein
	// d'une dimension, AND entre dimensions). Permettent au front de griser les
	// valeurs à count=0 et d'afficher le compte par option.
	AvailableOutcomes       []LabelValue `json:"available_outcomes,omitempty"`
	AvailablePerfTiers      []LabelValue `json:"available_perf_tiers,omitempty"`
	AvailableSkillTiers     []LabelValue `json:"available_skill_tiers,omitempty"`
	AvailableRankedContexts []LabelValue `json:"available_ranked_contexts,omitempty"`
	AvailableSquadScopes    []LabelValue `json:"available_squad_scopes,omitempty"`
}

// MatchHistoryTable est la table paginée de l'historique.
type MatchHistoryTable struct {
	Items      []MatchHistoryRow `json:"items"`
	Pagination PaginationMeta    `json:"pagination"`
	Freshness  *string           `json:"freshness"`
}

// MatchHistoryQueryRequest est le corps de POST match-history/query.
type MatchHistoryQueryRequest struct {
	Filters           FilterContextInput `json:"filters"`
	Pagination        PaginationRequest  `json:"pagination"`
	SortField         string             `json:"sort_field"`
	SortDir           string             `json:"sort_dir"`
	IncludeExportHint bool               `json:"include_export_hint"`
	// Columns permet au client de préciser les colonnes souhaitées dans la réponse.
	// Nil/vide = toutes les colonnes disponibles (comportement par défaut).
	Columns []string `json:"columns,omitempty"`
	// §5 plan Squad/Sessions : filtre multi-sessions solo. Liste vide = pas
	// de filtre. Filtré côté service (post-LoadAll, avant pagination).
	PickedSoloSessionLabels []string `json:"picked_solo_session_labels,omitempty"`
	// PickedSquadSessionLabels : sessions d'escouade choisies (temps forts) ; elles gardent tous les matchs de leur label.
	PickedSquadSessionLabels []string `json:"picked_squad_session_labels,omitempty"`
	// PerfTiers filtre par palier de performance (1=Excellent … 5=Mauvais).
	// Liste vide = pas de filtre. Valeurs hors [1-5] ignorées.
	PerfTiers []int `json:"perf_tiers,omitempty"`
	// SkillTiers filtre par tier ranked/LUSR ("Bronze","Silver","Gold","Platinum","Diamond","Onyx").
	// Nécessite RankedContext non vide pour éviter le mélange CSR/LUSR.
	SkillTiers []string `json:"skill_tiers,omitempty"`
	// RankedContext restreint aux matchs ranked ("ranked") ou non-ranked ("unranked").
	// Valeur vide = pas de filtre. Requis pour activer SkillTiers.
	RankedContext string `json:"ranked_context,omitempty"`
	// OutcomeFilter liste les codes de résultats acceptés (1=Égalité, 2=Victoire, 3=Défaite, 4=Abandon).
	// Liste vide = pas de filtre.
	OutcomeFilter []int `json:"outcome_filter,omitempty"`
	// Filtres Explorer additionnels (no-op pour match-history classique si non renseignés).
	MatchStartDate  *time.Time `json:"match_start_date,omitempty"`
	MatchEndDate    *time.Time `json:"match_end_date,omitempty"`
	ExperienceTypes []string   `json:"experience_types,omitempty"`
	Playlists       []string   `json:"playlists,omitempty"`
	MapNames        []string   `json:"map_names,omitempty"`
	ModeNames       []string   `json:"mode_names,omitempty"`
	SquadScope      string     `json:"squad_scope,omitempty"`
	// ReplayScope : présence d'un rejeu — "" (tous) | "with" (rejeu 2D) | "without" | "with_3d" (s'ouvre en 3D).
	// Même forme à 3 états que SquadScope. Filtré côté Go depuis l'ensemble des
	// artefacts listé une fois par requête (jamais un accès disque par ligne).
	ReplayScope   string `json:"replay_scope,omitempty"`
	MatchIDSearch string `json:"match_id_search,omitempty"`
	// MatchIDs : whitelist de match_id à conserver. Si non vide, seules les
	// rows dont match_id ∈ MatchIDs sont gardées (filtre exact). Utilisé par
	// l'Explorer mode Joueur pour scoper aux matchs en commun avec une cible.
	MatchIDs []string `json:"match_ids,omitempty"`
	// IncludeExplorerBriefing : quand vrai, GetPage construit le bloc Briefing
	// étendu (KPIs + baseline + dimensions + tendance + classé) sur le
	// sous-ensemble filtré. Faux (défaut) = réponse strictement identique à
	// aujourd'hui (la page Historique/Stats ne paie rien). Propagé depuis
	// ExplorerMatchesQueryRequest.IncludeBriefing (opt-in Explorer).
	IncludeExplorerBriefing bool `json:"-"`
}

// maxPageSize est la taille de page maximale acceptée.
// Relevé de 200 à 10000 pour couvrir le cas Explorer qui charge tout l'historique
// d'un joueur en une requête (pagination client). 10000 = ordre de grandeur de
// l'historique max plausible d'un joueur très actif (Halo Infinite, plusieurs saisons).
const maxPageSize = 10000

// Validate vérifie la cohérence des paramètres de la requête historique.
// Page=0 et PageSize=0 sont acceptés (defaults : 1 et 20 côté service).
func (r MatchHistoryQueryRequest) Validate() error {
	if r.Pagination.Page < 0 {
		return fmt.Errorf("MatchHistoryQueryRequest: page doit être ≥ 0 (reçu %d)", r.Pagination.Page)
	}
	if r.Pagination.PageSize < 0 {
		return fmt.Errorf("MatchHistoryQueryRequest: page_size doit être ≥ 0 (reçu %d)", r.Pagination.PageSize)
	}
	if r.Pagination.PageSize > maxPageSize {
		return fmt.Errorf("MatchHistoryQueryRequest: page_size maximal est %d (reçu %d)", maxPageSize, r.Pagination.PageSize)
	}
	if err := r.Filters.Validate(); err != nil {
		return fmt.Errorf("MatchHistoryQueryRequest.Filters: %w", err)
	}
	return nil
}

// MatchHistoryPageResponse est la réponse de POST match-history/query.
type MatchHistoryPageResponse struct {
	Summary             MatchHistoryQuerySummary `json:"summary"`
	Table               MatchHistoryTable        `json:"table"`
	AvailableSortFields []string                 `json:"available_sort_fields"`
	AvailableColumns    []string                 `json:"available_columns"`
	ExportHint          *ExportHint              `json:"export_hint"`
	// Sprint 54 B : avertissement de privacy si le compte a des matchs privés.
	PrivacyWarning *MatchPrivacyWarning `json:"privacy_warning,omitempty"`
	// §5 plan Squad/Sessions : sessions disponibles (split solo/squad) pour
	// alimenter SessionMultiSelect côté front. Triées StartedAt DESC.
	SessionLabels SessionLabelsList `json:"session_labels"`
	// BriefingKPIs alimente le composant <SessionBriefing> en haut de la page
	// Stats Solo (mode solo : pas de squad verdict). Calculé sur les canonical
	// rows correspondant aux match_id filtrés. Nil si aucun match.
	BriefingKPIs *KPIStats `json:"briefing_kpis,omitempty"`
	// Briefing : bandeau de briefing ÉTENDU de l'Explorer (mode Matchs). Émis
	// uniquement quand la requête pose IncludeExplorerBriefing=true ET que le
	// scope est non vide. Nil pour la page Historique/Stats (flag absent).
	Briefing *ExplorerBriefing `json:"briefing,omitempty"`
}

// ExportHint indique qu'un export CSV est disponible.
type ExportHint struct {
	FileName      string  `json:"file_name"`
	EstimatedRows int     `json:"estimated_rows"`
	Token         *string `json:"token"`
}
