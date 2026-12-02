package domain

import "testing"

func TestReplay3DFormat_NewerEtKnown(t *testing.T) {
	f := Replay3DFormat{Build: 7, Variant: 3}
	for _, tc := range []struct {
		nom   string
		other Replay3DFormat
		want  bool
	}{
		{"égal", Replay3DFormat{Build: 7, Variant: 3}, false},
		{"format des cartes plus récent chez l'autre", Replay3DFormat{Build: 8, Variant: 1}, false},
		{"format des cartes plus ancien chez l'autre", Replay3DFormat{Build: 6, Variant: 9}, true},
		{"révision plus ancienne chez l'autre", Replay3DFormat{Build: 7, Variant: 2}, true},
		{"révision plus récente chez l'autre", Replay3DFormat{Build: 7, Variant: 4}, false},
	} {
		if got := f.Newer(tc.other); got != tc.want {
			t.Errorf("%s : %+v.Newer(%+v) = %v", tc.nom, f, tc.other, got)
		}
	}
	if (Replay3DFormat{}).Known() || !f.Known() {
		t.Error("le format zéro est inconnu, un format numéroté est connu")
	}
}
