package service

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// TestRetexteCapacites_ParFamille : le texte vient du catalogue par la famille, quel que soit le
// rang ; vignette et famille restent celles du document ; une entrée sans famille connue garde
// son texte cuit.
func TestRetexteCapacites_ParFamille(t *testing.T) {
	palettes := []replay.AbilityPalette{
		{
			Ranks:    map[int]replay.Label{6: {Text: replay.Text{"en": "Repulsor", "fr": "Répulseur"}}},
			Families: map[int]string{6: "repulsor"},
		},
		{
			Ranks:    map[int]replay.Label{20: {Text: replay.Text{"en": "Grappleshot", "fr": "Grappin"}}},
			Families: map[int]string{20: "grapple"},
		},
	}
	labels := map[string]replay.Label{
		"6":  {Text: replay.Text{"en": "Repulsor", "fr": "repulseur"}, Img: "/r.png", Family: "repulsor"},
		"4":  {Text: replay.Text{"en": "Grappleshot", "fr": "grappin"}, Family: "grapple"},
		"99": {Text: replay.Text{"en": "Other", "fr": "autre"}, Family: "unknown"},
		"98": {Text: replay.Text{"en": "Bare", "fr": "nu"}},
	}

	retexteCapacites(labels, palettes)

	if got := labels["6"]; got.Text["fr"] != "Répulseur" || got.Img != "/r.png" || got.Family != "repulsor" {
		t.Errorf("rang 6 = %+v, attendu le texte du catalogue avec la vignette et la famille du document", got)
	}
	if got := labels["4"].Text["fr"]; got != "Grappin" {
		t.Errorf("rang 4 = %q, attendu « Grappin » : la jointure passe par la famille, pas par le rang", got)
	}
	if got := labels["99"].Text["fr"]; got != "autre" {
		t.Errorf("famille inconnue réécrite (%q) : elle doit garder son texte cuit", got)
	}
	if got := labels["98"].Text["fr"]; got != "nu" {
		t.Errorf("entrée sans famille réécrite (%q) : elle doit garder son texte cuit", got)
	}

	labels["6"].Text["fr"] = "modifié"
	if palettes[0].Ranks[6].Text["fr"] != "Répulseur" {
		t.Error("le document servi partage la carte du catalogue : une copie est attendue")
	}
}
