package coachadvisor

import (
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
)

// Chaque dimension du profil a au moins un modèle proposable, et les six listes ne sortent que de la table
// des objectifs du coach.
func TestDimensionTargets_CoversEveryDimension(t *testing.T) {
	for _, d := range playerdims.AllDimensions() {
		metrics, _ := DimensionTargets(string(d))
		if len(metrics) == 0 {
			t.Errorf("dimension %s : aucune métrique proposable", d)
		}
	}
	if m, c := DimensionTargets("inconnue"); len(m) != 0 || len(c) != 0 {
		t.Errorf("dimension inconnue : %v %v, want vide", m, c)
	}
}

func TestDimensionTargets_ReadsTheCoachTable(t *testing.T) {
	metrics, components := DimensionTargets(string(playerdims.DimShooting))
	has := func(list []string, v string) bool {
		for _, x := range list {
			if x == v {
				return true
			}
		}
		return false
	}
	if !has(metrics, "accuracy") || !has(components, "accuracy_delta") {
		t.Errorf("Tir : metrics=%v components=%v, want accuracy et accuracy_delta", metrics, components)
	}
}
