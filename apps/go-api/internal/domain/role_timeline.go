package domain

// role_timeline.go : les champs servis des RÔLES MVP ET LVP DANS LE TEMPS (page du match, Sessions,
// Séries temporelles, Escouade) et du rôle de fin de match de l'Explorateur. Les durées sont en
// millisecondes de la partie jouée ; la part d'un rôle se calcule à l'affichage, en fraction 0..1
// (ADR 0006) : durée du rôle / RankedMS. Sur plusieurs matchs, les durées s'additionnent ; un match
// non mesuré n'entre ni au numérateur ni au dénominateur.

// Statuts du bloc des rôles d'un match ([MatchRoleTimeline.Status]).
const (
	// RoleTimelineMeasured : le film a permis la mesure ; tranches et temps par joueur sont servis.
	RoleTimelineMeasured = "measured"
	// RoleTimelineNoFilm : aucune mesure rangée pour ce match (pas de film, ou film pas encore lu).
	RoleTimelineNoFilm = "no_film"
	// RoleTimelineUnmeasured : le film de ce match ne permet pas la mesure.
	RoleTimelineUnmeasured = "unmeasured"
	// RoleTimelinePlayerAbsent : servi sur une SESSION seulement. Des matchs de la session sont mesurés, mais le
	// joueur de la page n'a de ligne dans aucun d'eux.
	RoleTimelinePlayerAbsent = "player_absent"
)

// Rôles de fin de match d'une ligne de l'Explorateur ([MatchHistoryRow.FinalRole]).
const (
	FinalRoleMVP = "mvp"
	FinalRoleLVP = "lvp"
)

// MatchRoleTimeline : les rôles MVP et LVP d'UN match, tranche par tranche, et le temps passé par
// chaque joueur dans chaque rôle. Absent de la réponse pour un titre qui ne les mesure pas.
type MatchRoleTimeline struct {
	Status string `json:"status" enum:"measured,no_film,unmeasured" doc:"measured : tranches et temps servis ; no_film : aucune mesure rangée pour ce match ; unmeasured : le film ne permet pas la mesure."`
	// SliceMS : largeur d'une tranche (la dernière peut être plus courte). Absent hors mesure.
	SliceMS int64 `json:"slice_ms,omitempty" doc:"Largeur d'une tranche, en millisecondes ; absent hors mesure."`
	// Estimated : dégâts ou précision ont été estimés depuis le film avant la dernière tranche.
	Estimated bool `json:"estimated,omitempty" doc:"Vrai quand des dégâts ou une précision estimés ont servi avant la dernière tranche."`
	// Slices : les tranches de la partie jouée, dans l'ordre. La dernière porte le badge de fin de
	// match servi par le tableau des scores de la même réponse.
	Slices []MatchRoleSlice `json:"slices,omitempty" doc:"Tranches de la partie jouée, dans l'ordre ; la dernière porte le badge de fin de match."`
	// Players : temps par rôle de chaque joueur classé.
	Players []MatchRolePlayer `json:"players,omitempty" doc:"Temps passé dans chaque rôle, par joueur classé."`
}

// MatchRoleSlice : une tranche et ses titulaires.
type MatchRoleSlice struct {
	// StartMS, EndMS : bornes sur l'axe du match, depuis le coup d'envoi.
	StartMS int64 `json:"start_ms" doc:"Début de la tranche, en millisecondes depuis le coup d'envoi."`
	EndMS   int64 `json:"end_ms" doc:"Fin de la tranche, en millisecondes depuis le coup d'envoi."`
	// MVPXUID, LVPXUID : titulaires ; absents quand personne ne tient le rôle.
	MVPXUID string `json:"mvp_xuid,omitempty" doc:"Joueur MVP de la tranche ; absent quand personne ne tient le rôle."`
	LVPXUID string `json:"lvp_xuid,omitempty" doc:"Joueur LVP de la tranche ; absent quand personne ne tient le rôle."`
}

// MatchRolePlayer : le temps d'un joueur dans chaque rôle. Invariant : MVPMS + LVPMS <= RankedMS.
type MatchRolePlayer struct {
	XUID     string `json:"xuid"`
	MVPMS    int64  `json:"mvp_ms" doc:"Temps passé MVP, en millisecondes."`
	LVPMS    int64  `json:"lvp_ms" doc:"Temps passé LVP, en millisecondes."`
	RankedMS int64  `json:"ranked_ms" doc:"Temps passé dans le classement, en millisecondes."`
	// JoinedMS : entrée au classement depuis le coup d'envoi ; les tranches d'avant sont vides.
	JoinedMS int64 `json:"joined_ms" doc:"Entrée dans le classement, en millisecondes depuis le coup d'envoi (0 : dès la première tranche)."`
}

// RoleTime : le temps d'un joueur dans chaque rôle, sommé sur les matchs MESURÉS d'un ensemble.
type RoleTime struct {
	MVPMS    int64 `json:"mvp_ms" doc:"Temps passé MVP, en millisecondes, sommé sur les matchs mesurés."`
	LVPMS    int64 `json:"lvp_ms" doc:"Temps passé LVP, en millisecondes, sommé sur les matchs mesurés."`
	RankedMS int64 `json:"ranked_ms" doc:"Temps passé dans le classement, en millisecondes, sommé sur les matchs mesurés."`
	// Matches : nombre de matchs mesurés sommés (toujours au moins 1 quand le bloc est servi).
	Matches int `json:"matches" doc:"Nombre de matchs mesurés sommés."`
}

// RolesOverTime : le temps dans chaque rôle sur tout l'historique du joueur, par session ; par
// semaine ISO puis par mois quand les sessions sont trop nombreuses (l'échelle de SoloSessionPerfBlock).
type RolesOverTime struct {
	Granularity string `json:"granularity" enum:"session,week,month" doc:"Largeur d'une période : session, semaine ISO ou mois."`
	// Points : une période par élément, de la plus ancienne à la plus récente ; une période sans match
	// mesuré est absente.
	Points []RolePeriodPoint `json:"points" doc:"Une période mesurée par élément, de la plus ancienne à la plus récente."`
}

// RolePeriodPoint : le temps dans chaque rôle sur les matchs mesurés d'une période.
type RolePeriodPoint struct {
	// PeriodLabel : l'identifiant de la session, la semaine ISO (« 2026-S45 ») ou le mois (« 2026-11 »).
	PeriodLabel string `json:"period_label" doc:"Identifiant de la période : session, semaine ISO ou mois."`
	// StartedAtUTC : le début de la période (premier match mesuré d'une session, lundi d'une semaine,
	// premier jour d'un mois), d'où le client tire la date affichée.
	StartedAtUTC string `json:"started_at_utc" doc:"Début de la période, RFC 3339."`
	RoleTime
}

// SquadMemberRoleTime : le temps d'un membre de l'escouade dans chaque rôle, sur les matchs mesurés
// du périmètre.
type SquadMemberRoleTime struct {
	XUID     string `json:"xuid"`
	Gamertag string `json:"gamertag"`
	RoleTime
}
