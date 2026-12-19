package archlint

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestPorteProfilSuiviUneSeuleLecture : `HasTrackedProfile` n'est appelé que par `internal/config`, qui
// en tire les deux portes `TrackedProfileGate` (refuse dans le doute) et `TrackedProfileGateDansLeDoute`
// (marque dans le doute). Tout autre site recopierait la lecture, le journal et le choix de la réponse en
// cas d'erreur, et les copies divergeraient.
func TestPorteProfilSuiviUneSeuleLecture(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a échoué")
	}
	internalRoot := filepath.Dir(filepath.Dir(thisFile))
	racines := []string{internalRoot, filepath.Join(filepath.Dir(internalRoot), "cmd")}
	for _, racine := range racines {
		err := filepath.WalkDir(racine, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if strings.HasPrefix(filepath.ToSlash(path), filepath.ToSlash(filepath.Join(internalRoot, "config"))+"/") {
				return nil
			}
			f, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if perr != nil {
				return perr
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if call, isCall := n.(*ast.CallExpr); isCall {
					if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "HasTrackedProfile" {
						rel, _ := filepath.Rel(filepath.Dir(internalRoot), path)
						t.Errorf("%s : HasTrackedProfile appelé hors internal/config — utiliser cfg.TrackedProfileGate() "+
							"ou cfg.TrackedProfileGateDansLeDoute()", filepath.ToSlash(rel))
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
