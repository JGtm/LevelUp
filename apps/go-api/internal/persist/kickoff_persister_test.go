//go:build integration

// Package persist — kickoff_persister_test.go : le persisteur du coup d'envoi écrit registre et
// temps de jeu d'un match dans une transaction, sur le schéma migré.
package persist

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func semerMatchCoupDEnvoi(t *testing.T, db *sql.DB, start time.Time) {
	t.Helper()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO match_registry (match_id, start_time, start_time_utc) VALUES ('m1', ?, ?)`, []any{start, start}},
		{`INSERT INTO match_participants (match_id, xuid, time_played_seconds) VALUES ('m1', '1', 600), ('m1', '2', 300)`, nil},
	} {
		if _, err := db.ExecContext(context.Background(), q.sql, q.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
}

func lireCoupDEnvoi(t *testing.T, db *sql.DB) (sql.NullTime, sql.NullString, map[string]int) {
	t.Helper()
	var rst sql.NullTime
	var src sql.NullString
	if err := db.QueryRowContext(context.Background(),
		`SELECT real_start_time, real_start_source FROM match_registry WHERE match_id = 'm1'`).Scan(&rst, &src); err != nil {
		t.Fatalf("registre: %v", err)
	}
	rows, err := db.QueryContext(context.Background(),
		`SELECT xuid, time_played_seconds FROM match_participants WHERE match_id = 'm1'`)
	if err != nil {
		t.Fatalf("participants: %v", err)
	}
	defer func() { _ = rows.Close() }()
	tp := map[string]int{}
	for rows.Next() {
		var x string
		var v int
		if err := rows.Scan(&x, &v); err != nil {
			t.Fatalf("scan: %v", err)
		}
		tp[x] = v
	}
	return rst, src, tp
}

func TestKickoffPersister_EcritRegistreEtTempsDeJeu(t *testing.T) {
	db := openSharedTestDB(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerMatchCoupDEnvoi(t, db, start)
	rs := start.Add(26304 * time.Millisecond)
	p := NewKickoffPersister(db)
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{
		MatchID:    "m1",
		Kickoff:    &KickoffValue{RealStart: &rs, Source: "film"},
		TimePlayed: []PlayerTimePlayed{{XUID: "1", Seconds: 573}},
	}); err != nil {
		t.Fatalf("WriteMatch: %v", err)
	}
	rst, src, tp := lireCoupDEnvoi(t, db)
	if !rst.Valid || !rst.Time.UTC().Equal(rs) || src.String != "film" {
		t.Fatalf("registre = (%v, %v)", rst, src)
	}
	if tp["1"] != 573 || tp["2"] != 300 {
		t.Fatalf("temps de jeu = %v, attendu 1=573 (ecrit) et 2=300 (inchange)", tp)
	}

	// Coup d'envoi devenu inconnu : valeur et source remises à NULL.
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{MatchID: "m1", Kickoff: &KickoffValue{}}); err != nil {
		t.Fatalf("WriteMatch inconnu: %v", err)
	}
	rst, src, _ = lireCoupDEnvoi(t, db)
	if rst.Valid || src.Valid {
		t.Fatalf("inconnu : registre = (%v, %v), attendu NULL, NULL", rst, src)
	}
}

func TestKickoffPersister_EcritureVideEtRevision(t *testing.T) {
	db := openSharedTestDB(t)
	p := NewKickoffPersister(db)
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{MatchID: "absent"}); err != nil {
		t.Fatalf("ecriture vide : %v", err)
	}
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{}); err == nil {
		t.Fatal("matchID vide accepte")
	}
	for _, v := range []string{"rev-a", "rev-b"} {
		if err := p.StoreRevision(context.Background(), "kickoff_revision", v); err != nil {
			t.Fatalf("StoreRevision %s: %v", v, err)
		}
	}
	var got string
	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT MAX(value), COUNT(*) FROM sync_meta WHERE key = 'kickoff_revision'`).Scan(&got, &n); err != nil {
		t.Fatalf("relecture: %v", err)
	}
	if got != "rev-b" || n != 1 {
		t.Fatalf("sync_meta = %q (%d ligne(s)), attendu rev-b en une ligne", got, n)
	}
}

// La durée et l'heure de fin se rangent dans la même transaction que le temps de jeu ; sans heure de fin,
// l'heure rangée n'est pas touchée.
func TestKickoffPersister_EcritLaDureeEtLHeureDeFin(t *testing.T) {
	db := openSharedTestDB(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerMatchCoupDEnvoi(t, db, start)
	oldEnd := start.Add(24 * time.Second)
	if _, err := db.ExecContext(context.Background(),
		`UPDATE match_registry SET duration_seconds = 24, end_time = ?, end_time_utc = ? WHERE match_id = 'm1'`, oldEnd, oldEnd); err != nil {
		t.Fatalf("seed: %v", err)
	}
	p := NewKickoffPersister(db)
	fin := start.Add(674 * time.Second)
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{
		MatchID:    "m1",
		Duration:   &MatchDuration{DurationSeconds: 674, EndTime: &fin},
		TimePlayed: []PlayerTimePlayed{{XUID: "1", Seconds: 650}},
	}); err != nil {
		t.Fatalf("WriteMatch: %v", err)
	}
	var dur int
	var end, endUTC time.Time
	read := func() {
		if err := db.QueryRowContext(context.Background(),
			`SELECT duration_seconds, end_time, end_time_utc FROM match_registry WHERE match_id = 'm1'`).Scan(&dur, &end, &endUTC); err != nil {
			t.Fatalf("relecture: %v", err)
		}
	}
	read()
	if dur != 674 || !end.UTC().Equal(fin) || !endUTC.UTC().Equal(fin) {
		t.Fatalf("registre = %d, %v, %v ; attendu 674 et %v", dur, end, endUTC, fin)
	}
	if _, _, tp := lireCoupDEnvoi(t, db); tp["1"] != 650 {
		t.Fatalf("temps de jeu = %v, attendu 1=650", tp)
	}

	// Sans heure de fin : la durée seule change.
	if err := p.WriteMatch(context.Background(), MatchKickoffWrite{MatchID: "m1", Duration: &MatchDuration{DurationSeconds: 700}}); err != nil {
		t.Fatalf("WriteMatch durée seule: %v", err)
	}
	read()
	if dur != 700 || !end.UTC().Equal(fin) {
		t.Fatalf("durée seule : %d, fin %v ; attendu 700 et la fin inchangée %v", dur, end, fin)
	}
}

// Une ligne ancienne porte `start_time` en heure de Paris (une heure d'écart avec `start_time_utc`) : son
// heure de fin naïve garde le même décalage, son heure de fin UTC reste l'instant exact.
func TestKickoffPersister_LHeureDeFinGardeLaConventionDeLaLigne(t *testing.T) {
	db := openSharedTestDB(t)
	start := time.Date(2025, 4, 7, 14, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO match_registry (match_id, start_time, start_time_utc) VALUES ('m2', ?, ?)`,
		start.Add(time.Hour), start); err != nil {
		t.Fatalf("seed: %v", err)
	}
	fin := start.Add(674 * time.Second)
	if err := NewKickoffPersister(db).WriteMatch(context.Background(), MatchKickoffWrite{
		MatchID: "m2", Duration: &MatchDuration{DurationSeconds: 674, EndTime: &fin},
	}); err != nil {
		t.Fatalf("WriteMatch: %v", err)
	}
	var end, endUTC time.Time
	if err := db.QueryRowContext(context.Background(),
		`SELECT end_time, end_time_utc FROM match_registry WHERE match_id = 'm2'`).Scan(&end, &endUTC); err != nil {
		t.Fatalf("relecture: %v", err)
	}
	if !endUTC.UTC().Equal(fin) || !end.UTC().Equal(fin.Add(time.Hour)) {
		t.Fatalf("fin = %v (naïve), %v (UTC) ; attendu %v et %v", end.UTC(), endUTC.UTC(), fin.Add(time.Hour), fin)
	}
}

// Les marques « notes à rejouer » se posent dans la transaction du match, une ligne par joueur (une marque
// reposée met la valeur à jour), et se lèvent seulement si elles portent encore la valeur lue.
func TestKickoffPersister_MarquesDeRejeuDesNotes(t *testing.T) {
	db := openSharedTestDB(t)
	semerMatchCoupDEnvoi(t, db, time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC))
	p := NewKickoffPersister(db)
	ctx := context.Background()
	if err := p.WriteMatch(ctx, MatchKickoffWrite{MatchID: "m1",
		TimePlayed:  []PlayerTimePlayed{{XUID: "1", Seconds: 573}},
		ReplayMarks: []string{"1", "2"}}); err != nil {
		t.Fatalf("WriteMatch: %v", err)
	}
	valeur := func(xuid string) string {
		var v sql.NullString
		err := db.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, ScoringReplayMarkKey(xuid)).Scan(&v)
		if err != nil {
			t.Fatalf("marque %s: %v", xuid, err)
		}
		return v.String
	}
	m1, m2 := valeur("1"), valeur("2")
	if m1 == "" || m2 == "" {
		t.Fatalf("marques = %q, %q ; attendu deux instants", m1, m2)
	}
	// Une marque seule suffit à écrire (aucun autre changement) et se repose sans doublon.
	if err := p.WriteMatch(ctx, MatchKickoffWrite{MatchID: "m1", ReplayMarks: []string{"1"}}); err != nil {
		t.Fatalf("WriteMatch (marque seule): %v", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sync_meta WHERE key = ?`, ScoringReplayMarkKey("1")).Scan(&n); err != nil || n != 1 {
		t.Fatalf("lignes de la marque 1 = %d (err %v), attendu 1", n, err)
	}

	// Levée avec une valeur périmée : la marque reste ; avec la valeur lue : elle est levée.
	if err := p.ClearScoringReplay(ctx, "2", "autre-valeur"); err != nil {
		t.Fatalf("ClearScoringReplay (périmée): %v", err)
	}
	if valeur("2") != m2 {
		t.Fatal("une levée avec une valeur périmée a levé la marque")
	}
	if err := p.ClearScoringReplay(ctx, "2", m2); err != nil {
		t.Fatalf("ClearScoringReplay: %v", err)
	}
	if valeur("2") != "" {
		t.Fatal("la marque n'est pas levée")
	}
	if err := p.ClearScoringReplay(ctx, "", m2); err == nil {
		t.Fatal("xuid vide accepté")
	}
}

// MarkScoringReplay pose la marque hors d'une écriture de coup d'envoi (match rangé sous le filigrane LUSR) ; la
// valeur porte l'instant de pose, que ScoringReplayMarkPosedAt relit.
func TestKickoffPersister_MarkScoringReplay(t *testing.T) {
	db := openSharedTestDB(t)
	p := NewKickoffPersister(db)
	ctx := context.Background()
	avant := time.Now().Add(-time.Second)
	if err := p.MarkScoringReplay(ctx, "1"); err != nil {
		t.Fatalf("MarkScoringReplay: %v", err)
	}
	var v sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT value FROM sync_meta WHERE key = ?`, ScoringReplayMarkKey("1")).Scan(&v); err != nil {
		t.Fatalf("marque: %v", err)
	}
	at, ok := ScoringReplayMarkPosedAt(v.String)
	if !ok || at.Before(avant) {
		t.Fatalf("instant de pose de %q = %v (%v), attendu après %v", v.String, at, ok, avant)
	}
	if err := p.MarkScoringReplay(ctx, ""); err == nil {
		t.Fatal("xuid vide accepté")
	}
}
