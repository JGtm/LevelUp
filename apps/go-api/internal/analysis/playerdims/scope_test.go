package playerdims

import "testing"

func TestParseScope(t *testing.T) {
	for in, want := range map[string]Scope{"": ScopeAll, "all": ScopeAll, "ranked": ScopeRanked, "social": ScopeSocial} {
		if got, ok := ParseScope(in); !ok || got != want {
			t.Errorf("ParseScope(%q) = %q, %v", in, got, ok)
		}
	}
	if _, ok := ParseScope("firefight"); ok {
		t.Error("un périmètre hors énumération est refusé")
	}
}

func TestFilterByScope(t *testing.T) {
	all := []MatchRef{{MatchID: "a", Kind: MatchKindRanked}, {MatchID: "b", Kind: MatchKindSocial}, {MatchID: "c", Kind: MatchKindOther}, {MatchID: "d"}}
	for scope, want := range map[Scope]int{ScopeAll: 4, ScopeRanked: 1, ScopeSocial: 1} {
		if got := FilterByScope(all, scope); len(got) != want {
			t.Errorf("%s : %d matchs, attendu %d", scope, len(got), want)
		}
	}
}
