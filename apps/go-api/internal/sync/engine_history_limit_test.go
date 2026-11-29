package sync

import (
	"testing"

	"levelup/go-api/internal/domain"
)

// La page de la liste de l'API est coupée à la première entrée que la limite exclut, la position étant
// absolue (début de la page compris) ; sans limite ou sans entrée exclue, la page est rendue entière.
func TestTruncateByHistoryLimit(t *testing.T) {
	page := func(n int) []MatchHistoryEntry {
		out := make([]MatchHistoryEntry, n)
		for i := range out {
			out[i] = MatchHistoryEntry{MatchID: string(rune('a' + i)), StartTime: "2026-06-01T10:00:00Z"}
		}
		return out
	}
	last := domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 30}

	if got, cut := truncateByHistoryLimit(last, page(25), 0); len(got) != 25 || cut {
		t.Errorf("page 0 sous « 30 derniers » : %d entrées, coupée %v, want 25, non", len(got), cut)
	}
	if got, cut := truncateByHistoryLimit(last, page(25), 25); len(got) != 5 || !cut {
		t.Errorf("page 25 sous « 30 derniers » : %d entrées, coupée %v, want 5, oui", len(got), cut)
	}
	if got, cut := truncateByHistoryLimit(last, page(25), 50); len(got) != 0 || !cut {
		t.Errorf("page 50 : %d entrées, coupée %v, want 0, oui", len(got), cut)
	}
	if got, cut := truncateByHistoryLimit(domain.HistoryLimit{}, page(25), 5000); len(got) != 25 || cut {
		t.Errorf("sans limite : %d entrées, coupée %v, want 25, non", len(got), cut)
	}
	since := domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-06-02"}
	if got, cut := truncateByHistoryLimit(since, page(3), 0); len(got) != 0 || !cut {
		t.Errorf("depuis le 2 juin, matchs du 1er : %d entrées, coupée %v, want 0, oui", len(got), cut)
	}
}
