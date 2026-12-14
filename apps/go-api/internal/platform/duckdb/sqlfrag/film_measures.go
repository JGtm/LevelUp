package sqlfrag

// film_measures.go — les lectures par (match, joueur) des mesures que le film fournit : temps de meilleur
// joueur, prises de drapeau nettes, armes de puissance prises, placement près des coéquipiers, bonus et
// équipement. Source unique du texte SQL pour le profil par dimensions (profilerepo) et pour la mesure des
// objectifs (prestige) : une mesure n'a pas deux calculs qui peuvent diverger.
//
// Chaque fragment est un SELECT qui rend (match_id, xuid, <colonnes nommées>) et lit une vue `_latest`
// seulement (ADR 0026). Il porte UN prédicat de liste de matchs (SQLDansListe, constant, que DuckDB pousse
// sous la fenêtre de la vue) : le premier paramètre lié est la liste ; un fragment qui prend un autre
// paramètre le dit dans son commentaire, et ce paramètre vient après la liste. Une ligne absente ou une
// valeur NULL dit « non mesuré », jamais zéro.

import (
	"fmt"
	"strings"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/equipmentusage"
)

// Noms des colonnes de valeur des fragments du film.
const (
	FilmColMVPShare          = "mvp_share"
	FilmColFlagGrabsNet      = "flag_grabs_net"
	FilmColPowerTaken        = "power_weapons_taken"
	FilmColPowerKillsPerPick = "power_kills_per_pickup"
	FilmColNearTeammate      = "near_teammate_time"
	FilmColTeammateDistance  = "teammate_distance"
	FilmColBonusTaken        = "bonus_taken"
	FilmColBonusKills        = "bonus_kills"
	FilmColEquipmentUsed     = "equipment_used_share"
	FilmColShieldlessKills   = "shieldless_kills"
	FilmColRevengeKills      = "revenge_kills"
)

// FilmUsageLists : nombre de paramètres de liste de matchs de SQLFilmUsage (le résumé du match, puis les lignes
// de joueur), à lier l'un après l'autre.
const FilmUsageLists = 2

// SQLFilmMVPShare : part du temps classé passée meilleur joueur (colonne mvp_share). Seules les passes
// mesurées et les lignes de joueur comptent.
func SQLFilmMVPShare() string {
	return `SELECT match_id, xuid, CAST(mvp_ms AS DOUBLE) / NULLIF(ranked_ms, 0) AS ` + FilmColMVPShare + `
FROM match_role_timeline_latest
WHERE ` + SQLDansListe("match_id") + ` AND row_kind = 'player' AND measured AND xuid IS NOT NULL`
}

// SQLFilmFlagGrabsNet : prises de drapeau nettes du match (colonne flag_grabs_net).
func SQLFilmFlagGrabsNet() string {
	return `SELECT match_id, xuid, CAST(flag_grabs_net AS DOUBLE) AS ` + FilmColFlagGrabsNet + `
FROM match_flag_grabs_net_latest WHERE ` + SQLDansListe("match_id")
}

// SQLFilmPowerPickups : armes de puissance prises (colonne power_weapons_taken) et frags d'arme de
// puissance par arme prise (colonne power_kills_per_pickup). Le niveau d'arme est la constante
// domain.PadTierPower, écrite dans le texte : le seul paramètre lié est la liste de matchs. Les prises du niveau se somment sur TOUTES les lignes du joueur pour
// le match : un joueur dont le film est lu et qui n'a rien pris à ce niveau (autres niveaux seulement, ou la
// ligne « aucune prise ») a une observation à zéro, pas une absence. Sans prise, le rapport est NULL.
func SQLFilmPowerPickups() string {
	return `SELECT t.match_id, t.xuid, t.n AS ` + FilmColPowerTaken + `,
  CAST(mp.power_weapon_kills AS DOUBLE) / NULLIF(t.n, 0) AS ` + FilmColPowerKillsPerPick + `
FROM (SELECT match_id, xuid, CAST(SUM(CASE WHEN tier = '` + domain.PadTierPower + `' THEN COALESCE(pickups, 0) ELSE 0 END) AS DOUBLE) AS n
      FROM match_pad_pickups_by_tier_latest
      WHERE ` + SQLDansListe("match_id") + `
      GROUP BY match_id, xuid) t
LEFT JOIN match_participants mp ON mp.match_id = t.match_id AND mp.xuid = t.xuid`
}

// SQLFilmPlacement : part du temps près d'un coéquipier (colonne near_teammate_time, 1 moins la part hors
// portée du radar, sur les vies où la portée est connue) et distance médiane au coéquipier en mètres
// (colonne teammate_distance). `metersPerUnit` convertit les unités du jeu en mètres.
func SQLFilmPlacement(metersPerUnit float64) string {
	return `SELECT match_id, xuid,
  1.0 - CAST(SUM(CASE WHEN beyond_ms IS NOT NULL THEN beyond_ms END) AS DOUBLE)
        / NULLIF(SUM(CASE WHEN beyond_ms IS NOT NULL THEN measured_ms END), 0) AS ` + FilmColNearTeammate + `,
  MEDIAN(median_m) * ` + fmt.Sprintf("%g", metersPerUnit) + ` AS ` + FilmColTeammateDistance + `
FROM match_life_placement_latest
WHERE ` + SQLDansListe("match_id") + `
GROUP BY match_id, xuid`
}

// SQLFilmUsage : bonus activés (colonne bonus_taken), frags sous bonus (bonus_kills), part de l'équipement pris
// qui a servi (equipment_used_share, NULL sans prise), frags faits bouclier à zéro (shieldless_kills) et
// vengeances (revenge_kills). Les ventilations par famille viennent du résumé d'usage ; « utilisé » suit la règle
// de sessionusage (les deux bonus par épisodes, le mur par poses, tout autre déployable par charges
// consommées), et les familles du référentiel equipmentusage.
//
// LE ZÉRO. Le décodeur n'écrit une ligne de joueur que sur un événement : un joueur qui n'a rien fait n'a pas
// de ligne. Un match dont le RÉSUMÉ d'usage existe (match_usage_films_latest : sa présence définit « film lu »)
// compte donc zéro pour chacun de ses joueurs humains sans ligne, pour les mesures que ce match porte :
//   - bonus_taken, bonus_kills : colonnes NOT NULL, mesurées par tout résumé ;
//   - shieldless_kills, revenge_kills : colonnes NULLABLES, mesurées seulement si une ligne du match les porte non
//     NULL (sans fil des morts lu, toutes sont NULL et le match reste non mesuré) ; un match sans aucune ligne reste
//     non mesuré, faute de preuve ;
//   - equipment_used_share : un rapport, sans prise pas de rapport.
//
// Les lignes d'usage existantes sont rendues telles quelles (bots compris) ; seuls les humains hors fantômes du
// roster de match_participants reçoivent un zéro. Deux listes de matchs à lier (FilmUsageLists) : le résumé,
// puis les lignes de joueur (les deux sous une fenêtre `_latest`).
func SQLFilmUsage() string {
	taken := make([]string, 0, 8)
	used := make([]string, 0, 8)
	for _, family := range equipmentusage.EquipmentOutcomeFamilies() {
		taken = append(taken, jsonCount("taken_json", family))
		used = append(used, usedOfFamily(family))
	}
	return `WITH f AS (
  SELECT match_id FROM match_usage_films_latest WHERE ` + SQLDansListe("match_id") + `
), u AS (
  SELECT * FROM match_usage_players_latest WHERE ` + SQLDansListe("match_id") + `
), measured AS (
  SELECT match_id, BOOL_OR(shieldless_kills IS NOT NULL) AS shieldless, BOOL_OR(revenge_kills IS NOT NULL) AS revenge
  FROM u GROUP BY match_id
), roster AS (
  SELECT mp.match_id, mp.xuid FROM match_participants mp JOIN f ON f.match_id = mp.match_id
  WHERE ` + SQLIsNotBotCol("mp.xuid") + ` AND NOT (` + SQLParticipantFantome("mp") + `)
  UNION
  SELECT u.match_id, u.xuid FROM u JOIN f ON f.match_id = u.match_id
)
SELECT r.match_id, r.xuid,
  CAST(COALESCE(u.camo_episodes + u.overshield_episodes, 0) AS DOUBLE) AS ` + FilmColBonusTaken + `,
  CAST(COALESCE(u.camo_kills + u.overshield_kills, 0) AS DOUBLE) AS ` + FilmColBonusKills + `,
  CAST(` + strings.Join(used, " + ") + ` AS DOUBLE) / NULLIF(CAST(` + strings.Join(taken, " + ") + ` AS DOUBLE), 0) AS ` + FilmColEquipmentUsed + `,
  CAST(CASE WHEN u.xuid IS NOT NULL THEN u.shieldless_kills WHEN COALESCE(m.shieldless, FALSE) THEN 0 END AS DOUBLE) AS ` + FilmColShieldlessKills + `,
  CAST(CASE WHEN u.xuid IS NOT NULL THEN u.revenge_kills WHEN COALESCE(m.revenge, FALSE) THEN 0 END AS DOUBLE) AS ` + FilmColRevengeKills + `
FROM roster r
LEFT JOIN u ON u.match_id = r.match_id AND u.xuid = r.xuid
LEFT JOIN measured m ON m.match_id = r.match_id`
}

// usedOfFamily : le côté « utilisé » d'une famille d'équipement, miroir de sessionusage.equipmentUsedOf.
func usedOfFamily(family string) string {
	switch {
	case family == equipmentusage.EquipmentFamilyPowerupCamo:
		return "camo_episodes"
	case family == equipmentusage.EquipmentFamilyPowerupOvershield:
		return "overshield_episodes"
	case equipmentusage.UsageFamilySpawnsPiece(family):
		return jsonCount("deployed_json", family)
	default:
		return jsonCount("spent_json", family)
	}
}

// jsonCount : le compte d'une famille dans une colonne JSON {"famille": n} ; 0 si la famille ou la colonne
// est absente. Les noms de famille sont des constantes du référentiel (lettres et tirets bas).
func jsonCount(col, family string) string {
	return `COALESCE(CAST(json_extract_string(COALESCE(NULLIF(` + col + `, ''), '{}'), '$."` + family + `"') AS DOUBLE), 0)`
}
