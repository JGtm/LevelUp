package ascension

import (
	"testing"

	"levelup/go-api/internal/analysis/narrative"
	"levelup/go-api/internal/analysis/playerdims"
)

func TestRoleShares_PartDeLEquipe(t *testing.T) {
	cols := narrative.ObjectiveRoleColumns(narrative.ObjectiveRoleTake)
	if len(cols) == 0 {
		t.Fatal("le rôle de prise doit porter des colonnes")
	}
	rows := []narrative.ObjectiveTeamRow{
		{XUID: "a", TeamID: 0, Family: "ctf", Values: map[string]float64{cols[0]: 3}},
		{XUID: "b", TeamID: 0, Family: "ctf", Values: map[string]float64{cols[0]: 1}},
		{XUID: "c", TeamID: 1, Family: "ctf", Values: map[string]float64{}},
		{XUID: "d", TeamID: narrative.NoObjectiveTeam, Family: "ctf", Values: map[string]float64{cols[0]: 9}},
	}
	got := roleShares("m1", rows, narrative.ObjectiveRoleTake, playerdims.MeasureObjectiveTakeShare)
	shares := map[string]float64{}
	for _, o := range got {
		shares[o.XUID] = o.Value
	}
	if len(shares) != 2 || shares["a"] != 0.75 || shares["b"] != 0.25 {
		t.Fatalf("parts = %v, attendu a=0,75 et b=0,25 (équipe sans action et camp inconnu écartés)", shares)
	}
}
