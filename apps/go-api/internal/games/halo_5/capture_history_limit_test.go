package halo_5

// capture_history_limit_test.go : la limite d'historique choisie par le joueur termine la collecte Halo 5 à
// la première entrée exclue de la liste de l'API, comme une page vide : la fin de l'historique est vue.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"

	"github.com/JGtm/halo-api/halo5"
)

func collectWithLimit(t *testing.T, src CaptureSource, known map[string]bool, limit domain.HistoryLimit) ([]string, CaptureStats) {
	t.Helper()
	batches, stats, err := CollectRecentMatches(context.Background(), src, jgtmViewer(), idResolver,
		func(id string) bool { return known[id] }, CaptureOptions{PageSize: 25, MaxMatches: 1000, HistoryLimit: limit})
	if err != nil {
		t.Fatalf("CollectRecentMatches: %v", err)
	}
	out := make([]string, 0, len(batches))
	for _, b := range batches {
		out = append(out, b.Shared.Match.MatchID)
	}
	return out, stats
}

func TestCollectRecentMatches_LimiteNombreDeMatchs(t *testing.T) {
	list := ids("m", 80)
	src := newCountingSource(t, arena(list...))
	got, stats := collectWithLimit(t, src, nil, domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30})
	if !sameIDs(got, list[:30]) {
		t.Errorf("collectés = %v, want les 30 plus récents", got)
	}
	if !stats.HistoryEnd {
		t.Error("HistoryEnd = false : la première entrée exclue est la fin de l'historique sous la limite")
	}
	for _, s := range src.starts {
		if s >= 50 {
			t.Errorf("page lue au décalage %d, au-delà de la page de la première entrée exclue (%v)", s, src.starts)
		}
	}
}

// Un match déjà rangé compte dans la limite (c'est la position dans la liste de l'API) : les 30 derniers
// matchs, dont 5 connus, en rangent 25.
func TestCollectRecentMatches_LimiteCompteLesConnus(t *testing.T) {
	list := ids("m", 80)
	src := newCountingSource(t, arena(list...))
	got, _ := collectWithLimit(t, src, knownSet(list[10:15]), domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30})
	if len(got) != 25 || got[0] != list[0] || got[len(got)-1] != list[29] {
		t.Errorf("collectés = %v, want les positions 0 à 29 sauf les 5 connus", got)
	}
}

// « Depuis le » : le début du match (fin du match moins sa durée) se compare à la date, jour UTC.
func TestCollectRecentMatches_LimiteDepuisUneDate(t *testing.T) {
	list := ids("m", 10)
	// Les matchs de la fixture commencent le 4 avril 2023 à 23 h 55 UTC.
	src := newCountingSource(t, arena(list...))
	got, stats := collectWithLimit(t, src, nil, domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2023-04-04"})
	if len(got) != 10 {
		t.Errorf("depuis le 4 avril : %d collectés, want 10", len(got))
	}
	src = newCountingSource(t, arena(list...))
	got, stats = collectWithLimit(t, src, nil, domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2023-04-05"})
	if len(got) != 0 || !stats.HistoryEnd {
		t.Errorf("depuis le 5 avril : %d collectés (fin vue %v), want 0 et fin vue", len(got), stats.HistoryEnd)
	}
}

// Page par page (rattrapage) : la même règle s'applique à la position absolue de l'entrée.
func TestCapturePageAt_LimiteNombreDeMatchs(t *testing.T) {
	list := ids("m", 80)
	src := newCountingSource(t, arena(list...))
	opts := CaptureOptions{HistoryLimit: domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30}}
	stats := &CaptureStats{}
	seen := map[string]struct{}{}

	batches, hasMore, err := CapturePageAt(context.Background(), src, jgtmViewer(), idResolver, nil, opts, 0, 25, seen, stats)
	if err != nil || !hasMore || len(batches) != 25 {
		t.Fatalf("page 0 : %d batches, hasMore %v, err %v, want 25, vrai", len(batches), hasMore, err)
	}
	batches, hasMore, err = CapturePageAt(context.Background(), src, jgtmViewer(), idResolver, nil, opts, 25, 25, seen, stats)
	if err != nil || hasMore || len(batches) != 5 || !stats.HistoryEnd {
		t.Errorf("page 25 : %d batches, hasMore %v, fin vue %v, err %v, want 5, faux, vrai", len(batches), hasMore, stats.HistoryEnd, err)
	}
}

// Un match dont la date de fin est inconnue n'est jamais exclu par « depuis le » : une date inconnue ne se
// lit pas comme « avant la limite » (sinon la collecte s'arrête sur lui et l'historique se range complet à tort).
func TestCollectRecentMatches_DateInconnueNExclutPas(t *testing.T) {
	list := ids("m", 10)
	parts := make([]string, len(list))
	for i, id := range list {
		parts[i] = strings.Replace(matchJSONMode(id, 1), `"ISO8601Date":"2023-04-05T00:00:00Z"`, `"ISO8601Date":""`, 1)
	}
	raw := fmt.Sprintf(`{"Start":0,"Count":10,"ResultCount":10,"Results":[%s]}`, strings.Join(parts, ","))
	var resp halo5.H5MatchesResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal(err)
	}
	src := &countingSource{fakeH5Source: &fakeH5Source{pages: map[int]*halo5.H5MatchesResponse{0: &resp}}}
	got, stats := collectWithLimit(t, src, nil, domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-01-01"})
	if len(got) != 10 {
		t.Errorf("%d collectés, want les 10 (aucune date connue, aucune exclusion)", len(got))
	}
	if stats.HistoryEnd && len(got) < 10 {
		t.Error("la fin de l'historique est vue sur une date inconnue")
	}
}
