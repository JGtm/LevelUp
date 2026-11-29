// Package v2 — cycle_history_limit_test.go : la limite d'historique choisie par le joueur sur le chemin du
// cycle. Le rattrapage s'arrête à la limite et range la fin ; resserrer ne supprime ni ne rejoue rien ;
// élargir fait reprendre le rattrapage au cycle suivant, de lui-même.
package v2

import (
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/sync/historystate"
)

// limitSeen rend la limite rangée avec la fin d'historique (le second champ de sa valeur ; vide sans fin rangée).
func (e *histEnv) limitSeen() string {
	e.t.Helper()
	v, _, err := syncMetaGet(e.db, historystate.Key)
	if err != nil {
		e.t.Fatal(err)
	}
	if f := strings.Fields(v); len(f) > 1 {
		return f[1]
	}
	return ""
}

func TestCycleHistory_LimiteRangeLaFinPuisSElargit(t *testing.T) {
	e := newHistEnv(t, 120)

	// « Les 50 derniers matchs » : 50 rangés, la fin est vue sous cette limite, plus de rattrapage ensuite.
	e.limit = domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 50}
	out, err := e.cycle()
	if err != nil {
		t.Fatal(err)
	}
	if e.knownCount() != 50 || !e.complete() || e.limitSeen() != "last:50" || out.HistoryPending {
		t.Fatalf("limite 50 : %d connus, fin rangée %v, limite rangée %q, en attente %v, want 50, oui, last:50, non",
			e.knownCount(), e.complete(), e.limitSeen(), out.HistoryPending)
	}
	if _, err := e.cycle(); err != nil {
		t.Fatal(err)
	}
	if len(e.client.starts) != 1 || e.knownCount() != 50 {
		t.Errorf("cycle suivant : %d lectures et %d connus, want un delta d'une page et rien de plus", len(e.client.starts), e.knownCount())
	}

	// Resserrer à 20 : rien n'est supprimé, rien n'est récupéré ; la passe reparcourt la tête de la liste (les
	// matchs connus sont sautés) et range la fin sous la limite plus étroite.
	e.limit = domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 20}
	if _, err := e.cycle(); err != nil {
		t.Fatal(err)
	}
	if e.knownCount() != 50 || !e.complete() || e.limitSeen() != "last:20" || int(e.fetcher.totalCalls.Load()) != 50 {
		t.Errorf("limite resserrée : %d connus, fin rangée %v, limite rangée %q, %d récupérations, want 50, oui, last:20, 50 (aucune de plus)",
			e.knownCount(), e.complete(), e.limitSeen(), int(e.fetcher.totalCalls.Load()))
	}

	// Élargir à 100 : le rattrapage reprend seul, ne lit que ce qui manque et range la fin sous la nouvelle limite.
	e.limit = domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 100}
	out, err = e.cycle()
	if err != nil {
		t.Fatal(err)
	}
	if e.knownCount() != 100 || !e.complete() || e.limitSeen() != "last:100" || out.HistoryPending {
		t.Fatalf("limite élargie à 100 : %d connus, fin rangée %v, limite rangée %q, en attente %v, want 100, oui, last:100, non",
			e.knownCount(), e.complete(), e.limitSeen(), out.HistoryPending)
	}

	// Lever la limite : tout l'historique, la fin est vue sous « all ».
	e.limit = domain.HistoryLimit{}
	if _, err := e.cycle(); err != nil {
		t.Fatal(err)
	}
	if e.knownCount() != 120 || !e.complete() || e.limitSeen() != "all" {
		t.Errorf("limite levée : %d connus, fin rangée %v, limite rangée %q, want 120, oui, all", e.knownCount(), e.complete(), e.limitSeen())
	}
}

// Une limite plus large que l'historique du joueur ne change rien : la fin est la page vide.
func TestCycleHistory_LimiteAuDelaDeLHistorique(t *testing.T) {
	e := newHistEnv(t, 30)
	e.limit = domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 1000}
	if _, err := e.cycle(); err != nil {
		t.Fatal(err)
	}
	if e.knownCount() != 30 || !e.complete() || e.limitSeen() != "last:1000" {
		t.Errorf("%d connus, fin rangée %v, limite rangée %q, want 30, oui, last:1000", e.knownCount(), e.complete(), e.limitSeen())
	}
}
