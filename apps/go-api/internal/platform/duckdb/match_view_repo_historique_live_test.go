package duckdb

// match_view_repo_historique_live_test.go — LES LECTURES D'HISTORIQUE DE LA PAGE D'UN MATCH LISENT
// LE LIVE. Un snapshot ne porte que les matchs complets à l'heure de son cut : une lecture qui
// agrège plusieurs matchs y rendrait un compte trop bas, sans erreur.

import (
	"context"
	"reflect"
	"testing"
	"time"

	"levelup/go-api/internal/migration"
)

// semerHistoriqueLive pose, pour chaque match, moi et un coéquipier contre un adversaire, et un frag
// de moi sur l'adversaire assisté par le coéquipier.
func semerHistoriqueLive(t *testing.T, pdb *PlayerDB, matchs ...string) {
	t.Helper()
	base := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	for i, m := range matchs {
		tacMatch(t, pdb, m, tacCarteA, base.Add(time.Duration(i)*time.Hour))
		tacParticipant(t, pdb, m, tacXUIDMoi, 0, 2)
		tacParticipant(t, pdb, m, "2533274000002001", 0, 2)
		tacParticipant(t, pdb, m, "2533274000002002", 1, 3)
		tacExec(t, pdb, `UPDATE match_participants SET kills = 1, deaths = 0, assists = 0 WHERE match_id = ?`, m)
		tacExec(t, pdb, `INSERT INTO match_kill_events
			(match_id, decode_pass, decoder_rev, publishable, time_ms,
			 victim_gamertag, victim_xuid, feed_killer_gamertag, feed_killer_xuid,
			 feed_present, assist_known, assist_gamertag, assist_xuid, read_path, read_origin)
			VALUES (?, 'pass_v1', 'rev_test', TRUE, 1000, 'adv', '2533274000002002', 'moi', ?,
			 TRUE, TRUE, 'ami', '2533274000002001', 'film-walk', 'credit-concordant')`, m, tacXUIDMoi)
		ecrireResumes(t, pdb.Shared.SQLDb(), m)
	}
}

// TestMatchView_HistoriqueLitLeLiveJamaisLeSnapshot : la page d'un match PRÉSENT dans le snapshot
// rend les mêmes chiffres d'historique que le live, y compris les matchs que le snapshot n'a pas.
func TestMatchView_HistoriqueLitLeLiveJamaisLeSnapshot(t *testing.T) {
	ctx := context.Background()
	live := newTacticalTestPlayerDB(t)
	semerHistoriqueLive(t, live, "m_ancien", "m_recent")
	sharedSnap := newTestDB(OpenMigratedMemory(t, migration.TargetShared), ":memory:")
	snap := &PlayerDB{Shared: sharedSnap, SharedReader: LegacySharedReader(sharedSnap), Metadata: live.Metadata,
		XUID: tacXUIDMoi, TitleSlug: live.TitleSlug}
	semerHistoriqueLive(t, snap, "m_ancien")

	lectures := map[string]func(*MatchViewRepo) (any, error){
		"rencontres": func(r *MatchViewRepo) (any, error) {
			return r.GetMatchEncounters(ctx, "m_ancien", tacXUIDMoi)
		},
		"statistiques de rencontre": func(r *MatchViewRepo) (any, error) {
			return r.GetMatchEncounterStats(ctx, "m_ancien", tacXUIDMoi)
		},
		"assistances échangées": func(r *MatchViewRepo) (any, error) {
			return r.GetMatchEncounterAssists(ctx, "m_ancien", tacXUIDMoi)
		},
		"moyennes du joueur": func(r *MatchViewRepo) (any, error) {
			return r.GetHistoryForAvg(ctx, tacXUIDMoi)
		},
		"moyennes des autres joueurs": func(r *MatchViewRepo) (any, error) {
			return r.GetHistoryForAvgBulk(ctx, []string{"2533274000002001", "2533274000002002"})
		},
	}
	for nom, lire := range lectures {
		t.Run(nom, func(t *testing.T) {
			lu := func(r *MatchViewRepo) any {
				v, err := lire(r)
				if err != nil {
					t.Fatalf("lecture : %v", err)
				}
				return v
			}
			attendu := lu(NewMatchViewRepo(live, tacXUIDMoi))
			tronque := lu(NewMatchViewRepo(snap, tacXUIDMoi))
			if reflect.DeepEqual(attendu, tronque) {
				t.Fatalf("jeu d'essai muet : le live et le snapshot rendent la même chose (%+v)", attendu)
			}
			got := lu(NewMatchViewRepo(live, tacXUIDMoi).WithSharedReader(snap.SharedReader))
			if !reflect.DeepEqual(got, attendu) {
				t.Errorf("lu %+v, attendu celui du live %+v", got, attendu)
			}
		})
	}
}
