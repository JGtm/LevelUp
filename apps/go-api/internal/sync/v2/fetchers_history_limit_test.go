// Package v2 — fetchers_history_limit_test.go : la limite d'historique choisie par le joueur borne le
// rattrapage (la liste s'arrête à la première entrée exclue, fin vue) et le delta qui le précède.
package v2

import (
	"context"
	"reflect"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	syncpkg "levelup/go-api/internal/sync"
)

// datedClient est un pagedClient dont les entrées portent leur début : un match par jour, le plus récent à
// `base`, le suivant la veille, et ainsi de suite.
type datedClient struct {
	*pagedClient
	base time.Time
}

func (c datedClient) GetMatchHistory(ctx context.Context, gt, matchType string, start, count int) ([]syncpkg.MatchHistoryEntry, error) {
	entries, err := c.pagedClient.GetMatchHistory(ctx, gt, matchType, start, count)
	for i := range entries {
		entries[i].StartTime = c.base.AddDate(0, 0, -(start + i)).Format(time.RFC3339)
	}
	return entries, err
}

func limitedProvider(c HaloClient) MatchListProvider {
	return NewMatchListProvider(func(string, string) HaloClient { return c }, "matchmaking", 25, 20)
}

func datedList(n int) (datedClient, []string) {
	ids := matchIDs("m", n)
	return datedClient{pagedClient: newPagedClient(ids), base: time.Date(2026, 11, 1, 20, 0, 0, 0, time.UTC)}, ids
}

func catchUpWithLimit(t *testing.T, c datedClient, known map[string]bool, limit domain.HistoryLimit) Listing {
	t.Helper()
	l, err := limitedProvider(c).ListUnknownMatches(context.Background(),
		PlayerProfile{Gamertag: "alice", XUID: "999", HistoryLimit: limit}, known, HistoryState{Incomplete: true})
	if err != nil {
		t.Fatalf("ListUnknownMatches: %v", err)
	}
	return l
}

// « Les 30 derniers matchs » : les 30 premières entrées de la liste, la fin est vue sans lire plus loin que
// la page qui porte la première entrée exclue.
func TestListCatchUp_LimiteNombreDeMatchs(t *testing.T) {
	c, ids := datedList(100)
	l := catchUpWithLimit(t, c, nil, domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30})
	if !reflect.DeepEqual(l.Unknown, ids[:30]) {
		t.Errorf("inconnus = %v, want les 30 plus récents", l.Unknown)
	}
	if !l.EndSeen {
		t.Error("la fin de l'historique sous la limite doit être vue")
	}
	if c.startsBetween(50, 1000) != 0 {
		t.Errorf("lectures au-delà de la page de la première entrée exclue : %v", c.starts)
	}
}

// Les connus sont sautés comme avant, et seuls les inconnus de la limite sont gardés.
func TestListCatchUp_LimiteSauteLesConnus(t *testing.T) {
	c, ids := datedList(100)
	known := knownOfIDs(ids[:10], ids[20:25])
	l := catchUpWithLimit(t, c, known, domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30})
	var want []string
	want = append(want, ids[10:20]...)
	want = append(want, ids[25:30]...)
	if !reflect.DeepEqual(l.Unknown, want) || !l.EndSeen {
		t.Errorf("inconnus = %v (fin vue %v), want %v", l.Unknown, l.EndSeen, want)
	}
}

// « Depuis le » : les entrées commencées à partir de la date, bornes comprises.
func TestListCatchUp_LimiteDepuisUneDate(t *testing.T) {
	c, ids := datedList(100)
	// Un match par jour depuis le 1er novembre : la position 19 est le 13 octobre.
	l := catchUpWithLimit(t, c, nil, domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-10-13"})
	if !reflect.DeepEqual(l.Unknown, ids[:20]) {
		t.Errorf("inconnus = %v, want les 20 matchs depuis le 13 octobre", l.Unknown)
	}
	if !l.EndSeen {
		t.Error("la fin de l'historique sous la limite doit être vue")
	}
}

// Une limite plus large que la liste ne change rien : la fin est la page vide, comme sans limite.
func TestListCatchUp_LimiteLargeCommeSansLimite(t *testing.T) {
	c, ids := datedList(60)
	for _, limit := range []domain.HistoryLimit{
		{},
		{Kind: domain.HistoryLimitAll},
		{Kind: domain.HistoryLimitLast, Matches: 5000},
		{Kind: domain.HistoryLimitSince, Since: "2020-01-01"},
	} {
		l := catchUpWithLimit(t, c, nil, limit)
		if !reflect.DeepEqual(l.Unknown, ids) || !l.EndSeen {
			t.Errorf("limite %q : %d inconnus (fin vue %v), want les 60 de la liste, fin vue", limit.Key(), len(l.Unknown), l.EndSeen)
		}
	}
}

// Le budget de la passe prime : la limite n'est pas atteinte, la fin n'est pas vue, la passe suivante reprend.
func TestListCatchUp_BudgetAvantLaLimite(t *testing.T) {
	c, ids := datedList(500)
	p := limitedProvider(c)
	l, err := p.ListUnknownMatches(context.Background(),
		PlayerProfile{Gamertag: "alice", XUID: "999", HistoryLimit: domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 400}},
		nil, HistoryState{Incomplete: true, Budget: 30})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(l.Unknown, ids[:30]) || l.EndSeen {
		t.Errorf("inconnus = %d (fin vue %v), want 30 et fin non vue (budget atteint avant la limite)", len(l.Unknown), l.EndSeen)
	}
}

// Le delta d'un historique complet ne dépasse pas la limite non plus : il s'arrête à la première entrée exclue.
func TestListDelta_NeLitPasAuDelaDeLaLimite(t *testing.T) {
	c, ids := datedList(100)
	l, err := limitedProvider(c).ListUnknownMatches(context.Background(),
		PlayerProfile{Gamertag: "alice", XUID: "999", HistoryLimit: domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 12}},
		nil, HistoryState{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(l.Unknown, ids[:12]) {
		t.Errorf("inconnus = %v, want les 12 plus récents", l.Unknown)
	}
}
