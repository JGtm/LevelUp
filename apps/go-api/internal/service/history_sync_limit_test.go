package service

import (
	"context"
	"testing"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// La limite d'historique du profil est rendue avec son libellé, dans la langue de la requête, et l'état
// « complet » dit sous quelle limite la fin a été vue.
func TestHistorySyncStatus_LimiteDHistorique(t *testing.T) {
	since := historyProfile("JGtm", "halo_infinite", "JGtm", "1")
	since.HistoryLimit = domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-03-01"}
	last := historyProfile("JGtm", "halo_5", "JGtm", "1")
	last.HistoryLimit = domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 200}
	prog := &fakeHistoryProgress{byTitle: map[string]port.HistoryProgress{
		"halo_infinite": {MatchCount: 40, Complete: true},
		"halo_5":        {MatchCount: 200, Complete: false},
	}}
	svc := newHistoryService([]domain.PlayerSummary{since, last}, prog, fakeSyncActivity{})

	for _, c := range []struct {
		locale                                       string
		sinceLimit, sinceState, lastLimit, lastState string
	}{
		{"fr", "Depuis le 1 mars 2026", "Historique complet depuis le 1 mars 2026", "Les 200 derniers matchs", "Rattrapage en cours"},
		{"en", "Since 1 Mar 2026", "History complete since 1 Mar 2026", "The last 200 matches", "Catching up"},
	} {
		got, err := svc.HistorySyncStatus(ctxkeys.WithLocale(context.Background(), c.locale), "JGtm")
		if err != nil {
			t.Fatal(err)
		}
		h5, hi := got.Titles[0], got.Titles[1]
		if hi.Limit != since.HistoryLimit || hi.LimitLabel != c.sinceLimit || hi.StateLabel != c.sinceState {
			t.Errorf("%s halo_infinite = %+v / %q / %q, want %q / %q", c.locale, hi.Limit, hi.LimitLabel, hi.StateLabel, c.sinceLimit, c.sinceState)
		}
		if h5.Limit != last.HistoryLimit || h5.LimitLabel != c.lastLimit || h5.StateLabel != c.lastState {
			t.Errorf("%s halo_5 = %+v / %q / %q, want %q / %q", c.locale, h5.Limit, h5.LimitLabel, h5.StateLabel, c.lastLimit, c.lastState)
		}
	}

	// « Complet : N derniers matchs » quand la fin est vue sous une limite en nombre.
	prog.byTitle["halo_5"] = port.HistoryProgress{MatchCount: 200, Complete: true}
	got, _ := svc.HistorySyncStatus(ctxkeys.WithLocale(context.Background(), "fr"), "JGtm")
	if l := got.Titles[0].StateLabel; l != "Historique complet : 200 derniers matchs" {
		t.Errorf("halo_5 complet = %q", l)
	}
}

// Sans choix, la limite est « tout l'historique » (jamais un genre vide) et l'état complet garde son libellé.
func TestHistorySyncStatus_SansLimiteToutLHistorique(t *testing.T) {
	prog := &fakeHistoryProgress{byTitle: map[string]port.HistoryProgress{"halo_infinite": {Complete: true}}}
	svc := newHistoryService([]domain.PlayerSummary{historyProfile("JGtm", "halo_infinite", "JGtm", "1")}, prog, fakeSyncActivity{})
	got, err := svc.HistorySyncStatus(ctxkeys.WithLocale(context.Background(), "fr"), "JGtm")
	if err != nil {
		t.Fatal(err)
	}
	if hi := got.Titles[0]; hi.Limit.Kind != domain.HistoryLimitAll || hi.LimitLabel != "Tout l'historique" || hi.StateLabel != "Complet" {
		t.Errorf("halo_infinite = %+v / %q / %q", hi.Limit, hi.LimitLabel, hi.StateLabel)
	}
}
