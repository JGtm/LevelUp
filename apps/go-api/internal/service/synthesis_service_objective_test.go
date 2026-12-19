package service

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games/canonical"
)

func synthesisRows(ids ...string) []canonical.PlayerMatchRow {
	out := make([]canonical.PlayerMatchRow, len(ids))
	for i, id := range ids {
		out[i].Summary.MatchID = id
	}
	return out
}

// La Synthèse ne sert pas les six totaux d'élimination liés à l'objectif (aucun lecteur) : le cumul qu'elle
// publie garde les actions et les durées, les Séries temporelles, Sessions et Escouade servent les six.
func TestSynthesisLoadObjectiveStats_SansLesTotauxDEliminations(t *testing.T) {
	f := &objectiveStatsFake{aggregate: &domain.ObjectiveAggregate{
		FlagCaptures: 3, ZoneSeconds: 12.5,
		FlagCarriersKilled: 4, FlagReturnersKilled: 1, ZoneOffensiveKills: 2, ZoneDefensiveKills: 5, SkullCarriersKilled: 6, VipAssists: 7,
	}}
	s := &SynthesisService{objectiveStatsRepo: f, playerXUID: "xu1"}
	got := s.loadObjectiveStats(context.Background(), synthesisRows("m1"))
	want := domain.ObjectiveAggregate{FlagCaptures: 3, ZoneSeconds: 12.5}
	if got == nil || *got != want {
		t.Errorf("cumul de la Synthèse = %+v, want %+v", got, want)
	}
}

// Un cumul qui ne portait que des totaux d'élimination n'a rien à montrer dans la Synthèse : bloc omis.
func TestSynthesisLoadObjectiveStats_SeulsLesTotauxDEliminationsOmis(t *testing.T) {
	f := &objectiveStatsFake{aggregate: &domain.ObjectiveAggregate{FlagCarriersKilled: 4, VipAssists: 2}}
	s := &SynthesisService{objectiveStatsRepo: f, playerXUID: "xu1"}
	if got := s.loadObjectiveStats(context.Background(), synthesisRows("m1")); got != nil {
		t.Errorf("cumul = %+v, want absent", got)
	}
}
