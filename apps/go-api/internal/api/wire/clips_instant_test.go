package wire

// clips_instant_test.go — la date d'un clip rangé est celle de son moment dans le match, pas celle du rendu.

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"levelup/go-api/internal/platform/duckdb"
)

const (
	clipInstantMatch  = "39910eb1-8c01-4e26-bc60-965cb2dcc789"
	clipInstantOldTop = "0a0a0a0a-8c01-4e26-bc60-965cb2dcc789"
)

// clipInstantRepo : un registre en mémoire avec un match d'il y a trois semaines (coup d'envoi 25 s après le début), un
// match sans coup d'envoi lu et une ligne dont l'heure de début est absente.
func clipInstantRepo(t *testing.T, start time.Time) *duckdb.ReplayRegistryRepo {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	const layout = "2006-01-02 15:04:05"
	for _, q := range []string{
		`CREATE TABLE match_registry (match_id VARCHAR, map_name VARCHAR, map_id VARCHAR, pair_name VARCHAR, pair_id VARCHAR, is_firefight BOOLEAN,
			start_time TIMESTAMP, start_time_utc TIMESTAMPTZ, real_start_time TIMESTAMP)`,
		`INSERT INTO match_registry (match_id, start_time, start_time_utc, real_start_time) VALUES
			('` + clipInstantMatch + `', TIMESTAMP '` + start.Format(layout) + `', TIMESTAMPTZ '` + start.Format(layout) + `+00',
			 TIMESTAMP '` + start.Add(25*time.Second).Format(layout) + `'),
			('` + clipInstantOldTop + `', TIMESTAMP '` + start.Format(layout) + `', TIMESTAMPTZ '` + start.Format(layout) + `+00', NULL)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return duckdb.NewReplayRegistryRepo(db, nil)
}

// Un clip rendu aujourd'hui pour un match d'il y a trois semaines porte la date du match, plus le coup d'envoi, plus le
// décalage du moment sur l'horloge du match.
func TestClipMomentInstant_MatchDIlYATroisSemaines(t *testing.T) {
	start := time.Now().UTC().Add(-21 * 24 * time.Hour).Truncate(time.Second)
	repo := clipInstantRepo(t, start)
	offset := int64(754_000)

	got := clipMomentInstant(context.Background(), repo, "t", clipInstantMatch, &offset)
	want := start.Add(25*time.Second + 754*time.Second)
	if got == nil || !got.Equal(want) {
		t.Fatalf("date du clip = %v, attendue %v (début du match + coup d'envoi + décalage)", got, want)
	}
	if time.Since(*got) < 20*24*time.Hour {
		t.Errorf("date du clip = %v : c'est la date du rendu, pas celle du match", got)
	}

	// La forme courte de l'identifiant désigne le même match.
	if short := clipMomentInstant(context.Background(), repo, "t", "39910eb1", &offset); short == nil || !short.Equal(want) {
		t.Errorf("forme courte : %v, attendue %v", short, want)
	}
}

// Sans coup d'envoi rangé, l'horloge part du début du match ; sans décalage du moment, la date du match seule ; match
// inconnu : aucune date (le rendu servira, journalisé).
func TestClipMomentInstant_Replis(t *testing.T) {
	start := time.Now().UTC().Add(-21 * 24 * time.Hour).Truncate(time.Second)
	repo := clipInstantRepo(t, start)
	ctx := context.Background()
	offset := int64(10_000)

	if got := clipMomentInstant(ctx, repo, "t", clipInstantOldTop, &offset); got == nil || !got.Equal(start.Add(10*time.Second)) {
		t.Errorf("coup d'envoi inconnu : %v, attendu %v", got, start.Add(10*time.Second))
	}
	if got := clipMomentInstant(ctx, repo, "t", clipInstantMatch, nil); got == nil || !got.Equal(start) {
		t.Errorf("décalage absent : %v, attendu la date du match %v", got, start)
	}
	if got := clipMomentInstant(ctx, repo, "t", "ffffffff-0000-4000-8000-000000000000", &offset); got != nil {
		t.Errorf("match inconnu : %v, attendu aucune date", got)
	}
}
