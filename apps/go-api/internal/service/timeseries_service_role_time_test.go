package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
)

// populationRoles : la population de la Mainmise (m1..m3 en octobre, m4 et m5 en novembre), une
// session par soirée.
func populationRoles() []legacymatch.StatsMatchRow {
	rows, _ := populationMainmise()
	oct, nov := "s-oct", "s-nov"
	for i := range rows {
		rows[i].SessionLabel = &oct
		if rows[i].StartTime.Month() == time.November {
			rows[i].SessionLabel = &nov
		}
	}
	return rows
}

func TestAttachRolesOverTime_ParSessionSurLHistorique(t *testing.T) {
	rows := populationRoles()
	sansSession := ligneDeCarte("m6", "Bazaar", rows[len(rows)-1].StartTime.Add(time.Hour))
	rows = append(rows, sansSession)
	f := &roleTimelineFake{temps: map[string]map[string]roletimeline.PlayerTime{
		"m1": {"xu1": {XUID: "xu1", MVPMS: 30_000, RankedMS: 300_000}},
		"m3": {"xu1": {XUID: "xu1", LVPMS: 60_000, RankedMS: 200_000}},
		"m5": {"xu1": {XUID: "xu1", MVPMS: 90_000, RankedMS: 400_000}},
		"m6": {"xu1": {XUID: "xu1", MVPMS: 1, RankedMS: 1}},
	}}
	s := &TimeseriesService{playerXUID: "xu1", roleTimelineRepo: f}
	resp := domain.TimeseriesPageResponse{}
	s.attachRolesOverTime(context.Background(), &resp, rows)

	if f.nbLectures != 1 || len(f.vusIDs) != len(rows) || len(f.vusXUIDs) != 1 || f.vusXUIDs[0] != "xu1" {
		t.Fatalf("une lecture des %d matchs de l'historique pour xu1 attendue : %d lectures, %v, %v",
			len(rows), f.nbLectures, f.vusIDs, f.vusXUIDs)
	}
	got := resp.RolesOverTime
	if got == nil || got.Granularity != sessionSeriesBySession || len(got.Points) != 2 {
		t.Fatalf("deux sessions mesurées attendues (le match sans session hors série) : %+v", got)
	}
	first := got.Points[0]
	if first.PeriodLabel != "s-oct" || first.StartedAtUTC != rows[0].StartTime.Format(time.RFC3339) {
		t.Errorf("première session %q datée %q, attendu s-oct au début de m1", first.PeriodLabel, first.StartedAtUTC)
	}
	if first.RoleTime != (domain.RoleTime{MVPMS: 30_000, LVPMS: 60_000, RankedMS: 500_000, Matches: 2}) {
		t.Errorf("première session %+v : m2 non mesuré hors somme", first.RoleTime)
	}
}

// Au-delà de sessionSeriesCap sessions la série passe à la semaine, puis au mois : l'échelle de
// buildSoloSessionPerf.
func TestRolesOverTime_SemainesPuisMois(t *testing.T) {
	sessions := func(n int, pas time.Duration) []roletimeline.TimePoint {
		debut := time.Date(2026, 1, 5, 20, 0, 0, 0, time.UTC) // un lundi
		out := make([]roletimeline.TimePoint, 0, n)
		for i := range n {
			out = append(out, roletimeline.TimePoint{
				Label: fmt.Sprintf("s%03d", i), Start: debut.Add(time.Duration(i) * pas),
				Time: domain.RoleTime{MVPMS: 1, RankedMS: 10, Matches: 1},
			})
		}
		return out
	}
	jour := 24 * time.Hour
	for _, c := range []struct {
		nom         string
		points      []roletimeline.TimePoint
		granularite string
		periodes    int
	}{
		{"au plafond : par session", sessions(sessionSeriesCap, jour), sessionSeriesBySession, sessionSeriesCap},
		{"une de plus : par semaine", sessions(sessionSeriesCap+1, jour), sessionSeriesByWeek, 5},
		{"trop de semaines : par mois", sessions(sessionSeriesCap+1, 7*jour), sessionSeriesByMonth, 8},
	} {
		t.Run(c.nom, func(t *testing.T) {
			got := rolesOverTime(c.points)
			if got.Granularity != c.granularite || len(got.Points) != c.periodes {
				t.Fatalf("%q en %d périodes, attendu %q en %d", got.Granularity, len(got.Points), c.granularite, c.periodes)
			}
			matchs := 0
			for _, p := range got.Points {
				matchs += p.Matches
			}
			if matchs != len(c.points) {
				t.Errorf("%d matchs sommés, attendu %d : aucun perdu au regroupement", matchs, len(c.points))
			}
		})
	}
	if got := rolesOverTime(sessions(sessionSeriesCap+1, jour)); got.Points[0].PeriodLabel != "2026-S02" ||
		got.Points[0].StartedAtUTC != "2026-01-05T00:00:00Z" {
		t.Errorf("première semaine %+v, attendu 2026-S02 datée de son lundi", got.Points[0])
	}
	if rolesOverTime(nil) != nil {
		t.Error("aucune session mesurée : nil")
	}
}

func TestAttachRolesOverTime_ChampAbsent(t *testing.T) {
	rows := populationRoles()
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
