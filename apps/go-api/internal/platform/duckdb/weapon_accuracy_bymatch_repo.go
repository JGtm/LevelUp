// Package duckdb — weapon_accuracy_bymatch_repo.go : lectures par (match, joueur, arme) de la précision par
// arme, totaux de têtes de la base et compteur du jeu (port.WeaponAccuracyRepository).
//
// Source film : la vue match_weapon_accuracy_latest (dernière passe entière par match, ADR 0026), jamais la
// table brute. Source native (Halo 5) : la table weapon_accuracy. Un titre n'alimente qu'une source ; les
// lignes des deux se réunissent sans le supposer.
//
// Les identifiants d'une même arme du registre sont réunis en une ligne par (match, joueur) : tirs, touches
// et têtes se somment avant tout quotient. La clé de l'arme est celle du registre quand elle existe, sinon
// l'identifiant du film en 0x + 16 chiffres hexadécimaux (les identifiants dépassent 2^53 et ne passent pas
// en nombre côté web).
package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// weaponKeyOf rend la clé d'une arme : la clé du registre, à défaut l'identifiant du film en
// 0x + 16 chiffres hexadécimaux majuscules.
func weaponKeyOf(id int64, meta map[int64]weaponResolved) string {
	if k := meta[id].weaponKey; k != "" {
		return k
	}
	return fmt.Sprintf("0x%016X", uint64(id)) //nolint:gosec // réinterprétation bit à bit, cf. UBigint
}

// matchWeaponRow est une ligne brute (match, joueur, identifiant de film) avant réunion par arme.
type matchWeaponRow struct {
	matchID    string
	xuid       string
	weaponID   int64
	shots      int64
	hits       float64
	approx     bool
	headHits   *int64
	sufficient bool
}

// LoadWeaponAccuracyByMatch charge les lignes (match, joueur, arme) du périmètre. Retourne
// games.ErrCapabilityNotSupported si ni weapon_accuracy ni la vue du film n'existent.
func (r *WeaponAccuracyRepo) LoadWeaponAccuracyByMatch(
	ctx context.Context,
	slug string,
	filters port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyMatchRow, error) {
	if err := filters.Validate(); err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponAccuracyByMatch: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	native, nativeErr := r.queryNativeByMatch(ctx, filters)
	film, filmErr := r.queryFilmByMatch(ctx, filters)
	if isTableNotFoundErr(nativeErr) && isTableNotFoundErr(filmErr) {
		slog.DebugContext(ctx, "WeaponAccuracyRepo: aucune source de précision par arme",
			"slug", slug, "match_count", len(filters.MatchIDs))
		return nil, games.ErrCapabilityNotSupported
	}
	for _, err := range []error{nativeErr, filmErr} {
		if err != nil && !isTableNotFoundErr(err) {
			slog.ErrorContext(ctx, "WeaponAccuracyRepo: by-match query failed",
				"slug", slug, "match_count", len(filters.MatchIDs), "err", err)
			return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponAccuracyByMatch: %w", err)
		}
	}
	raw := append(native, film...)
	meta := r.resolveIDsMeta(ctx, slug, matchWeaponIDs(raw))
	return foldMatchWeaponRows(ctx, raw, meta), nil
}

// LoadWeaponHeadTotals rend les totaux de touches et de têtes par arme sur toute la base du titre. Ils se
// lisent une fois puis se gardent (weapon_head_totals_cache.go) : une page ne relit pas la table entière.
func (r *WeaponAccuracyRepo) LoadWeaponHeadTotals(
	ctx context.Context, slug string,
) ([]weaponprecision.WeaponHeadTotal, error) {
	return cachedHeadTotals(ctx, r.pdb, slug, func(ctx context.Context) ([]weaponprecision.WeaponHeadTotal, error) {
		return r.queryWeaponHeadTotals(ctx, slug)
	})
}

// queryWeaponHeadTotals lit les totaux de touches et de têtes par arme sur toute la base du titre.
func (r *WeaponAccuracyRepo) queryWeaponHeadTotals(
	ctx context.Context, slug string,
) ([]weaponprecision.WeaponHeadTotal, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponHeadTotals: shared reader: %w", err)
	}
	defer release()
	// Seules les lignes suffisantes aux têtes connues entrent : une ligne aux têtes inconnues ne dit rien
	// de la part des têtes de l'arme et la diluerait.
	dbRows, err := db.QueryContext(ctx, `
SELECT a.weapon_id,
       SUM(LEAST(a.hits, a.shots))::DOUBLE AS hits,
       SUM(a.head_hits)::BIGINT            AS head_hits
FROM match_weapon_accuracy_latest a
WHERE a.sufficient AND a.head_hits IS NOT NULL
GROUP BY a.weapon_id`)
	if err != nil {
		if isTableNotFoundErr(err) {
			return nil, games.ErrCapabilityNotSupported
		}
		slog.ErrorContext(ctx, "WeaponAccuracyRepo: head totals query failed", "slug", slug, "err", err)
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponHeadTotals: query: %w", err)
	}
	defer dbRows.Close()
	type total struct {
		id   int64
		hits float64
		head int64
	}
	var totals []total
	ids := make([]int64, 0, 64)
	for dbRows.Next() {
		var (
			id UBigint
			t  total
		)
		if err := dbRows.Scan(&id, &t.hits, &t.head); err != nil {
			return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponHeadTotals: scan: %w", err)
		}
		t.id = id.Int64()
		totals = append(totals, t)
		ids = append(ids, t.id)
	}
	if err := dbRows.Err(); err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadWeaponHeadTotals: rows: %w", err)
	}
	meta := r.resolveIDsMeta(ctx, slug, ids)
	out := make([]weaponprecision.WeaponHeadTotal, 0, len(totals))
	for _, t := range totals {
		out = append(out, weaponprecision.WeaponHeadTotal{
			WeaponID: weaponKeyOf(t.id, meta), Key: meta[t.id].weaponKey, Hits: t.hits, HeadHits: t.head,
		})
	}
	return out, nil
}

// LoadMatchShotCounters charge le compteur du jeu (tirs et touches de la feuille du match).
func (r *WeaponAccuracyRepo) LoadMatchShotCounters(
	ctx context.Context,
	slug string,
	filters port.WeaponAccuracyFilters,
) ([]domain.MatchShotCounter, error) {
	if err := filters.Validate(); err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadMatchShotCounters: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var sb strings.Builder
	args := make([]any, 0, len(filters.MatchIDs)+len(filters.XUIDs)+1)
	for _, id := range filters.MatchIDs {
		args = append(args, id)
	}
	sb.WriteString(`
SELECT p.match_id, p.xuid, p.shots_fired, p.shots_hit
FROM match_participants p
WHERE p.match_id IN (`)
	sb.WriteString(Placeholders(len(filters.MatchIDs)))
	sb.WriteString(`)`)
	appendXUIDFilter(&sb, &args, "p.xuid", port.WeaponKillFilters{Gamertag: filters.Gamertag, XUIDs: filters.XUIDs})

	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadMatchShotCounters: shared reader: %w", err)
	}
	defer release()
	dbRows, err := db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		if isTableNotFoundErr(err) {
			return nil, games.ErrCapabilityNotSupported
		}
		slog.ErrorContext(ctx, "WeaponAccuracyRepo: shot counters query failed", "slug", slug, "err", err)
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadMatchShotCounters: query: %w", err)
	}
	defer dbRows.Close()
	var out []domain.MatchShotCounter
	for dbRows.Next() {
		var (
			c          domain.MatchShotCounter
			fired, hit sql.NullInt64
		)
		if err := dbRows.Scan(&c.MatchID, &c.XUID, &fired, &hit); err != nil {
			return nil, fmt.Errorf("WeaponAccuracyRepo.LoadMatchShotCounters: scan: %w", err)
		}
		if fired.Valid {
			c.ShotsFired = &fired.Int64
		}
		if hit.Valid {
			c.ShotsHit = &hit.Int64
		}
		out = append(out, c)
	}
	if err := dbRows.Err(); err != nil {
		return nil, fmt.Errorf("WeaponAccuracyRepo.LoadMatchShotCounters: rows: %w", err)
	}
	return out, nil
}

// queryFilmByMatch lit la vue du film, lignes suffisantes ou non (le calcul sait qu'un film existe).
func (r *WeaponAccuracyRepo) queryFilmByMatch(
	ctx context.Context, f port.WeaponAccuracyFilters,
) ([]matchWeaponRow, error) {
	var sb strings.Builder
	args := make([]any, 0, len(f.MatchIDs)+len(f.XUIDs)+1)
	for _, id := range f.MatchIDs {
		args = append(args, id)
	}
	sb.WriteString(`
SELECT a.match_id, a.xuid, a.weapon_id, a.shots, a.hits,
       (a.shots_approx > 0 OR a.hits_approx > 0) AS approx, a.head_hits, a.sufficient
FROM match_weapon_accuracy_latest a
WHERE a.match_id IN (`)
	sb.WriteString(Placeholders(len(f.MatchIDs)))
	sb.WriteString(`)`)
	appendXUIDFilter(&sb, &args, "a.xuid", port.WeaponKillFilters{Gamertag: f.Gamertag, XUIDs: f.XUIDs})
	return r.scanMatchWeaponRows(ctx, sb.String(), args, true)
}

// queryNativeByMatch lit la table native (Halo 5) : toute ligne est suffisante, sans têtes.
func (r *WeaponAccuracyRepo) queryNativeByMatch(
	ctx context.Context, f port.WeaponAccuracyFilters,
) ([]matchWeaponRow, error) {
	var sb strings.Builder
	args := make([]any, 0, len(f.MatchIDs)+len(f.XUIDs)+1)
	for _, id := range f.MatchIDs {
		args = append(args, id)
	}
	sb.WriteString(`
SELECT wa.match_id, wa.xuid, wa.weapon_id, wa.shots_fired, wa.shots_landed
FROM weapon_accuracy wa
WHERE wa.match_id IN (`)
	sb.WriteString(Placeholders(len(f.MatchIDs)))
	sb.WriteString(`)`)
	appendXUIDFilter(&sb, &args, "wa.xuid", port.WeaponKillFilters{Gamertag: f.Gamertag, XUIDs: f.XUIDs})
	return r.scanMatchWeaponRows(ctx, sb.String(), args, false)
}

// scanMatchWeaponRows exécute une des deux lectures ; film = true : colonnes approx, head_hits, sufficient.
func (r *WeaponAccuracyRepo) scanMatchWeaponRows(
	ctx context.Context, q string, args []any, film bool,
) ([]matchWeaponRow, error) {
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("shared reader: %w", err)
	}
	defer release()
	dbRows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query by match: %w", err)
	}
	defer dbRows.Close()
	var out []matchWeaponRow
	for dbRows.Next() {
		var (
			row  matchWeaponRow
			id   UBigint
			head sql.NullInt64
		)
		if film {
			err = dbRows.Scan(&row.matchID, &row.xuid, &id, &row.shots, &row.hits, &row.approx, &head, &row.sufficient)
		} else {
			var landed int64
			err = dbRows.Scan(&row.matchID, &row.xuid, &id, &row.shots, &landed)
			row.hits, row.sufficient = float64(landed), true
		}
		if err != nil {
			return nil, fmt.Errorf("scan by match: %w", err)
		}
		row.weaponID = id.Int64()
		if head.Valid {
			row.headHits = &head.Int64
		}
		out = append(out, row)
	}
	if err := dbRows.Err(); err != nil {
		return nil, fmt.Errorf("rows by match: %w", err)
	}
	return out, nil
}

// resolveIDsMeta résout les armes d'une liste d'identifiants ; map vide sans metadata.
func (r *WeaponAccuracyRepo) resolveIDsMeta(ctx context.Context, slug string, ids []int64) map[int64]weaponResolved {
	if r.pdb == nil || r.pdb.Metadata == nil || len(ids) == 0 {
		return nil
	}
	return resolveWeaponMeta(ctx, r.pdb.Metadata, slug, ids)
}

func matchWeaponIDs(rows []matchWeaponRow) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.weaponID)
	}
	return ids
}

// foldMatchWeaponRows réunit les identifiants d'une même arme par (match, joueur) et pose clé, libellé
// (dans la langue de la requête) et classe. L'ordre de première apparition est conservé.
func foldMatchWeaponRows(
	ctx context.Context, raw []matchWeaponRow, meta map[int64]weaponResolved,
) []port.WeaponAccuracyMatchRow {
	type cle struct{ match, xuid, weapon string }
	locale := ctxkeys.Locale(ctx)
	idx := make(map[cle]int, len(raw))
	out := make([]port.WeaponAccuracyMatchRow, 0, len(raw))
	for _, r := range raw {
		key := weaponKeyOf(r.weaponID, meta)
		k := cle{r.matchID, r.xuid, key}
		i, ok := idx[k]
		if !ok {
			row := port.WeaponAccuracyMatchRow{WeaponPrecisionRow: domain.WeaponPrecisionRow{
				MatchID: r.matchID, XUID: r.xuid, WeaponID: key, Sufficient: r.sufficient,
			}}
			if m, found := meta[r.weaponID]; found {
				if !m.label.Empty() {
					row.Label = m.displayLabel(locale)
				}
				row.Class = m.class
			}
			idx[k] = len(out)
			out = append(out, row)
			i = len(out) - 1
		}
		o := &out[i]
		o.Shots += r.shots
		o.Hits += r.hits
		o.Approx = o.Approx || r.approx
		o.Sufficient = o.Sufficient && r.sufficient
		o.HeadHits = sumHeadHits(o.HeadHits, r.headHits)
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
