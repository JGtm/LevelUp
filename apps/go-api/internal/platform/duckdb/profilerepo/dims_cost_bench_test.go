package profilerepo

// dims_cost_bench_test.go — coût de lecture de la série d'un cap (ascension.DimensionSamples.LoadAxisSamples,
// appelée à chaque ouverture de Progresser) sur des bases migrées au schéma réel, remplies de matchs
// synthétiques : 8 humains par match, un match toutes les 2 heures. Les familles de film sont fermées
// (le titre de test n'en déclare aucune) : seuls le tableau des scores et les lignes d'objectif sont lus.
// Mesure : go test ./internal/platform/duckdb/profilerepo -run '^$' -bench BenchmarkCapSeries -benchtime 5x

import (
	"context"
	"fmt"
	"testing"
	"time"

	"levelup/go-api/internal/games"
	"levelup/go-api/internal/service/ascension"
)

const benchHumans = 8

func benchSeed(b *testing.B, matches int) (*Repo, time.Time) {
	b.Helper()
	pdb := dimsEnv(b)
	ctx := context.Background()
	end := dimsDay
	if _, err := pdb.Shared.Exec(ctx, fmt.Sprintf(`
		INSERT INTO match_registry (match_id, start_time)
		SELECT 'b' || i, TIMESTAMP '%s' - to_hours(2 * i)::INTERVAL FROM range(%d) t(i)`,
		end.Format("2006-01-02 15:04:05"), matches)); err != nil {
		b.Fatalf("registre: %v", err)
	}
	if _, err := pdb.Shared.Exec(ctx, fmt.Sprintf(`
		INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
			personal_score, max_killing_spree, time_played_seconds, shots_hit, shots_fired)
		SELECT 'b' || m.i, CASE WHEN p.j = 0 THEN '%s' ELSE 'xuid-b' || p.j END, 'gt' || p.j, p.j %% 2, 2,
			5 + (m.i + p.j) %% 9, 4 + (m.i * p.j) %% 7, (m.i + p.j) %% 6, 1000, 3, 600,
			20 + (m.i * 7 + p.j * 13) %% 60, 100
		FROM range(%d) m(i), range(%d) p(j)`, dimsMe, matches, benchHumans)); err != nil {
		b.Fatalf("participants: %v", err)
	}
	return New(pdb), end
}

func benchCapSeries(b *testing.B, matches int, films bool, since func(end time.Time) time.Time) {
	repo, end := benchSeed(b, matches)
	samples := ascension.NewDimensionSamples(ascension.Scope{
		XUID: dimsMe, Dims: repo, Has: func(games.CapabilityKey) bool { return films }, KillJournal: films,
	})
	ctx := context.Background()
	b.ResetTimer()
	var n int
	for i := 0; i < b.N; i++ {
		got, err := samples.LoadAxisSamples(ctx, dimsMe, "halo_infinite", "shooting", "all", since(end), end)
		if err != nil {
			b.Fatal(err)
		}
		n = len(got)
	}
	b.ReportMetric(float64(n), "points")
}

// Un cap de deux mois : environ 700 matchs depuis son départ.
func BenchmarkCapSeries_DeuxMois(b *testing.B) {
	benchCapSeries(b, 3000, false, func(end time.Time) time.Time { return end.AddDate(0, 0, -60) })
}

// Pire cas : un cap vieux de douze mois (borne de lecture des mesures), 3 000 matchs.
func BenchmarkCapSeries_DouzeMois(b *testing.B) {
	benchCapSeries(b, 4400, false, func(end time.Time) time.Time { return end.AddDate(0, -12, 0) })
}

// Mêmes lectures avec toutes les familles de film ouvertes sur des tables de film VIDES : le coût de requête
// par famille (une lecture par famille, bornée à la liste des matchs), sans le volume de lignes d'un vrai film.
func BenchmarkCapSeries_DouzeMoisFamillesOuvertes(b *testing.B) {
	benchCapSeries(b, 4400, true, func(end time.Time) time.Time { return end.AddDate(0, -12, 0) })
}

// Un cap de deux mois, familles de film ouvertes sur tables vides.
func BenchmarkCapSeries_DeuxMoisFamillesOuvertes(b *testing.B) {
	benchCapSeries(b, 3000, true, func(end time.Time) time.Time { return end.AddDate(0, 0, -60) })
}
