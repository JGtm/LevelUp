//go:build integration

package kickoff

// backfill_illisible_integration_test.go — un rejeu durablement illisible ne retient pas la révision ; une erreur
// d'écriture, si.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/timeline"
)

// parcIllisible : un dossier de rejeux où ceux des trois matchs semés (`film`, `api`, `faux`) sont des fichiers abîmés.
func parcIllisible(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, id := range []string{"film", "api", "faux"} {
		if err := os.WriteFile(filepath.Join(dir, id+".json.gz"), []byte("pas du gzip"), 0o600); err != nil {
			t.Fatalf("artefact: %v", err)
		}
	}
	return dir
}

func revisionRangee(t *testing.T, db *sql.DB) bool {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM sync_meta WHERE key = ?`, SyncMetaKey).Scan(&n); err != nil {
		t.Fatalf("revision: %v", err)
	}
	return n == 1
}

// Source rangée `film`, rejeu illisible : le coup d'envoi est gardé tel quel, le cas est compté, la révision est rangée ;
// la source rangée `api` ou inconnue retombe sur l'estimation comme si le rejeu était absent ; un second démarrage ne
// refait rien.
func TestApplyRevision_RejeuxIllisibles_RevisionRangeeEtCasComptes(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semer(t, db, start)
	semerFilmRange(t, db, start)
	o := optionsVers(parcIllisible(t))

	writes := 0
	applied, rep, err := ApplyRevision(context.Background(), acces(db, &writes), o)
	if err != nil || !applied || !revisionRangee(t, db) {
		t.Fatalf("applied=%v err=%v revision=%v, attendu une révision rangée", applied, err, revisionRangee(t, db))
	}
	if rep.UnreadableArtifacts != 3 || rep.UnreadableKeptFilm != 1 || rep.UnreadableFellBack != 2 || rep.Failures != 0 {
		t.Fatalf("bilan = %+v, attendu 3 illisibles : 1 film gardé, 2 résolus sans le rejeu, aucun échec", rep)
	}
	if rst, src, tp := etat(t, db, "film"); src != "film" || !rst.Time.UTC().Equal(start.Add(26304*time.Millisecond)) || tp != 573 {
		t.Fatalf("film = (%v, %q, %d), attendu gardé tel quel", rst, src, tp)
	}
	if rst, src, _ := etat(t, db, "api"); src != string(timeline.KickoffSourceAPI) || !rst.Time.UTC().Equal(start.Add(20*time.Second)) {
		t.Fatalf("api = (%v, %q), attendu l'estimation", rst, src)
	}
	if rst, src, _ := etat(t, db, "faux"); rst.Valid || src != "" {
		t.Fatalf("faux = (%v, %q), attendu inconnu (estimation refusée)", rst, src)
	}

	writes = 0
	applied, _, err = ApplyRevision(context.Background(), acces(db, &writes), o)
	if err != nil || applied || writes != 0 {
		t.Fatalf("second démarrage : applied=%v writer=%d err=%v, attendu rien", applied, writes, err)
	}
	// Un second passage de la commande ne réécrit rien non plus.
	rep, err = Backfill(context.Background(), acces(db, &writes), o)
	if err != nil || rep.Written != 0 || rep.ValueChanged != 0 || rep.SourceChanged != 0 || rep.PlayersChanged != 0 {
		t.Fatalf("second passage : err=%v bilan=%+v, attendu rien à écrire", err, rep)
	}
}

// Une erreur d'écriture retient la révision, rejeux illisibles ou non.
func TestApplyRevision_RejeuxIllisiblesEtEcritureEnEchec_RevisionRetenue(t *testing.T) {
	db := baseMigree(t)
	semer(t, db, time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC))
	acc := Access{
		Read:  func(context.Context) (*sql.DB, func(), error) { return db, func() {}, nil },
		Write: func(context.Context) (*sql.DB, func(), error) { return nil, nil, errors.New("lease tenu") },
	}
	applied, _, err := ApplyRevision(context.Background(), acc, optionsVers(parcIllisible(t)))
	if err == nil || applied || revisionRangee(t, db) {
		t.Fatalf("applied=%v err=%v revision=%v, attendu un échec et aucune révision", applied, err, revisionRangee(t, db))
	}
}

// Une écriture refusée est un échec du match, pas un traitement réussi : [Persist] le rend dans les échecs et ne le
// compte pas écrit. Le contexte annulé fait échouer l'ouverture de chaque transaction : les deux matchs dont le plan
// change quelque chose échouent, et la base ne bouge pas.
func TestPersist_EcritureRefusee_MatchEnEchec(t *testing.T) {
	db := baseMigree(t)
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	semer(t, db, start)
	avant := photoDesMatchs(t, db)
	plans, _, err := Prepare(context.Background(), db, "halo_infinite", map[string]Film{"api": {State: FilmUnreadable}, "film": {State: FilmAbsent}})
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].Unchanged() || plans[1].Unchanged() {
		t.Fatalf("plans = %+v, attendu deux plans qui changent quelque chose", plans)
	}
	ctx, annuler := context.WithCancel(context.Background())
	annuler()
	written, failed := Persist(ctx, db, "halo_infinite", plans)
	if written != 0 || !slices.Equal(failed, []string{"api", "film"}) {
		t.Fatalf("écrits=%d échecs=%v, attendu 0 écrit et les échecs [api film]", written, failed)
	}
	if apres := photoDesMatchs(t, db); apres != avant {
		t.Fatalf("la base a bougé malgré les échecs :\navant %s\naprès %s", avant, apres)
	}
}

// Une écriture refusée par la base retient la révision, de bout en bout : la base partagée, rouverte en lecture seule,
// sert d'accès d'écriture. La lecture et la résolution passent, chaque UPDATE est refusé. Attendu : [ErrPartial], le
// nombre de matchs en échec et un exemple nommé, la révision non rangée, et les trois matchs inchangés.
func TestApplyRevision_EcritureDeMatchRefusee_RevisionRetenue(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "shared.duckdb")
	start := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	rw := baseMigreeA(t, chemin)
	semer(t, rw, start)
	avant := photoDesMatchs(t, rw)
	if err := rw.Close(); err != nil {
		t.Fatal(err)
	}

	ro, err := sql.Open("duckdb", chemin+"?access_mode=read_only")
	if err != nil {
		t.Fatal(err)
	}
	ro.SetMaxOpenConns(1)
	ecritures := 0
	applied, rep, err := ApplyRevision(context.Background(), acces(ro, &ecritures), options(t))
	if err := ro.Close(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(err, ErrPartial) || applied {
		t.Fatalf("applied=%v err=%v, attendu ErrPartial et aucune révision appliquée", applied, err)
	}
	if ecritures == 0 {
		t.Fatal("aucun segment d'écriture ouvert : la commande n'a rien tenté d'écrire")
	}
	if rep.Written != 0 || rep.Failures != 3 || rep.FailedExample == "" {
		t.Fatalf("bilan = %+v, attendu 0 écrit, 3 matchs en échec et un exemple nommé", rep)
	}

	db, err := sql.Open("duckdb", chemin)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	if revisionRangee(t, db) {
		t.Fatal("la révision est rangée malgré les écritures refusées")
	}
	if apres := photoDesMatchs(t, db); apres != avant {
		t.Fatalf("la base a bougé malgré les écritures refusées :\navant %s\naprès %s", avant, apres)
	}
}

// photoDesMatchs rend l'état rangé des trois matchs semés (coup d'envoi, source, temps de jeu), pour comparer avant et après.
func photoDesMatchs(t *testing.T, db *sql.DB) string {
	t.Helper()
	var sb strings.Builder
	for _, id := range []string{"api", "faux", "film"} {
		rst, src, tp := etat(t, db, id)
		fmt.Fprintf(&sb, "%s=(%v, %q, %d) ", id, rst, src, tp)
	}
	return sb.String()
}
