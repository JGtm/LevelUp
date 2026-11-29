package domain

import (
	"errors"
	"testing"
	"time"
)

func TestHistoryLimit_Normalized(t *testing.T) {
	valid := []struct {
		name string
		in   HistoryLimit
		want HistoryLimit
	}{
		{"valeur zéro : tout", HistoryLimit{}, HistoryLimit{Kind: HistoryLimitAll}},
		{"tout", HistoryLimit{Kind: HistoryLimitAll}, HistoryLimit{Kind: HistoryLimitAll}},
		{"depuis une date", HistoryLimit{Kind: HistoryLimitSince, Since: " 2026-01-05 "}, HistoryLimit{Kind: HistoryLimitSince, Since: "2026-01-05"}},
		{"derniers matchs", HistoryLimit{Kind: HistoryLimitLast, Matches: 100}, HistoryLimit{Kind: HistoryLimitLast, Matches: 100}},
		{"aujourd'hui", HistoryLimit{Kind: HistoryLimitSince, Since: time.Now().UTC().Format("2006-01-02")}, HistoryLimit{Kind: HistoryLimitSince, Since: time.Now().UTC().Format("2006-01-02")}},
		{"borne haute", HistoryLimit{Kind: HistoryLimitLast, Matches: HistoryLimitMaxMatches}, HistoryLimit{Kind: HistoryLimitLast, Matches: HistoryLimitMaxMatches}},
	}
	for _, c := range valid {
		got, err := c.in.Normalized()
		if err != nil || got != c.want {
			t.Errorf("%s : %+v, %v, want %+v", c.name, got, err, c.want)
		}
	}
	invalid := []struct {
		name string
		in   HistoryLimit
	}{
		{"genre inconnu", HistoryLimit{Kind: "depuis"}},
		{"date illisible", HistoryLimit{Kind: HistoryLimitSince, Since: "05/01/2026"}},
		{"date future", HistoryLimit{Kind: HistoryLimitSince, Since: "2999-01-01"}},
		{"demain", HistoryLimit{Kind: HistoryLimitSince, Since: time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")}},
		{"date vide", HistoryLimit{Kind: HistoryLimitSince}},
		{"zéro match", HistoryLimit{Kind: HistoryLimitLast}},
		{"trop de matchs", HistoryLimit{Kind: HistoryLimitLast, Matches: HistoryLimitMaxMatches + 1}},
		{"tout avec un nombre", HistoryLimit{Kind: HistoryLimitAll, Matches: 5}},
		{"date avec un nombre", HistoryLimit{Kind: HistoryLimitSince, Since: "2026-01-01", Matches: 5}},
		{"nombre avec une date", HistoryLimit{Kind: HistoryLimitLast, Matches: 5, Since: "2026-01-01"}},
	}
	for _, c := range invalid {
		if _, err := c.in.Normalized(); !errors.Is(err, ErrInvalidHistoryLimit) {
			t.Errorf("%s : err = %v, want ErrInvalidHistoryLimit", c.name, err)
		}
	}
}

func TestHistoryLimit_KeyAller_Retour(t *testing.T) {
	for _, l := range []HistoryLimit{
		{Kind: HistoryLimitAll},
		{Kind: HistoryLimitSince, Since: "2026-03-01"},
		{Kind: HistoryLimitLast, Matches: 250},
	} {
		got, ok := ParseHistoryLimitKey(l.Key())
		if !ok || got != l {
			t.Errorf("%q : %+v, %v, want %+v", l.Key(), got, ok, l)
		}
	}
	if got := (HistoryLimit{}).Key(); got != "all" {
		t.Errorf("clé de la valeur zéro = %q, want all", got)
	}
	for _, bad := range []string{"", "since:", "since:hier", "last:", "last:0", "last:abc", "tout", "all:3"} {
		if l, ok := ParseHistoryLimitKey(bad); ok {
			t.Errorf("%q relu comme %+v, want refusé", bad, l)
		}
	}
}

func TestHistoryLimit_Excludes(t *testing.T) {
	last := HistoryLimit{Kind: HistoryLimitLast, Matches: 3}
	for pos, want := range map[int]bool{0: false, 2: false, 3: true, 40: true} {
		if got := last.Excludes(pos, ""); got != want {
			t.Errorf("last:3, position %d : %v, want %v", pos, got, want)
		}
	}
	since := HistoryLimit{Kind: HistoryLimitSince, Since: "2026-06-01"}
	for _, c := range []struct {
		start string
		want  bool
	}{
		{"2026-06-01T00:00:00Z", false},        // le premier instant du jour est dedans
		{"2026-05-31T23:59:59.999Z", true},     // la veille
		{"2026-06-01T01:30:00+02:00", true},    // 31 mai 23:30 UTC : la limite est en UTC
		{"2027-01-01T10:00:00.123456Z", false}, // fractions de seconde
		{"", false},                            // inconnue : jamais exclue
		{"pas une date", false},
		{"0001-01-01T00:00:00Z", false}, // la date zéro est une date inconnue
	} {
		if got := since.Excludes(0, c.start); got != c.want {
			t.Errorf("since:2026-06-01, début %q : %v, want %v", c.start, got, c.want)
		}
	}
	if (HistoryLimit{}).Excludes(10_000, "1999-01-01T00:00:00Z") {
		t.Error("« tout » exclut une entrée")
	}
}

func TestHistoryLimit_Covers(t *testing.T) {
	all := HistoryLimit{Kind: HistoryLimitAll}
	since := func(d string) HistoryLimit { return HistoryLimit{Kind: HistoryLimitSince, Since: d} }
	last := func(n int) HistoryLimit { return HistoryLimit{Kind: HistoryLimitLast, Matches: n} }
	for _, c := range []struct {
		name         string
		rangee, veut HistoryLimit
		want         bool
	}{
		{"tout couvre tout", all, since("2026-01-01"), true},
		{"valeur zéro vaut tout", HistoryLimit{}, last(10), true},
		{"resserrer : une date plus récente", since("2025-01-01"), since("2026-01-01"), true},
		{"élargir : une date plus ancienne", since("2026-01-01"), since("2025-01-01"), false},
		{"même date", since("2026-01-01"), since("2026-01-01"), true},
		{"resserrer : moins de matchs", last(200), last(50), true},
		{"élargir : plus de matchs", last(50), last(200), false},
		{"élargir jusqu'à tout", last(50), all, false},
		{"une date ne couvre pas un nombre", since("2020-01-01"), last(5), false},
		{"un nombre ne couvre pas une date", last(50_000), since("2026-01-01"), false},
	} {
		if got := c.rangee.Covers(c.veut); got != c.want {
			t.Errorf("%s : %v, want %v", c.name, got, c.want)
		}
	}
}

// La page de la liste de l'API est coupée à la première entrée que la limite exclut, la position étant
// absolue (début de la page compris) ; sans limite ou sans entrée exclue, la page est rendue entière.
func TestHistoryLimit_CutIndex(t *testing.T) {
	at := func(int) string { return "2026-06-01T10:00:00Z" }
	last := HistoryLimit{Kind: HistoryLimitLast, Matches: 30}

	if n, cut := last.CutIndex(0, 25, at); n != 25 || cut {
		t.Errorf("page 0 sous « 30 derniers » : %d, coupée %v, want 25, non", n, cut)
	}
	if n, cut := last.CutIndex(25, 25, at); n != 5 || !cut {
		t.Errorf("page 25 sous « 30 derniers » : %d, coupée %v, want 5, oui", n, cut)
	}
	if n, cut := last.CutIndex(50, 25, at); n != 0 || !cut {
		t.Errorf("page 50 : %d, coupée %v, want 0, oui", n, cut)
	}
	if n, cut := (HistoryLimit{}).CutIndex(5000, 25, at); n != 25 || cut {
		t.Errorf("sans limite : %d, coupée %v, want 25, non", n, cut)
	}
	since := HistoryLimit{Kind: HistoryLimitSince, Since: "2026-06-02"}
	if n, cut := since.CutIndex(0, 3, at); n != 0 || !cut {
		t.Errorf("depuis le 2 juin, matchs du 1er : %d, coupée %v, want 0, oui", n, cut)
	}
}
