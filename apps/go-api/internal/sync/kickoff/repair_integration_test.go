//go:build integration

package kickoff

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/replaybuild"
)

// semerEcrete range deux matchs de 700 s dont la durée rangée est fausse : `ecrete` (60 s) et `obstine` (60 s,
// que l'API redonne à l'identique), plus `sain` (700 s). Le dernier temps fort de chacun tombe à 695 s.
func semerEcrete(t *testing.T, db *sql.DB, start time.Time) {
	t.Helper()
	for _, c := range []struct {
		id  string
		dur int
	}{{"ecrete", 60}, {"obstine", 60}, {"sain", 700}} {
		end := start.Add(time.Duration(c.dur) * time.Second)
		exec(t, db, `INSERT INTO match_registry (match_id, start_time, start_time_utc, end_time, end_time_utc, duration_seconds)
			VALUES (?, ?, ?, ?, ?, ?)`, c.id, start, start, end, end, c.dur)
		exec(t, db, `INSERT INTO highlight_events (match_id, event_type, time_ms, xuid) VALUES (?, 'kill', 695000, '2603225103667623')`, c.id)
		exec(t, db, `INSERT INTO match_participants (match_id, xuid, present_at_beginning, first_joined_time, time_played_seconds)
			VALUES (?, '2603225103667623', TRUE, ?, 40), (?, '2547408409520575', TRUE, ?, 40)`,
			c.id, start.Add(20*time.Second), c.id, start.Add(20*time.Second))
	}
}

// faussaire rend l'API : `ecrete` dit sa vraie durée, `obstine` redit 60 s, `absent` échoue.
func faussaire(start time.Time) FetchFunc {
	return func(_ context.Context, id string) (Reread, error) {
		fin := start.Add(700 * time.Second)
		switch id {
		case "ecrete":
			return Reread{DurationSeconds: ip(700), EndTime: &fin,
				TimePlayed: map[string]int{"2603225103667623": 690, "2547408409520575": 690}}, nil
		case "obstine":
			return Reread{DurationSeconds: ip(60), TimePlayed: map[string]int{"2603225103667623": 40}}, nil
		}
		return Reread{}, errors.New("API indisponible")
	}
}

func dureeEtFin(t *testing.T, db *sql.DB, id string) (int, time.Time, time.Time, int) {
	t.Helper()
	var dur, played int
	var end, endUTC time.Time
	if err := db.QueryRowContext(context.Background(), `
		SELECT mr.duration_seconds, mr.end_time, mr.end_time_utc, MIN(mp.time_played_seconds)
		FROM match_registry mr JOIN match_participants mp USING (match_id)
		WHERE mr.match_id = ? GROUP BY ALL`, id).Scan(&dur, &end, &endUTC, &played); err != nil {
		t.Fatalf("lecture %s: %v", id, err)
	}
	return dur, end.UTC(), endUTC.UTC(), played
}

func TestRepair_RelitEcritEtNeTouchePasLeReste(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerEcrete(t, db, start)
	writes := 0
	o := RepairOptions{TitleSlug: "halo_infinite"}

	// La liste mesurée désigne les deux matchs écrêtés, pas le sain.
	suspects, err := ListSuspects(context.Background(), acces(db, &writes), o)
	if err != nil || len(suspects) != 2 || suspects[0].MatchID != "ecrete" || suspects[1].MatchID != "obstine" ||
		!suspects[0].ByEvent || suspects[0].ByFilm {
		t.Fatalf("liste = %+v (err %v), attendu ecrete et obstine, par le dernier temps fort", suspects, err)
	}

	// Simulation : la relecture a lieu, rien n'est écrit (aucun segment d'écriture ouvert).
	sim := o
	sim.DryRun = true
	rep, err := Repair(context.Background(), acces(db, &writes), sim, faussaire(start))
	if err != nil || writes != 0 || rep.Written != 0 || rep.Count(IssueWouldWrite) != 1 || rep.Count(IssueIncoherent) != 1 {
		t.Fatalf("simulation : err=%v segments d'écriture=%d bilan=%+v", err, writes, rep.Lines)
	}
	if dur, _, _, played := dureeEtFin(t, db, "ecrete"); dur != 60 || played != 40 {
		t.Fatalf("la simulation a écrit : durée %d, temps de jeu %d", dur, played)
	}

	// Application : `ecrete` est réécrit ; `obstine` (API toujours à 60 s) est refusé et laissé tel quel.
	rep, err = Repair(context.Background(), acces(db, &writes), o, faussaire(start))
	if err != nil || rep.Written != 1 {
		t.Fatalf("application : err=%v ecrits=%d lignes=%+v", err, rep.Written, rep.Lines)
	}
	fin := start.Add(700 * time.Second)
	if dur, end, endUTC, played := dureeEtFin(t, db, "ecrete"); dur != 700 || !end.Equal(fin) || !endUTC.Equal(fin) || played != 680 {
		t.Fatalf("ecrete = durée %d, fin %v / %v, temps de jeu min %d ; attendu 700, %v, 680", dur, end, endUTC, played, fin)
	}
	if dur, end, _, played := dureeEtFin(t, db, "obstine"); dur != 60 || !end.Equal(start.Add(60*time.Second)) || played != 40 {
		t.Fatalf("obstine modifié : durée %d, fin %v, temps de jeu %d", dur, end, played)
	}
	if dur, _, _, played := dureeEtFin(t, db, "sain"); dur != 700 || played != 40 {
		t.Fatalf("sain modifié : durée %d, temps de jeu %d", dur, played)
	}

	// Second passage : `ecrete` n'est plus désigné, `obstine` reste refusé, rien ne s'écrit.
	rep, err = Repair(context.Background(), acces(db, &writes), o, faussaire(start))
	if err != nil || rep.Written != 0 || len(rep.Lines) != 1 || rep.Lines[0].MatchID != "obstine" || rep.Lines[0].Issue != IssueIncoherent {
		t.Fatalf("second passage : err=%v lignes=%+v", err, rep.Lines)
	}
}

func TestRepair_UneApiEnEchecNArreteNiNEcritRien(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerEcrete(t, db, start)
	writes := 0
	panne := func(context.Context, string) (Reread, error) { return Reread{}, errors.New("API indisponible") }
	rep, err := Repair(context.Background(), acces(db, &writes), RepairOptions{TitleSlug: "halo_infinite"}, panne)
	if err != nil || rep.Written != 0 || rep.Count(IssueFetchFailed) != 2 || writes != 0 {
		t.Fatalf("err=%v ecrits=%d echecs=%d segments d'écriture=%d", err, rep.Written, rep.Count(IssueFetchFailed), writes)
	}
}

func TestRepair_UnMatchDemandeHorsListeEstRelu(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerEcrete(t, db, start)
	writes := 0
	rep, err := Repair(context.Background(), acces(db, &writes),
		RepairOptions{TitleSlug: "halo_infinite", MatchIDs: []string{"sain", "inconnu"}}, faussaire(start))
	if err != nil || len(rep.Lines) != 2 {
		t.Fatalf("err=%v lignes=%+v", err, rep.Lines)
	}
	// `sain` : l'API (faussaire) ne le connaît pas -> échec de relecture ; `inconnu` de même.
	if rep.Count(IssueFetchFailed) != 2 || rep.Written != 0 {
		t.Fatalf("bilan = %+v", rep.Lines)
	}
}

func marquesPosees(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(),
		`SELECT key, value FROM sync_meta WHERE key LIKE 'scoring_replay_pending:%'`)
	if err != nil {
		t.Fatalf("marques: %v", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			t.Fatalf("scan: %v", err)
		}
		out[k] = v
	}
	return out
}

// La reprise des durées pose la marque « notes à rejouer » des joueurs dont le temps de jeu change assez ; le
// rattrapage de révision, lui, n'en pose aucune (la révision des notes le suit).
func TestRepair_PoseLesMarquesDeRejeuDesNotes_PasLeRattrapage(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerEcrete(t, db, start)
	writes := 0
	if _, err := Backfill(context.Background(), acces(db, &writes), Options{TitleSlug: "halo_infinite"}); err != nil {
		t.Fatalf("Backfill: %v", err)
	}
	if m := marquesPosees(t, db); len(m) != 0 {
		t.Fatalf("le rattrapage de révision a posé des marques : %v", m)
	}
	// Le rattrapage a déjà recalculé le temps de jeu sur la fenêtre (fausse) de 60 s ; on le remet au 40 s de semer.
	exec(t, db, `UPDATE match_participants SET time_played_seconds = 40`)

	if _, err := Repair(context.Background(), acces(db, &writes), RepairOptions{TitleSlug: "halo_infinite", Suivi: tousSuivis}, faussaire(start)); err != nil {
		t.Fatalf("Repair: %v", err)
	}
	m := marquesPosees(t, db)
	if len(m) != 2 || m["scoring_replay_pending:2603225103667623"] == "" || m["scoring_replay_pending:2547408409520575"] == "" {
		t.Fatalf("marques = %v, attendu les deux joueurs du match relu", m)
	}
}

// instantane rend, pour chaque fichier du dossier, sa taille et sa date de modification : deux instantanés
// égaux prouvent qu'aucun fichier n'a été créé, retiré ni modifié.
func instantane(t *testing.T, dir string) map[string]string {
	t.Helper()
	entrees, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("lecture de %s: %v", dir, err)
	}
	out := map[string]string{}
	for _, e := range entrees {
		info, err := e.Info()
		if err != nil {
			t.Fatalf("info %s: %v", e.Name(), err)
		}
		out[e.Name()] = fmt.Sprintf("%d@%d", info.Size(), info.ModTime().UnixNano())
	}
	return out
}

// La liste et la simulation ne modifient aucun fichier : ni en-tête créé quand il manque, ni en-tête périmé réécrit.
func TestRepair_ListeEtSimulationNEcriventAucunFichier(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semerEcrete(t, db, start)
	dir := t.TempDir()
	path := func(id string) string { return filepath.Join(dir, id+".json.gz") }
	doc := []byte(`{"schemaVersion":127,"matchId":"ecrete","frameCount":7000,"frameIntervalMs":100,"tracks":[]}`)
	for _, id := range []string{"ecrete", "obstine"} {
		if _, _, err := replayartifact.Write(context.Background(), path(id), doc); err != nil {
			t.Fatalf("artefact %s: %v", id, err)
		}
	}
	// `obstine` porte un en-tête PÉRIMÉ (plus ancien que l'artefact, autre taille) ; `ecrete` n'en a pas.
	meta := replaybuild.MetaPath(path("obstine"))
	if err := os.WriteFile(meta, []byte(`{"schemaVersion":1,"bytes":1}`), 0o644); err != nil {
		t.Fatalf("en-tête périmé: %v", err)
	}
	vieux := time.Now().Add(-time.Hour)
	if err := os.Chtimes(meta, vieux, vieux); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	avant := instantane(t, dir)

	writes := 0
	o := RepairOptions{TitleSlug: "halo_infinite", ArtifactPath: path}
	if _, err := ListSuspects(context.Background(), acces(db, &writes), o); err != nil {
		t.Fatalf("ListSuspects: %v", err)
	}
	if apres := instantane(t, dir); !reflect.DeepEqual(avant, apres) {
		t.Fatalf("la liste a modifié le dossier des rejeux :\navant %v\naprès %v", avant, apres)
	}

	o.DryRun = true
	if _, err := Repair(context.Background(), acces(db, &writes), o, faussaire(start)); err != nil {
		t.Fatalf("Repair (simulation): %v", err)
	}
	if apres := instantane(t, dir); !reflect.DeepEqual(avant, apres) {
		t.Fatalf("la simulation a modifié le dossier des rejeux :\navant %v\naprès %v", avant, apres)
	}
}

// Un joueur parti tôt dont le temps de jeu ne bouge pas quand la durée du match est corrigée est marqué quand même :
// son poids dans les notes (temps de jeu / durée) change avec la durée.
func TestRepair_DureeCorrigee_MarqueLeJoueurDontLeTempsDeJeuNeBougePas(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	const parti, reste = "2603225103667623", "2547408409520575"
	exec(t, db, `INSERT INTO match_registry (match_id, start_time, start_time_utc, end_time, end_time_utc, duration_seconds)
		VALUES ('ecrete', ?, ?, ?, ?, 60)`, start, start, start.Add(60*time.Second), start.Add(60*time.Second))
	exec(t, db, `INSERT INTO highlight_events (match_id, event_type, time_ms, xuid) VALUES ('ecrete', 'kill', 695000, ?)`, parti)
	exec(t, db, `INSERT INTO match_participants (match_id, xuid, present_at_beginning, first_joined_time, last_leave_time, time_played_seconds)
		VALUES ('ecrete', ?, TRUE, ?, ?, 40), ('ecrete', ?, TRUE, ?, NULL, 40)`,
		parti, start.Add(20*time.Second), start.Add(60*time.Second), reste, start.Add(20*time.Second))
	fetch := func(context.Context, string) (Reread, error) {
		fin := start.Add(700 * time.Second)
		// L'API ne redonne que le temps de jeu de `reste` ; `parti` (parti à 60 s) garde ses 40 s.
		return Reread{DurationSeconds: ip(700), EndTime: &fin, TimePlayed: map[string]int{reste: 680}}, nil
	}
	writes := 0
	// Seul `reste` est suivi : `parti`, humain du match mais sans profil, ne reçoit aucune marque.
	suivi := func(x string) bool { return x == reste }
	if _, err := Repair(context.Background(), acces(db, &writes), RepairOptions{TitleSlug: "halo_infinite", Suivi: suivi}, fetch); err != nil {
		t.Fatalf("Repair: %v", err)
	}
	var tp int
	if err := db.QueryRowContext(context.Background(),
		`SELECT time_played_seconds FROM match_participants WHERE match_id = 'ecrete' AND xuid = ?`, parti).Scan(&tp); err != nil || tp != 40 {
		t.Fatalf("temps de jeu du joueur parti = %d (err %v), attendu 40 inchangé", tp, err)
	}
	m := marquesPosees(t, db)
	if m["scoring_replay_pending:"+reste] == "" || len(m) != 1 {
		t.Fatalf("marques = %v, attendu le seul joueur suivi du match", m)
	}
}
