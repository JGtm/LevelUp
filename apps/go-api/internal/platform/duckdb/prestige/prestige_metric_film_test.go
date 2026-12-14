package prestige

// prestige_metric_film_test.go — les métriques du film sur une base partagée MIGRÉE (schéma réel, vues
// `_latest`), fichier temporaire : la valeur de chaque match, l'absence de zéro inventé, la parité avec le
// calcul de l'équipement de sessionusage, l'escouade et le cumul.

import (
	"context"
	"database/sql"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/analysis/gameunits"
	"levelup/go-api/internal/analysis/sessionusage"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/equipmentusage"
	"levelup/go-api/internal/migration"
)

const filmDecoy = "2533274800099999"

// newFilmReader migre une base partagée temporaire et y sème quatre matchs du joueur (m1 à m4, du plus
// ancien au plus récent) et un leurre. Ce que le film porte :
//
//	m1  rôles 0,5 (une passe plus ancienne disait 0,9), drapeaux 3, armes de puissance 3 (2 + 1) et 6 frags,
//	    placement 0,5 près d'un coéquipier, bonus 2 pour 3 frags, équipement 4 utilisé sur 5 pris
//	m2  rôles non mesurés, drapeaux 1
//	m3  rôles 0,1, 1 arme de puissance sans frag, placement sans portée de radar, un usage sans prise
//	m4  rien (film non lu)
func newFilmReader(t *testing.T) *exprSharedReader {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shared.duckdb")
	db, err := sql.Open("duckdb", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("migration: %v", err)
	}
	for _, s := range filmFixture() {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	return &exprSharedReader{db: db}
}

func filmFixture() []string {
	x, d := exprXUID, filmDecoy
	role := func(match, pass, written, xuid string, measured bool, mvp int) string {
		m := "FALSE"
		if measured {
			m = "TRUE"
		}
		return `INSERT INTO match_role_timeline (match_id, decode_pass, written_at, row_kind, measured, unmeasured_reason,
			doc_schema, calc_rev, slice_ms, measured_ms, estimated, xuid, mvp_ms, lvp_ms, ranked_ms, joined_ms)
			VALUES ('` + match + `', '` + pass + `', '` + written + `', 'player', ` + m + `, '', 1, 1, 30000, 600000, FALSE,
			'` + xuid + `', ` + itoa(mvp) + `, 0, 600000, 0)`
	}
	flag := func(match, xuid string, net int) string {
		return `INSERT INTO match_flag_grabs_net (match_id, decode_pass, xuid, flag_grabs_raw, flag_grabs_net, openings, juggle_window_ms)
			VALUES ('` + match + `', 'p1', '` + xuid + `', ` + itoa(net+1) + `, ` + itoa(net) + `, 0, 0)`
	}
	pad := func(match, tier, family string, pickups int) string {
		return `INSERT INTO match_pad_pickups_by_tier (match_id, decode_pass, xuid, tier, weapon_family, pickups,
			pads_confirmed, pads_total, random_starts) VALUES ('` + match + `', 'p1', '` + exprXUID + `', '` + tier +
			`', '` + family + `', ` + itoa(pickups) + `, 1, 1, FALSE)`
	}
	life := func(match string, start int, measured int, beyond, median string) string {
		return `INSERT INTO match_life_placement (match_id, decode_pass, decoder_rev, xuid, start_ms, end_ms, duration_ms,
			measured_ms, median_m, beyond_ms, radar_m, carrier_ms, team_down_ms, unplaced_ms, teammate_unplaced_ms, kills)
			VALUES ('` + match + `', 'p1', 'r1', '` + exprXUID + `', ` + itoa(start) + `, ` + itoa(start+1000) + `, 1000, ` +
			itoa(measured) + `, ` + median + `, ` + beyond + `, 30, 0, 0, 0, 0, 0)`
	}
	usageFilm := func(match string) string {
		return `INSERT INTO match_usage_films (match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms,
			frame_count, duration_ms, pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json)
			VALUES ('` + match + `', 'u1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}')`
	}
	usagePlayer := func(match string, camoEp, camoKills, osEp, osKills int, deployed, taken, spent string) string {
		return `INSERT INTO match_usage_players (match_id, summary_pass, summary_rev, xuid, grapple_pulls, camo_episodes,
			camo_ms, camo_kills, overshield_episodes, overshield_ms, overshield_kills, deployed_json, dropped_objects,
			grenades_thrown, pad_pickups, pad_pickups_json, taken_json, spent_json)
			VALUES ('` + match + `', 'u1', 'us7', '` + exprXUID + `', 0, ` + itoa(camoEp) + `, 0, ` + itoa(camoKills) + `, ` +
			itoa(osEp) + `, 0, ` + itoa(osKills) + `, '` + deployed + `', 0, 0, 0, '{}', '` + taken + `', '` + spent + `')`
	}
	return []string{
		`INSERT INTO match_registry (match_id, start_time) VALUES
			('m1', '2026-09-01 10:00:00'), ('m2', '2026-09-02 10:00:00'),
			('m3', '2026-09-03 10:00:00'), ('m4', '2026-09-04 10:00:00')`,
		`INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
			personal_score, max_killing_spree, time_played_seconds, power_weapon_kills) VALUES
			('m1', '` + x + `', 'gt', 1, 2, 10, 5, 3, 1000, 3, 600, 6),
			('m2', '` + x + `', 'gt', 1, 3, 4, 4, 0, 500, 1, 600, 0),
			('m3', '` + x + `', 'gt', 1, 2, 6, 2, 0, 800, 2, 600, 0),
			('m4', '` + x + `', 'gt', 1, 3, 3, 0, 0, 300, 1, 600, 0),
			('m1', '` + d + `', 'gt2', 2, 3, 2, 9, 0, 100, 1, 600, 0),
			('m3', '` + d + `', 'gt2', 2, 3, 1, 9, 0, 100, 1, 600, 0)`,
		role("m1", "old", "2026-09-01 11:00:00", x, true, 540000),
		role("m1", "new", "2026-09-01 12:00:00", x, true, 300000),
		role("m1", "new", "2026-09-01 12:00:00", d, true, 600000),
		role("m2", "p1", "2026-09-02 11:00:00", x, false, 120000),
		role("m3", "p1", "2026-09-03 11:00:00", x, true, 60000),
		flag("m1", x, 3), flag("m1", d, 8), flag("m2", x, 1),
		pad("m1", domain.PadTierPower, "rocket", 2), pad("m1", domain.PadTierPower, "sniper", 1),
		pad("m1", domain.PadTierPowerup, "camo", 4), pad("m3", domain.PadTierPower, "rocket", 1),
		life("m1", 0, 1000, "250", "10"), life("m1", 5000, 1000, "750", "30"),
		life("m3", 0, 1000, "NULL", "12"),
		usageFilm("m1"), usageFilm("m3"),
		usagePlayer("m1", 1, 2, 1, 1, `{"wall":1}`, `{"wall":2,"powerup_camo":1,"powerup_overshield":1,"sensor":1}`, `{"sensor":1}`),
		usagePlayer("m3", 0, 0, 0, 0, `{}`, `{}`, `{}`),
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func filmProvider(t *testing.T) *HaloBaselineProvider {
	t.Helper()
	return NewHaloBaselineProvider(newFilmReader(t), exprXUID)
}

func filmValues(t *testing.T, p *HaloBaselineProvider, metric string) []float64 {
	t.Helper()
	got, err := p.RecentMatches(context.Background(), exprTitle, metric, 20)
	if err != nil {
		t.Fatalf("%s: %v", metric, err)
	}
	vals := make([]float64, len(got))
	for i, m := range got {
		vals[i] = m.MetricValue
	}
	return vals
}

// Chaque métrique du film rend la valeur de chaque match où le film la porte, le plus récent d'abord, et
// rien pour les autres : jamais un zéro inventé, jamais la valeur d'une passe plus ancienne.
func TestFilm_ValeurParMatchDeChaqueMetrique(t *testing.T) {
	usedShare := func() float64 {
		row := sessionusage.PlayerRow{
			CamoEpisodes: 1, OvershieldEpisodes: 1, DeployedByFamily: map[string]int{"wall": 1},
			TakenByFamily: map[string]int{"wall": 2, "powerup_camo": 1, "powerup_overshield": 1, "sensor": 1},
			SpentByFamily: map[string]int{"sensor": 1},
		}
		c := sessionusage.PlayerOutcomeCounts(&row, equipmentusage.EquipmentOutcomeFamilies())
		return float64(c.Used) / float64(c.Taken)
	}()
	cases := []struct {
		metric string
		want   []float64
	}{
		{"mvp_share", []float64{0.1, 0.5}},
		{"flag_grabs_net", []float64{1, 3}},
		{"power_weapons_taken", []float64{1, 3}},
		{"power_kills_per_pickup", []float64{0, 2}},
		{"near_teammate_time", []float64{0.5}},
		{"bonus_taken", []float64{0, 2}},
		{"bonus_kills", []float64{0, 3}},
		{"equipment_used_share", []float64{usedShare}},
	}
	p := filmProvider(t)
	for _, tc := range cases {
		if got := filmValues(t, p, tc.metric); !sameFloats(got, tc.want) {
			t.Errorf("%s : valeurs %v, attendu %v", tc.metric, got, tc.want)
		}
	}
}

// L'équipement mesuré en SQL est celui de sessionusage : 5 pris (mur 2, camouflage 1, surbouclier 1,
// capteur 1), utilisés par pose (mur 1), épisode (les deux bonus) et charge consommée (capteur 1) = 4/5.
func TestFilm_EquipementIdentiqueAuCalculDeSessionusage(t *testing.T) {
	got := filmValues(t, filmProvider(t), "equipment_used_share")
	if !sameFloats(got, []float64{0.8}) {
		t.Fatalf("équipement utilisé = %v, attendu [0,8]", got)
	}
}

// La distance au coéquipier (mètres, médiane des vies d'un match) est mesurée comme la mesure du profil : un
// objectif « au plus » la lit. Le match m3, dont la portée du radar est inconnue (pas de temps près d'un
// coéquipier), a pourtant une distance.
func TestFilm_DistanceAuCoequipierEstMesuree(t *testing.T) {
	if !metricIsMeasurable("teammate_distance") {
		t.Fatal("teammate_distance doit être mesurable")
	}
	want := []float64{gameunits.UnitsToMeters(20), gameunits.UnitsToMeters(12)}
	sort.Float64s(want)
	got := filmValues(t, filmProvider(t), "teammate_distance")
	sort.Float64s(got)
	if !sameFloats(got, want) {
		t.Fatalf("teammate_distance = %v, attendu %v", got, want)
	}
}

// Un match sans la valeur ne compte pas non plus dans le cumul, et la borne de date s'applique.
func TestFilm_CumulEtTranches(t *testing.T) {
	p := filmProvider(t)
	ctx := context.Background()
	total, n, err := p.CumulativeSince(ctx, exprTitle, "flag_grabs_net", time.Time{})
	if err != nil || total != 4 || n != 2 {
		t.Errorf("cumul des drapeaux = %v sur %d matchs (err %v), attendu 4 sur 2", total, n, err)
	}
	since := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	total, n, err = p.CumulativeSince(ctx, exprTitle, "flag_grabs_net", since)
	if err != nil || total != 1 || n != 1 {
		t.Errorf("cumul des drapeaux depuis le 2 = %v sur %d (err %v), attendu 1 sur 1", total, n, err)
	}
	got, err := p.SliceValues(ctx, exprTitle, "bonus_taken", false, 2, 2, exprNow)
	if err != nil || !sameFloats(got, []float64{0, 2}) {
		t.Errorf("tranches de bonus = %v (err %v), attendu [0 2]", got, err)
	}
}

// Les autres joueurs ne passent jamais dans la mesure (leurre : 8 prises nettes, 600 000 ms de meilleur
// joueur) ; une lecture hors des matchs candidats ne sert rien.
func TestFilm_IgnoreLesAutresJoueurs(t *testing.T) {
	p := NewHaloBaselineProvider(newFilmReader(t), "inconnu")
	if got := filmValues(t, p, "flag_grabs_net"); len(got) != 0 {
		t.Fatalf("joueur sans match : %v, attendu aucun", got)
	}
}

// L'escouade lit la même table : un participant sans la valeur n'a pas de ligne.
func TestFilm_Escouade(t *testing.T) {
	sp := NewPrestigeSquadMatchProvider(newFilmReader(t))
	got, err := sp.SquadMatchMetrics(context.Background(), []string{exprXUID, filmDecoy}, exprTitle, "flag_grabs_net", 20, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].MatchID != "m1" {
		t.Fatalf("matchs d'escouade = %+v, attendu m1 seul (m3 sans drapeaux)", got)
	}
	if got[0].Values[exprXUID] != 3 || got[0].Values[filmDecoy] != 8 {
		t.Errorf("valeurs = %v, attendu 3 et 8", got[0].Values)
	}
}

// Sans moyenne de population, le plafond de population est désactivé (valeurs neutres).
func TestFilm_PopulationNeutre(t *testing.T) {
	pct, n, err := filmProvider(t).PopulationPercentile(context.Background(), exprTitle, "mvp_share", 0.2)
	if err != nil || pct != 0.5 || n != 0 {
		t.Errorf("population = %v, %d (err %v), attendu 0,5 et 0", pct, n, err)
	}
}

// Un joueur dont le film est lu et qui n'a pris aucune arme de puissance a une observation à zéro : m5 ne
// porte que des prises d'un autre niveau, m6 la ligne « aucune prise » que l'écrivain pose pour le zéro mesuré.
// Les prises par arme de puissance n'ont pas de rapport sans prise (rien n'est rendu, jamais zéro inventé).
func TestFilm_ArmesDePuissanceZeroMesure(t *testing.T) {
	r := newFilmReader(t)
	x := exprXUID
	for _, s := range []string{
		`INSERT INTO match_registry (match_id, start_time) VALUES ('m5', '2026-09-05 10:00:00'), ('m6', '2026-09-06 10:00:00')`,
		`INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
			personal_score, max_killing_spree, time_played_seconds, power_weapon_kills) VALUES
			('m5', '` + x + `', 'gt', 1, 2, 3, 3, 0, 100, 1, 600, 2),
			('m6', '` + x + `', 'gt', 1, 2, 3, 3, 0, 100, 1, 600, 0)`,
		`INSERT INTO match_pad_pickups_by_tier (match_id, decode_pass, xuid, tier, weapon_family, pickups,
			pads_confirmed, pads_total, random_starts) VALUES
			('m5', 'p1', '` + x + `', '` + domain.PadTierGround + `', 'br', 2, 1, 1, FALSE),
			('m5', 'p1', '` + x + `', '` + domain.PadTierBase + `', 'ar', 1, 1, 1, FALSE),
			('m6', 'p1', '` + x + `', '` + domain.PadTierNoPickup + `', '', 0, 1, 1, FALSE)`,
	} {
		if _, err := r.db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	p := NewHaloBaselineProvider(r, x)
	if got, want := filmValues(t, p, "power_weapons_taken"), []float64{0, 0, 1, 3}; !sameFloats(got, want) {
		t.Errorf("armes de puissance prises = %v, attendu %v", got, want)
	}
	if got, want := filmValues(t, p, "power_kills_per_pickup"), []float64{0, 2}; !sameFloats(got, want) {
		t.Errorf("frags par arme prise = %v, attendu %v (rien sans prise)", got, want)
	}
}

// Un joueur d'un match dont le résumé d'usage est présent et qui n'a aucune ligne d'usage (aucun événement)
// compte ZÉRO bonus : m5 porte le résumé du match sans ligne pour le joueur. Un match sans résumé (m6) reste
// non mesuré. L'équipement utilisé, un rapport, n'existe pas sans prise.
func TestFilm_UsageSansLigneDeJoueurCompteZero(t *testing.T) {
	r := newFilmReader(t)
	x := exprXUID
	for _, s := range []string{
		`INSERT INTO match_registry (match_id, start_time) VALUES ('m5', '2026-09-05 10:00:00'), ('m6', '2026-09-06 10:00:00')`,
		`INSERT INTO match_participants (match_id, xuid, gamertag, team_id, outcome, kills, deaths, assists,
			personal_score, max_killing_spree, time_played_seconds, power_weapon_kills) VALUES
			('m5', '` + x + `', 'gt', 1, 2, 3, 3, 0, 100, 1, 600, 0),
			('m6', '` + x + `', 'gt', 1, 2, 3, 3, 0, 100, 1, 600, 0)`,
		`INSERT INTO match_usage_films (match_id, summary_pass, summary_rev, artifact_schema, frame_interval_ms,
			frame_count, duration_ms, pad_occupancies, pad_named, pad_unnamed, weapon_pads_json, powerup_pickups_json)
			VALUES ('m5', 'u1', 'us7', 70, 100, 10, 1000, 0, 0, 0, '[]', '{}')`,
	} {
		if _, err := r.db.Exec(s); err != nil {
			t.Fatalf("fixture: %v\n%s", err, s)
		}
	}
	p := NewHaloBaselineProvider(r, x)
	if got, want := filmValues(t, p, "bonus_taken"), []float64{0, 0, 2}; !sameFloats(got, want) {
		t.Errorf("bonus activés = %v, attendu %v (m5 à zéro, m6 non mesuré)", got, want)
	}
	if got, want := filmValues(t, p, "bonus_kills"), []float64{0, 0, 3}; !sameFloats(got, want) {
		t.Errorf("frags sous bonus = %v, attendu %v", got, want)
	}
	if got, want := filmValues(t, p, "equipment_used_share"), []float64{0.8}; !sameFloats(got, want) {
		t.Errorf("équipement utilisé = %v, attendu %v (rien sans prise)", got, want)
	}
}
