package historystate_test

import (
	"context"
	"database/sql"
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

// La fin d'historique se range avec la limite sous laquelle elle a été vue, et ne vaut que pour une limite
// qu'elle couvre : resserrer garde l'historique complet, élargir le rouvre.
func TestComplete_SousLaLimiteRangee(t *testing.T) {
	ctx := context.Background()
	all := domain.HistoryLimit{Kind: domain.HistoryLimitAll}
	for _, c := range []struct {
		name         string
		rangee, veut domain.HistoryLimit
		want         bool
	}{
		{"même limite", last(100), last(100), true},
		{"resserrer : moins de matchs", last(100), last(40), true},
		{"élargir : plus de matchs", last(100), last(300), false},
		{"élargir jusqu'à tout", last(100), all, false},
		{"resserrer depuis tout", all, last(10), true},
		{"resserrer : une date plus récente", since("2025-01-01"), since("2026-01-01"), true},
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

// Un joueur marqué avant la limite n'a pas de limite rangée : sa fin a été vue sans limite, elle couvre tout.
func TestComplete_FinSansLimiteRangeeVautTout(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if err := syncmeta.Set(ctx, db, historystate.Key, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	for _, l := range []domain.HistoryLimit{{}, last(5), since("2026-06-01")} {
		if !mustCompleteFor(t, ctx, db, l) {
			t.Errorf("limite %s : une fin vue sans limite doit couvrir toute limite", l.Key())
		}
	}
}

// Une limite rangée illisible ne couvre rien : le rattrapage reparcourt (les matchs connus sont sautés) et
// range la fin sous la limite courante.
func TestComplete_LimiteRangeeIllisibleReparcourt(t *testing.T) {
	ctx := context.Background()
	db := openMemDB(t, true)
	if !historystate.MarkComplete(ctx, db, "gt", last(10)) {
		t.Fatal("MarkComplete")
	}
	if err := syncmeta.Set(ctx, db, historystate.LimitKey, "n'importe quoi"); err != nil {
		t.Fatal(err)
	}
	if mustCompleteFor(t, ctx, db, last(10)) {
		t.Error("limite rangée illisible : l'historique ne doit pas être réputé complet")
	}
	if !historystate.MarkComplete(ctx, db, "gt", last(10)) || !mustCompleteFor(t, ctx, db, last(10)) {
		t.Error("après un nouveau rangement, la fin couvre la limite")
	}
}

// Sans fin rangée, aucune limite ne rend l'historique complet.
func TestComplete_SansFinAucuneLimiteNeSuffit(t *testing.T) {
	db := openMemDB(t, true)
	if mustCompleteFor(t, context.Background(), db, last(1)) {
		t.Error("base neuve : l'historique ne doit pas être réputé complet")
	}
}

// La limite se range avant la fin : si son écriture échoue, la fin n'est pas rangée.
func TestMarkComplete_LimiteNonRangeeFinNonRangee(t *testing.T) {
	if historystate.MarkComplete(context.Background(), openMemDB(t, false), "gt", last(10)) {
		t.Error("table absente : MarkComplete doit rendre faux")
	}
}

// Le nom de la clé de limite est un contrat de données (les bases déjà marquées le portent).
func TestLimitKey_NomStable(t *testing.T) {
	if historystate.LimitKey != "history_limit_seen" {
		t.Errorf("LimitKey = %q : le nom de la clé est un contrat de données", historystate.LimitKey)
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
