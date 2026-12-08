package duckdb

// final_scoreboard_film_perfect_test.go — D-19 : LES ÉLIMINATIONS PARFAITES DU BADGE SE LISENT DANS LE
// FILM QUAND IL EST LISIBLE, DANS `medals_earned` SINON. Les deux lectures du tableau final (la page du
// match et les tableaux réduits de l'historique) portent le même texte de CTE et rendent les mêmes
// valeurs, donc le même badge.

import (
	"context"
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/domain"
)

// poserMatchParfaites pose un match à deux humains dont seules les éliminations parfaites départagent :
// A a plus de frags, B a moins de morts ; les autres colonnes sont à égalité. `medals_earned` donne une
// élimination parfaite à B et aucune à A.
func poserMatchParfaites(t *testing.T, b baseNotee, match string) {
	t.Helper()
	for _, p := range []struct {
		xuid          string
		kills, deaths int
	}{{"A", 10, 5}, {"B", 8, 2}} {
		tacExec(t, b.pdb, `INSERT INTO match_participants
			(match_id, xuid, team_id, rank, outcome, kills, deaths, assists, personal_score, present_at_completion)
			VALUES (?, ?, 0, 1, 2, ?, ?, 0, 500, true)`, match, p.xuid, p.kills, p.deaths)
	}
	tacExec(t, b.pdb, `INSERT INTO medals_earned (match_id, xuid, medal_name_id, count) VALUES (?, 'B', 1512363953, 1)`, match)
}

// poserFilmParfaites range le résumé d'usage du match : lu ou non, avec les comptes du film.
func poserFilmParfaites(t *testing.T, b baseNotee, match string, lu bool, parfaites map[string]int) {
	t.Helper()
	tacExec(t, b.pdb, `INSERT INTO match_usage_films
		(match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms, frame_count, duration_ms,
		 pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json, perfect_read)
		VALUES (?, 'p1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}', ?)`, match, lu)
	for xuid, n := range parfaites {
		tacExec(t, b.pdb, `INSERT INTO match_usage_players
			(match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes, camo_ms, camo_kills,
			 overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects, grenades_thrown,
			 pad_pickups, pad_pickups_json, perfect_kills)
			VALUES (?, 'p1', 'us7', ?, 0, 0, 0, 0, 0, 0, 0, '{}', 0, 0, 0, '{}', ?)`, match, xuid, n)
	}
}

func parfaitesDe(rows []domain.ScoreboardRaw) map[string]int {
	out := map[string]int{}
	for _, r := range rows {
		out[r.XUID] = r.PerfectKills
	}
	return out
}

func TestTableauFinal_ParfaitesDuFilmChangentLeBadge(t *testing.T) {
	b := newBaseNotee(t)
	ctx := context.Background()
	poserMatchParfaites(t, b, "pf-film")
	poserFilmParfaites(t, b, "pf-film", true, map[string]int{"A": 2, "B": 1})
	poserMatchParfaites(t, b, "pf-base") // aucun résumé d'usage : medals_earned seul
	poserMatchParfaites(t, b, "pf-illisible")
	poserFilmParfaites(t, b, "pf-illisible", false, map[string]int{"A": 9})

	// Avec medals_earned seul, B est MVP et A LVP.
	base, err := LireTableauFinal(ctx, b.brute, "halo_infinite", "pf-base")
	if err != nil {
		t.Fatalf("LireTableauFinal base: %v", err)
	}
	if ext := analysis.ComputeMVPLVP(base); ext.MVPXUID != "B" || ext.LVPXUID != "A" {
		t.Fatalf("medals_earned seul : MVP %q LVP %q, attendu B et A (la mise en scène du test)", ext.MVPXUID, ext.LVPXUID)
	}

	// Le film lisible donne deux parfaites à A et une à B : les rôles s'inversent.
	film, err := LireTableauFinal(ctx, b.brute, "halo_infinite", "pf-film")
	if err != nil {
		t.Fatalf("LireTableauFinal film: %v", err)
	}
	if got := parfaitesDe(film); got["A"] != 2 || got["B"] != 1 {
		t.Fatalf("parfaites lues %v, attendu A=2 B=1 (le film)", got)
	}
	if ext := analysis.ComputeMVPLVP(film); ext.MVPXUID != "A" || ext.LVPXUID != "B" {
		t.Errorf("film lisible : MVP %q LVP %q, attendu A et B", ext.MVPXUID, ext.LVPXUID)
	}

	// Film illisible (drapeau faux) : le repli est medals_earned, même si des lignes de joueur existent.
	repli, err := LireTableauFinal(ctx, b.brute, "halo_infinite", "pf-illisible")
	if err != nil {
		t.Fatalf("LireTableauFinal repli: %v", err)
	}
	if got := parfaitesDe(repli); got["A"] != 0 || got["B"] != 1 {
		t.Errorf("film illisible : parfaites %v, attendu le repli A=0 B=1", got)
	}

	// Film lisible sans ligne pour un joueur : zéro, jamais la valeur de medals_earned.
	poserMatchParfaites(t, b, "pf-zero")
	poserFilmParfaites(t, b, "pf-zero", true, map[string]int{"A": 1})
	zero, err := LireTableauFinal(ctx, b.brute, "halo_infinite", "pf-zero")
	if err != nil {
		t.Fatalf("LireTableauFinal zéro: %v", err)
	}
	if got := parfaitesDe(zero); got["A"] != 1 || got["B"] != 0 {
		t.Errorf("film lisible sans ligne pour B : parfaites %v, attendu A=1 B=0", got)
	}
}

// Les tableaux réduits de l'historique rendent les mêmes lignes que la page du match : même badge.
func TestFinalScoreboards_ParfaitesDuFilmCommeLaPage(t *testing.T) {
	b := newBaseNotee(t)
	ctx := context.Background()
	poserMatchParfaites(t, b, "pf-film")
	poserFilmParfaites(t, b, "pf-film", true, map[string]int{"A": 2, "B": 1})
	poserMatchParfaites(t, b, "pf-base")

	got, err := NewFinalScoreboardRepo(b.pdb).LoadFinalScoreboards(ctx, []string{"pf-film", "pf-base"})
	if err != nil {
		t.Fatalf("LoadFinalScoreboards: %v", err)
	}
	for _, id := range []string{"pf-film", "pf-base"} {
		page, err := LireTableauFinal(ctx, b.brute, "halo_infinite", id)
		if err != nil {
			t.Fatalf("LireTableauFinal %s: %v", id, err)
		}
		hist, pagePerfect := analysis.ComputeMVPLVP(got[id].Rows), analysis.ComputeMVPLVP(page)
		if hist != pagePerfect {
			t.Errorf("%s : badge de l'historique %+v, badge de la page %+v", id, hist, pagePerfect)
		}
		if p, h := parfaitesDe(page), parfaitesDe(got[id].Rows); p["A"] != h["A"] || p["B"] != h["B"] {
			t.Errorf("%s : parfaites page %v, historique %v", id, p, h)
		}
	}
	if ext := analysis.ComputeMVPLVP(got["pf-film"].Rows); ext.MVPXUID != "A" {
		t.Errorf("historique, film lisible : MVP %q, attendu A", ext.MVPXUID)
	}
}

// generationsParfaitesFenetres : passes du résumé d'usage par match. Deux, pour que la fenêtre de la
// dernière passe ait quelque chose à départager.
const generationsParfaitesFenetres = 2

// TestTableauFinal_ParfaitesDuFilm_FenetresBornees (ADR 0036 I2) : dix matchs au résumé d'usage, deux
// demandés ; la fenêtre de `match_usage_films_latest` ne voit que les passes des matchs demandés, que
// le périmètre soit une liste (historique) ou un match (page du match).
func TestTableauFinal_ParfaitesDuFilm_FenetresBornees(t *testing.T) {
	b := newBaseNotee(t)
	ctx := context.Background()
	ids := seedFenetresTactiques(t, b.pdb, 10)
	for _, m := range ids {
		poserMatchParfaites(t, b, m)
		for g := 1; g <= generationsParfaitesFenetres; g++ {
			pass := "p" + string(rune('0'+g))
			tacExec(t, b.pdb, `INSERT INTO match_usage_films
				(match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms, frame_count, duration_ms,
				 pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json, perfect_read)
				VALUES (?, ?, 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}', true)`, m, pass)
			tacExec(t, b.pdb, `INSERT INTO match_usage_players
				(match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes, camo_ms, camo_kills,
				 overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects, grenades_thrown,
				 pad_pickups, pad_pickups_json, perfect_kills)
				VALUES (?, ?, 'us7', 'A', 0, 0, 0, 0, 0, 0, 0, '{}', 0, 0, 0, '{}', ?)`, m, pass, g)
		}
	}
	deux := ids[:2]
	b.carnet.vider()

	got, err := NewFinalScoreboardRepo(b.pdb).LoadFinalScoreboards(ctx, deux)
	if err != nil {
		t.Fatalf("LoadFinalScoreboards: %v", err)
	}
	// Dernière passe : 2 éliminations parfaites pour A, zéro pour B (sans ligne dans un film lu).
	if p := parfaitesDe(got[deux[0]].Rows); p["A"] != generationsParfaitesFenetres || p["B"] != 0 {
		t.Fatalf("parfaites lues %v, attendu A=%d B=0", p, generationsParfaitesFenetres)
	}
	exigerFenetresBornees(t, b, "LoadFinalScoreboards", len(deux)*generationsParfaitesFenetres, 1)

	db, release, err := b.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		t.Fatalf("lecteur partagé: %v", err)
	}
	defer release()
	b.carnet.vider()
	if _, err := LireTableauFinal(ctx, db, "halo_infinite", ids[0]); err != nil {
		t.Fatalf("LireTableauFinal: %v", err)
	}
	exigerFenetresBornees(t, b, "LireTableauFinal (Q12)", generationsParfaitesFenetres, 1)
}
