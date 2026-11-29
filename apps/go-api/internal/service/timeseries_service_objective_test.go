package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/legacymatch"
)

// objectiveStatsFake sert un cumul et des éliminations par match, ou une erreur.
type objectiveStatsFake struct {
	aggregate *domain.ObjectiveAggregate
	kills     map[string]domain.ObjectiveMatchKills
	err       error
	killsErr  error
	vusKills  []string
}

func (f *objectiveStatsFake) LoadAggregatedByXUID(_ context.Context, _, xuids []string) (map[string]*domain.ObjectiveAggregate, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.aggregate == nil {
		return map[string]*domain.ObjectiveAggregate{}, nil
	}
	return map[string]*domain.ObjectiveAggregate{xuids[0]: f.aggregate}, nil
}

func (f *objectiveStatsFake) LoadKillsByMatch(_ context.Context, ids []string, _ string) (map[string]domain.ObjectiveMatchKills, error) {
	f.vusKills = ids
	return f.kills, f.killsErr
}

func matchesObjectif() []legacymatch.StatsMatchRow {
	oct := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	nov := time.Date(2026, 11, 3, 20, 0, 0, 0, time.UTC)
	return []legacymatch.StatsMatchRow{
		{MatchID: "m1", StartTime: oct}, {MatchID: "m2", StartTime: oct.Add(time.Hour)},
		{MatchID: "m3", StartTime: oct.Add(2 * time.Hour)}, {MatchID: "m4", StartTime: nov},
	}
}

func TestAttachObjectiveStats_CumulEtSerie(t *testing.T) {
	f := &objectiveStatsFake{
		aggregate: &domain.ObjectiveAggregate{FlagCarriersKilled: 12, VipAssists: 3},
		kills: map[string]domain.ObjectiveMatchKills{
			"m1": {Kills: 4, Measured: true}, "m2": {Kills: 6, Measured: true},
			"m3": {Measured: false}, // ligne d'objectif sans les cinq colonnes
			// m4 : aucune ligne (mode sans objectif)
		},
	}
	s := &TimeseriesService{objectiveStatsRepo: f, playerXUID: "xu1"}
	resp := &domain.TimeseriesPageResponse{}
	s.attachObjectiveStats(context.Background(), resp, matchesObjectif())

	if resp.ObjectiveStats == nil || resp.ObjectiveStats.FlagCarriersKilled != 12 || resp.ObjectiveStats.VipAssists != 3 {
		t.Errorf("cumul = %+v, want porteurs 12 et aides VIP 3", resp.ObjectiveStats)
	}
	if len(f.vusKills) != 4 {
		t.Errorf("%d matchs lus, want les 4 du périmètre en une lecture", len(f.vusKills))
	}
	if resp.ObjectiveKillsOverTime == nil {
		t.Fatal("série absente")
	}
	pts := resp.ObjectiveKillsOverTime.Points
	if len(pts) != 2 || pts[0].PerMatch == nil || *pts[0].PerMatch != 5 || pts[0].Matches != 3 || pts[0].MeasuredMatches != 2 {
		t.Fatalf("série = %+v, want octobre à 5 par match (10 sur 2 matchs à objectif)", pts)
	}
	if pts[1].PerMatch != nil {
		t.Errorf("novembre = %+v, want un point sans moyenne (aucun match à objectif)", pts[1])
	}
}

func TestAttachObjectiveStats_SansSourceOuSansMatchNePoseRien(t *testing.T) {
	resp := &domain.TimeseriesPageResponse{}
	(&TimeseriesService{playerXUID: "xu1"}).attachObjectiveStats(context.Background(), resp, matchesObjectif())
	f := &objectiveStatsFake{aggregate: &domain.ObjectiveAggregate{FlagCarriersKilled: 1}}
	(&TimeseriesService{objectiveStatsRepo: f}).attachObjectiveStats(context.Background(), resp, matchesObjectif())
	(&TimeseriesService{objectiveStatsRepo: f, playerXUID: "xu1"}).attachObjectiveStats(context.Background(), resp, nil)
	if resp.ObjectiveStats != nil || resp.ObjectiveKillsOverTime != nil || f.vusKills != nil {
		t.Errorf("rien ne devait être posé ni lu : %+v", resp)
	}
}

func TestAttachObjectiveStats_PerimetreSansMatchAObjectifPoseRien(t *testing.T) {
	f := &objectiveStatsFake{kills: map[string]domain.ObjectiveMatchKills{}}
	s := &TimeseriesService{objectiveStatsRepo: f, playerXUID: "xu1"}
	resp := &domain.TimeseriesPageResponse{}
	s.attachObjectiveStats(context.Background(), resp, matchesObjectif())
	if resp.ObjectiveStats != nil || resp.ObjectiveKillsOverTime != nil {
		t.Errorf("%+v : aucun match à objectif, aucun bloc", resp)
	}
}

// Un zéro mesuré est une mesure : des matchs à objectif mesurés tous à zéro (cumul entièrement nul, donc écarté
// par IsEmpty) donnent quand même la série, « 0 par match à objectif » avec son dénominateur.
func TestAttachObjectiveStats_ZeroMesureDonneLaSerie(t *testing.T) {
	f := &objectiveStatsFake{
		kills: map[string]domain.ObjectiveMatchKills{"m1": {Measured: true}, "m2": {Measured: true}, "m4": {Measured: true}},
	}
	s := &TimeseriesService{objectiveStatsRepo: f, playerXUID: "xu1"}
	resp := &domain.TimeseriesPageResponse{}
	s.attachObjectiveStats(context.Background(), resp, matchesObjectif())
	if resp.ObjectiveStats != nil {
		t.Errorf("cumul = %+v, want absent (entièrement nul)", resp.ObjectiveStats)
	}
	if resp.ObjectiveKillsOverTime == nil || len(resp.ObjectiveKillsOverTime.Points) != 2 {
		t.Fatalf("série = %+v, want deux périodes", resp.ObjectiveKillsOverTime)
	}
	oct := resp.ObjectiveKillsOverTime.Points[0]
	if oct.PerMatch == nil || *oct.PerMatch != 0 || oct.MeasuredMatches != 2 || oct.Matches != 3 {
		t.Errorf("octobre = %+v, want 0 par match sur 2 matchs mesurés", oct)
	}
}

func TestAttachObjectiveStats_UneLectureEnEchecGardeLautre(t *testing.T) {
	f := &objectiveStatsFake{
		aggregate: &domain.ObjectiveAggregate{ZoneOffensiveKills: 2},
		killsErr:  errors.New("lecture"),
	}
	s := &TimeseriesService{objectiveStatsRepo: f, playerXUID: "xu1"}
	resp := &domain.TimeseriesPageResponse{}
	s.attachObjectiveStats(context.Background(), resp, matchesObjectif())
	if resp.ObjectiveStats == nil || resp.ObjectiveKillsOverTime != nil {
		t.Errorf("%+v : le cumul reste servi, la série absente", resp)
	}

	g := &objectiveStatsFake{err: errors.New("lecture")}
	resp = &domain.TimeseriesPageResponse{}
	(&TimeseriesService{objectiveStatsRepo: g, playerXUID: "xu1"}).attachObjectiveStats(context.Background(), resp, matchesObjectif())
	if resp.ObjectiveStats != nil || resp.ObjectiveKillsOverTime != nil {
		t.Errorf("%+v : cumul en échec, ni cumul ni série", resp)
	}
}
