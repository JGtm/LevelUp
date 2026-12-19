package skill

// lusr_gap_scan.go — détecteur read-only de « trous d'intérieur » LUSR.
//
// Un trou d'intérieur = un match LUSR-ÉLIGIBLE, SANS ligne canonique
// rating_type='LUSR' dans match_skill_rank, ET SOUS le watermark chronologique
// de son groupe (player_skill_state_v2_latest.last_match_at). Autrement dit : le
// scoreur a fait avancer le watermark du groupe PAR-DESSUS ce match sans jamais
// écrire sa note (arrivée hors-ordre → skippedAlready permanent, cf. incident
// ac313879 / JGtm). C'est un trou RÉEL et PERMANENT, réparable seulement par
// replay chronologique (RecomputeLUSRCanonical).
//
// Distinct du « récent-en-attente » : un match éligible sans note mais AU-DESSUS
// du watermark n'a simplement pas encore été scoré — il le sera au prochain cycle,
// ce n'est pas une anomalie.
//
// Le détecteur RÉUTILISE loadShadowMatches (même filtre SQL) + le prédicat
// classifyLUSREligibility (mêmes checks rosters/équilibre/outcome) que le
// scoreur : source unique d'éligibilité, garde-rail
// lusr_eligibility_guardrail_test.go. Read-only, best-effort, aucun write.

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"levelup/go-api/internal/ctxkeys"
)

// LUSRGapMatch identifie un match sans note LUSR (trou d'intérieur ou récent).
type LUSRGapMatch struct {
	MatchID   string
	Group     string    // chaîne LUSR (playlist_group)
	PairName  string    // libellé playlist source (pair_name), pour l'affichage
	StartTime time.Time // canonique UTC (COALESCE start_time_utc/start_time)
}

// LUSRGroupGaps agrège l'état LUSR d'un groupe pour un joueur.
type LUSRGroupGaps struct {
	Group         string
	Eligible      int            // matchs LUSR-éligibles du groupe
	Rated         int            // parmi eux, ceux avec une ligne rating_type='LUSR'
	InteriorGaps  []LUSRGapMatch // éligibles SANS note ET sous le watermark (permanents)
	PendingRecent int            // éligibles SANS note ET au-dessus du watermark (attente)
}

// LUSRGapReport est le résultat d'un scan pour un joueur.
type LUSRGapReport struct {
	XUID   string
	Groups []LUSRGroupGaps
	// Agrégats tous groupes confondus (pratiques pour métriques/alerte).
	TotalEligible      int
	TotalRated         int
	TotalInteriorGaps  int
	TotalPendingRecent int
}

// ScanLUSRGaps calcule les trous LUSR d'un joueur. Read-only sur les deux DBs :
// sharedDB (candidats + rosters + watermark) et playerDB (lignes LUSR notées via
// la vue _latest). Best-effort côté caller (timeout-gardé, cf.
// runDualRowSentinelBestEffort) ; ici on retourne l'erreur brute.
//
// playerDB nil (pas de player DB) ou table match_skill_rank absente → ensemble
// des notés vide : tout éligible non-rated devient trou/pending selon le
// watermark (dégradation propre, pas d'erreur).
func ScanLUSRGaps(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string) (*LUSRGapReport, error) {
	return scanLUSRGaps(ctx, playerDB, sharedDB, xuid, nil)
}

// InteriorGapsAmong rend les trous d'intérieur LUSR du joueur parmi les matchs `ids` seulement : même lecture et
// mêmes prédicats que [ScanLUSRGaps] (chaîne, éligibilité, filigrane), l'éligibilité n'étant évaluée que pour ces
// matchs. Sert au post-sync, qui demande si un match qu'il vient de ranger est arrivé sous le filigrane de son
// groupe. Read-only ; aucun identifiant, aucun trou.
func InteriorGapsAmong(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string, ids []string) ([]LUSRGapMatch, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	among := make(map[string]bool, len(ids))
	for _, id := range ids {
		among[id] = true
	}
	rep, err := scanLUSRGaps(ctx, playerDB, sharedDB, xuid, among)
	if err != nil {
		return nil, err
	}
	var out []LUSRGapMatch
	for _, g := range rep.Groups {
		out = append(out, g.InteriorGaps...)
	}
	return out, nil
}

// scanLUSRGaps : le corps de [ScanLUSRGaps]. among non nil restreint le scan aux matchs qu'il porte.
func scanLUSRGaps(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string, among map[string]bool) (*LUSRGapReport, error) {
	if sharedDB == nil {
		return nil, fmt.Errorf("ScanLUSRGaps: sharedDB nil")
	}
	candidates, err := loadShadowMatches(ctx, sharedDB, xuid)
	if err != nil {
		return nil, fmt.Errorf("ScanLUSRGaps.loadShadowMatches: %w", err)
	}
	rated, err := loadRatedLUSRMatchIDs(ctx, playerDB)
	if err != nil {
		return nil, fmt.Errorf("ScanLUSRGaps.loadRated: %w", err)
	}
	watermarks, err := loadGroupWatermarks(ctx, sharedDB, xuid)
	if err != nil {
		return nil, fmt.Errorf("ScanLUSRGaps.loadWatermarks: %w", err)
	}

	byGroup := make(map[string]*LUSRGroupGaps)
	title := ctxkeys.TitleSlug(ctx)
	for _, m := range candidates {
		if among != nil && !among[m.matchID] {
			continue
		}
		group := GetLUSRChainForTitle(title, m.pairName)
		if group == "" {
			continue // pas de chaîne LUSR → pas un match éligible (skippedChain)
		}
		if !classifyLUSREligibility(ctx, sharedDB, m).eligible {
			continue // FFA / ≠ 2 équipes / déséquilibré / outcome non scorable
		}
		g := byGroup[group]
		if g == nil {
			g = &LUSRGroupGaps{Group: group}
			byGroup[group] = g
		}
		g.Eligible++
		if rated[m.matchID] {
			g.Rated++
			continue
		}
		// Non noté : trou d'intérieur (sous le watermark) vs récent-en-attente.
		// Sous le watermark = le scoreur considère ce match « déjà vu »
		// (skippedAlready, prédicat partagé lusrWatermarkCovers) → note définitivement
		// absente = trou permanent. Pas de watermark (groupe jamais scoré) → rien
		// n'a encore été traité, donc « en attente », pas un trou.
		if lusrWatermarkCovers(watermarks[group], m.startTime) {
			g.InteriorGaps = append(g.InteriorGaps, LUSRGapMatch{
				MatchID: m.matchID, Group: group, PairName: m.pairName, StartTime: m.startTime,
			})
		} else {
			g.PendingRecent++
		}
	}
	return buildGapReport(xuid, byGroup), nil
}

// buildGapReport assemble le rapport final + les agrégats depuis la map par groupe.
func buildGapReport(xuid string, byGroup map[string]*LUSRGroupGaps) *LUSRGapReport {
	rep := &LUSRGapReport{XUID: xuid}
	for _, g := range byGroup {
		rep.Groups = append(rep.Groups, *g)
		rep.TotalEligible += g.Eligible
		rep.TotalRated += g.Rated
		rep.TotalInteriorGaps += len(g.InteriorGaps)
		rep.TotalPendingRecent += g.PendingRecent
	}
	return rep
}

// loadRatedLUSRMatchIDs retourne l'ensemble des match_id ayant une ligne
// rating_type='LUSR' dans le player DB. Lecture sur la vue _latest (règle ART
// n°2 : jamais la table brute). playerDB nil ou table absente → set vide, nil
// (dégradation propre : match jamais migré / joueur sans player DB).
func loadRatedLUSRMatchIDs(ctx context.Context, playerDB *sql.DB) (map[string]bool, error) {
	set := make(map[string]bool)
	if playerDB == nil {
		return set, nil
	}
	// Table absente (player DB pas migrée append-only) → pas une erreur.
	if _, err := playerDB.ExecContext(ctx, `SELECT 1 FROM match_skill_rank_latest LIMIT 0`); err != nil {
		return set, nil
	}
	rows, err := playerDB.QueryContext(ctx,
		`SELECT match_id FROM match_skill_rank_latest WHERE rating_type = 'LUSR'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		set[id] = true
	}
	return set, rows.Err()
}

// loadGroupWatermarks retourne last_match_at par groupe pour le joueur, depuis la
// vue _latest (règle ART n°2). Un groupe absent = jamais scoré (nil dans la map).
// Deux consommateurs : ce détecteur et le pré-filtre du shadow, lu sur le lecteur
// avant toute prise d'écrivain (selectShadowWorkUnderRead, skill_v2_watermark.go).
func loadGroupWatermarks(ctx context.Context, sharedDB *sql.DB, xuid string) (map[string]*time.Time, error) {
	rows, err := sharedDB.QueryContext(ctx,
		`SELECT playlist_group, last_match_at
		   FROM player_skill_state_v2_latest
		  WHERE xuid = ?`, xuid)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck
	out := make(map[string]*time.Time)
	for rows.Next() {
		var group string
		var lastMatchAt sql.NullTime
		if err := rows.Scan(&group, &lastMatchAt); err != nil {
			return nil, err
		}
		if lastMatchAt.Valid {
			t := lastMatchAt.Time
			out[group] = &t
		} else {
			out[group] = nil
		}
	}
	return out, rows.Err()
}

// maxIDsParRequete borne la liste d'identifiants d'une requête `IN (...)`.
const maxIDsParRequete = 500

// TrackedMatesOf rend, triés, les participants des matchs `ids` que `tracked` déclare suivis, hors `owner`. Lecture
// seule de la base partagée.
func TrackedMatesOf(ctx context.Context, sharedDB *sql.DB, owner string, tracked func(xuid string) bool, ids []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for chunk := range slices.Chunk(ids, maxIDsParRequete) {
		args := make([]any, 0, len(chunk)+1)
		args = append(args, owner)
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := sharedDB.QueryContext(ctx,
			`SELECT DISTINCT xuid FROM match_participants WHERE xuid <> '' AND xuid <> ? AND match_id IN (`+
				strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")+`)`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var xuid string
			if err := rows.Scan(&xuid); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if !seen[xuid] && tracked(xuid) {
				seen[xuid] = true
				out = append(out, xuid)
			}
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(out)
	return out, nil
}
