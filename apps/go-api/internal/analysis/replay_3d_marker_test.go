package analysis

import "testing"

func TestReplayOpensIn3D(t *testing.T) {
	ok := Replay3DMarkerInput{Has2D: true, SceneActive: true, MapRecognised: true}
	cases := []struct {
		nom  string
		edit func(in *Replay3DMarkerInput)
		want bool
	}{
		{"rejeu 2D, scène active, carte reconnue", func(*Replay3DMarkerInput) {}, true},
		{"rejeu 2D absent", func(in *Replay3DMarkerInput) { in.Has2D = false }, false},
		{"carte non reconnue (match jamais passé par la file)", func(in *Replay3DMarkerInput) { in.MapRecognised = false }, false},
		{"scène inactive ou hébergé", func(in *Replay3DMarkerInput) { in.SceneActive = false }, false},
		{"échec définitif de la préparation", func(in *Replay3DMarkerInput) { in.DefinitivelyFailed = true }, false},
		{"rien du tout", func(in *Replay3DMarkerInput) { *in = Replay3DMarkerInput{} }, false},
	}
	for _, c := range cases {
		in := ok
		c.edit(&in)
		if got := ReplayOpensIn3D(in); got != c.want {
			t.Errorf("%s : %v, attendu %v", c.nom, got, c.want)
		}
	}
}
