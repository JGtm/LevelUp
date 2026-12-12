// Package duckdb — weapon_accuracy_film_repo.go : la précision par arme LUE DU FILM (Halo Infinite),
// seconde source de port.WeaponAccuracyRepository.
//
// Source : la vue match_weapon_accuracy_latest (dernière passe entière par match, ADR 0026), jamais la
// table brute. Seuls les joueurs dont les données SUFFISENT (colonne sufficient, verdict du décodeur)
// sont lus : un joueur insuffisant est rangé mais ne se sert pas.
//
// Agrégation côté DuckDB par (xuid, weapon_id) : Σ tirs, Σ touches (arrondie à l'entier, le décodeur les
// compte au centième) et un indicateur d'approximation. La précision reste le quotient calculé par le
// service. Les identifiants d'une même arme du registre sont ensuite réunis en une ligne
// (foldWeaponAccuracyByKey).
//
// Les touches d'une ligne (match, joueur, arme) ne dépassent jamais ses tirs : le plafond se pose ligne
// par ligne AVANT la somme, de sorte que l'excédent d'un match (arme à effet de zone, une roquette qui
// touche deux cibles) ne compense pas les ratés d'un autre, et le quotient ne dépasse jamais 100 %. Une
// ligne plafonnée n'est pas mesurée : elle rend l'agrégat approximatif, comme une part approximative de
// tirs ou de touches.
package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"levelup/go-api/internal/port"
)

// buildFilmWeaponAccuracyQuery compose le SELECT agrégé sur la vue de précision lue du film, avec les
// mêmes filtres que la lecture native (MatchIDs requis, Gamertag XOR XUIDs).
func buildFilmWeaponAccuracyQuery(f port.WeaponAccuracyFilters) (string, []any) {
	var sb strings.Builder
	args := make([]any, 0, len(f.MatchIDs)+len(f.XUIDs)+1)
	for _, id := range f.MatchIDs {
		args = append(args, id)
	}
	sb.WriteString(`
SELECT
    a.xuid,
    a.weapon_id,
    SUM(a.shots)::INTEGER                                           AS shots_fired,
    ROUND(SUM(LEAST(a.hits, a.shots)))::INTEGER                     AS shots_landed,
    BOOL_OR(a.shots_approx > 0 OR a.hits_approx > 0 OR a.hits > a.shots) AS approximate,
    SUM(a.head_hits)::BIGINT                                        AS head_hits,
    COALESCE(SUM(LEAST(a.hits, a.shots)) FILTER (WHERE a.head_hits IS NOT NULL), 0)::DOUBLE AS head_known_hits
FROM match_weapon_accuracy_latest a
WHERE a.sufficient
  AND a.match_id IN (`)
	sb.WriteString(Placeholders(len(f.MatchIDs)))
	sb.WriteString(`)`)
	appendXUIDFilter(&sb, &args, "a.xuid", port.WeaponKillFilters{Gamertag: f.Gamertag, XUIDs: f.XUIDs})
	sb.WriteString(`
GROUP BY a.xuid, a.weapon_id`)
	return sb.String(), args
}

// queryFilmWeaponAccuracy exécute la lecture de la précision lue du film.
func (r *WeaponAccuracyRepo) queryFilmWeaponAccuracy(
	ctx context.Context, filters port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyRow, error) {
	q, args := buildFilmWeaponAccuracyQuery(filters)
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("shared reader: %w", err)
	}
	defer release()

	dbRows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query film: %w", err)
	}
	defer dbRows.Close()

	var out []port.WeaponAccuracyRow
	for dbRows.Next() {
		var (
			row      port.WeaponAccuracyRow
			weaponID UBigint
			head     sql.NullInt64
		)
		if err := dbRows.Scan(&row.XUID, &weaponID, &row.ShotsFired, &row.ShotsLanded, &row.Approximate,
			&head, &row.HeadKnownHits); err != nil {
			return nil, fmt.Errorf("scan film: %w", err)
		}
		row.WeaponID = weaponID.Int64()
		if head.Valid {
			row.HeadHits = &head.Int64
		}
		out = append(out, row)
	}
	if err := dbRows.Err(); err != nil {
		return nil, fmt.Errorf("rows film: %w", err)
	}
	return out, nil
}

// foldWeaponAccuracyByKey réunit les lignes du film dont les identifiants désignent la même arme du
// registre (une arme peut porter plusieurs identifiants de film : Bandit, Fusil à choc, Stalker). Tirs et
// touches se somment avant tout quotient, l'approximation se propage. La ligne gardée porte le plus petit
// identifiant du groupe (résultat déterministe). Une ligne sans clé de registre reste telle quelle : le
// regroupement par identifiant de la requête suffit pour elle. Seul le film est replié : un titre
// n'alimente qu'une source, et la lecture native reste inchangée.
func foldWeaponAccuracyByKey(film []port.WeaponAccuracyRow, meta map[int64]weaponResolved) []port.WeaponAccuracyRow {
	if len(film) == 0 || len(meta) == 0 {
		return film
	}
	type cle struct {
		xuid string
		key  string
	}
	idx := make(map[cle]int, len(film))
	out := make([]port.WeaponAccuracyRow, 0, len(film))
	for _, r := range film {
		key := meta[r.WeaponID].weaponKey
		if key == "" {
			out = append(out, r)
			continue
		}
		k := cle{r.XUID, key}
		i, ok := idx[k]
		if !ok {
			idx[k] = len(out)
			out = append(out, r)
			continue
		}
		out[i].ShotsFired += r.ShotsFired
		out[i].ShotsLanded += r.ShotsLanded
		out[i].Approximate = out[i].Approximate || r.Approximate
		out[i].HeadKnownHits += r.HeadKnownHits
		out[i].HeadHits = sumHeadHits(out[i].HeadHits, r.HeadHits)
		if uint64(r.WeaponID) < uint64(out[i].WeaponID) { //nolint:gosec // réinterprétation bit à bit, cf. UBigint
			out[i].WeaponID = r.WeaponID
		}
	}
	return out
}

// mergeWeaponAccuracy réunit les lignes des deux sources par (xuid, weapon_id) : somme des tirs et des
// touches, approximation si l'une des deux l'est. Un titre n'alimente qu'une source ; la fusion ne
// change donc rien à ses lignes, elle évite seulement de supposer laquelle.
func mergeWeaponAccuracy(native, film []port.WeaponAccuracyRow) []port.WeaponAccuracyRow {
	if len(film) == 0 {
		return native
	}
	if len(native) == 0 {
		return film
	}
	type cle struct {
		xuid   string
		weapon int64
	}
	idx := make(map[cle]int, len(native)+len(film))
	out := make([]port.WeaponAccuracyRow, 0, len(native)+len(film))
	for _, rows := range [][]port.WeaponAccuracyRow{native, film} {
		for _, r := range rows {
			k := cle{r.XUID, r.WeaponID}
			if i, ok := idx[k]; ok {
				out[i].ShotsFired += r.ShotsFired
				out[i].ShotsLanded += r.ShotsLanded
				out[i].Approximate = out[i].Approximate || r.Approximate
				out[i].HeadKnownHits += r.HeadKnownHits
				out[i].HeadHits = sumHeadHits(out[i].HeadHits, r.HeadHits)
				continue
			}
			idx[k] = len(out)
			out = append(out, r)
		}
	}
	return out
}

// sumHeadHits somme deux nombres de têtes dont l'absence veut dire « inconnues » : nil + nil reste nil, une
// valeur connue d'un côté seulement est gardée telle quelle. Jamais de nil pris pour 0.
func sumHeadHits(a, b *int64) *int64 {
	if a == nil && b == nil {
		return nil
	}
	var sum int64
	if a != nil {
		sum += *a
	}
	if b != nil {
		sum += *b
	}
	return &sum
}
