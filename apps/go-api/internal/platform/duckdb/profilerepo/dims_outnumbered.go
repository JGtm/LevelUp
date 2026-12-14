package profilerepo

// dims_outnumbered.go — la part des morts d'un joueur survenues en infériorité numérique, lue de deux
// tables de film déjà rangées (aucune table neuve) : le voisinage de chaque mort (`match_death_context_latest`,
// coéquipiers vivants) et les vies nommées de tous les joueurs (`match_lives_latest`, adversaires vivants au
// même instant).
//
// Règle. À l'instant d'une mort, le camp de la victime compte (coéquipiers vivants + la victime) joueurs et
// le camp adverse en compte autant que de joueurs ayant une vie ouverte à cet instant. La mort est en
// infériorité numérique quand le camp de la victime est strictement plus petit. Un joueur est vivant entre le
// début et la fin de sa vie ; une vie close par `cut` (silence de réplication, souvent un véhicule) laisse le
// joueur vivant jusqu'au début de sa vie suivante. Le temps d'attente entre une mort et la réapparition n'est
// pas une vie.
//
// Un match n'est mesuré que si ses adversaires sont tous lisibles : aucun bot (ses vies n'ont pas de xuid),
// une équipe connue pour chaque participant, et une vie nommée au moins pour chaque participant. Sans cela, un
// adversaire absent des vies se lirait « mort » et gonflerait la supériorité du joueur.

import (
	"context"
	"fmt"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// outnumberedDeathsSQL rend (match_id, xuid, part des morts en infériorité). Trois listes de matchs : le
// roster, les vies, les contextes de mort. Les prédicats sur les vues `_latest` sont des constantes de liste
// (sous la fenêtre de la dernière passe) ; celui du roster, une table, passe par jointure.
const outnumberedDeathsSQL = `
WITH roster AS (
  SELECT match_id, xuid, team_id FROM match_participants
  WHERE ` + "%s" + `
),
lv AS (
  SELECT match_id, xuid, start_ms,
         CASE WHEN end_cause = 'cut'
              THEN COALESCE(LEAD(start_ms) OVER (PARTITION BY match_id, xuid ORDER BY start_ms), end_ms)
              ELSE end_ms END AS stop_ms
  FROM match_lives_latest
  WHERE ` + "%s" + `
),
cov AS (SELECT match_id, COUNT(DISTINCT xuid) AS n FROM lv GROUP BY match_id),
ok AS (
  SELECT r.match_id FROM roster r JOIN cov ON cov.match_id = r.match_id
  GROUP BY r.match_id, cov.n
  HAVING COUNT(*) = cov.n AND BOOL_AND(r.team_id IS NOT NULL) AND BOOL_AND(` + "%s" + `)
),
d AS (
  SELECT c.match_id, c.victim_xuid, c.time_ms,
         c.teammates_visible + c.teammates_out_of_sight AS mates_alive
  FROM match_death_context_latest c
  WHERE ` + "%s" + ` AND c.teammates_total > 0
),
per_death AS (
  SELECT d.match_id, d.victim_xuid, d.time_ms, d.mates_alive, COUNT(DISTINCT e.xuid) AS enemies
  FROM d
  JOIN ok ON ok.match_id = d.match_id
  JOIN roster v ON v.match_id = d.match_id AND v.xuid = d.victim_xuid
  LEFT JOIN (SELECT lv.match_id, lv.xuid, lv.start_ms, lv.stop_ms, r.team_id
             FROM lv JOIN roster r ON r.match_id = lv.match_id AND r.xuid = lv.xuid) e
         ON e.match_id = d.match_id AND e.team_id <> v.team_id
        AND e.start_ms <= d.time_ms AND d.time_ms < e.stop_ms
  GROUP BY d.match_id, d.victim_xuid, d.time_ms, d.mates_alive
)
SELECT match_id, victim_xuid,
       AVG(CASE WHEN mates_alive + 1 < enemies THEN 1.0 ELSE 0.0 END)
FROM per_death
GROUP BY match_id, victim_xuid`

// outnumberedDeathsSpec lit la part des morts en infériorité numérique, joueur et autres humains des matchs.
func outnumberedDeathsSpec() dimsSpec {
	return dimsSpec{
		query: fmt.Sprintf(outnumberedDeathsSQL,
			sqlfrag.SQLDansListeParJointure("match_id"), sqlfrag.SQLDansListe("match_id"), sqlfrag.SQLIsNotBotCol("r.xuid"),
			sqlfrag.SQLDansListe("c.match_id")),
		keys:  []string{playerdims.MeasureOutnumberedDeathShare},
		lists: 3,
	}
}

// outnumberedDeathObservations exécute la lecture sur les matchs de la fenêtre.
func (r *Repo) outnumberedDeathObservations(ctx context.Context, matchIDs []string) ([]playerdims.Observation, error) {
	return r.runSpec(ctx, outnumberedDeathsSpec(), matchIDs)
}
