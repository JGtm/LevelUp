package sync

import (
	"context"
	"fmt"
	"testing"

	"levelup/go-api/internal/domain"
)

// clientListe sert la liste de l'API d'un joueur, du plus récent au plus ancien, et note les décalages lus.
type clientListe struct {
	*mockHaloClient
	ids    []string
	starts []int
}

func (c *clientListe) GetMatchHistory(_ context.Context, _, _ string, start, count int) ([]MatchHistoryEntry, error) {
	c.starts = append(c.starts, start)
	if start >= len(c.ids) {
		return nil, nil
	}
	out := make([]MatchHistoryEntry, 0, count)
	for _, id := range c.ids[start:min(start+count, len(c.ids))] {
		out = append(out, MatchHistoryEntry{MatchID: id, StartTime: "2026-06-01T10:00:00Z"})
	}
	return out, nil
}

// Le parcours de la première synchronisation ne remonte pas au-delà de la limite d'historique du joueur :
// avec « les 30 derniers matchs », les pages au-delà de celle qui porte la première entrée exclue ne sont pas
// lues. Sans limite, toute la liste est parcourue jusqu'à la page vide.
func TestPaginateAndPersistHistory_NeRemontePasAuDelaDeLaLimite(t *testing.T) {
	ids := make([]string, 120)
	known := map[string]bool{} // tous connus : le parcours saute, il ne récupère rien
	for i := range ids {
		ids[i] = fmt.Sprintf("m%03d", i)
		known[ids[i]] = true
	}
	run := func(limit domain.HistoryLimit) (*clientListe, *domain.SyncResult) {
		c := &clientListe{mockHaloClient: &mockHaloClient{}, ids: ids}
		e := &SyncEngine{gamertag: "J900004", xuid: "2601461636236373"}
		res := &domain.SyncResult{}
		e.paginateAndPersistHistory(context.Background(), historyPaginationInputs{
			client: c, known: known,
			opts: domain.SyncOptions{MaxMatches: 1000, MatchType: "matchmaking", HistoryLimit: limit},
		}, res)
		return c, res
	}

	c, res := run(domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30})
	if res.MatchesSkipped != 30 {
		t.Errorf("sous « 30 derniers » : %d entrées parcourues, want 30", res.MatchesSkipped)
	}
	for _, s := range c.starts {
		if s >= 50 {
			t.Errorf("page lue au décalage %d, au-delà de la page de la première entrée exclue : %v", s, c.starts)
		}
	}

	c, res = run(domain.HistoryLimit{})
	if res.MatchesSkipped != 120 || c.starts[len(c.starts)-1] < 120 {
		t.Errorf("sans limite : %d entrées parcourues, décalages %v, want les 120 jusqu'à la page vide", res.MatchesSkipped, c.starts)
	}
}

// La limite portée par le moteur (câblée par BuildEngine depuis la fiche du profil) s'applique aux options qui
// n'en portent pas : un delta lancé à la main ou par le watcher (options par défaut) ne range pas de match
// hors limite. Une limite posée sur les options prime.
func TestPaginateAndPersistHistory_LimiteDuMoteurSurOptionsSansLimite(t *testing.T) {
	ids := make([]string, 120)
	known := map[string]bool{}
	for i := range ids {
		ids[i] = fmt.Sprintf("m%03d", i)
		known[ids[i]] = true
	}
	run := func(engineLimit, optsLimit domain.HistoryLimit) int {
		c := &clientListe{mockHaloClient: &mockHaloClient{}, ids: ids}
		e := (&SyncEngine{gamertag: "J900004", xuid: "2601461636236373"}).WithHistoryLimit(engineLimit)
		res := &domain.SyncResult{}
		e.paginateAndPersistHistory(context.Background(), historyPaginationInputs{
			client: c, known: known,
			opts: domain.SyncOptions{MaxMatches: 1000, MatchType: "matchmaking", HistoryLimit: optsLimit},
		}, res)
		return res.MatchesSkipped
	}
	last := func(n int) domain.HistoryLimit { return domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: n} }
	if got := run(last(30), domain.HistoryLimit{}); got != 30 {
		t.Errorf("limite du moteur seule : %d entrées parcourues, want 30", got)
	}
	if got := run(last(30), last(10)); got != 10 {
		t.Errorf("limite des options : %d entrées parcourues, want 10 (elle prime)", got)
	}
	if got := run(domain.HistoryLimit{}, domain.HistoryLimit{}); got != 120 {
		t.Errorf("sans limite : %d entrées parcourues, want 120", got)
	}
}
