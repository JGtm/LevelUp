package historystate_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/sync/historystate"
	"levelup/go-api/internal/sync/syncmeta"
)

func since(d string) domain.HistoryLimit {
	return domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: d}
}

func last(n int) domain.HistoryLimit {
	return domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: n}
}

// La fin d'historique se range avec la limite sous laquelle elle a été vue et ne vaut que pour CETTE limite :
// élargir rouvre le rattrapage, resserrer aussi (la passe reparcourt sans rien récupérer, les matchs connus
// sont sautés, et range la fin sous la limite plus étroite : un élargissement ultérieur la rouvre alors, même
// si plus de N matchs ont été joués entre-temps).
func TestComplete_SousLaLimiteRangee(t *testing.T) {
	ctx := context.Background()
	all := domain.HistoryLimit{Kind: domain.HistoryLimitAll}
	for _, c := range []struct {
		name         string
		rangee, veut domain.HistoryLimit
		want         bool
	}{
		{"même limite", last(100), last(100), true},
		{"tout et valeur zéro sont la même limite", all, domain.HistoryLimit{}, true},
		{"resserrer : moins de matchs", last(100), last(40), false},
		{"élargir : plus de matchs", last(100), last(300), false},
		{"élargir jusqu'à tout", last(100), all, false},
		{"resserrer depuis tout", all, last(10), false},
		{"même date", since("2026-01-01"), since("2026-01-01"), true},
		{"resserrer : une date plus récente", since("2025-01-01"), since("2026-01-01"), false},
		{"élargir : une date plus ancienne", since("2026-01-01"), since("2025-01-01"), false},
		{"changer de genre : reparcourir", last(100), since("2026-01-01"), false},
	} {
		db := openMemDB(t, true)
		if !historystate.MarkComplete(ctx, db, "gt", c.rangee) {
			t.Fatalf("%s : MarkComplete", c.name)
		}
		got, err := historystate.Complete(ctx, db, c.veut)
		if err != nil || got != c.want {
			t.Errorf("%s : fin vue sous %s, limite %s : (%v, %v), want %v", c.name, c.rangee.Key(), c.veut.Key(), got, err, c.want)
		}
	}
}

// Le scénario de la revue : fin vue sous « les 100 derniers », limite resserrée à 20, fin rangée sous 20 ; un
// élargissement ultérieur rouvre le rattrapage (la fin ne reste pas valable sous la limite plus large).
func TestComplete_ResserrerPuisElargirRouvre(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if !historystate.MarkComplete(ctx, db, "gt", last(100)) {
		t.Fatal("MarkComplete 100")
	}
	if mustCompleteFor(t, ctx, db, last(20)) {
		t.Fatal("limite resserrée : la fin sous 100 ne vaut plus, le rattrapage reparcourt")
	}
	if !historystate.MarkComplete(ctx, db, "gt", last(20)) || !mustCompleteFor(t, ctx, db, last(20)) {
		t.Fatal("la fin se range sous la limite resserrée")
	}
	if mustCompleteFor(t, ctx, db, last(100)) {
		t.Error("élargir à 100 après un resserrement doit rouvrir le rattrapage : la fin vaut pour 20, pas pour 100")
	}
}

// Un joueur marqué avant la limite a une valeur sans limite : sa fin a été vue sans limite, elle vaut « tout »
// et rien d'autre.
func TestComplete_FinSansLimiteRangeeVautTout(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if err := syncmeta.Set(ctx, db, historystate.Key, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if !mustCompleteFor(t, ctx, db, domain.HistoryLimit{}) {
		t.Error("une fin sans limite vaut pour « tout l'historique »")
	}
	for _, l := range []domain.HistoryLimit{last(5), since("2026-06-01")} {
		if mustCompleteFor(t, ctx, db, l) {
			t.Errorf("limite %s : une fin vue sans limite doit être rangée sous elle (un resserrement reparcourt)", l.Key())
		}
	}
}

// Une limite rangée illisible ne vaut pour aucune limite : le rattrapage reparcourt (les matchs connus sont
// sautés) et range la fin sous la limite courante.
func TestComplete_LimiteRangeeIllisibleReparcourt(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if err := syncmeta.Set(ctx, db, historystate.Key, "2026-01-01T00:00:00Z n'importe-quoi"); err != nil {
		t.Fatal(err)
	}
	if mustCompleteFor(t, ctx, db, last(10)) {
		t.Error("limite rangée illisible : l'historique ne doit pas être réputé complet")
	}
	if !historystate.MarkComplete(ctx, db, "gt", last(10)) || !mustCompleteFor(t, ctx, db, last(10)) {
		t.Error("après un nouveau rangement, la fin vaut pour la limite")
	}
}

// Sans fin rangée, aucune limite ne rend l'historique complet.
func TestComplete_SansFinAucuneLimiteNeSuffit(t *testing.T) {
	db := openMemDB(t, true)
	if mustCompleteFor(t, context.Background(), db, last(1)) {
		t.Error("base neuve : l'historique ne doit pas être réputé complet")
	}
}

// La fin et sa limite se rangent en UNE écriture (la valeur de la clé de fin) : aucun état intermédiaire où
// une limite plus étroite aurait été rangée sans la fin, ou l'inverse ; une écriture en échec ne range rien.
func TestMarkComplete_UneSeuleEcritureAtomique(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if !historystate.MarkComplete(ctx, db, "gt", last(30)) {
		t.Fatal("MarkComplete")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sync_meta WHERE key LIKE 'history_%'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("clés d'historique rangées = %d (err %v), want une seule : la fin porte sa limite", n, err)
	}
	v, ok, err := syncmeta.Get(ctx, db, historystate.Key)
	if err != nil || !ok || !strings.HasSuffix(v, " last:30") {
		t.Errorf("valeur de la fin = %q (%v, %v), want un horodatage suivi de la limite", v, ok, err)
	}
	if historystate.MarkComplete(ctx, openMemDB(t, false), "gt", last(10)) {
		t.Error("table absente : MarkComplete doit rendre faux")
	}
}

// La borne d'un nombre de matchs récents est la profondeur maximale d'un parcours.
func TestHistoryLimitMaxMatchesSuitLaProfondeur(t *testing.T) {
	if domain.HistoryLimitMaxMatches != historystate.MaxDepth {
		t.Errorf("HistoryLimitMaxMatches = %d, MaxDepth = %d : un nombre de matchs au-delà de la profondeur n'aurait pas de sens",
			domain.HistoryLimitMaxMatches, historystate.MaxDepth)
	}
}

func mustCompleteFor(t *testing.T, ctx context.Context, db *sql.DB, l domain.HistoryLimit) bool {
	t.Helper()
	complete, err := historystate.Complete(ctx, db, l)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	return complete
}

// EndSeen : une fin rangée sous une limite quelconque compte (premier parcours fini), aucune fin rangée ne compte
// pas, et une base absente est une erreur.
func TestEndSeen_SousUneLimiteQuelconque(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if seen, err := historystate.EndSeen(ctx, db); err != nil || seen {
		t.Fatalf("aucune fin rangée : (%v, %v), attendu (false, nil)", seen, err)
	}
	if !historystate.MarkComplete(ctx, db, "gt", last(40)) {
		t.Fatal("MarkComplete 40")
	}
	if seen, err := historystate.EndSeen(ctx, db); err != nil || !seen {
		t.Fatalf("fin rangée sous 40 : (%v, %v), attendu (true, nil)", seen, err)
	}
	if _, err := historystate.EndSeen(ctx, nil); err == nil {
		t.Fatal("base absente acceptée")
	}
}
