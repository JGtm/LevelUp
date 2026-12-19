package duelfacts

import (
	"math"
	"testing"
)

const step = 100 // ms par image : ChainGapMS = 50 images

func TestShieldAtDuelStart(t *testing.T) {
	cases := []struct {
		name  string
		ms    []Measure
		death int
		want  float32
	}{
		{"aucune mesure : le bouclier n'a jamais bougé", nil, 50, 1},
		{"chute dès la première mesure : plein avant", []Measure{{10, 0.7}, {12, 0}}, 13, 1},
		{"chute précédée d'une remontée : sa mesure la plus haute", []Measure{{5, 0.3}, {8, 0.5}, {9, 0.4}, {10, 0}}, 11, 0.5},
		{"mesure plus haute mais ancienne : recharge présumée", []Measure{{10, 0.8}, {210, 0.5}, {212, 0}}, 213, 1},
		{"les mesures après la mort sont ignorées", []Measure{{5, 0.3}, {8, 0.5}, {9, 0.4}, {10, 0}}, 9, 0.5},
		{"une seule mesure basse avant une remontée plus ancienne", []Measure{{5, 0.2}, {100, 0.4}, {102, 0.1}}, 103, 0.4},
	}
	for _, c := range cases {
		if got := shieldAtDuelStart(c.ms, c.death, step); got != c.want {
			t.Errorf("%s : %v, attendu %v", c.name, got, c.want)
		}
	}
}

func TestLostDuelShield_MoyenneDesDuelsPerdusContreUnAdversaire(t *testing.T) {
	lives := []Life{
		{XUID: "v", Team: 0, Start: 0, End: 100, Shield: []Measure{{5, 0.3}, {8, 0.5}, {9, 0.4}, {10, 0}}},
		{XUID: "v", Team: 0, Start: 200, End: 300},
		{XUID: "k", Team: 1, Start: 0, End: 1000},
		{XUID: "mate", Team: 0, Start: 0, End: 1000},
	}
	kills := []Kill{
		{Killer: "k", Victim: "v", Frame: 11},    // duel perdu, bouclier au début : 0,5
		{Killer: "k", Victim: "v", Frame: 250},   // second duel perdu, aucune mesure : plein
		{Killer: "mate", Victim: "v", Frame: 50}, // même équipe : pas un duel
		{Killer: "", Victim: "v", Frame: 60},     // bot ou identité non résolue : pas un duel
	}
	got := LostDuelShield(lives, kills, step)
	if len(got) != 1 || math.Abs(got["v"]-0.75) > 1e-6 {
		t.Fatalf("LostDuelShield = %v, attendu v = 0,75 seul", got)
	}
	if LostDuelShield(lives, kills, 0) != nil {
		t.Error("sans durée d'image, aucune mesure")
	}
}

func TestIsolatedKillShare(t *testing.T) {
	lives := []Life{
		{XUID: "a", Team: 0, Start: 0, End: 1000, Positions: []Sample{{100, 0, 0}, {200, 0, 0}, {300, 0, 0}, {400, 0, 0}, {500, 0, 0}}},
		{XUID: "b", Team: 0, Start: 0, End: 250, Positions: []Sample{{95, 5, 0}, {195, 80, 0}, {245, 5, 0}}},
		{XUID: "c", Team: 0, Start: 0, End: 1000}, // vivant, jamais vu
		{XUID: "e", Team: 1, Start: 0, End: 1000},
	}
	kills := []Kill{
		{Killer: "a", Victim: "e", Frame: 100}, // b à 5 : accompagné
		{Killer: "a", Victim: "e", Frame: 200}, // b à 80, c invisible : isolé
		{Killer: "a", Victim: "e", Frame: 300}, // b mort, c vivant : examiné, isolé
		{Killer: "a", Victim: "e", Frame: 450}, // position du tueur ancienne (50 images) : non examiné
		{Killer: "a", Victim: "b", Frame: 100}, // même équipe : pas un frag d'adversaire
		{Killer: "e", Victim: "a", Frame: 100}, // e n'a aucune position : non examiné
	}
	got := IsolatedKillShare(lives, kills, 10, step)
	if len(got) != 1 || math.Abs(got["a"]-2.0/3.0) > 1e-9 {
		t.Fatalf("IsolatedKillShare = %v, attendu a = 2/3 seul", got)
	}
	if IsolatedKillShare(lives, kills, 0, step) != nil {
		t.Error("sans portée de radar, aucune mesure")
	}
}

func TestIsolatedKillShare_EquipeATerreSortDuDenominateur(t *testing.T) {
	lives := []Life{
		{XUID: "a", Team: 0, Start: 0, End: 1000, Positions: []Sample{{100, 0, 0}}},
		{XUID: "e", Team: 1, Start: 0, End: 1000},
	}
	if got := IsolatedKillShare(lives, []Kill{{Killer: "a", Victim: "e", Frame: 100}}, 10, step); len(got) != 0 {
		t.Fatalf("aucun coéquipier en vie : le frag n'est pas examiné, reçu %v", got)
	}
}
