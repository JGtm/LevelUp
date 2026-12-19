// Package scoringreplay décide QUAND le rejeu complet des notes d'un joueur a lieu (ADR 0047, amendement S.4) ; il
// ne rejoue rien et n'écrit rien. Le rejeu complet coûte des minutes de rafales d'écriture ; trois règles évitent ceux
// qui ne servent à rien, sans rien changer à ce qu'un rejeu écrit :
//
//   - REPORT tant que le parc du joueur se construit : la publication de chaque tranche de rejeux, et chaque tranche
//     d'historique, repose la marque « notes à rejouer » ; rejouer à chaque tranche refait le même travail N fois. La
//     marque reste posée et le rejeu a lieu au cycle où le parc est construit ([Building], [DeferMark]). Une révision
//     de formule différente n'est jamais reportée. Une marque qu'aucune tranche n'a reposée depuis [StallLimit] se
//     rejoue même si l'arriéré n'est pas vide.
//   - RÉVISION RANGÉE À LA CRÉATION : une base sans révision et sans rien qu'une formule ait calculé ([HasScores]
//     faux) reçoit la révision du binaire avant ses premières notes.
//   - MARQUE POUR UN MATCH ANCIEN : un match rangé sous le filigrane LUSR de son groupe est sauté par la passe
//     incrémentale ; le post-sync pose alors la marque (compteur [CompteurTrouMarque]).
//
// Le moteur de sync (paquet sync) applique ces décisions, journalise et compte.
package scoringreplay

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"levelup/go-api/internal/sync/filmbacklog"
	"levelup/go-api/internal/sync/historystate"
)

// Compteurs expvar (ADR 0009), par titre.
const (
	// CompteurRejeuNotesReporte : étapes 1.585 qui ont laissé la marque posée parce que le parc du joueur se
	// construit encore (arriéré de rejeux du joueur, ou historique dont la fin n'a jamais été vue).
	CompteurRejeuNotesReporte = "scoring_replay_reporte_total"
	// CompteurRevisionInitialisee : bases neuves dont la révision des formules a été rangée sans rejeu.
	CompteurRevisionInitialisee = "scoring_revision_initialisee_total"
	// CompteurTrouMarque : passes incrémentales qui ont posé la marque pour un match rangé sous le filigrane.
	CompteurTrouMarque = "scoring_replay_trou_marque_total"
)

// StallLimit borne le report : au-delà de cet âge de la dernière pose de la marque, le rejeu a lieu même si le parc
// se construit encore. Douze cycles de la cadence de rattrapage (10 min) : une construction qui avance repose la
// marque à chaque tranche, une construction arrêtée ne retient pas les notes plus longtemps.
const StallLimit = 2 * time.Hour

// DeferMark dit si le rejeu d'une marque se reporte : parc en construction, révision à jour, et dernière pose connue
// et plus récente que [StallLimit].
func DeferMark(posedAt time.Time, posedKnown bool, now time.Time, building, staleRevision bool) bool {
	return building && !staleRevision && posedKnown && now.Sub(posedAt) < StallLimit
}

// Building dit si le parc du joueur se construit encore, et pourquoi : arriéré de rejeux du joueur publié par l'étape
// 1.58, ou fin de l'historique jamais vue (sous une limite quelconque). Une lecture de l'historique en échec rend
// l'erreur : l'appelant ne reporte pas.
func Building(ctx context.Context, titleSlug, xuid string, playerDB *sql.DB) (bool, string, error) {
	if n := filmbacklog.LireJoueur(titleSlug, xuid).Rejeux; n > 0 {
		return true, fmt.Sprintf("arriere_de_rejeux=%d", n), nil
	}
	seen, err := historystate.EndSeen(ctx, playerDB)
	if err != nil {
		return false, "", err
	}
	if !seen {
		return true, "historique_en_rattrapage", nil
	}
	return false, "", nil
}

// HasScores dit si une formule a déjà calculé quelque chose pour le joueur : une note de performance ou une note LUSR
// dans sa base, ou un état LUSR du joueur dans la base partagée (profil recréé : la purge ne touche pas la base
// partagée, son filigrane sauterait l'historique). Une table ou une vue absente compte comme vide.
func HasScores(ctx context.Context, playerDB, sharedDB *sql.DB, xuid string) (bool, error) {
	checks := []struct {
		db    *sql.DB
		rel   string
		query string
		args  []any
	}{
		{playerDB, "player_match_enrichment_latest",
			`SELECT COUNT(*) FROM player_match_enrichment_latest WHERE performance_score IS NOT NULL`, nil},
		{playerDB, "match_skill_rank_latest",
			`SELECT COUNT(*) FROM match_skill_rank_latest WHERE rating_type = 'LUSR'`, nil},
		{sharedDB, "player_skill_state_v2_latest",
			`SELECT COUNT(*) FROM player_skill_state_v2_latest WHERE xuid = ?`, []any{xuid}},
	}
	for _, c := range checks {
		n, err := countIfPresent(ctx, c.db, c.rel, c.query, c.args...)
		if err != nil {
			return false, fmt.Errorf("%s: %w", c.rel, err)
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}

// countIfPresent rend le compte de query, ou zéro quand la relation `rel` n'existe pas dans db.
func countIfPresent(ctx context.Context, db *sql.DB, rel, query string, args ...any) (int, error) {
	if db == nil {
		return 0, errors.New("base absente")
	}
	var present int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = ?`, rel).Scan(&present); err != nil {
		return 0, err
	}
	if present == 0 {
		return 0, nil
	}
	var n int
	if err := db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
