package ascension

import (
	"context"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/patterns"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// fakePatterns rend toutes les lignes de la fenêtre demandée, sans aucun plafond de nombre.
type fakePatterns struct {
	all     []patterns.MatchRow
	gotFrom time.Time
	gotTo   time.Time
}

func (f *fakePatterns) LoadRowsBetween(_ context.Context, since, until time.Time) ([]patterns.MatchRow, error) {
	f.gotFrom, f.gotTo = since, until
	var out []patterns.MatchRow
	for _, r := range f.all {
		if !r.PlayedAt.Before(since) && !r.PlayedAt.After(until) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakePatterns) ResolveMapLabels(context.Context, []string) (map[string]string, error) {
	return map[string]string{"map-y": "Carte Y"}, nil
}

var _ port.PatternsWindowRepository = (*fakePatterns)(nil)

// longHistory : 1 000 matchs sur 300 jours, le plus récent d'abord. Les 300 plus anciens se jouent sur
// la carte X et sont tous perdus ; les 700 autres, sur la carte Y, à moitié gagnés. Un plafond de 500
// matchs ne verrait jamais la carte X.
func longHistory() []patterns.MatchRow {
	rows := make([]patterns.MatchRow, 0, 1000)
	for i := 0; i < 1000; i++ {
		r := patterns.MatchRow{
			MatchID: "m", PlayedAt: testNow.Add(-time.Duration(i) * 7 * time.Hour), Mode: "Slayer",
			MapID: "map-y", Outcome: 2, SessionID: "s" + string(rune('a'+i%26)),
		}
		switch {
		case i >= 700:
			r.MapID, r.Outcome = "map-x", 3
		case i%2 == 1:
			r.Outcome = 3
		}
		rows = append(rows, r)
	}
	return rows
}

func TestProfile_ContextesSurToutLHistoriqueDeLaFenetre(t *testing.T) {
	f := &fakeDims{n: 40}
	pat := &fakePatterns{all: longHistory()}
	svc := New(func(context.Context, string) (Scope, error) {
		return Scope{XUID: me, Dims: f, Patterns: pat, Has: func(games.CapabilityKey) bool { return false }}, nil
	})
	got, err := svc.Profile(frCtx(), "joueur", "12m", testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !pat.gotFrom.Equal(got.Window.From) || !pat.gotTo.Equal(got.Window.To) {
		t.Errorf("la lecture doit porter la fenêtre servie : %v-%v contre %v-%v", pat.gotFrom, pat.gotTo, got.Window.From, got.Window.To)
	}
	var x *domain.AscensionContext
	for i := range got.Contexts {
		if got.Contexts[i].Key == "map-x" {
			x = &got.Contexts[i]
		}
	}
	if x == nil || x.Kind != "map" || x.Matches != 300 || x.WinRateGap >= 0 {
		t.Fatalf("la carte jouée avant les 500 derniers matchs doit être vue : %+v", got.Contexts)
	}
	if x.Label != "Carte inconnue" {
		t.Errorf("carte sans libellé : %q, attendu le repli localisé", x.Label)
	}
}
