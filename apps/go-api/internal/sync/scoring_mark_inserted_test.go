package sync

import (
	"context"
	"database/sql"
	"testing"
	"time"

	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/sync/replayartifacts"
)

const (
	marqueProprio   = "1000000000000001"
	marqueCoequip   = "1000000000000002"
	marqueNonSuivi  = "1000000000000003"
	marqueAdvers1   = "1000000000000004"
	marqueAdvers2   = "1000000000000005"
	marqueFiligrane = 12 * time.Hour
)

// fixtureMarquesInserees range, dans la base partagée, un match 2v2 éligible au LUSR par heure donnée (depuis le
// début de la journée de référence) et un filigrane de groupe par joueur donné.
type fixtureMarquesInserees struct {
	t        *testing.T
	sharedDB *sql.DB
	base     time.Time
}

func nouvelleFixtureMarques(t *testing.T, sharedDB *sql.DB) *fixtureMarquesInserees {
	t.Helper()
	for _, ddl := range []string{
		`CREATE SEQUENCE IF NOT EXISTS player_skill_state_v2_seq START 1`,
		`CREATE TABLE IF NOT EXISTS player_skill_state_v2 (
			id BIGINT DEFAULT nextval('player_skill_state_v2_seq') PRIMARY KEY,
			xuid VARCHAR NOT NULL, playlist_group VARCHAR NOT NULL, mu DOUBLE NOT NULL, sigma DOUBLE NOT NULL,
			experience INTEGER NOT NULL DEFAULT 0, last_match_id VARCHAR, last_match_at TIMESTAMP,
			written_at TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP))`,
		`CREATE OR REPLACE VIEW player_skill_state_v2_latest AS
			SELECT s.* FROM player_skill_state_v2 s
			JOIN (SELECT xuid, playlist_group, MAX(written_at) AS w FROM player_skill_state_v2 GROUP BY 1, 2) m
			ON s.xuid = m.xuid AND s.playlist_group = m.playlist_group AND s.written_at = m.w`,
	} {
		if _, err := sharedDB.Exec(ddl); err != nil {
			t.Fatalf("schéma de test: %v", err)
		}
	}
	return &fixtureMarquesInserees{t: t, sharedDB: sharedDB, base: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)}
}

// match range un match 2v2 éligible débuté à `base + at` ; `equipe` joue dans la première équipe (gagnante).
func (f *fixtureMarquesInserees) match(id string, at time.Duration, equipe ...string) {
	f.t.Helper()
	ts := f.base.Add(at)
	if _, err := f.sharedDB.Exec(`INSERT INTO match_registry
		(match_id, start_time, start_time_utc, pair_name, is_ranked, is_firefight, duration_seconds)
		VALUES (?, ?, ?, 'Slayer', FALSE, FALSE, 600)`, id, ts, ts); err != nil {
		f.t.Fatalf("match %s: %v", id, err)
	}
	joueurs := [][3]any{{equipe[0], 0, 2}, {equipe[1], 0, 2}, {marqueAdvers1, 1, 3}, {marqueAdvers2, 1, 3}}
	for _, j := range joueurs {
		if _, err := f.sharedDB.Exec(`INSERT INTO match_participants
			(match_id, xuid, team_id, outcome, kills, deaths, present_at_beginning, left_in_progress, time_played_seconds)
			VALUES (?, ?, ?, ?, 10, 8, TRUE, FALSE, 600)`, id, j[0], j[1], j[2]); err != nil {
			f.t.Fatalf("participant %s/%v: %v", id, j[0], err)
		}
	}
}

// filigrane pose le filigrane du groupe du joueur à `base + at`.
func (f *fixtureMarquesInserees) filigrane(xuid string, at time.Duration) {
	f.t.Helper()
	if _, err := f.sharedDB.Exec(`INSERT INTO player_skill_state_v2
		(xuid, playlist_group, mu, sigma, experience, last_match_id, last_match_at)
		VALUES (?, 'arena_slayer', 25, 5, 3, 'm_vu', ?)`, xuid, f.base.Add(at)); err != nil {
		f.t.Fatalf("filigrane %s: %v", xuid, err)
	}
}

func moteurDeMarques(suivis ...string) *SyncEngine {
	e := &SyncEngine{gamertag: "TestPlayer", xuid: marqueProprio, titleSlug: titlePkg.DefaultSlug}
	e.replayArtifacts = &replayartifacts.Hook{Tracked: func(_, xuid string) bool {
		for _, s := range suivis {
			if s == xuid {
				return true
			}
		}
		return false
	}}
	return e
}

// Un match ancien inséré (sous le filigrane du groupe du joueur) pose sa marque de rejeu des notes, que le cycle ait
// pu ou non tenir la base du joueur (base nil : verrou refusé).
func TestMarkScoringReplayForInserted_MatchAncien_PoseLaMarque(t *testing.T) {
	for _, tc := range []struct {
		nom     string
		avecDB  bool
		attendu bool
	}{{"avec base joueur", true, true}, {"verrou de la base joueur refusé", false, true}} {
		t.Run(tc.nom, func(t *testing.T) {
			playerDB, sharedDB := basesDeTest(t)
			f := nouvelleFixtureMarques(t, sharedDB)
			f.filigrane(marqueProprio, marqueFiligrane)
			f.match("m_ancien", 10*time.Hour, marqueProprio, marqueCoequip)
			var pdb *sql.DB
			if tc.avecDB {
				pdb = playerDB
			}
			moteurDeMarques().markScoringReplayForInserted(context.Background(), pdb, NewPinnedSharedAccess(sharedDB),
				[]string{"m_ancien"})
			if got := marqueDe(t, sharedDB, marqueProprio) != ""; got != tc.attendu {
				t.Fatalf("marque posée = %v, attendu %v", got, tc.attendu)
			}
		})
	}
}

// Un match inséré dans l'ordre (au-dessus du filigrane) n'a rien d'ancien : aucune marque.
func TestMarkScoringReplayForInserted_MatchDansLOrdre_AucuneMarque(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	f := nouvelleFixtureMarques(t, sharedDB)
	f.filigrane(marqueProprio, marqueFiligrane)
	f.match("m_recent", 13*time.Hour, marqueProprio, marqueCoequip)
	moteurDeMarques(marqueCoequip).markScoringReplayForInserted(context.Background(), playerDB,
		NewPinnedSharedAccess(sharedDB), []string{"m_recent"})
	if v := marqueDe(t, sharedDB, marqueProprio); v != "" {
		t.Fatalf("marque posée pour un match dans l'ordre : %q", v)
	}
}

// Un match ancien rangé par le cycle d'un joueur marque aussi ses coéquipiers SUIVIS dont le filigrane le dépasse ;
// un coéquipier non suivi n'est jamais marqué, un coéquipier suivi sans filigrane au-dessus non plus.
func TestMarkScoringReplayForInserted_Coequipiers_SeulsLesSuivisSousLeurFiligrane(t *testing.T) {
	playerDB, sharedDB := basesDeTest(t)
	f := nouvelleFixtureMarques(t, sharedDB)
	f.filigrane(marqueProprio, 5*time.Hour) // match plus récent que son filigrane : rien pour lui
	f.filigrane(marqueCoequip, marqueFiligrane)
	f.filigrane(marqueNonSuivi, marqueFiligrane)
	f.match("m_ancien", 10*time.Hour, marqueCoequip, marqueNonSuivi)
	f.match("m_du_proprio", 11*time.Hour, marqueProprio, marqueCoequip)

	moteurDeMarques(marqueCoequip).markScoringReplayForInserted(context.Background(), playerDB,
		NewPinnedSharedAccess(sharedDB), []string{"m_ancien", "m_du_proprio"})
	if marqueDe(t, sharedDB, marqueCoequip) == "" {
		t.Error("le coéquipier suivi, dont le filigrane dépasse le match, n'est pas marqué")
	}
	if v := marqueDe(t, sharedDB, marqueNonSuivi); v != "" {
		t.Errorf("coéquipier non suivi marqué : %q", v)
	}
	if v := marqueDe(t, sharedDB, marqueProprio); v != "" {
		t.Errorf("le propriétaire du cycle, dont le filigrane est plus ancien, est marqué : %q", v)
	}
}
