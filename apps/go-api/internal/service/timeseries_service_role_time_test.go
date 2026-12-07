package service

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
)

func TestAttachRolesOverTime_PeriodesDesIssuesEtSommes(t *testing.T) {
	rows, _ := populationMainmise() // m1..m3 en octobre, m4 et m5 en novembre
	f := &roleTimelineFake{temps: map[string]map[string]roletimeline.PlayerTime{
		"m1": {"xu1": {XUID: "xu1", MVPMS: 30_000, RankedMS: 300_000}},
		"m3": {"xu1": {XUID: "xu1", LVPMS: 60_000, RankedMS: 200_000}},
		"m5": {"xu1": {XUID: "xu1", MVPMS: 90_000, RankedMS: 400_000}},
	}}
	s := &TimeseriesService{playerXUID: "xu1", roleTimelineRepo: f}
	resp := domain.TimeseriesPageResponse{OutcomesOverTime: buildOutcomesOverTime(rows)}
	s.attachRolesOverTime(context.Background(), &resp, rows)

	if f.nbLectures != 1 || len(f.vusIDs) != len(rows) || len(f.vusXUIDs) != 1 || f.vusXUIDs[0] != "xu1" {
		t.Fatalf("une lecture des %d matchs du périmètre pour xu1 attendue : %d lectures, %v, %v",
			len(rows), f.nbLectures, f.vusIDs, f.vusXUIDs)
	}
	got := resp.RolesOverTime
	if got == nil || len(got.Points) != 2 {
		t.Fatalf("deux périodes mesurées attendues : %+v", got)
	}
	total := analysis.ScopeSpanDays(rows[0].StartTime, rows[len(rows)-1].StartTime)
	if got.Granularity != analysis.PeriodOf(rows[0].StartTime, total).Granularity {
		t.Errorf("granularité %q, attendu celle des issues par période", got.Granularity)
	}
	labels := map[string]bool{}
	for _, p := range resp.OutcomesOverTime {
		labels[p.PeriodLabel] = true
	}
	for _, p := range got.Points {
		if !labels[p.PeriodLabel] {
			t.Errorf("période %q hors des périodes des issues %v", p.PeriodLabel, resp.OutcomesOverTime)
		}
	}
	first := got.Points[0].RoleTime
	if first != (domain.RoleTime{MVPMS: 30_000, LVPMS: 60_000, RankedMS: 500_000, Matches: 2}) {
		t.Errorf("première période %+v : m2 non mesuré hors somme", first)
	}
}

func TestAttachRolesOverTime_ChampAbsent(t *testing.T) {
	rows, _ := populationMainmise()
	for nom, s := range map[string]*TimeseriesService{
		"titre sans la capacité": {playerXUID: "xu1"},
		"aucun match mesuré":     {playerXUID: "xu1", roleTimelineRepo: &roleTimelineFake{}},
		"lecture en échec":       {playerXUID: "xu1", roleTimelineRepo: &roleTimelineFake{err: errors.New("boom")}},
		"sans joueur":            {roleTimelineRepo: &roleTimelineFake{}},
	} {
		t.Run(nom, func(t *testing.T) {
			resp := domain.TimeseriesPageResponse{}
			s.attachRolesOverTime(context.Background(), &resp, rows)
			if resp.RolesOverTime != nil {
				t.Fatalf("champ absent attendu : %+v", resp.RolesOverTime)
			}
		})
	}
	s := &TimeseriesService{playerXUID: "xu1", roleTimelineRepo: &roleTimelineFake{}}
	resp := domain.TimeseriesPageResponse{}
	s.attachRolesOverTime(context.Background(), &resp, nil)
	if resp.RolesOverTime != nil {
		t.Fatal("périmètre vide : champ absent")
	}
}
