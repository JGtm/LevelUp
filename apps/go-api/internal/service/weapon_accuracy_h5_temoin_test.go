package service

// weapon_accuracy_h5_temoin_test.go — TEMOIN : la precision par arme de Halo 5 se sert octet pour
// octet comme avant le branchement de celle d Infinite (plan de precision de la Fiesta, etape 7).
//
// Les lignes sont celles d une lecture NATIVE (aucune part approximative) ; la reponse JSON attendue
// a ete capturee sur le code d AVANT le branchement et ne change pas : le champ d approximation, absent
// d une lecture native, ne doit pas apparaitre dans la reponse.

import (
	"encoding/json"
	"testing"

	"levelup/go-api/internal/port"
)

func TestBuildWeaponAccuracy_TemoinHalo5(t *testing.T) {
	rows := []port.WeaponAccuracyRow{
		{XUID: "1", WeaponID: 42, ShotsFired: 100, ShotsLanded: 60, Label: "BR75", Class: "rifle", Role: "precision"},
		{XUID: "1", WeaponID: 100, ShotsFired: 50, ShotsLanded: 45, Label: "Pistolet", Class: "pistol", Role: "precision"},
		{XUID: "1", WeaponID: 7, ShotsFired: 3, ShotsLanded: 0, Label: "Grenade", Class: "grenade"},
	}
	got, err := json.Marshal(buildWeaponAccuracy(rows, 10))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const attendu = `[{"label":"Pistolet","shots_fired":50,"shots_landed":45,"accuracy":0.9},{"label":"BR75","shots_fired":100,"shots_landed":60,"accuracy":0.6}]`
	if string(got) != attendu {
		t.Errorf("reponse Halo 5 changee :\n got  %s\n want %s", got, attendu)
	}
}

// TestBuildWeaponAccuracy_MarqueLesArmesApproximatives : la part approximative lue du film (Infinite)
// sort sur l entree de l arme, et seulement sur elle.
func TestBuildWeaponAccuracy_MarqueLesArmesApproximatives(t *testing.T) {
	rows := []port.WeaponAccuracyRow{
		{XUID: "1", WeaponID: 42, ShotsFired: 100, ShotsLanded: 60, Label: "BR75", Class: "rifle", Approximate: true},
		{XUID: "1", WeaponID: 100, ShotsFired: 50, ShotsLanded: 45, Label: "Pistolet", Class: "pistol"},
	}
	got, err := json.Marshal(buildWeaponAccuracy(rows, 10))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const attendu = `[{"label":"Pistolet","shots_fired":50,"shots_landed":45,"accuracy":0.9},` +
		`{"label":"BR75","shots_fired":100,"shots_landed":60,"accuracy":0.6,"approximate":true}]`
	if string(got) != attendu {
		t.Errorf("got  %s\n want %s", got, attendu)
	}
}
