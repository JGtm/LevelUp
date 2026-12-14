package prestige

import "testing"

func TestPrestigeSquadMatchProvider_SupportsMetric(t *testing.T) {
	p := &PrestigeSquadMatchProvider{}
	if !p.SupportsMetric("kills") {
		t.Error("kills doit être mesurable")
	}
	if p.SupportsMetric("no_such_metric") {
		t.Error("une métrique sans colonne mappée ne doit pas être mesurable")
	}
}
