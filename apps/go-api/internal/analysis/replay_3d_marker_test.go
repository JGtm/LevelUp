package analysis

import "testing"

func TestReplayOpensIn3D(t *testing.T) {
	ok := Replay3DMarkerInput{Has2D: true, SceneActive: true, StandardReady: true}
	cases := []struct {
		nom  string
		edit func(in *Replay3DMarkerInput)
		want bool
	}{
		{"rejeu 2D, scène active, rejeu 3D prêt", func(*Replay3DMarkerInput) {}, true},
		{"rejeu 2D absent", func(in *Replay3DMarkerInput) { in.Has2D = false }, false},
		{"pas prêt : en file, en préparation, échec (définitif ou non), annulé ou fichiers retirés", func(in *Replay3DMarkerInput) { in.StandardReady = false }, false},
		{"scène fermée (hébergé, 3D inactive)", func(in *Replay3DMarkerInput) { in.SceneActive = false }, false},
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
