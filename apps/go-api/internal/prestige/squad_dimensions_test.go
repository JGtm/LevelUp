package prestige

import (
	"context"
	"testing"

	"levelup/go-api/internal/i18n"
)

func TestBuildSquadOrientation_ValuesAndThresholds(t *testing.T) {
	members := []SquadMember{{Xuid: xA, Gamertag: "A"}, {Xuid: xB, Gamertag: "B"}, {Xuid: "x-sans-profil"}}
	values := map[string]SquadDimensionValues{
		xA: {"shooting": 80, "survival": 30, "duels": 50},
		xB: {"shooting": 60, "survival": 20},
	}
	got := BuildSquadOrientation(i18n.LocaleFR, members, values)
	if len(got.Dimensions) != 6 {
		t.Fatalf("dimensions = %d, want 6", len(got.Dimensions))
	}
	byKey := map[string]SquadOrientationDimension{}
	for _, d := range got.Dimensions {
		byKey[d.Key] = d
	}
	if v := byKey["shooting"].Value; v == nil || *v != 70 {
		t.Errorf("Tir escouade = %v, want 70 (moyenne des mesurés)", v)
	}
	if v := byKey["survival"].Value; v == nil || *v != 25 {
		t.Errorf("Survie escouade = %v, want 25", v)
	}
	if v := byKey["teamplay"].Value; v != nil {
		t.Errorf("Jeu d'équipe sans mesure = %v, want nil", *v)
	}
	if got.Strongest != "shooting" || got.Axis != "survival" {
		t.Errorf("fort=%q à travailler=%q, want shooting / survival", got.Strongest, got.Axis)
	}
	duels := byKey["duels"]
	if duels.Value == nil || *duels.Value != 50 || got.Axis == "duels" {
		t.Errorf("Duels à 50 : ni fort ni à travailler, got %+v", duels)
	}
	if len(duels.Members) != 3 {
		t.Fatalf("membres = %d, want 3 (le non mesuré est servi)", len(duels.Members))
	}
	if duels.Members[1].Value != nil || duels.Members[2].Value != nil {
		t.Errorf("membres non mesurés sur Duels doivent avoir Value nil : %+v", duels.Members)
	}
}

func TestBuildSquadOrientation_NoStrongNoWeakInTheMiddle(t *testing.T) {
	values := map[string]SquadDimensionValues{xA: {"shooting": 64.9, "survival": 35.1}}
	got := BuildSquadOrientation(i18n.LocaleFR, []SquadMember{{Xuid: xA}}, values)
	if got.Axis != "" || got.Strongest != "" {
		t.Errorf("aucune dimension aux seuils : axis=%q strongest=%q, want vides", got.Axis, got.Strongest)
	}
}

// countingProfiles compte les lectures : une par appel du fournisseur, quel que soit le nombre de membres.
type countingProfiles struct {
	calls  int
	values map[string]SquadDimensionValues
}

func (c *countingProfiles) MemberDimensions(_ context.Context, _ []string, _ string) (map[string]SquadDimensionValues, error) {
	c.calls++
	return c.values, nil
}

// Le coût d'un chargement de la page est une lecture du fournisseur (une lecture de profil par membre suivi),
// et une proposition ou un tirage de pool n'en ajoute qu'une chacun.
func TestSquadOrientation_OneProviderReadPerCall(t *testing.T) {
	svc, _, _, _, sqRepo, _ := buildFullService()
	sqRepo.members = []SquadMember{{SquadID: "sq1", Xuid: xA, UserID: "alice"}, {SquadID: "sq1", Xuid: xB}}
	prov := &countingProfiles{values: map[string]SquadDimensionValues{xA: {"shooting": 40}}}
	svc.deps.SquadProfile = prov
	if _, err := svc.SquadOrientation(context.Background(), "sq1", "alice"); err != nil {
		t.Fatal(err)
	}
	if prov.calls != 1 {
		t.Errorf("lectures = %d, want 1", prov.calls)
	}
}
