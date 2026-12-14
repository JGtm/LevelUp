package coachadvisor_test

import (
	"context"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/progression/coachadvisor"
)

// Les mesures du film du profil ont chacune un modèle au catalogue du titre : quand la mesure est à
// travailler, le coach propose ce modèle, et lui seul (pas un modèle d'une autre mesure de la même
// dimension).
func TestGenerate_UneMesureDuFilmAtravaillerDonneSonModele(t *testing.T) {
	_, tplRepo, _, deps := buildFullDeps(t)
	catalog := filepath.Join("..", "..", "..", "..", "..", "config", "titles", "halo_infinite", "challenges", "templates.toml")
	if n, err := prestige.LoadTemplatesFromTOML(context.Background(), tplRepo, catalog); err != nil || n == 0 {
		t.Fatalf("catalogue: %d modèles, err %v", n, err)
	}
	film := []string{
		playerdims.MeasureMVPShare, playerdims.MeasureFlagGrabsNet, playerdims.MeasurePowerWeaponsTaken,
		playerdims.MeasurePowerKillsPerPickup, playerdims.MeasureBonusTaken, playerdims.MeasureBonusKills,
		playerdims.MeasureEquipmentUsedShare, playerdims.MeasureNearTeammateTime,
		playerdims.MeasureTeammateDistance, playerdims.MeasureDamagePerKill,
	}
	dimension := map[string]string{}
	for _, d := range playerdims.Catalog() {
		dimension[d.Key] = string(d.Dimension)
	}
	for _, key := range film {
		measure := coachadvisor.MeasureRef{
			Key: key, Dimension: dimension[key], Unit: "count", Value: 1, Position: 15, Kind: coachadvisor.MeasureKindLevel,
		}
		out, err := coachadvisor.NewService(deps).GenerateProposals(context.Background(), coachadvisor.GenerateInput{
			UserID: "u-" + key, TitleSlug: "halo_infinite", ProactiveEnabled: true,
			Signals: coachadvisor.SignalsFromProfile([]coachadvisor.MeasureRef{measure}),
		})
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if len(out) != 1 {
			t.Errorf("%s : %d propositions, attendu 1", key, len(out))
			continue
		}
		if want := "halo_infinite.weekly." + key; out[0].TemplateID != want || out[0].Origin != coachadvisor.OriginCatalog {
			t.Errorf("%s : modèle %q (%s), attendu %q du catalogue", key, out[0].TemplateID, out[0].Origin, want)
		}
	}
}
