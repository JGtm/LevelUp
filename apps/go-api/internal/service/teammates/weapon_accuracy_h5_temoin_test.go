package teammates

// weapon_accuracy_h5_temoin_test.go — TEMOIN : la barre « Precision par role » de l Escouade pour
// Halo 5 se sert octet pour octet comme avant le branchement de la precision d Infinite : aucun champ
// d approximation ne sort d une lecture native.

import (
	"context"
	"encoding/json"
	"testing"

	"levelup/go-api/internal/port"
)

func TestAggregateSquadWeaponAccuracy_TemoinHalo5(t *testing.T) {
	rows := []port.WeaponAccuracyRow{
		{XUID: "1", WeaponID: 42, ShotsFired: 100, ShotsLanded: 60, Class: "rifle", Role: "precision"},
		{XUID: "1", WeaponID: 100, ShotsFired: 50, ShotsLanded: 45, Class: "pistol", Role: "precision"},
		{XUID: "2", WeaponID: 42, ShotsFired: 80, ShotsLanded: 8, Class: "rifle", Role: "precision"},
		{XUID: "2", WeaponID: 9, ShotsFired: 20, ShotsLanded: 5, Class: "rifle", Role: "automatic"},
	}
	got, err := json.Marshal(aggregateSquadWeaponAccuracy(context.Background(), rows, map[string]string{"1": "A", "2": "B"}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const attendu = `[{"role":"automatic","accuracy_by_player":{"B":0.25},"shots_fired_by_player":{"B":20},"total_shots_squad":20},{"role":"precision","accuracy_by_player":{"A":0.7,"B":0.1},"shots_fired_by_player":{"A":150,"B":80},"total_shots_squad":230}]`
	if string(got) != attendu {
		t.Errorf("reponse Halo 5 changee :\n got  %s\n want %s", got, attendu)
	}
}

// TestAggregateSquadWeaponAccuracy_MarqueLesJoueursApproximatifs : un joueur dont une arme du rôle est
// approximative l'est sur le rôle ; les autres ne figurent pas dans la table.
func TestAggregateSquadWeaponAccuracy_MarqueLesJoueursApproximatifs(t *testing.T) {
	rows := []port.WeaponAccuracyRow{
		{XUID: "1", WeaponID: 42, ShotsFired: 100, ShotsLanded: 60, Class: "rifle", Role: "precision", Approximate: true},
		{XUID: "2", WeaponID: 42, ShotsFired: 80, ShotsLanded: 8, Class: "rifle", Role: "precision"},
	}
	got, err := json.Marshal(aggregateSquadWeaponAccuracy(context.Background(), rows, map[string]string{"1": "A", "2": "B"}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const attendu = `[{"role":"precision","accuracy_by_player":{"A":0.6,"B":0.1},"shots_fired_by_player":{"A":100,"B":80},` +
		`"total_shots_squad":180,"approximate_by_player":{"A":true}}]`
	if string(got) != attendu {
		t.Errorf("got  %s\n want %s", got, attendu)
	}
}
