package prestige

import (
	"reflect"
	"testing"
)

func TestBiasTemplatesByDimension_MatchedFirstStable(t *testing.T) {
	templates := []Template{
		{ID: "t_kills", Metric: "kills_total"},
		{ID: "t_assist", Metric: "assists"},
		{ID: "t_comp", Metric: "autre", LUSRComponents: []string{"assists_per_kill"}},
		{ID: "t_deaths", Metric: "deaths_total"},
	}
	got := BiasTemplatesByDimension(templates, []string{"assists"}, []string{"assists_per_kill"})
	ids := make([]string, len(got))
	for i, tpl := range got {
		ids[i] = tpl.ID
	}
	want := []string{"t_assist", "t_comp", "t_kills", "t_deaths"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("ordre = %v, want %v", ids, want)
	}
}

func TestBiasTemplatesByDimension_NoTargetUnchanged(t *testing.T) {
	templates := []Template{{ID: "a", Metric: "kills_total"}, {ID: "b", Metric: "assists"}}
	if got := BiasTemplatesByDimension(templates, nil, nil); !reflect.DeepEqual(got, templates) {
		t.Errorf("sans cible, la liste doit rester inchangée, got %v", got)
	}
}
