//go:build integration

// Package persist — usage_summary_persister_test.go : ce que [UsageSummaryPersister] ECRIT,
// et surtout que la lecture passe par les vues `_latest` (ADR 0026) et que leur semantique
// est LA DERNIERE PASSE PAR MATCH — jamais la derniere ligne par cle.
//
// Le schema est celui des migrations REELLES (RunForDB sur TargetShared), pas un DDL recopie —
// meme doctrine que kill_position_persister_test.go.

package persist

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"

	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"levelup/go-api/internal/migration"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

func openUsageSummaryTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", ":memory:")
	if err != nil {
		t.Fatalf("open duckdb: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	migration.SetTitleStepsProvider(halomigrations.StepsFor)
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("migrate shared: %v", err)
	}
	return db
}

// resumeUsageDeTest — un resume minimal : deux joueurs, un socle d arme, un socle de bonus.
func resumeUsageDeTest() *replay.UsageSummary {
	return &replay.UsageSummary{
		Match: replay.UsageMatchSummary{
			SchemaVersion:   replay.SchemaVersion,
			FrameIntervalMS: 100,
			FrameCount:      1000,
			DurationMS:      100000,
			PadOccupancies:  4,
			PadNamed:        2,
			PadUnnamed:      1,
			PowerupPadPickups: map[string]int{
				"powerup_camo": 1,
			},
			WeaponPads: []replay.UsageWeaponPad{
				{Weapon: "11223344", Occupations: 3, Named: 2},
			},
		},
		Players: []replay.UsagePlayerSummary{
			{
				XUID: "111", GrapplePulls: 2,
				CamoEpisodes: 1, CamoMS: 6000, CamoKills: 2,
				DeployedByFamily: map[string]int{"wall": 1},
				DroppedObjects:   3, GrenadesThrown: 5,
				DroppedByFamily:    map[string]int{"wall": 1, "powerup_camo": 2},
				TakenByFamily:      map[string]int{"wall": 4},
				SpentByFamily:      map[string]int{"wall": 2},
				KeptByFamily:       map[string]int{"wall": 2},
				PadPickups:         2,
				PadPickupsByWeapon: map[string]int{"11223344": 2},
			},
			{XUID: "222", OvershieldEpisodes: 1, OvershieldMS: 1000},
		},
	}
}

// TestUsageSummaryPersistPass_EcritEtRelitParLesVues — le chemin nominal : une passe, les
// deux tables, lecture par `_latest` uniquement, JSON relus tels qu ecrits.
func TestUsageSummaryPersistPass_EcritEtRelitParLesVues(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()

	if err := NewUsageSummaryPersister(db).PersistPass(ctx, "m1", resumeUsageDeTest(), UsageLevelUp{}); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}

	var rev string
	var schema, named, unnamed int
	var powerups, weaponPads string
	err := db.QueryRow(`SELECT summary_rev, artifact_schema, pad_named, pad_unnamed,
			powerup_pickups_json, weapon_pads_json
		FROM match_usage_films_latest WHERE match_id = 'm1'`).
		Scan(&rev, &schema, &named, &unnamed, &powerups, &weaponPads)
	if err != nil {
		t.Fatalf("select films_latest: %v", err)
	}
	if rev != replay.UsageSummaryRev || schema != replay.SchemaVersion {
		t.Errorf("(rev, schema) = (%s, %d), attendu (%s, %d)", rev, schema,
			replay.UsageSummaryRev, replay.SchemaVersion)
	}
	if named != 2 || unnamed != 1 {
		t.Errorf("pad_named/pad_unnamed = %d/%d, attendu 2/1", named, unnamed)
	}
	if powerups != `{"powerup_camo":1}` {
		t.Errorf("powerup_pickups_json = %s, attendu {\"powerup_camo\":1}", powerups)
	}
	if weaponPads != `[{"weapon":"11223344","occupations":3,"named":2}]` {
		t.Errorf("weapon_pads_json inattendu : %s", weaponPads)
	}

	var joueurs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players_latest
		WHERE match_id = 'm1'`).Scan(&joueurs); err != nil {
		t.Fatalf("select players_latest: %v", err)
	}
	if joueurs != 2 {
		t.Fatalf("match_usage_players_latest = %d lignes, attendu 2", joueurs)
	}
	var pads int
	var padsJSON, deployed string
	err = db.QueryRow(`SELECT pad_pickups, pad_pickups_json, deployed_json
		FROM match_usage_players_latest WHERE match_id = 'm1' AND xuid = '111'`).
		Scan(&pads, &padsJSON, &deployed)
	if err != nil {
		t.Fatalf("select joueur 111: %v", err)
	}
	if pads != 2 || padsJSON != `{"11223344":2}` || deployed != `{"wall":1}` {
		t.Errorf("joueur 111 relu : pad_pickups=%d pads=%s deployed=%s", pads, padsJSON, deployed)
	}
	// Les maps vides du joueur 222 sont des JSON VIDES, jamais NULL (colonnes NOT NULL).
	var deployed222 string
	if err := db.QueryRow(`SELECT deployed_json FROM match_usage_players_latest
		WHERE match_id = 'm1' AND xuid = '222'`).Scan(&deployed222); err != nil {
		t.Fatalf("select joueur 222: %v", err)
	}
	if deployed222 != "{}" {
		t.Errorf("deployed_json(222) = %q, attendu {}", deployed222)
	}
}

// TestUsageSummaryPersistPass_LaSecondePasseRemplaceEntierement — la semantique de
// generation : la vue `_latest` retient LA DERNIERE PASSE PAR MATCH. Un joueur present
// dans la passe A et absent de la passe B disparait avec la passe A — un `_latest` ligne
// par ligne le laisserait survivre, et c est exactement le melange que la vue interdit.
func TestUsageSummaryPersistPass_LaSecondePasseRemplaceEntierement(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()
	p := NewUsageSummaryPersister(db)

	if err := p.PersistPass(ctx, "m2", resumeUsageDeTest(), UsageLevelUp{}); err != nil {
		t.Fatalf("passe A: %v", err)
	}
	passeB := resumeUsageDeTest()
	passeB.Players = passeB.Players[:1] // le joueur 222 n est plus produit
	passeB.Players[0].PadPickups = 9
	if err := p.PersistPass(ctx, "m2", passeB, UsageLevelUp{}); err != nil {
		t.Fatalf("passe B: %v", err)
	}

	var joueurs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players_latest
		WHERE match_id = 'm2'`).Scan(&joueurs); err != nil {
		t.Fatalf("select players_latest: %v", err)
	}
	if joueurs != 1 {
		t.Fatalf("players_latest = %d lignes, attendu 1 (le joueur 222 de la passe A ne doit pas survivre)", joueurs)
	}
	var pads int
	if err := db.QueryRow(`SELECT pad_pickups FROM match_usage_players_latest
		WHERE match_id = 'm2' AND xuid = '111'`).Scan(&pads); err != nil {
		t.Fatalf("select 111: %v", err)
	}
	if pads != 9 {
		t.Errorf("pad_pickups(111) = %d, attendu 9 (la passe la PLUS RECENTE)", pads)
	}
	// La table brute, elle, garde TOUT (append-only) : 2 lignes A + 1 ligne B.
	var brut int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players WHERE match_id = 'm2'`).Scan(&brut); err != nil {
		t.Fatalf("select table brute: %v", err)
	}
	if brut != 3 {
		t.Errorf("table brute = %d lignes, attendu 3 (aucun DELETE, jamais)", brut)
	}
	var films int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_films_latest WHERE match_id = 'm2'`).Scan(&films); err != nil {
		t.Fatalf("select films_latest: %v", err)
	}
	if films != 1 {
		t.Errorf("films_latest = %d lignes, attendu 1", films)
	}
}

// TestUsageSummaryPersistPass_SansLigneJoueur — un match ou personne n a rien fait
// d attribuable reste un match MESURE : la ligne films s ecrit, zero ligne joueur.
func TestUsageSummaryPersistPass_SansLigneJoueur(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	s := &replay.UsageSummary{Match: replay.UsageMatchSummary{
		SchemaVersion: replay.SchemaVersion, FrameIntervalMS: 100, FrameCount: 500,
	}}
	if err := NewUsageSummaryPersister(db).PersistPass(context.Background(), "m3", s, UsageLevelUp{}); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	var films, joueurs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_films_latest WHERE match_id = 'm3'`).Scan(&films); err != nil {
		t.Fatalf("select films: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players WHERE match_id = 'm3'`).Scan(&joueurs); err != nil {
		t.Fatalf("select players: %v", err)
	}
	if films != 1 || joueurs != 0 {
		t.Errorf("films/joueurs = %d/%d, attendu 1/0", films, joueurs)
	}
}

// TestUsageSummaryPersistPass_PasseVideDeJoueursSupplante — LE CAS DEGENERE attrape par la
// revue adversariale du 2026-09-04 (deux relecteurs, independamment) : une passe B LEGALE
// sans aucune ligne joueur (artefact re-cuit appauvri, roster perdu) doit supplanter les
// joueurs de la passe A. L autorite de passe est la ligne `match_usage_films` — une vue
// joueurs partitionnee sur sa propre table servirait ici les joueurs perimes de A pendant
// que films_latest sert B : le melange de passes exact que les vues interdisent.
func TestUsageSummaryPersistPass_PasseVideDeJoueursSupplante(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()
	p := NewUsageSummaryPersister(db)

	if err := p.PersistPass(ctx, "m5", resumeUsageDeTest(), UsageLevelUp{}); err != nil {
		t.Fatalf("passe A: %v", err)
	}
	passeB := resumeUsageDeTest()
	passeB.Players = nil // re-projection legale qui n attribue plus rien a personne
	passeB.Match.PadNamed = 0
	if err := p.PersistPass(ctx, "m5", passeB, UsageLevelUp{}); err != nil {
		t.Fatalf("passe B: %v", err)
	}

	var joueurs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players_latest
		WHERE match_id = 'm5'`).Scan(&joueurs); err != nil {
		t.Fatalf("select players_latest: %v", err)
	}
	if joueurs != 0 {
		t.Fatalf("players_latest = %d lignes, attendu 0 : les joueurs de la passe A survivent "+
			"a une passe B vide — la passe courante doit se decider sur match_usage_films", joueurs)
	}
	var named int
	if err := db.QueryRow(`SELECT pad_named FROM match_usage_films_latest
		WHERE match_id = 'm5'`).Scan(&named); err != nil {
		t.Fatalf("select films_latest: %v", err)
	}
	if named != 0 {
		t.Errorf("films_latest.pad_named = %d, attendu 0 (la passe B)", named)
	}
	// La table brute garde tout : 2 lignes joueur de A, 0 de B.
	var brut int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players WHERE match_id = 'm5'`).Scan(&brut); err != nil {
		t.Fatalf("select table brute: %v", err)
	}
	if brut != 2 {
		t.Errorf("table brute = %d lignes, attendu 2 (append-only)", brut)
	}
}

// TestUsageSummaryPersistPass_Refus — matchID vide, resume nil, xuid vide, xuid double :
// quatre refus AVANT la transaction, qui ne laissent aucune ligne derriere eux.
func TestUsageSummaryPersistPass_Refus(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()
	p := NewUsageSummaryPersister(db)

	if err := p.PersistPass(ctx, "", resumeUsageDeTest(), UsageLevelUp{}); err == nil {
		t.Error("matchID vide : attendu un refus")
	}
	if err := p.PersistPass(ctx, "m4", nil, UsageLevelUp{}); err == nil {
		t.Error("resume nil : attendu un refus")
	}
	sansXUID := resumeUsageDeTest()
	sansXUID.Players[0].XUID = ""
	if err := p.PersistPass(ctx, "m4", sansXUID, UsageLevelUp{}); err == nil {
		t.Error("xuid vide : attendu un refus")
	}
	double := resumeUsageDeTest()
	double.Players[1].XUID = "111"
	if err := p.PersistPass(ctx, "m4", double, UsageLevelUp{}); err == nil {
		t.Error("xuid double : attendu un refus")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_usage_players`).Scan(&n); err != nil {
		t.Fatalf("select table: %v", err)
	}
	if n != 0 {
		t.Errorf("les refus doivent laisser la table intacte (0 ligne), lu %d", n)
	}
}

// TestUsageSummaryPersistPass_LesQuatreVentilationsDIssue — les colonnes ajoutees par
// `shared_match_usage_players_outcomes_v1` (etape E3) sont ECRITES et RELUES PAR LA VUE.
//
// LA VUE EST LE VRAI SUJET DU TEST : `match_usage_players_latest` est un `SELECT p.*`, et
// DuckDB FIGE cette etoile a la creation de la vue. Sans la recreation embarquee dans le
// step de migration, ces quatre colonnes existeraient en table et resteraient INVISIBLES au
// seul chemin de lecture autorise (ADR 0026) — la requete ci-dessous echouerait sur un
// « Binder Error ». C est exactement le piege qui a coute un second step aux manches
// (refresh_views_after_team_rounds).
func TestUsageSummaryPersistPass_LesQuatreVentilationsDIssue(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	if err := NewUsageSummaryPersister(db).PersistPass(
		context.Background(), "m4", resumeUsageDeTest(), UsageLevelUp{}); err != nil {
		t.Fatalf("PersistPass: %v", err)
	}
	var taken, spent, kept, dropped string
	err := db.QueryRow(`SELECT taken_json, spent_json, kept_json, dropped_json
		FROM match_usage_players_latest WHERE match_id = 'm4' AND xuid = '111'`).
		Scan(&taken, &spent, &kept, &dropped)
	if err != nil {
		t.Fatalf("select des issues par la vue _latest: %v", err)
	}
	if taken != `{"wall":4}` || spent != `{"wall":2}` || kept != `{"wall":2}` {
		t.Errorf("issues relues : taken=%s spent=%s kept=%s", taken, spent, kept)
	}
	if dropped != `{"powerup_camo":2,"wall":1}` {
		t.Errorf("dropped_json = %s, attendu {\"powerup_camo\":2,\"wall\":1} (cles triees par encoding/json)", dropped)
	}
	// Une ligne sans aucune issue porte `{}` — jamais NULL (colonnes NOT NULL).
	var taken222 string
	if err := db.QueryRow(`SELECT taken_json FROM match_usage_players_latest
		WHERE match_id = 'm4' AND xuid = '222'`).Scan(&taken222); err != nil {
		t.Fatalf("select joueur 222: %v", err)
	}
	if taken222 != "{}" {
		t.Errorf("taken_json(222) = %q, attendu {}", taken222)
	}
}

func entier(n int) *int { return &n }

// TestUsageSummaryPersistPass_MesuresDeLevelUp — les trois mesures et la révision du calcul se
// rangent avec la passe et se relisent par les vues `_latest` ; un joueur sans mesure et une passe
// sans mesures lisent NULL, jamais zéro ; la passe suivante supplante entièrement la précédente.
func TestUsageSummaryPersistPass_MesuresDeLevelUp(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()
	p := NewUsageSummaryPersister(db)

	lu := UsageLevelUp{Rev: "lu-test", Players: map[string]UsageLevelUpPlayer{
		"111": {ShieldBreaks: entier(9), ShieldRecharges: entier(0), RevengeKills: entier(2)},
		"222": {RevengeKills: entier(0)}, // bouclier non mesuré, vengeances mesurées à zéro
	}}
	if err := p.PersistPass(ctx, "m6", resumeUsageDeTest(), lu); err != nil {
		t.Fatalf("passe A: %v", err)
	}
	lire := func(match, xuid string) (b, r, v sql.NullInt64) {
		t.Helper()
		if err := db.QueryRow(`SELECT shield_breaks, shield_recharges, revenge_kills
			FROM match_usage_players_latest WHERE match_id = ? AND xuid = ?`, match, xuid).Scan(&b, &r, &v); err != nil {
			t.Fatalf("lecture %s/%s: %v", match, xuid, err)
		}
		return b, r, v
	}
	b, r, v := lire("m6", "111")
	if !b.Valid || b.Int64 != 9 || !r.Valid || r.Int64 != 0 || !v.Valid || v.Int64 != 2 {
		t.Errorf("111 = %+v %+v %+v, attendu 9 / 0 / 2 (le zero mesure reste un zero)", b, r, v)
	}
	b, r, v = lire("m6", "222")
	if b.Valid || r.Valid || !v.Valid || v.Int64 != 0 {
		t.Errorf("222 = %+v %+v %+v, attendu NULL / NULL / 0", b, r, v)
	}
	var rev sql.NullString
	if err := db.QueryRow(`SELECT levelup_rev FROM match_usage_films_latest WHERE match_id = 'm6'`).Scan(&rev); err != nil {
		t.Fatalf("levelup_rev: %v", err)
	}
	if !rev.Valid || rev.String != "lu-test" {
		t.Errorf("levelup_rev = %+v, attendu lu-test", rev)
	}

	// Passe B sans mesures : la valeur zéro range une révision NULL et des colonnes NULL, et
	// supplante la passe A (la vue ne mélange jamais deux passes).
	if err := p.PersistPass(ctx, "m6", resumeUsageDeTest(), UsageLevelUp{}); err != nil {
		t.Fatalf("passe B: %v", err)
	}
	b, r, v = lire("m6", "111")
	if b.Valid || r.Valid || v.Valid {
		t.Errorf("passe B sans mesures : 111 = %+v %+v %+v, attendu NULL partout", b, r, v)
	}
	if err := db.QueryRow(`SELECT levelup_rev FROM match_usage_films_latest WHERE match_id = 'm6'`).Scan(&rev); err != nil {
		t.Fatalf("levelup_rev B: %v", err)
	}
	if rev.Valid {
		t.Errorf("levelup_rev de la passe B = %+v, attendu NULL", rev)
	}
}

// TestUsageSummaryPersistPass_MesuresDeDuel — le bouclier au début d'un duel perdu et la part des frags isolés se
// rangent avec la passe et se relisent par la vue `_latest` ; une mesure absente lit NULL, un zéro mesuré reste un zéro.
func TestUsageSummaryPersistPass_MesuresDeDuel(t *testing.T) {
	db := openUsageSummaryTestDB(t)
	ctx := context.Background()
	f := func(v float64) *float64 { return &v }
	lu := UsageLevelUp{Rev: "lu-test", Players: map[string]UsageLevelUpPlayer{
		"111": {LostDuelShield: f(0.625), IsolatedKillShare: f(0)},
		"222": {IsolatedKillShare: f(0.5)},
	}}
	if err := NewUsageSummaryPersister(db).PersistPass(ctx, "m7", resumeUsageDeTest(), lu); err != nil {
		t.Fatalf("passe: %v", err)
	}
	read := func(xuid string) (shield, isolated sql.NullFloat64) {
		t.Helper()
		if err := db.QueryRow(`SELECT lost_duel_shield, isolated_kill_share FROM match_usage_players_latest
			WHERE match_id = 'm7' AND xuid = ?`, xuid).Scan(&shield, &isolated); err != nil {
			t.Fatalf("lecture %s: %v", xuid, err)
		}
		return shield, isolated
	}
	if s, i := read("111"); !s.Valid || s.Float64 != 0.625 || !i.Valid || i.Float64 != 0 {
		t.Errorf("111 = %+v %+v, attendu 0,625 et le zéro mesuré", s, i)
	}
	if s, i := read("222"); s.Valid || !i.Valid || i.Float64 != 0.5 {
		t.Errorf("222 = %+v %+v, attendu NULL et 0,5", s, i)
	}
}
