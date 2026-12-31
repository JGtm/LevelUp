// Package archlint — match_exclusion_guard_test.go : un lecteur de platform/duckdb qui exclut la Campagne
// exclut aussi les matchs que le joueur a retirés de ses statistiques.
//
// Les fonctions de campagneSeule ne posent que la Campagne ; les méthodes masquage* et resoudreMasquage* de
// PlayerDB posent les deux. Un appel direct des premières hors de lecteursGardantLesExclus est refusé :
// un match exclu y compterait encore. Le garde de la Campagne (campaign_exclusion_guard_test.go) oblige tout
// lecteur des matchs d'un joueur à poser l'une ou l'autre.
package archlint

import (
	"go/ast"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// campagneSeule : les résolveurs qui ne posent que l'exclusion de la Campagne.
var campagneSeule = map[string]bool{
	"SQLResolveCampaignExclusion":       true,
	"SQLExcludeCampaignVariants":        true,
	"SQLExcludeCampaignByMatchID":       true,
	"SQLExcludeAllCampaignByMatchID":    true,
	"SQLExcludeCampaignByMatchIDCtx":    true,
	"SQLResolveCampaignExclusionCtx":    true,
	"resolveCampaignExclusion":          true,
	"resolveCampaignExclusionByMatchID": true,
	"excludeCampaignClause":             true,
	"excludeCampaignByMatchID":          true,
	"excludeAllCampaignByMatchID":       true,
}

// lecteursGardantLesExclus : déclarations qui appellent un résolveur de campagneSeule, avec la date et la
// raison pour lesquelles un match exclu y reste. Une entrée sans appel fait rougir le test.
var lecteursGardantLesExclus = map[string]string{
	// Exclusion appliquée ailleurs dans la même lecture.
	"internal/platform/duckdb/match_history_repo.go:MatchHistoryRepo.loadSharedHistory":  "2026-12-31 : l'historique porte is_excluded et le service retire ces lignes après avoir compté les placements",
	"internal/platform/duckdb/player_matches_repo.go:PlayerMatchesRepo.buildSharedQuery": "2026-12-31 : branche IncludeExcluded, lecture d'un coéquipier pour la page d'un autre joueur",
	"internal/platform/duckdb/profilerepo/repo.go:Repo.masquageMR":                       "2026-12-31 : pose les deux masques",
	"internal/platform/duckdb/prestige/prestige_baseline_provider.go:measureBase":        "2026-12-31 : la clause des exclus arrive par playerWhere",
	"internal/platform/duckdb/prestige/prestige_metric_film.go:filmScope":                "2026-12-31 : la clause des exclus arrive par playerScope.where",
	// Liste de matchs fournie par l'appelant, déjà sans les exclus.
	"internal/platform/duckdb/killsource_weapon_kills_repo.go:buildKillSourceWeaponQuery": "2026-12-31 : liste de matchs obligatoire, déjà filtrée",
	"internal/platform/duckdb/weapon_kills_repo.go:buildWeaponKillsQuery":                 "2026-12-31 : liste de matchs obligatoire, déjà filtrée",
	"internal/platform/duckdb/weapon_kills_repo.go:buildKillMechanicsQuery":               "2026-12-31 : liste de matchs obligatoire, déjà filtrée",
	"internal/platform/duckdb/weapon_kills_repo.go:appendMechanicBranch":                  "2026-12-31 : liste de matchs obligatoire, déjà filtrée",
	"internal/platform/duckdb/squad_vehicle_repo.go:lireCampDuJoueur":                     "2026-12-31 : camp du joueur sur une liste de matchs donnée",
	"internal/platform/duckdb/objective_team_rows_repo.go:LoadObjectiveTeamRowsForPlayer": "2026-12-31 : lignes jointes aux matchs du moteur de notes, qui retire les exclus",
	// Le match lui-même reste consultable, et la navigation passe par lui.
	"internal/platform/duckdb/solo_lives_repo.go:SoloLivesRepo.lireParJoueur":                             "2026-12-31 : liste de matchs obligatoire, déjà filtrée par les pages de statistiques ; sert aussi la page du match",
	"internal/platform/duckdb/match_view_repo_neighbors_skill.go:MatchViewRepo.GetMatchNeighbors":         "2026-12-31 : navigation entre matchs, pas une statistique",
	"internal/platform/duckdb/match_view_repo_neighbors_skill.go:MatchViewRepo.GetMatchNeighborsFiltered": "2026-12-31 : navigation entre matchs, pas une statistique",
	"internal/platform/duckdb/replay_same_map_repo.go:ReplaySameMapRepo.MatchesOnMap":                     "2026-12-31 : rejeux à préparer, pas une statistique",
	// Dernier match joué : un repère de temps, exclu ou non.
	"internal/platform/duckdb/player_snapshot_store.go:PlayerSnapshotStore.FillSharedAggregates":      "2026-12-31 : dernier match joué seulement ; les agrégats passent par masquageParMatch",
	"internal/platform/duckdb/post_sync_progression_store.go:PostSyncProgressionStore.LastMatchTimes": "2026-12-31 : dates des derniers matchs joués",
	// Plusieurs joueurs, ou aucun : l'exclusion est le choix d'un seul joueur sur ses propres statistiques.
	"internal/platform/duckdb/match_view_repo_extras.go:MatchViewRepo.GetHistoryForAvgBulk":                            "2026-12-31 : moyennes des autres joueurs du match, jamais celles du propriétaire de la base",
	"internal/platform/duckdb/leaderboard_world_repo.go:LeaderboardRepo.GetStatLeaderboard":                            "2026-12-31 : classement entre joueurs",
	"internal/platform/duckdb/prestige/prestige_squad_match_provider.go:PrestigeSquadMatchProvider.SquadUsualContexts": "2026-12-31 : matchs communs d'une escouade",
	"internal/platform/duckdb/prestige/prestige_squad_match_provider.go:PrestigeSquadMatchProvider.candidateMatches":   "2026-12-31 : matchs communs d'une escouade",
	"internal/platform/duckdb/profilerepo/dims_validity.go:Repo.ValidityParticipants":                                  "2026-12-31 : validité d'une mesure sur tous les joueurs de la période",
	"internal/platform/duckdb/filters_repo.go:FiltersRepo.GetMatchCount":                                               "2026-12-31 : nombre de matchs de la base partagée, tous joueurs",
	"internal/platform/duckdb/queries.go:Q11GamertagSearch":                                                            "2026-12-31 : recherche de joueurs, sans base joueur",
	"internal/platform/duckdb/cross_game_repo.go:CountCrossTitleCooccurrences":                                         "2026-12-31 : rencontres entre titres, sans base joueur",
	"internal/platform/duckdb/catalog_repo.go:CatalogRepo.playlistsPlayedByXUID":                                       "2026-12-31 : playlists déjà jouées, sans base joueur",
	"internal/platform/duckdb/historyrepo/repo.go:Repo.ReadHistoryProgress":                                            "2026-12-31 : avancement de l'import de l'historique",
}

func TestLecteursExcluentLesMatchsRetires(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a échoué")
	}
	goAPIRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	paquets, err := chargerPaquetsCampagne(goAPIRoot, "internal/platform/duckdb")
	if err != nil {
		t.Fatal(err)
	}
	vues := map[string]bool{}
	var violations []string
	for _, p := range paquets {
		for _, d := range p.decls {
			if strings.HasPrefix(d.cle, "internal/platform/duckdb/campaign_exclusion.go:") ||
				strings.HasPrefix(d.cle, "internal/platform/duckdb/match_exclusion_filter.go:") ||
				strings.HasPrefix(d.cle, "internal/platform/duckdb/sqlfrag/") || !appelleCampagneSeule(d.noeud) {
				continue
			}
			if _, permis := lecteursGardantLesExclus[d.cle]; permis {
				vues[d.cle] = true
				continue
			}
			violations = append(violations, d.cle+" (ligne "+strconv.Itoa(d.ligne)+")")
		}
	}
	for cle, raison := range lecteursGardantLesExclus {
		if len(raison) < 12 || raison[:2] != "20" {
			t.Errorf("%s : l'entrée commence par une date et porte une raison", cle)
		}
		if !vues[cle] {
			t.Errorf("%s : entrée périmée, la retirer", cle)
		}
	}
	sort.Strings(violations)
	if len(violations) > 0 {
		t.Errorf("lecteur qui masque la Campagne mais garde les matchs exclus par le joueur : passer par les "+
			"méthodes masquage* / resoudreMasquage* de PlayerDB, ou une entrée datée et justifiée de "+
			"lecteursGardantLesExclus :\n  %s", strings.Join(violations, "\n  "))
	}
}

// appelleCampagneSeule dit si la déclaration appelle un résolveur de campagneSeule.
func appelleCampagneSeule(n ast.Node) bool {
	trouve := false
	ast.Inspect(n, func(x ast.Node) bool {
		if appel, ok := x.(*ast.CallExpr); ok && campagneSeule[nomAppele(appel.Fun)] {
			trouve = true
		}
		return !trouve
	})
	return trouve
}
