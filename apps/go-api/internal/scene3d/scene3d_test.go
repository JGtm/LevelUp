package scene3d

import (
	"runtime/debug"
	"testing"
)

// La révision de build est la version du module de la scène, celle du `replace` quand il y en a un.
func TestModuleVersionIn(t *testing.T) {
	for _, tc := range []struct {
		nom  string
		deps []*debug.Module
		want string
	}{
		{"remplacé par le fork", []*debug.Module{{Path: modulePath, Version: "v0.0.0", Replace: &debug.Module{Path: "fork", Version: "v1.2.3-fork"}}}, "v1.2.3-fork"},
		{"sans remplacement", []*debug.Module{{Path: modulePath, Version: "v1.0.0"}}, "v1.0.0"},
		{"remplacement local sans version", []*debug.Module{{Path: modulePath, Version: "v1.0.0", Replace: &debug.Module{Path: "../fork"}}}, "v1.0.0"},
		{"module absent", []*debug.Module{{Path: "autre/module", Version: "v9"}}, ""},
		{"aucune dépendance", nil, ""},
	} {
		if got := moduleVersionIn(&debug.BuildInfo{Deps: tc.deps}); got != tc.want {
			t.Errorf("%s : %q, attendu %q", tc.nom, got, tc.want)
		}
	}
}
