package domain

import (
	"strings"
	"testing"
)

func TestHighlightsScopeQuery_Validate(t *testing.T) {
	cases := []struct {
		name    string
		q       HighlightsScopeQuery
		wantErr string
	}{
		{"vide", HighlightsScopeQuery{}, ""},
		{"tout renseigné", HighlightsScopeQuery{
			Pagination: PaginationRequest{Page: 2, PageSize: MaxHighlightsPageSize},
			SortField:  HighlightsSortKDA, SortDir: "desc", TeammateXUIDs: []string{"1", "2"},
		}, ""},
		{"page négative", HighlightsScopeQuery{Pagination: PaginationRequest{Page: -1}}, "page"},
		{"page trop grande", HighlightsScopeQuery{Pagination: PaginationRequest{PageSize: MaxHighlightsPageSize + 1}}, "page_size"},
		{"champ inconnu", HighlightsScopeQuery{SortField: "rank"}, "sort_field"},
		{"sens inconnu", HighlightsScopeQuery{SortDir: "up"}, "sort_dir"},
		{"xuid vide", HighlightsScopeQuery{TeammateXUIDs: []string{"1", "  "}}, "xuid vide"},
		{"trop de coéquipiers", HighlightsScopeQuery{TeammateXUIDs: make([]string, MaxHighlightsTeammates+1)}, "coéquipiers"},
		{"filtres invalides", HighlightsScopeQuery{Filters: FilterContextInput{FilterMode: "bogus"}}, "filter_mode"},
	}
	for _, c := range cases {
		err := c.q.Validate()
		switch {
		case c.wantErr == "" && err != nil:
			t.Errorf("%s : erreur inattendue %v", c.name, err)
		case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
			t.Errorf("%s : erreur = %v, attendu %q", c.name, err, c.wantErr)
		}
	}
}

func TestHighlightsSortFields_ToutChampAccepte(t *testing.T) {
	for _, f := range HighlightsSortFields {
		if err := (HighlightsScopeQuery{SortField: f}).Validate(); err != nil {
			t.Errorf("%s refusé : %v", f, err)
		}
	}
}
