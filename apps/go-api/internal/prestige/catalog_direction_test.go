package prestige

import (
	"strings"
	"testing"

	"levelup/go-api/internal/i18n"
)

func entry(metric, direction, eval string, targets [4]float64) templateEntryTOML {
	return templateEntryTOML{
		ID: "t", Metric: metric, WindowType: string(WindowSession), WindowValue: "3",
		Cadence: string(CadenceWeekly), EvalType: eval, Direction: direction,
		Label:        i18n.Text{"en": "x", "fr": "x"},
		NormalTarget: targets[0], HeroicTarget: targets[1], LegendaryTarget: targets[2], MythicTarget: targets[3],
	}
}

func TestValidateTemplateEntry_Sens(t *testing.T) {
	up := [4]float64{1, 2, 3, 4}
	down := [4]float64{12, 10, 8, 6}
	thr := string(EvalThreshold)
	cases := []struct {
		name string
		e    templateEntryTOML
		want string // sous-chaîne de l'erreur, vide = valide
	}{
		{"au moins croissant", entry("mvp_share", "", thr, up), ""},
		{"au moins déclaré", entry("mvp_share", "at_least", thr, up), ""},
		{"au plus décroissant", entry("teammate_distance", "at_most", thr, down), ""},
		{"au plus croissant refusé", entry("teammate_distance", "at_most", thr, up), "non monotones"},
		{"au moins décroissant refusé", entry("mvp_share", "", thr, down), "non monotones"},
		{"au plus non déclaré", entry("teammate_distance", "", thr, down), "contredit"},
		{"au plus déclaré sur une métrique au moins", entry("mvp_share", "at_most", thr, down), "contredit"},
		{"sens inconnu", entry("mvp_share", "sideways", thr, up), "invalide"},
		{"au plus cumulé refusé", entry("teammate_distance", "at_most", string(EvalCumulative), down), "ne se cumule pas"},
	}
	for _, c := range cases {
		err := validateTemplateEntry(c.e)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s : erreur inattendue %v", c.name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s : erreur %v, attendu %q", c.name, err, c.want)
		}
	}
}
