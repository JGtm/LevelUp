package profilerepo

// dims.go — les lectures du profil par dimensions (port.PlayerDimsStore) : une requête par famille de
// source, bornée aux matchs de la fenêtre, qui rend les valeurs par match du joueur ET des autres joueurs
// de ces matchs. Tables append-only lues par leur vue `_latest` seule (ADR 0026).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/port"
)

var _ port.PlayerDimsStore = (*Repo)(nil)

const dimsQueryTimeout = 20 * time.Second

// dimsSpec décrit la lecture d'une famille : une requête qui rend (match_id, xuid, v1..vn) et les mesures
// que portent les colonnes de valeur, dans l'ordre. `lists` compte les paramètres de liste de matchs du
// texte (chacun reçoit la même liste).
type dimsSpec struct {
	query string
	keys  []string
	lists int
	args  []any
}

// PlayerMatches rend les matchs du joueur dans [since, until], avec leur début canonique et leur nature
// (classé, social, autre), décidée par le prédicat de playlist du projet.
func (r *Repo) PlayerMatches(ctx context.Context, xuid string, since, until time.Time) ([]playerdims.MatchRef, error) {
	ranked, err := duckdb.PlaylistKindClauseFor("ranked", "mr")
	if err != nil {
		return nil, err
	}
	social, err := duckdb.PlaylistKindClauseFor("social", "mr")
	if err != nil {
		return nil, err
	}
	rows, err := r.queryShared(ctx, `SELECT mp.match_id, `+startTimeCanonicalMR+`,
  CASE WHEN `+ranked+` THEN 'ranked' WHEN `+social+` THEN 'social' ELSE 'other' END
FROM match_participants mp
JOIN match_registry mr ON mr.match_id = mp.match_id
WHERE mp.xuid = ?`+r.campaignExclMR()+`
  AND `+startTimeCanonicalMR+` >= ? AND `+startTimeCanonicalMR+` <= ?`, xuid, since, until)
	if err != nil {
		return nil, fmt.Errorf("profile dims: matchs du joueur: %w", err)
	}
	defer rows.Close()
	var out []playerdims.MatchRef
	for rows.Next() {
		var (
			id   string
			at   sql.NullTime
			kind string
		)
		if err := rows.Scan(&id, &at, &kind); err != nil {
			return nil, fmt.Errorf("profile dims: matchs du joueur, scan: %w", err)
		}
		if !at.Valid {
			continue
		}
		out = append(out, playerdims.MatchRef{MatchID: id, StartedAt: at.Time, Kind: playerdims.MatchKind(kind)})
	}
	return out, rows.Err()
}

// FilmMatchIDs rend, parmi les matchs donnés, ceux dont le résumé d'usage du film est rangé. Table
// absente : aucun match de film.
func (r *Repo) FilmMatchIDs(ctx context.Context, matchIDs []string) ([]string, error) {
	if len(matchIDs) == 0 {
		return nil, nil
	}
	rows, err := r.queryShared(ctx, `SELECT match_id FROM match_usage_films_latest WHERE `+
		sqlfrag.SQLDansListe("match_id"), matchIDs)
	if err != nil {
		if tableMissing(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("profile dims: films: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("profile dims: films scan: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Observations rend les valeurs par match d'une famille. Une famille dont la table est absente rend
// games.ErrCapabilityNotSupported.
func (r *Repo) Observations(ctx context.Context, family port.DimFamily, read port.DimRead) ([]playerdims.Observation, error) {
	if len(read.MatchIDs) == 0 {
		return nil, nil
	}
	var (
		obs []playerdims.Observation
		err error
	)
	switch family {
	case port.DimFamilyUsage:
		obs, err = r.usageObservations(ctx, read)
	case port.DimFamilyWeaponAccuracy:
		obs, err = r.weaponAccuracyObservations(ctx, read)
	case port.DimFamilyPlacement:
		obs, err = r.placementObservations(ctx, read.MatchIDs)
	case port.DimFamilyAssists:
		obs, err = r.preparedKillObservations(ctx, read.MatchIDs)
	case port.DimFamilyKillDistances:
		obs, err = r.distanceObservations(ctx, read.MatchIDs)
	case port.DimFamilyOutnumbered:
		obs, err = r.outnumberedDeathObservations(ctx, read.MatchIDs)
	default:
		spec, ok := r.dimsSpecFor(family)
		if !ok {
			return nil, fmt.Errorf("profile dims: famille inconnue %q", family)
		}
		obs, err = r.runSpec(ctx, spec, read.MatchIDs)
	}
	if err != nil && tableMissing(err) {
		return nil, games.ErrCapabilityNotSupported
	}
	return obs, err
}

func (r *Repo) dimsSpecFor(family port.DimFamily) (dimsSpec, bool) {
	switch family {
	case port.DimFamilyScoreboard:
		return r.scoreboardSpec(), true
	case port.DimFamilyWeaponTiers:
		return dimsSpec{
			query: sqlfrag.SQLFilmPowerPickups(),
			keys:  []string{playerdims.MeasurePowerWeaponsTaken, playerdims.MeasurePowerKillsPerPickup},
			lists: 1,
		}, true
	case port.DimFamilyRoles:
		return dimsSpec{
			query: sqlfrag.SQLFilmMVPShare(),
			keys:  []string{playerdims.MeasureMVPShare}, lists: 1,
		}, true
	case port.DimFamilyFlagGrabs:
		return dimsSpec{
			query: sqlfrag.SQLFilmFlagGrabsNet(),
			keys:  []string{playerdims.MeasureFlagGrabsNet}, lists: 1,
		}, true
	}
	return dimsSpec{}, false
}

// scoreboardSpec : tableau des scores et frags parfaits. Bots et fantômes sont retirés ; un dénominateur
// nul rend NULL (mesure non lue), jamais zéro.
func (r *Repo) scoreboardSpec() dimsSpec {
	slug := r.pdb.TitleSlug
	return dimsSpec{
		query: `SELECT mp.match_id, mp.xuid,
  CAST(mp.shots_hit AS DOUBLE) / NULLIF(mp.shots_fired, 0),
  CAST(mp.damage_dealt AS DOUBLE) / NULLIF(mp.kills, 0),
  NULLIF(CAST(mp.avg_life_seconds AS DOUBLE), 0),
  CAST(mp.damage_taken AS DOUBLE) / NULLIF(mp.deaths, 0),
  CAST(mp.assists AS DOUBLE),
  CAST(COALESCE(pk.n, 0) AS DOUBLE)
FROM match_participants mp
LEFT JOIN (SELECT match_id, xuid, SUM(count) AS n FROM v_medals_earned
           WHERE ` + sqlfrag.SQLDansListe("match_id") + ` AND ` + analysis.PerfectKillMedalInClause("medal_name_id", slug) + `
           GROUP BY match_id, xuid) pk ON pk.match_id = mp.match_id AND pk.xuid = mp.xuid
WHERE ` + sqlfrag.SQLDansListeParJointure("mp.match_id") + ` AND ` + sqlfrag.SQLIsNotBotCol("mp.xuid") +
			` AND NOT (` + sqlfrag.SQLParticipantFantome("mp") + `)`,
		keys: []string{
			playerdims.MeasureAccuracy, playerdims.MeasureDamagePerKill, playerdims.MeasureLifeDuration,
			playerdims.MeasureDamageTakenPerDeath, playerdims.MeasureAssists, playerdims.MeasurePerfectKills,
		},
		lists: 2,
	}
}

// placementObservations : placement des vies (temps près d'un coéquipier, distance) et isolement des morts.
func (r *Repo) placementObservations(ctx context.Context, matchIDs []string) ([]playerdims.Observation, error) {
	obs, err := r.runSpec(ctx, placementSpec(), matchIDs)
	if err != nil {
		return nil, err
	}
	isolated, err := r.isolatedDeathObservations(ctx, matchIDs)
	if err != nil {
		return nil, err
	}
	return append(obs, isolated...), nil
}

// placementSpec : part du temps près d'un coéquipier et distance médiane (mètres) des vies mesurées.
func placementSpec() dimsSpec {
	return dimsSpec{
		query: sqlfrag.SQLFilmPlacement(gameunits.UnitsToMeters(1)),
		keys:  []string{playerdims.MeasureNearTeammateTime, playerdims.MeasureTeammateDistance},
		lists: 1,
	}
}

// runSpec exécute une requête de famille et déplie ses colonnes de valeur en observations ; une valeur
// NULL n'en produit pas.
func (r *Repo) runSpec(ctx context.Context, spec dimsSpec, matchIDs []string) ([]playerdims.Observation, error) {
	args := make([]any, 0, spec.lists+len(spec.args))
	for i := 0; i < spec.lists; i++ {
		args = append(args, matchIDs)
	}
	// Les paramètres propres à la requête suivent la dernière liste ; la requête les place en dernier.
	args = append(args, spec.args...)
	rows, err := r.queryShared(ctx, spec.query, args...)
	if err != nil {
		return nil, fmt.Errorf("profile dims: %w", err)
	}
	defer rows.Close()
	var out []playerdims.Observation
	for rows.Next() {
		vals := make([]sql.NullFloat64, len(spec.keys))
		var matchID, xuid string
		dest := make([]any, 0, 2+len(vals))
		dest = append(dest, &matchID, &xuid)
		for i := range vals {
			dest = append(dest, &vals[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("profile dims: scan: %w", err)
		}
		for i, v := range vals {
			if v.Valid {
				out = append(out, playerdims.Observation{MatchID: matchID, XUID: xuid, Key: spec.keys[i], Value: v.Float64})
			}
		}
	}
	return out, rows.Err()
}

// weaponAccuracyObservations : la précision de l'arme que le joueur a le plus tirée dans la fenêtre
// (lignes suffisantes seulement), pour lui et pour les autres joueurs qui l'ont tirée.
func (r *Repo) weaponAccuracyObservations(ctx context.Context, read port.DimRead) ([]playerdims.Observation, error) {
	rows, err := r.queryShared(ctx, `SELECT CAST(weapon_id AS VARCHAR) FROM match_weapon_accuracy_latest
WHERE `+sqlfrag.SQLDansListe("match_id")+` AND xuid = ? AND sufficient
GROUP BY weapon_id ORDER BY SUM(shots) DESC LIMIT 1`, read.MatchIDs, read.XUID)
	if err != nil {
		return nil, fmt.Errorf("profile dims: arme principale: %w", err)
	}
	var weapon string
	found := rows.Next()
	if found {
		if err := rows.Scan(&weapon); err != nil {
			rows.Close()
			return nil, fmt.Errorf("profile dims: arme principale scan: %w", err)
		}
	}
	rows.Close()
	if !found {
		return nil, nil
	}
	spec := dimsSpec{
		query: `SELECT match_id, xuid, CAST(LEAST(hits, shots) AS DOUBLE) / NULLIF(shots, 0)
FROM match_weapon_accuracy_latest
WHERE ` + sqlfrag.SQLDansListe("match_id") + ` AND sufficient AND CAST(weapon_id AS VARCHAR) = ?`,
		keys: []string{playerdims.MeasureWeaponAccuracy}, lists: 1, args: []any{weapon},
	}
	return r.runSpec(ctx, spec, read.MatchIDs)
}

// usageObservations : usages du film. Bonus, équipement, frags sans bouclier et vengeances viennent du fragment
// partagé sqlfrag.SQLFilmUsage (zéro d'un joueur sans événement compris, le même que pour les objectifs) ; les
// recharges de bouclier et les deux mesures de duel se lisent sur les lignes d'usage : une ligne absente y est « non
// mesuré », car un joueur sans piste de bouclier ne se distingue pas d'un joueur à zéro recharge.
func (r *Repo) usageObservations(ctx context.Context, read port.DimRead) ([]playerdims.Observation, error) {
	out, err := r.runSpec(ctx, dimsSpec{
		query: `SELECT match_id, xuid, CAST(shield_recharges AS DOUBLE), CAST(lost_duel_shield AS DOUBLE),
  CAST(isolated_kill_share AS DOUBLE)
FROM match_usage_players_latest WHERE ` + sqlfrag.SQLDansListe("match_id"),
		keys: []string{
			playerdims.MeasureShieldRecharges, playerdims.MeasureLostDuelShield, playerdims.MeasureIsolatedKillShare,
		},
		lists: 1,
	}, read.MatchIDs)
	if err != nil {
		return nil, err
	}
	zeroed, err := r.runSpec(ctx, dimsSpec{
		query: sqlfrag.SQLFilmUsage(),
		keys: []string{
			playerdims.MeasureBonusTaken, playerdims.MeasureBonusKills, playerdims.MeasureEquipmentUsedShare,
			playerdims.MeasureShieldlessKills, playerdims.MeasureRevengeKills,
		},
		lists: sqlfrag.FilmUsageLists,
	}, read.MatchIDs)
	if err != nil {
		return nil, err
	}
	return append(out, zeroed...), nil
}

// queryShared lit la base partagée du joueur (ADR 0016). Les arguments `[]string` se lient en liste.
func (r *Repo) queryShared(ctx context.Context, query string, args ...any) (*releasingRows, error) {
	ctx, cancel := context.WithTimeout(ctx, dimsQueryTimeout)
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("shared reader: %w", err)
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		release()
		cancel()
		return nil, err
	}
	return &releasingRows{Rows: rows, release: func() { release(); cancel() }}, nil
}

// releasingRows libère le lecteur partagé à la fermeture du curseur.
type releasingRows struct {
	*sql.Rows
	release func()
}

func (r *releasingRows) Close() error {
	err := r.Rows.Close()
	r.release()
	return err
}

// tableMissing reconnaît « table ou vue absente » (base d'un titre sans la source).
func tableMissing(err error) bool {
	if err == nil || errors.Is(err, games.ErrCapabilityNotSupported) {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Table with name") || strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "no such table")
}
