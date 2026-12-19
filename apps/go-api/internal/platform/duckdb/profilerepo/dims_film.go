package profilerepo

// dims_film.go — les mesures du film qui se déduisent de plusieurs lectures existantes : morts isolées,
// frags préparés par un coéquipier, distances des frags et des morts. Chaque règle vient de son
// propriétaire (analysis/coordination, domain.BaseFragsOfficiels, la jointure « mort mesurée »).

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"levelup/go-api/internal/analysis/coordination"
	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/mappings"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
)

// WithRadarRange injecte la table des portées de radar du titre (game_variant_name -> mètres), la même que
// les pages Tactique et Escouade. Sans elle, aucune mort n'est examinée pour l'isolement.
func (r *Repo) WithRadarRange(table map[string]int) *Repo {
	r.radar = table
	return r
}

type playerMatch struct{ matchID, xuid string }

// isolatedDeathObservations rend, par joueur et par match, la part de ses morts examinées qui sont isolées
// (aucun coéquipier visible dans le rayon du radar du match). Les morts d'une équipe à terre n'entrent pas
// au dénominateur ; un match sans portée de radar n'est pas examiné.
func (r *Repo) isolatedDeathObservations(ctx context.Context, matchIDs []string) ([]playerdims.Observation, error) {
	variants, err := r.matchVariants(ctx, matchIDs)
	if err != nil {
		return nil, err
	}
	radius, _ := mappings.PorteesDuRadarParMatch(r.radar, variants)
	if len(radius) == 0 {
		return nil, nil
	}
	rows, err := r.queryShared(ctx, fmt.Sprintf(duckdb.QTacticalContextes, duckdb.Placeholders(len(matchIDs))),
		duckdb.ToAnySlice(matchIDs)...)
	if err != nil {
		return nil, fmt.Errorf("profile dims: contexte des morts: %w", err)
	}
	defer rows.Close()
	deaths := map[playerMatch][]domain.MortAExaminer{}
	for rows.Next() {
		var (
			c      domain.ContexteDeMort
			nearby sql.NullFloat64
		)
		if err := rows.Scan(&c.MatchID, &c.VictimXUID, &c.TimeMs, &nearby, &c.Visibles, &c.HorsDeVue, &c.EnAttente, &c.Total); err != nil {
			return nil, fmt.Errorf("profile dims: contexte des morts, scan: %w", err)
		}
		if c.VictimXUID == "" {
			continue
		}
		m := domain.MortAExaminer{MatchID: c.MatchID, Visibles: c.Visibles, HorsDeVue: c.HorsDeVue}
		if nearby.Valid {
			v := nearby.Float64
			m.PlusProcheM = &v
		}
		k := playerMatch{c.MatchID, c.VictimXUID}
		deaths[k] = append(deaths[k], m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []playerdims.Observation
	for k, ds := range deaths {
		b := coordination.Isolement(ds, radius, 1)
		if b.Examinees > 0 {
			out = append(out, playerdims.Observation{
				MatchID: k.matchID, XUID: k.xuid, Key: playerdims.MeasureIsolatedDeathShare,
				Value: float64(len(b.Isolees)) / float64(b.Examinees),
			})
		}
	}
	return out, nil
}

// matchVariants rend la variante de jeu (game_variant_name) de chaque match, clé de la portée du radar.
func (r *Repo) matchVariants(ctx context.Context, matchIDs []string) (map[string]string, error) {
	rows, err := r.queryShared(ctx, `SELECT match_id, COALESCE(game_variant_name, '') FROM match_registry WHERE `+
		sqlfrag.SQLDansListeParJointure("match_id"), matchIDs)
	if err != nil {
		return nil, fmt.Errorf("profile dims: variantes: %w", err)
	}
	defer rows.Close()
	out := make(map[string]string, len(matchIDs))
	for rows.Next() {
		var id, variant string
		if err := rows.Scan(&id, &variant); err != nil {
			return nil, fmt.Errorf("profile dims: variantes, scan: %w", err)
		}
		out[id] = variant
	}
	return out, rows.Err()
}

// preparedKillObservations rend, par joueur et par match, la part de ses frags qu'un coéquipier a préparés :
// frags à assistant nommé par le film sur les frags officiels du match (jamais moins que ceux que le film
// lit). Seuls les matchs dont le film nomme les appuis sont mesurés.
func (r *Repo) preparedKillObservations(ctx context.Context, matchIDs []string) ([]playerdims.Observation, error) {
	appuis, err := duckdb.NewCoordinationRepo(r.pdb).LoadAppuis(ctx, matchIDs)
	if err != nil {
		return nil, fmt.Errorf("profile dims: appuis: %w", err)
	}
	type tally struct{ film, assisted int }
	tallies := map[playerMatch]*tally{}
	for _, a := range appuis {
		if a.KillerXUID == "" || a.Nombre <= 0 {
			continue
		}
		k := playerMatch{a.MatchID, a.KillerXUID}
		if tallies[k] == nil {
			tallies[k] = &tally{}
		}
		tallies[k].film += a.Nombre
		if a.Assiste() {
			tallies[k].assisted += a.Nombre
		}
	}
	official, err := r.officialKills(ctx, matchIDs)
	if err != nil {
		return nil, err
	}
	var out []playerdims.Observation
	for k, t := range tallies {
		var off *int
		if n, ok := official[k]; ok {
			off = &n
		}
		if base := domain.BaseFragsOfficiels(off, t.film); base > 0 {
			out = append(out, playerdims.Observation{
				MatchID: k.matchID, XUID: k.xuid, Key: playerdims.MeasurePreparedKillShare,
				Value: float64(t.assisted) / float64(base),
			})
		}
	}
	return out, nil
}

// officialKills rend les frags de la feuille de match de chaque joueur.
func (r *Repo) officialKills(ctx context.Context, matchIDs []string) (map[playerMatch]int, error) {
	rows, err := r.queryShared(ctx, `SELECT match_id, xuid, CAST(MAX(kills) AS BIGINT) FROM match_participants
WHERE `+sqlfrag.SQLDansListeParJointure("match_id")+` AND kills IS NOT NULL GROUP BY match_id, xuid`, matchIDs)
	if err != nil {
		return nil, fmt.Errorf("profile dims: frags officiels: %w", err)
	}
	defer rows.Close()
	out := map[playerMatch]int{}
	for rows.Next() {
		var k playerMatch
		var n int
		if err := rows.Scan(&k.matchID, &k.xuid, &n); err != nil {
			return nil, fmt.Errorf("profile dims: frags officiels, scan: %w", err)
		}
		out[k] = n
	}
	return out, rows.Err()
}

// distanceObservations rend, par joueur et par match, la distance médiane de ses frags et celle de ses morts
// (frags mesurés seulement).
func (r *Repo) distanceObservations(ctx context.Context, matchIDs []string) ([]playerdims.Observation, error) {
	kills, err := duckdb.NewKillDistancesRepo(r.pdb).LoadKillDistances(ctx, matchIDs)
	if err != nil {
		return nil, err
	}
	byKiller, byVictim := map[playerMatch][]float64{}, map[playerMatch][]float64{}
	for _, k := range kills {
		byKiller[playerMatch{k.MatchID, k.KillerXUID}] = append(byKiller[playerMatch{k.MatchID, k.KillerXUID}], k.Meters)
		if k.VictimXUID != "" {
			byVictim[playerMatch{k.MatchID, k.VictimXUID}] = append(byVictim[playerMatch{k.MatchID, k.VictimXUID}], k.Meters)
		}
	}
	var out []playerdims.Observation
	for key, side := range map[string]map[playerMatch][]float64{
		playerdims.MeasureKillDistance: byKiller, playerdims.MeasureDeathDistance: byVictim,
	} {
		for k, ds := range side {
			out = append(out, playerdims.Observation{MatchID: k.matchID, XUID: k.xuid, Key: key, Value: median(ds)})
		}
	}
	return out, nil
}

func median(vs []float64) float64 {
	s := append([]float64(nil), vs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}
