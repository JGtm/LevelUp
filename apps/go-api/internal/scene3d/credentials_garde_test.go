package scene3d

// credentials_garde_test.go : la scène ne tient son jeton que du helper canonique (ADR 0023, 0038).
//
// Du paquet `platform/auth` et de ses sous-paquets, les fichiers de production de `scene3d` n'importent
// que `platform/auth/tokencache` et n'y nomment que `ResolveFreshPlayerTokens` (jeton du joueur) et
// `RetryWithFreshTokens` (filet du refus d'authentification). La mise en commun (`platform/auth/pool`),
// le magasin de jetons et tout autre sous-paquet sont refusés à l'import ; un autre nom de
// `tokencache` est refusé. Liste blanche lue dans l'AST : une mention en commentaire n'est pas un usage.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	prefixeAuth     = "levelup/go-api/internal/platform/auth"
	importTokencach = prefixeAuth + "/tokencache"
)

var nomsTokencacheAdmis = map[string]bool{"ResolveFreshPlayerTokens": true, "RetryWithFreshTokens": true}

func TestCredentials_JetonSeulementParLeHelperCanonique(t *testing.T) {
	fichiers, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var violations []string
	vus := 0
	for _, f := range fichiers {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		alias := ""
		for _, imp := range file.Imports {
			chemin, _ := strconv.Unquote(imp.Path.Value)
			switch {
			case chemin == importTokencach:
				alias = "tokencache"
				if imp.Name != nil {
					alias = imp.Name.Name
				}
			case chemin == prefixeAuth || strings.HasPrefix(chemin, prefixeAuth+"/"):
				violations = append(violations, f+" importe "+chemin)
			}
		}
		if alias == "" {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == alias {
				vus++
				if !nomsTokencacheAdmis[sel.Sel.Name] {
					violations = append(violations, f+" nomme tokencache."+sel.Sel.Name)
				}
			}
			return true
		})
	}
	sort.Strings(violations)
	if len(violations) > 0 {
		t.Errorf("source de jeton hors liste blanche :\n%s", strings.Join(violations, "\n"))
	}
	if vus != 2 {
		t.Errorf("%d usage(s) de tokencache dans scene3d, attendu 2 (le helper et son filet) : le garde ne lit plus rien ?", vus)
	}
	if _, err := os.Stat("credentials.go"); err != nil {
		t.Errorf("credentials.go absent du dossier courant : %v", err)
	}
}
