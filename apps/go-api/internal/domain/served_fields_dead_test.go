package domain

import (
	"reflect"
	"strings"
	"testing"
)

// Règle 18 : un champ que LevelUp calcule et sert a un lecteur. Ces champs n'en avaient aucun (ni l'interface web, ni une
// autre route) et ont été retirés du contrat ; ils ne reviennent qu'avec leur lecteur.
func TestChampsServisSansLecteurRetires(t *testing.T) {
	cases := []struct {
		nom    string
		typ    reflect.Type
		champs []string
	}{
		{"clip de la file", reflect.TypeFor[ClipJobView](), []string{"media_path", "pause_reason", "fail_reason"}},
		{"état de la file", reflect.TypeFor[ClipQueueState](), []string{"min_free_bytes"}},
		{"moment", reflect.TypeFor[HighlightMoment](), []string{"end_match_ms"}},
		{"page d'un match", reflect.TypeFor[MatchHighlightsPage](), []string{"frame_interval_ms"}},
		{"résumé d'un périmètre", reflect.TypeFor[HighlightsScopeSummary](), []string{"scoped_matches"}},
	}
	for _, c := range cases {
		served := map[string]bool{}
		for f := range c.typ.Fields() {
			served[strings.Split(f.Tag.Get("json"), ",")[0]] = true
		}
		for _, k := range c.champs {
			if served[k] {
				t.Errorf("%s : le champ %q est encore servi sans lecteur", c.nom, k)
			}
		}
	}
}
