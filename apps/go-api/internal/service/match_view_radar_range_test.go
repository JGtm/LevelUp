// match_view_radar_range_test.go — branchement de `radar_range_m` sur l'en-tête de la vue match
// et du contexte du rejeu : la portée du radar du mode joué, en mètres, lue dans la table du titre.
//
// CE QUE CES TESTS PROTÈGENT :
//  1. une variante connue rend sa portée ;
//  2. une variante qui arrive avec des blancs la rend aussi (la clé se nettoie, comme pour l'onglet Tactique) ;
//  3. une variante absente de la table, sans table, ou sans variante laisse le champ ABSENT : jamais un rayon deviné ;
//  4. le contexte de la page de rejeu porte le champ, comme la vue complète (parité de l'en-tête).
package service

import (
	"testing"

	"levelup/go-api/internal/domain"
)

func TestApplyMatchHeaderRadarRange_VarianteConnue(t *testing.T) {
	table := map[string]int{"Slayer": 18, "BTB Slayer": 24}
	for variante, want := range map[string]float64{"Slayer": 18, "BTB Slayer": 24} {
		h := domain.MatchViewHeader{}
		applyMatchHeaderRadarRange(&h, &domain.MatchMetaRaw{GameVariantName: strPtr(variante)}, table)
		if h.RadarRangeM == nil || *h.RadarRangeM != want {
			t.Errorf("variante %q -> %v, want %v", variante, h.RadarRangeM, want)
		}
	}
}

func TestApplyMatchHeaderRadarRange_VarianteAvecBlancs(t *testing.T) {
	h := domain.MatchViewHeader{}
	applyMatchHeaderRadarRange(&h, &domain.MatchMetaRaw{GameVariantName: strPtr("  Slayer\t")}, map[string]int{"Slayer": 18})
	if h.RadarRangeM == nil || *h.RadarRangeM != 18 {
		t.Errorf("variante avec blancs -> %v, want 18", h.RadarRangeM)
	}
}

func TestApplyMatchHeaderRadarRange_SansPorteeLeChampEstAbsent(t *testing.T) {
	table := map[string]int{"Slayer": 18, "Nulle": 0}
	cas := map[string]struct {
		meta  *domain.MatchMetaRaw
		table map[string]int
	}{
		"variante absente de la table": {&domain.MatchMetaRaw{GameVariantName: strPtr("Husky Raid")}, table},
		"portée nulle":                 {&domain.MatchMetaRaw{GameVariantName: strPtr("Nulle")}, table},
		"variante inconnue du match":   {&domain.MatchMetaRaw{}, table},
		"titre sans table":             {&domain.MatchMetaRaw{GameVariantName: strPtr("Slayer")}, nil},
		"match sans métadonnées":       {nil, table},
	}
	for nom, c := range cas {
		h := domain.MatchViewHeader{}
		applyMatchHeaderRadarRange(&h, c.meta, c.table)
		if h.RadarRangeM != nil {
			t.Errorf("%s : portée %v, want absente", nom, *h.RadarRangeM)
		}
	}
	applyMatchHeaderRadarRange(nil, &domain.MatchMetaRaw{GameVariantName: strPtr("Slayer")}, table)
}

func TestGetReplayContext_PorteDuRadarDuMatch(t *testing.T) {
	svc, _ := replayFixtureService(replayFixture())
	svc.WithRadarRange(map[string]int{"Slayer": 18})
	got, full := getBoth(t, svc)
	if got.Header.RadarRangeM == nil || *got.Header.RadarRangeM != 18 {
		t.Fatalf("contexte du rejeu : portée %v, want 18", got.Header.RadarRangeM)
	}
	assertSamePiece(t, "en-tête", got.Header, full.Header)

	svcSans, _ := replayFixtureService(replayFixture())
	svcSans.WithRadarRange(map[string]int{"Autre": 24})
	sans, _ := getBoth(t, svcSans)
	if sans.Header.RadarRangeM != nil {
		t.Errorf("variante absente de la table : portée %v, want absente", *sans.Header.RadarRangeM)
	}
}
