package duckdb

// match_exclusion_filter_test.go — un match que le joueur a exclu ne compte dans aucune lecture de ses
// statistiques, y revient quand il est réintégré, et reste compté pour les autres joueurs. Bases sur
// fichiers, au schéma des migrations réelles.

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/port"
)

const (
	exclXUID = "2533274800000101"
	exclAmi  = "2533274800000102"
)

// newMatchsExclusPDB : deux matchs joués par le joueur et son ami, « garde » (5 frags, 5 morts, perdu) et
// « retire » (82 frags, 1 mort, gagné), dans la même session.
func newMatchsExclusPDB(t *testing.T) *PlayerDB {
	t.Helper()
	pdb := &PlayerDB{
		Player: openMigratedFile(t, "stats.duckdb", migration.TargetPlayer),
		Shared: openMigratedFile(t, "shared.duckdb", migration.TargetShared),
		XUID:   exclXUID, Gamertag: "Exclu", TitleSlug: "halo_infinite",
	}
	ctx := context.Background()
	day := time.Date(2026, 6, 1, 20, 0, 0, 0, time.UTC)
	for i, m := range []struct {
		id                     string
		kills, deaths, outcome int
	}{{"garde", 5, 5, 3}, {"retire", 82, 1, 2}} {
		start := day.Add(time.Duration(i) * 24 * time.Hour)
		if _, err := pdb.Shared.Exec(ctx, `INSERT INTO match_registry (match_id, start_time, start_time_utc, playlist_id, playlist_name)
			VALUES (?, ?, ?, 'pl', 'Partie rapide')`, m.id, start, start); err != nil {
			t.Fatal(err)
		}
		for _, xuid := range []string{exclXUID, exclAmi} {
			if _, err := pdb.Shared.Exec(ctx, `INSERT INTO match_participants (match_id, xuid, team_id, outcome, kills, deaths, assists)
				VALUES (?, ?, 0, ?, ?, ?, 0)`, m.id, xuid, m.outcome, m.kills, m.deaths); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := pdb.Shared.Exec(ctx, `INSERT INTO medals_earned (match_id, xuid, medal_name_id, count) VALUES (?, ?, 100, 1)`,
			m.id, exclXUID); err != nil {
			t.Fatal(err)
		}
		if _, err := pdb.Player.Exec(ctx, `INSERT INTO player_match_enrichment
			(match_id, performance_score, session_id, session_label, is_with_friends, stage)
			VALUES (?, 50, '1', 'Session', TRUE, 'legacy')`, m.id); err != nil {
			t.Fatal(err)
		}
	}
	return pdb
}

// lecteursDesStatistiques : nombre de matchs (ou valeur) que chaque lecteur compte pour le joueur.
var lecteursDesStatistiques = map[string]struct {
	lire       func(ctx context.Context, pdb *PlayerDB) (int, error)
	avec, sans int
}{
	"historique canonique": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewPlayerMatchesRepo(pdb).Load(ctx, port.PlayerMatchFilters{})
		return len(rows), err
	}, 2, 1},
	"filtres": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewFiltersRepo(pdb).LoadMatchesForFilters(ctx)
		return len(rows), err
	}, 2, 1},
	"nombre de matchs": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		return NewFiltersRepo(pdb).GetPlayerMatchCount(ctx)
	}, 2, 1},
	"statistiques": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewStatsRepo(pdb).LoadStatsMatches(ctx)
		return len(rows), err
	}, 2, 1},
	"sessions": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewSessionsRepo(pdb).LoadSessionMatches(ctx)
		return len(rows), err
	}, 2, 1},
	"sessions de l'accueil": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewHomeRepo(pdb).LoadHomeSessions(ctx)
		return len(rows), err
	}, 2, 1},
	"matchs avec amis": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		ids, err := NewSquadRepo(pdb).loadWithFriendsMatchIDs(ctx)
		return len(ids), err
	}, 2, 1},
	"médailles": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewMedalsRepo(pdb).LoadMedalTotals(ctx, exclXUID)
		if err != nil || len(rows) == 0 {
			return 0, err
		}
		return int(rows[0].TotalCount), nil
	}, 2, 1},
	"comparaison, joueur": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		s, err := NewCompareRepo(pdb).GetLocalStats(ctx, exclXUID, "halo_infinite")
		if err != nil {
			return 0, err
		}
		return s.Matches, nil
	}, 2, 1},
	"comparaison, autre joueur": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		s, err := NewCompareRepo(pdb).GetLocalStats(ctx, exclAmi, "halo_infinite")
		if err != nil {
			return 0, err
		}
		return s.Matches, nil
	}, 2, 2},
	"coéquipier, page d'un autre": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		rows, err := NewPlayerMatchesRepo(pdb).Load(ctx, port.PlayerMatchFilters{IncludeExcluded: true})
		return len(rows), err
	}, 2, 2},
	"rencontres, page d'un autre match": {rencontresSurLaPage("garde"), 2, 1},
	"rencontres, page du match exclu":   {rencontresSurLaPage("retire"), 2, 2},
	"meilleur FDA du profil": {func(ctx context.Context, pdb *PlayerDB) (int, error) {
		var s port.PlayerSnapshot
		NewPlayerSnapshotStore(pdb).FillSharedAggregates(ctx, &s)
		return int(s.BestKDA), nil
	}, 82, 1},
}

// rencontresSurLaPage : matchs joués avec l'ami, lus par la page du match `matchID` ; ses deux lectures
// (tableau et détail) doivent s'accorder.
func rencontresSurLaPage(matchID string) func(ctx context.Context, pdb *PlayerDB) (int, error) {
	return func(ctx context.Context, pdb *PlayerDB) (int, error) {
		repo := NewMatchViewRepo(pdb, exclXUID)
		tableau, err := repo.GetMatchEncounters(ctx, matchID, exclXUID)
		if err != nil {
			return 0, err
		}
		detail, err := repo.GetMatchEncounterStats(ctx, matchID, exclXUID)
		if err != nil {
			return 0, err
		}
		if len(tableau) != 1 || len(detail) != 1 || tableau[0].CountTogether != detail[0].AllyCount+detail[0].EnemyCount {
			return 0, fmt.Errorf("tableau %+v et détail %+v ne s'accordent pas", tableau, detail)
		}
		return tableau[0].CountTogether, nil
	}
}

func TestMatchExclu_SortDesStatistiquesEtYRevient(t *testing.T) {
	pdb := newMatchsExclusPDB(t)
	ctx := context.Background()
	repo := NewMatchExclusionRepo(pdb)
	verifier := func(etape string, exclu bool) {
		t.Helper()
		for nom, l := range lecteursDesStatistiques {
			want := l.avec
			if exclu {
				want = l.sans
			}
			got, err := l.lire(ctx, pdb)
			if err != nil {
				t.Errorf("%s, %s : %v", etape, nom, err)
			} else if got != want {
				t.Errorf("%s, %s : %d, attendu %d", etape, nom, got, want)
			}
		}
	}

	verifier("avant exclusion", false)
	if changed, err := repo.SetExclusion(ctx, "retire", true); err != nil || !changed {
		t.Fatalf("SetExclusion(true) = %v, %v", changed, err)
	}
	verifier("match exclu", true)
	if changed, err := repo.SetExclusion(ctx, "retire", false); err != nil || !changed {
		t.Fatalf("SetExclusion(false) = %v, %v", changed, err)
	}
	verifier("match réintégré", false)
}

// Une base sans la vue d'enrichissement n'exclut rien et n'échoue pas ; une base illisible laisse la page
// servie sans masquage, et l'erreur n'est pas mise en cache.
func TestExcludedMatchIDs_BaseSansVueOuIllisible(t *testing.T) {
	ctx := context.Background()
	sansVue := &PlayerDB{Player: openVideFile(t), XUID: "x-sans-vue", TitleSlug: "halo_infinite"}
	if ids, err := sansVue.ExcludedMatchIDs(ctx); err != nil || len(ids) != 0 {
		t.Fatalf("base sans vue : %v, %v ; attendu aucun exclu, aucune erreur", ids, err)
	}
	if got := (*PlayerDB)(nil).SQLWithoutExcluded(ctx, "m.match_id"); got != "" {
		t.Errorf("sans base : %q, attendu aucune clause", got)
	}

	pdb := newMatchsExclusPDB(t)
	pdb.XUID = "x-illisible"
	markExcluded(t, pdb, "retire")
	annule, cancel := context.WithCancel(ctx)
	cancel()
	if got := pdb.SQLWithoutExcluded(annule, "m.match_id"); got != "" {
		t.Errorf("lecture en échec : %q, attendu aucune clause", got)
	}
	if ids, err := pdb.ExcludedMatchIDs(ctx); err != nil || !slices.Equal(ids, []string{"retire"}) {
		t.Errorf("lecture suivante : %v, %v ; attendu [retire]", ids, err)
	}
	if got, want := pdb.SQLWithoutExcluded(ctx, "m.match_id"), " AND m.match_id NOT IN ('retire')"; got != want {
		t.Errorf("clause = %q, attendu %q", got, want)
	}
}

// openVideFile ouvre une base sans aucune table.
func openVideFile(t *testing.T) *DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "vide.duckdb")
	sqlDB, err := sql.Open("duckdb", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return newTestDB(sqlDB, path)
}
