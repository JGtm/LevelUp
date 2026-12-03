// Package sqlfrag — sql_fragments.go : fragments SQL canoniques.
//
// Centralise les expressions SQL répétées dans les repositories DuckDB pour
// éviter les divergences (revue 2026-04-29 axe 6 DETTE 11 — `IsBot` SQL
// répété 8 fois, bugs causés par ces duplications).
//
// Convention :
//   - Préfixer les noms par SQL (ex: SQLIsBot)
//   - Ne pas paramétrer les noms de tables/alias — laisser le repository
//     les composer. Exceptions (fonctions) : SQLStartTimeCanonical(alias) —
//     l'expression référence la colonne aliasée deux fois ; SQLIsBotCol(col) /
//     SQLIsNotBotCol(col) — les copies utilisaient des préfixes variables
//     (mp.xuid, opp.xuid), un const nu re-divergeait (34 copies constatées).
//   - Toujours utiliser ces fragments via concaténation explicite, pas via
//     fmt.Sprintf (lisibilité + audit grep).
package sqlfrag

import (
	"strings"

	"levelup/go-api/internal/analysis"
)

// SQLIsBotCol construit le prédicat SQL « colonne = xuid de bot » pour la colonne
// donnée (préfixe d'alias inclus : "xuid", "mp.xuid", "opp.xuid"…). Source unique
// du prédicat bot (préfixe bid(*), aligné sur analysis.IsBot côté Go). Le garde-rail
// archlint/no_raw_isbot_literal_test.go interdit le littéral brut ailleurs.
//
// Deux régimes d'usage selon le consommateur :
//   - chaîne backtick exécutée directement : concaténer
//     `... WHERE ` + sqlfrag.SQLIsNotBotCol("mp.xuid") + ` ...`
//   - template fmt.Sprintf : l'injecter comme ARGUMENT %s (le `%` interne de
//     'bid(%' n'est PAS réinterprété par Sprintf), JAMAIS dans la chaîne de format.
//
// H2 (2026-07-04) : remplace les ex-const nues SQLIsBot/SQLIsNotBot (0 consommateur
// SQL — centralisation abandonnée, 34 copies littérales re-divergées) — cf. leçon
// CLAUDE.md règle 6.
func SQLIsBotCol(col string) string { return col + " LIKE 'bid(%'" }

// SQLIsNotBotCol est le prédicat opposé (exclusion des bots) pour la colonne donnée.
func SQLIsNotBotCol(col string) string { return col + " NOT LIKE 'bid(%'" }

// Note : les prédicats d'issue (win/loss/tie) NE sont PAS des fragments const
// (ils dépendent du titre — MT-06 / PMT-5). Construire l'expression via le
// resolver d'issues : `duckdb.outcomeSQLEq(ctx, col, canonical.OutcomeWin, "outcome = 2")`.
// Les ex-const `SQLIsWin` / `SQLWinRateExpr` (codées en dur `outcome = 2`) ont été
// retirées (0 consommateur) au profit de ce seam title-aware.

// SQLKDRExpr est l'expression SQL canonique pour calculer un K/D ratio
// agrégé (sum(kills)/max(1,sum(deaths))). Aligné sur analysis.KDR.
//
// Note : c'est un KDR sur totaux, distinct de avg(KDR per match). Pour le
// "K/D moyen affiché" produit, préférer cette agrégation totaliste qui est
// stable face aux matchs aux scores extrêmes.
const SQLKDRExpr = `CAST(SUM(kills) AS DOUBLE) / NULLIF(SUM(deaths), 0)`

// SQLStartTimeCanonical est l'expression SQL canonique du timestamp de début
// de match, en UTC. Elle applique la règle CLAUDE.md n°8 : ne JAMAIS filtrer
// ni trier sur `start_time` brut — toujours COALESCE avec `start_time_utc`
// puis interpréter `start_time` en UTC. Toute divergence de cette expression
// a causé des décalages de fuseau (DETTE first_joined_time).
//
// alias est le préfixe de table (ex "mr", "r") ; "" pour une colonne non
// qualifiée. Les garde-rails vivent dans
// internal/archlint/no_raw_start_time_literal_test.go (le chemin
// analysis/start_time_canonical_test.go cité ici jusqu'au 2026-08-03 n'a jamais
// existé) : ils interdisent, hors de ce helper et de son délégué
// duckdb.StartTimeCanonicalSQL, la recopie du littéral, l'ORDER BY / CAST AS DATE
// sur start_time brut, et toute expression composée à la main autour de
// start_time_utc — c'est cette dernière forme qui a produit le bug 1.3
// (COALESCE mal parenthésé, AT TIME ZONE hors de la parenthèse).
//
// Usage :
//
//	`... ORDER BY ` + sqlfrag.SQLStartTimeCanonical("mr") + ` DESC`
func SQLStartTimeCanonical(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return "COALESCE(" + prefix + "start_time_utc, " + prefix + "start_time AT TIME ZONE 'UTC')"
}

// SQLT0Ms rend LE coup d'envoi d'un match en millisecondes depuis son début canonique (le
// countdown d'avant-match) : l'écart entre `real_start_time` et le début canonique, NULL quand
// le coup d'envoi est inconnu. Le consommateur ne remplace pas ce NULL de son côté : il passe
// par `timeline.ForMatch` (Go) ou par [SQLGameplayDurationMs] (SQL), qui portent la règle
// unique (inconnu = la chronologie part du début du match).
// SOURCE UNIQUE de l'expression : garde-rails `archlint/no_raw_real_start_offset_test.go` et
// `archlint/kickoff_read_guard_test.go`.
func SQLT0Ms(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return "CASE WHEN " + prefix + "real_start_time IS NOT NULL THEN " +
		"epoch_ms(" + prefix + "real_start_time AT TIME ZONE 'UTC') - epoch_ms(" + SQLStartTimeCanonical(alias) + ") END"
}

// SQLParticipantFantome rend le prédicat « cette ligne de match_participants est un FANTÔME » : un joueur
// compté dans le lobby qui n'a jamais joué (kills, morts, assistances et score personnel tous mesurés à zéro,
// une connexion suivie d'un départ immédiat). Un fantôme ne figure pas sur la feuille de match et ne fait pas
// partie d'une équipe : tout lecteur qui reconstitue une équipe (feuille de match, part d'objectif) l'écarte par
// ce fragment, sans quoi deux surfaces comptent un joueur de plus que l'autre. Une ligne dont les quatre colonnes
// sont NULL (match sans stats détaillées) n'est PAS un fantôme.
func SQLParticipantFantome(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	cols := []string{"kills", "deaths", "assists", "personal_score"}
	zeros := make([]string, len(cols))
	mesures := make([]string, len(cols))
	for i, c := range cols {
		zeros[i] = "COALESCE(" + prefix + c + ", 0) = 0"
		mesures[i] = prefix + c + " IS NOT NULL"
	}
	return "(" + strings.Join(zeros, " AND ") + " AND (" + strings.Join(mesures, " OR ") + "))"
}

// SQLMatchEndMs rend la fin du JEU d'un match en millisecondes epoch : le début canonique plus la durée du
// match (`duration_seconds`), ce que dit la chronologie des temps forts (le dernier tombe en médiane 1,3 s avant
// elle). L'heure de fin du registre (`end_time_utc`, `end_time`) n'est que le repli d'un match sans durée (absente ou à 0 : une durée nulle ferait une fenêtre vide) : l'API la
// donne APRÈS l'écran de fin, environ 29 s plus tard sur une partie sur cinq, donc un lecteur qui borne une fenêtre
// de jeu sur elle compte une queue vide. Les lecteurs d'une borne de fin du jeu passent par ce fragment ;
// `archlint/match_end_fragment_test.go` interdit la lecture directe de l'heure de fin pour cet usage.
func SQLMatchEndMs(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return "COALESCE(CASE WHEN COALESCE(" + prefix + "duration_seconds, 0) > 0 THEN epoch_ms(" + SQLStartTimeCanonical(alias) +
		") + " + prefix + "duration_seconds * 1000 END, epoch_ms(" + prefix + "end_time_utc), epoch_ms(" + prefix + "end_time))"
}

// SQLGameplayDurationMs rend LA durée de jeu d'un match en millisecondes : la durée du match
// (`duration_seconds`, countdown compris) moins le coup d'envoi ([SQLT0Ms]), bornée à 0. Coup
// d'envoi inconnu : la durée de jeu vaut la durée du match ; durée absente : 0. Même calcul que
// `timeline.ForMatch` / `domain.MatchTimeline.GameplayDurationMs`, écrit une fois côté SQL.
func SQLGameplayDurationMs(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return "GREATEST(0, COALESCE(" + prefix + "duration_seconds, 0) * 1000 - COALESCE(" + SQLT0Ms(alias) + ", 0))"
}

// SQLDansFenetreRetention rend le predicat « ce match est DANS la fenetre de retention des
// artefacts de rejeu », a comparer a la borne rendue par [BorneRetention].
//
// IL NE SUFFIT PAS A DIRE QU'UN MATCH SERA CUIT : la file en exige davantage (cf.
// [SQLEligibleALaCuisson]). Il ne s'emploie seul que pour repondre a « ce match est-il
// encore dans la fenetre », jamais a « la file le reprendra ».
//
// L'horodatage passe par le fragment canonique (regle n 8) : `start_time` brut trierait et
// filtrerait faux. ATTENTION, LE PREDICAT PEUT VALOIR NULL : les deux horodatages du
// registre sont nullables, et `NULL >= x` vaut NULL. Ne jamais le scanner seul dans un
// `bool` — [SQLEligibleALaCuisson] le protege par un `IS NOT NULL` en amont du AND.
func SQLDansFenetreRetention(alias string) string {
	return SQLStartTimeCanonical(alias) + " >= ?"
}

// SQLModeNonGere rend le predicat « le rejeu 2D ne gere pas le mode de ce match » : le
// match est du PvE Firefight, que l'application ne rejoue pas (decision du 2026-10-15). C'est
// le drapeau du REGISTRE (`match_registry.is_firefight`), pose a la synchronisation — jamais
// un nom de mode ni un slug.
//
// UNE SEULE FORMULATION, pour tout ce qui fabrique ou sert un rejeu : la file post-sync
// ([SQLEligibleALaCuisson]), `backfill-replay`, l'action admin, le service de rejeu, le choix
// des rejeux de la demo. Le garde-rail `archlint/no_replay_firefight_literal_test.go` interdit
// le litteral `is_firefight` dans ces fichiers. Vaut FALSE (jamais NULL) pour une ligne sans
// drapeau.
func SQLModeNonGere(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return "COALESCE(" + prefix + "is_firefight, FALSE)"
}

// SQLEligibleALaCuisson rend le predicat « la file de cuisson des artefacts de rejeu
// reprendra ce match », avec ses parametres DANS L'ORDRE.
//
// # UNE SEULE DEFINITION, PARCE QUE DEUX PROMESSES CONTRADICTOIRES SONT PIRES QU'AUCUNE
//
// Deux composants repondent a cette question : la FILE
// (`sync/replayartifacts.requeteQueueRecente`), qui decide ce qu'elle cuit, et la LECTURE
// TACTIQUE, qui annonce a l'utilisateur ce qui va l'etre (`matchs_en_attente` contre
// `matchs_non_cuisables`). Si la seconde est plus large que la premiere, la page promet une
// cuisson que rien ne fera — et l'utilisateur attend indefiniment un ecran qui ne se
// remplira pas. C'est arrive : la premiere version comptait « en attente » les matchs dont
// le FILM EST DEFINITIVEMENT PERDU. Le garde-rail
// `internal/archlint/no_retention_window_inline_test.go` interdit toute autre formulation.
//
// # LES QUATRE CONDITIONS
//
//	FILM PAS PERDU      `backfill_completed & bitFilmAbsent = 0`. Le marqueur est TERMINAL :
//	                    l'etape 1.57 le pose quand le film rend 404 ou 0 chunk, et il vaut
//	                    pour ~29 % du parc. Un match marque ne sera jamais cuit.
//	MODE GERE           `NOT` [SQLModeNonGere] : le Firefight n'est ni cuit ni compte « en
//	                    attente ».
//	DATABLE             les deux horodatages du registre sont nullables. Un match sans date
//	                    ne peut ni etre ordonne par recence ni etre situe dans la fenetre :
//	                    la file ne le prend pas.
//	DANS LA FENETRE     seulement si la retention est bornee (`mois > 0`).
//
// # LE PREDICAT NE VAUT JAMAIS NULL, ET C'EST DELIBERE
//
// `IS NOT NULL` precede la comparaison de fenetre : en logique ternaire SQL,
// `FALSE AND NULL` vaut FALSE. Le resultat se scanne donc sans risque dans un `bool` nu.
// Sans cet ordre, un match a horodatages NULL faisait echouer le scan
// (`converting NULL to bool`) et rendait 500 sur TOUTE la lecture de la carte.
func SQLEligibleALaCuisson(alias string, mois int, bitFilmAbsent int64) (string, []any) {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	sql := "COALESCE(" + prefix + "backfill_completed, 0) & ? = 0" +
		" AND NOT " + SQLModeNonGere(alias) +
		" AND " + SQLStartTimeCanonical(alias) + " IS NOT NULL"
	args := []any{bitFilmAbsent}
	if borne, bornee := analysis.BorneRetention(mois); bornee {
		sql += " AND " + SQLDansFenetreRetention(alias)
		args = append(args, borne)
	}
	return sql, args
}
