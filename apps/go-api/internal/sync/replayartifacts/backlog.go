package replayartifacts

// backlog.go — LE RATTRAPAGE DE L'ÉTAPE 1.58.
//
// # LE DÉFAUT QUE CE FICHIER CORRIGE
//
// L'étape ne voyait que `insertedIDs` : UNE tentative, à l'instant de l'insertion du match.
// Or le film Theater se publie APRÈS la partie — il n'est pas rare qu'il manque encore au
// moment où le cycle insère le match. Une tentative unique, ratée, n'était jamais reprise :
// le match n'ayant plus jamais le statut « inséré », plus rien ne le regardait.
//
// Mesure du 2026-09-01 : UN artefact sur les 222 matchs des 90 derniers jours, et les 50
// artefacts locaux sont tous d'anciens matchs cuits à la main. L'étape 1.57, elle, a un
// rattrapage depuis le 2026-08-29 (`killcollector.backlogAJour` + `ordonnancer`) ; ce fichier
// est son pendant.
//
// # CE QUE LE RATTRAPAGE REGARDE, ET CE QU'IL NE REGARDE PAS
//
// La QUEUE RÉCENTE du registre, et elle seule : les [BacklogHorizon] matchs les plus récents
// de la fenêtre de rétention, dont l'artefact est ABSENT du disque. Trois bornes, trois
// raisons :
//
//	horizon de lecture      Une fois la queue récente couverte, le retard est VIDE et l'étape
//	                        s'arrête d'elle-même. Sans cette borne, un dépôt de plusieurs
//	                        milliers de matchs verrait le fil de l'eau réclamer indéfiniment
//	                        des films expirés depuis des années. Le solde historique relève de
//	                        `levelup backfill-replay`, et c'est déjà ce que dit le garde-fou `maxPerCycle`.
//	présence du FICHIER     Le prédicat le moins cher qui existe : un `os.Stat` (par la porte, sous l'une ou l'autre forme). Le prédicat
//	                        complet (version de schéma + compteurs de joueur) lit et
//	                        désérialise l'artefact ENTIER — acceptable sur les quelques matchs
//	                        insérés d'un cycle, ruineux sur tout l'horizon à chaque cycle.
//	                        Le rattrapage répond donc à « ce match n'a AUCUN rejeu », qui est
//	                        exactement le défaut mesuré ; la réparation des artefacts appauvris
//	                        reste au chemin des matchs insérés, qui a les faits sous la main.
//	marqueur terminal       Un film expiré côté serveur Halo (~29 % du corpus) ne reviendra
//	                        jamais. Le registre le SAIT et le dit dans `backfill_completed`.
//
// # RÉSIDU ASSUMÉ
//
// Un match récent dont le film n'existera jamais mais que rien n'a encore marqué est retenté à
// chaque cycle, jusqu'à ce que des matchs plus récents l'aient chassé de l'horizon. Le coût d'une tentative est UN appel qui rend « absent », et la passe est bornée par
// son budget de temps : le pire cas est un cycle d'appels stériles, jamais un cycle sans fin.

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sqlfrag"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/sync/matchflags"
)

// BacklogHorizon : l'horizon de lecture SOUS LA CAPACITÉ FilmCatchUp ([BacklogHorizonHeberge] sinon). Il borne la LECTURE du retard, pas le travail (le travail est borné par le temps, puis
// par maxPerCycle). Il décide pourtant jusqu'où le rattrapage voit : le prédicat « l'artefact existe
// sur disque » s'applique APRÈS la lecture du registre, donc une fois les matchs les plus récents
// cuits, la fenêtre ne glisse pas vers les plus anciens. L'horizon doit donc couvrir l'historique
// qu'un joueur synchronise (plus de mille matchs mesurés) et dépasser [maxPerCycle], sans quoi le
// garde-fou ne serait jamais atteint et le retard publié plafonnerait à sa différence avec lui. Une
// lecture coûte les identifiants et un `os.Stat` par match, pas un décodage. Le solde plus ancien que
// l'horizon relève de `levelup backfill-replay`.
const BacklogHorizon = 2000

// BacklogHorizonHeberge : l'horizon de lecture du retard HORS de la capacité FilmCatchUp (serveur hébergé). Une
// lecture coûte les identifiants et un `os.Stat` par match, à chaque cycle et pour chaque joueur, deux fois
// (rattrapage de la cuisson, puis des dérivés) : 2000 matchs y pèseraient sans que la borne de
// [RejeuxParCycleHeberge] leur laisse de quoi servir. La fenêtre des matchs les plus récents suffit à qui ne
// rattrape pas l'arriéré.
const BacklogHorizonHeberge = 64

// BudgetParCycle : LA LIMITE DE DURÉE de la passe, et la seule qui la borne vraiment.
//
// Un film coûte de quelques secondes à plus d'une minute de décodage, et le pont disque télécharge
// en plus des dizaines de Mo : le nombre de films ne dit rien de la durée. Sans budget, un lot de
// gros films rallongerait un cycle de synchronisation, et tout ce qui vient après (PSA, agrégats,
// médias) attendrait derrière. Le budget arrête la passe ENTRE deux matchs ; le solde repart au
// cycle suivant, l'étape étant idempotente (l'artefact déjà à jour n'est pas reconstruit). Valeur
// alignée sur `killcollector.PostSyncBudget` ; `maxPerCycle` n'est qu'un garde-fou derrière lui.
const BudgetParCycle = 5 * time.Minute

// bitFilmAbsent : le marqueur terminal « film 404/expiré, 0 chunk disponible » du registre.
//
// ⚠ IL EST PARTAGÉ, ET CE N'EST PAS UN DÉTAIL. Il est POSÉ par l'étape 1.57 (kill source) et
// LU par le rattrapage de cette même étape (`killcollector.backlogAJour`) ; ce fichier en est
// le second usager.
//
// L'ÉTAPE 1.55 EN ÉTAIT LE POSEUR HISTORIQUE, et le marqueur s'appelait alors
// `MBitWeaponKillsNoFilm`. Sa suppression (lot arme-source-unique, 2026-09-01) a transféré la
// pose à l'étape 1.57 — qui télécharge le film du même match, au même moment, et constate donc
// le 404 aussi bien. La VALEUR du bit (1<<22) n'a pas bougé : elle est persistée dans
// `match_registry.backfill_completed`, on ne renumérote jamais un bit déjà posé en base.
// Sans ce marqueur, les rattrapages 1.57 et 1.58 redemanderaient à vie les ~29 % de films
// définitivement irrécupérables.
const bitFilmAbsent = matchflags.MBitFilmAbsent

// candidatARattraper : une ligne de la queue récente, telle que le registre la rend.
type candidatARattraper struct {
	matchID string
	rawName string
	mapID   string
}

// candidatsARattraper rend le travail de rattrapage du cycle (au plus `plafond` matchs) et le
// RETARD RESTANT dans l'horizon après ce prélèvement.
//
// `deja` porte les matchs que le chemin des insérés a déjà retenus : les reprendre ici les
// ferait traiter deux fois dans le même cycle.
func candidatsARattraper(
	ctx context.Context, sharedDB, metaDB *sql.DB, d Deps, deja map[string]bool, plafond int,
) (work []buildWork, restant int) {
	if sharedDB == nil {
		return nil, 0
	}
	enRetard := lireQueueRecente(ctx, sharedDB, d, deja)
	plafond = min(max(plafond, 0), len(enRetard))
	// La résolution du nom EN coûte une requête au catalogue PAR MATCH : elle ne se fait que
	// sur ce que le cycle prend réellement, jamais sur tout l'horizon.
	for _, c := range enRetard[:plafond] {
		work = append(work, buildWork{matchID: c.matchID, mapNames: nomsDeCarte(ctx, metaDB, c)})
	}
	return work, len(enRetard) - plafond
}

// nomsDeCarte rend les identités de carte candidates, dans l'ordre de préférence (nom EN du
// catalogue d'abord, nom brut du registre ensuite) — même règle que la sélection des insérés.
func nomsDeCarte(ctx context.Context, metaDB *sql.DB, c candidatARattraper) []string {
	var names []string
	if en := resolveMapCanonicalName(ctx, metaDB, strings.TrimSpace(c.mapID)); en != "" {
		names = append(names, en)
	}
	if raw := strings.TrimSpace(c.rawName); raw != "" {
		names = append(names, raw)
	}
	return names
}

// lireQueueRecente lit l'horizon au registre puis écarte, sur DISQUE, ceux qui ont déjà un
// artefact. L'ordre du registre (du plus récent au plus vieux) est conservé.
func lireQueueRecente(ctx context.Context, sharedDB *sql.DB, d Deps, deja map[string]bool) []candidatARattraper {
	sqlQueue, args := requeteQueueRecente(d.RetentionMonths)
	rows, err := sharedDB.QueryContext(ctx, sqlQueue, append(args, horizonDuRetard(d))...)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: rejeu 2D — retard illisible", "err", err)
		return nil
	}
	defer func() { _ = rows.Close() }()

	paths := resolveurDeChemins(d)
	var out []candidatARattraper
	for rows.Next() {
		var id string
		var rawName, mapID sql.NullString
		if err := rows.Scan(&id, &rawName, &mapID); err != nil {
			slog.WarnContext(ctx, "post-sync: rejeu 2D — retard (scan)", "err", err)
			return out
		}
		if deja[id] || artefactPresent(paths.ReplayArtifactPath(d.TitleSlug, id)) {
			continue
		}
		out = append(out, candidatARattraper{matchID: id, rawName: rawName.String, mapID: mapID.String})
	}
	if err := rows.Err(); err != nil {
		slog.WarnContext(ctx, "post-sync: rejeu 2D — retard (rows)", "err", err)
	}
	return out
}

// requeteQueueRecente : les matchs ÉLIGIBLES à la cuisson, du plus récent au plus ancien.
// Rend le SQL et ses paramètres, sauf la limite — l'appelant l'ajoute en dernier.
//
// LE PRÉDICAT D'ÉLIGIBILITÉ EST PARTAGÉ avec la lecture tactique
// (`sqlfrag.SQLEligibleALaCuisson`), qui annonce à l'utilisateur ce que cette file
// reprendra : deux formulations, et la page promet une cuisson que rien ne fait.
//
// ⚠ LE `IS NOT NULL` DU FRAGMENT RESSERRE CETTE REQUÊTE quand la rétention est ILLIMITÉE
// (2026-09-07, lot 7.10.3) : un match sans aucun horodatage n'entre plus dans la file. Il
// n'y avait rien à en faire — `ORDER BY <canonique> DESC` ne sait pas le placer, et
// `LIMIT` de l'horizon le laissait de toute façon au hasard du tri. Sous une fenêtre bornée, la
// comparaison l'excluait déjà.
//
// ORDRE DESCENDANT, comme `killcollector.requeteBacklog` et pour la même raison : un film déjà
// expiré ne se sauve pas, et les matchs récents sont à la fois les seuls récupérables et ceux
// que l'utilisateur regarde. `start_time` brut trierait faux (règle 8) — d'où le COALESCE
// canonique.
func requeteQueueRecente(months int) (string, []any) {
	predicat, args := sqlfrag.SQLEligibleALaCuisson("r", months, int64(bitFilmAbsent))
	return `SELECT r.match_id, r.map_name, r.map_id
		FROM match_registry r
		WHERE ` + predicat + `
		ORDER BY ` + sqlfrag.SQLStartTimeCanonical("r") + ` DESC, r.match_id
		LIMIT ?`, args
}

// artefactPresent : le prédicat le moins cher qui existe. Il répond à « ce match a-t-il UN
// rejeu », pas à « son rejeu est-il au bon schéma », ni à « ses dérivés sont-ils écrits » —
// cf. l'en-tête du fichier. La question des DÉRIVÉS a son propre prédicat, tout aussi bon
// marché : `replaybuild.DerivationsUpToDate` (derivations_backlog.go, constat A2).
func artefactPresent(path string) bool {
	f, err := replayartifact.Locate(path)
	return err == nil && f.Info.Size() > 0
}

// budgetDuCycle rend le budget de durée effectif.
//
// 0 = le contrat de production, [BudgetParCycle]. Une valeur NÉGATIVE veut dire « déjà
// épuisé » : c'est ainsi que les tests prouvent que la garde existe et qu'elle s'applique AVANT
// le premier match, sans attendre cinq minutes ni décoder quoi que ce soit.
// perCycle rend le plafond de matchs du cycle : celui des Deps, sinon [maxPerCycle].
func perCycle(d Deps) int {
	if d.PerCycle > 0 {
		return d.PerCycle
	}
	return maxPerCycle
}

// horizonDuRetard rend le nombre de matchs lus au registre : celui des Deps, sinon [BacklogHorizon].
func horizonDuRetard(d Deps) int {
	if d.Horizon > 0 {
		return d.Horizon
	}
	return BacklogHorizon
}

func budgetDuCycle(d Deps) time.Duration {
	if d.Budget != 0 {
		return d.Budget
	}
	return BudgetParCycle
}

// selectBuildWork lit les identités de carte des matchs insérés et applique la fenêtre de
// rétention (months <= 0 = illimité). Les matchs de mode non géré (Firefight) n'en sortent
// jamais : le rejeu ne les fabrique pas. metaDB peut être nil (pas de résolution EN : map_name
// brut seul, même dégradation que le backfill CLI).
func selectBuildWork(
	ctx context.Context, sharedDB, metaDB *sql.DB, insertedIDs []string, months int,
) []buildWork {
	if len(insertedIDs) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(insertedIDs)), ",")
	args := make([]any, 0, len(insertedIDs))
	for _, id := range insertedIDs {
		args = append(args, id)
	}
	q := fmt.Sprintf(`SELECT match_id, map_name, map_id, %s AS start_canonical
		FROM match_registry WHERE match_id IN (%s) AND NOT %s`,
		sqlfrag.SQLStartTimeCanonical("match_registry"), placeholders, sqlfrag.SQLModeNonGere(""))
	rows, err := sharedDB.QueryContext(ctx, q, args...)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: sélection rejeu échouée", "err", err)
		return nil
	}
	defer func() { _ = rows.Close() }()

	cutoff, _ := analysis.BorneRetention(months)
	var out []buildWork
	for rows.Next() {
		var id string
		var rawName, mapID sql.NullString
		var start sql.NullTime
		if err := rows.Scan(&id, &rawName, &mapID, &start); err != nil {
			slog.WarnContext(ctx, "post-sync: sélection rejeu (scan)", "err", err)
			return out
		}
		if months > 0 && start.Valid && start.Time.Before(cutoff) {
			continue // hors fenêtre de rétention : le backfill CLI reste libre de le faire
		}
		out = append(out, buildWork{matchID: id, mapNames: nomsDeCarte(ctx, metaDB,
			candidatARattraper{matchID: id, rawName: rawName.String, mapID: mapID.String}), priorite: domain.BuildPriorityInsere,
			start: start.Time})
	}
	if err := rows.Err(); err != nil {
		slog.WarnContext(ctx, "post-sync: sélection rejeu (rows)", "err", err)
	}
	return out
}

// resolveMapCanonicalName résout le nom EN d'une carte par son asset UGC (asset_translations).
// Best-effort : metaDB nil ou nom absent → "" (le candidat brut reste).
func resolveMapCanonicalName(ctx context.Context, metaDB *sql.DB, mapID string) string {
	if metaDB == nil || mapID == "" {
		return ""
	}
	var en string
	err := metaDB.QueryRowContext(ctx,
		`SELECT name FROM asset_translations WHERE asset_type = 'map' AND asset_id = ? AND lang = 'en-US'`,
		mapID).Scan(&en)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(en)
}

// prioriserLeRattrapage relève à domain.BuildPriorityRecent les matchs du rattrapage synchronisés
// depuis moins de analysis.AnalysisPendingWindow : ceux que l'indicateur « Analyse en cours »
// montre au joueur (film publié après le premier cycle, coéquipier suivi dont le cycle n'a pas
// inséré le match). Les autres restent à domain.BuildPriorityRattrapage.
//
// Une requête courte sur les seuls matchs retenus, dans le segment de lecture de la sélection ;
// en échec, le rattrapage garde sa priorité de base (journalisé) — jamais le cycle.
func prioriserLeRattrapage(ctx context.Context, sharedDB *sql.DB, rattrapage []buildWork, now time.Time) {
	if sharedDB == nil || len(rattrapage) == 0 {
		return
	}
	ids := make([]string, 0, len(rattrapage))
	for _, w := range rattrapage {
		ids = append(ids, w.matchID)
	}
	// L'âge se juge en Go, comme la règle de l'indicateur (analysis.AnalysisPendingParts) : une
	// seule définition de « récent », pas une seconde borne SQL.
	rows, err := sharedDB.QueryContext(ctx, `SELECT match_id, first_sync_at FROM match_registry
		WHERE first_sync_at IS NOT NULL AND match_id IN (`+duckdbpkg.Placeholders(len(ids))+`)`,
		duckdbpkg.ToAnySlice(ids)...)
	if err != nil {
		slog.WarnContext(ctx, "post-sync: rejeu 2D — âge de synchro du rattrapage illisible, priorité de base gardée",
			"err", err)
		return
	}
	defer func() { _ = rows.Close() }()
	recents := map[string]bool{}
	for rows.Next() {
		var id string
		var synchro time.Time
		if err := rows.Scan(&id, &synchro); err != nil {
			slog.WarnContext(ctx, "post-sync: rejeu 2D — âge de synchro du rattrapage (scan)", "err", err)
			return
		}
		recents[id] = now.Sub(synchro) < analysis.AnalysisPendingWindow
	}
	if err := rows.Err(); err != nil {
		slog.WarnContext(ctx, "post-sync: rejeu 2D — âge de synchro du rattrapage (rows)", "err", err)
		return
	}
	for i := range rattrapage {
		if recents[rattrapage[i].matchID] {
			rattrapage[i].priorite = domain.BuildPriorityRecent
		}
	}
}

// reglesDuLot rend les matchs du lot que le cycle a réglés : tous, sauf ceux qu'il laisse au cycle suivant. Un match
// réglé n'est pas du retard même sans artefact (mis en file chez l'ouvrier, film absent, refus, carte hors catalogue).
func reglesDuLot(work []buildWork, reprendre []string) map[string]bool {
	regles := make(map[string]bool, len(work))
	for _, w := range work {
		regles[w.matchID] = true
	}
	for _, id := range reprendre {
		delete(regles, id)
	}
	return regles
}

// retardDuJoueur rend la part du retard `retardDuTitre` qui concerne les matchs du joueur du cycle : ses matchs
// éligibles à la cuisson qui n'ont pas d'artefact et que le cycle n'a pas réglés (`regles`), sans dépasser le retard
// du titre. Sans joueur au cycle, ou sans retard, le retard du titre. Une lecture en échec rend le retard du titre :
// le report des traitements du joueur reste prudent, jamais plus court que la réalité.
func retardDuJoueur(ctx context.Context, d Deps, retardDuTitre int, regles map[string]bool) int {
	if d.XUID == "" || retardDuTitre <= 0 || d.WithRead == nil {
		return retardDuTitre
	}
	predicat, args := sqlfrag.SQLEligibleALaCuisson("r", d.RetentionMonths, int64(bitFilmAbsent))
	requete := `SELECT r.match_id FROM match_registry r
		WHERE ` + predicat + sqlfrag.SQLExcludeCampaignByMatchIDCtx(ctx, "r.match_id") + `
		  AND EXISTS (SELECT 1 FROM match_participants p WHERE p.match_id = r.match_id AND p.xuid = ?)
		ORDER BY ` + sqlfrag.SQLStartTimeCanonical("r") + ` DESC, r.match_id
		LIMIT ?`
	args = append(args, d.XUID, horizonDuRetard(d))
	paths := resolveurDeChemins(d)
	n, failed := 0, false
	d.WithRead(ctx, "replay_retard_joueur", func(sharedDB *sql.DB) {
		rows, err := sharedDB.QueryContext(ctx, requete, args...)
		if err != nil {
			slog.WarnContext(ctx, "post-sync: rejeu 2D — retard du joueur illisible, retard du titre retenu", "err", err)
			failed = true
			return
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				slog.WarnContext(ctx, "post-sync: rejeu 2D — retard du joueur (scan), retard du titre retenu", "err", err)
				failed = true
				return
			}
			if !regles[id] && !artefactPresent(paths.ReplayArtifactPath(d.TitleSlug, id)) {
				n++
			}
		}
		if err := rows.Err(); err != nil {
			slog.WarnContext(ctx, "post-sync: rejeu 2D — retard du joueur (rows), retard du titre retenu", "err", err)
			failed = true
		}
	})
	if failed {
		return retardDuTitre
	}
	return min(n, retardDuTitre)
}

// resolveurDeChemins rend le résolveur de chemins de la racine du dépôt du cycle.
func resolveurDeChemins(d Deps) *titlePkg.PathResolver { return titlePkg.NewPathResolver(d.RepoRoot) }
