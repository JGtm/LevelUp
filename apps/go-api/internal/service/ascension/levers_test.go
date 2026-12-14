package ascension

import (
	"testing"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/sync/skill"
)

// Toute mesure du catalogue qui n'est ni de style ni gardée sert exactement un levier : une mesure ajoutée
// sans rattachement fait échouer ce test.
func TestSousLeviers_ChaqueMesureServieSertUnLevier(t *testing.T) {
	count := map[string]int{}
	for _, subs := range leverSubMeasures {
		for _, k := range subs {
			count[k]++
		}
	}
	for _, d := range playerdims.Catalog() {
		switch {
		case d.Style || d.Guarded:
			if count[d.Key] != 0 {
				t.Errorf("%s : mesure de style ou gardée, absente de la table des sous-leviers", d.Key)
			}
		case count[d.Key] != 1:
			t.Errorf("%s : présente %d fois dans la table des sous-leviers, attendu exactement 1", d.Key, count[d.Key])
		}
	}
	known := map[string]bool{}
	for _, d := range playerdims.Catalog() {
		known[d.Key] = true
	}
	for k := range count {
		if !known[k] {
			t.Errorf("%s : absente du catalogue des mesures", k)
		}
	}
}

// La table et la note disent les mêmes leviers : aucune clé étrangère, aucune composante oubliée.
func TestSousLeviers_LesCleDeLevierSontLesComposantesDeLaNote(t *testing.T) {
	for k := range leverSubMeasures {
		if _, ok := skill.CompositeWeights[k]; !ok {
			t.Errorf("levier %s absent de skill.CompositeWeights", k)
		}
	}
	for k := range skill.CompositeWeights {
		if _, ok := leverSubMeasures[k]; !ok {
			t.Errorf("composante %s absente de la table (une entrée vide dit « aucun sous-levier »)", k)
		}
	}
}
