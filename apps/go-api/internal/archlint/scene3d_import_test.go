package archlint

// scene3d_import_test.go : garde-rail de l'import de la scène 3D (ADR 0051).
//
// La scène (module `github.com/llampwall/infinite-theater-3d`) compile du C++ par cgo : seul le
// serveur de l'application de bureau la porte, derrière l'étiquette de build `scene3d`. Deux règles
// tiennent cette frontière, sans exception :
//
//   - seul le paquet `internal/scene3d` importe la scène (ni un sous-paquet, ni `cmd/`, ni un test
//     d'un autre paquet) ;
//   - chaque fichier qui l'importe, test compris, porte une contrainte `//go:build` qui l'exclut du
//     build sans l'étiquette `scene3d` : le build du serveur hébergé n'en voit jamais une ligne.
//
// Les imports se lisent dans l'AST ; la contrainte se lit dans l'en-tête du fichier, avant la clause
// `package`, et s'évalue : `scene3d && windows` est admise, `!scene3d` et `windows` ne le sont pas.

import (
	"go/build/constraint"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const (
	// cheminSceneImportee : le module de la scène et la racine de ses paquets.
	cheminSceneImportee = "github.com/llampwall/infinite-theater-3d"
	// dossierAdaptateurScene : le seul dossier dont les fichiers importent la scène (chemin relatif à la
	// racine du dépôt).
	dossierAdaptateurScene = "apps/go-api/internal/scene3d/"
	// etiquetteScene : l'étiquette de build qui compile la scène.
	etiquetteScene = "scene3d"
)

// importeLaScene dit si l'un des imports du fichier est la scène ou un de ses paquets.
func importeLaScene(src goSource) bool {
	return len(importsSousArbre(src, []string{cheminSceneImportee})) > 0
}

// contrainteExclutSansEtiquette dit si le fichier porte une contrainte `//go:build` que la seule
// étiquette de la scène fait basculer : fausse sans elle, vraie avec, toute autre étiquette comptée
// vraie dans les deux évaluations.
func contrainteExclutSansEtiquette(src goSource) bool {
	for _, groupe := range src.File.Comments {
		if groupe.End() >= src.File.Package {
			break
		}
		for _, c := range groupe.List {
			if !constraint.IsGoBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			if err != nil {
				return false
			}
			sans := expr.Eval(func(tag string) bool { return tag != etiquetteScene })
			avec := expr.Eval(func(string) bool { return true })
			return avec && !sans
		}
	}
	return false
}

// violationsImportScene rend les violations d'un fichier, une phrase chacune ; rel est son chemin
// relatif à la racine du dépôt.
func violationsImportScene(rel string, src goSource) []string {
	if !importeLaScene(src) {
		return nil
	}
	var violations []string
	racine := strings.HasPrefix(rel, dossierAdaptateurScene) &&
		!strings.Contains(strings.TrimPrefix(rel, dossierAdaptateurScene), "/")
	if !racine {
		violations = append(violations, rel+" importe la scène hors de "+dossierAdaptateurScene)
	}
	if !contrainteExclutSansEtiquette(src) {
		violations = append(violations, rel+" importe la scène sans contrainte `//go:build "+etiquetteScene+"`")
	}
	return violations
}

// parserEnTeteEtImports analyse un fichier Go jusqu'à ses imports, commentaires gardés.
func parserEnTeteEtImports(t *testing.T, chemin string) goSource {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, chemin, nil, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		t.Fatalf("lecture de %s : %v", chemin, err)
	}
	return goSource{Rel: chemin, Fset: fset, File: file}
}

// TestSceneImporteSeulementParSonAdaptateur : aucun fichier Go de `apps/go-api` (tests compris)
// n'importe la scène hors de `internal/scene3d`, ni sans l'étiquette ; liste d'exceptions vide.
func TestSceneImporteSeulementParSonAdaptateur(t *testing.T) {
	var violations []string
	importeurs := 0
	for _, f := range workspaceGoSources(t, "apps/go-api") {
		src := parserEnTeteEtImports(t, f.Chemin)
		if importeLaScene(src) {
			importeurs++
		}
		violations = append(violations, violationsImportScene(f.Rel, src)...)
	}
	if len(violations) > 0 {
		t.Errorf("import de la scène 3D hors de la règle (ADR 0051) :\n  %s", strings.Join(violations, "\n  "))
	}
	if importeurs == 0 {
		t.Fatalf("aucun fichier de %s n'importe la scène : le garde-rail ne garde rien ; "+
			"le retirer avec la dépendance (CLAUDE.md règle 7)", dossierAdaptateurScene)
	}
}

// TestOutilImportScene : auto-preuve des deux règles sur des sources de test.
func TestOutilImportScene(t *testing.T) {
	const imp = `import "github.com/llampwall/infinite-theater-3d/theater"
`
	cas := []struct {
		nom, rel, tete string
		violations     int
	}{
		{"adaptateur etiquete", dossierAdaptateurScene + "hote.go", "//go:build scene3d\n\npackage scene3d\n", 0},
		{"etiquette composee", dossierAdaptateurScene + "hote.go", "//go:build scene3d && windows\n\npackage scene3d\n", 0},
		{"test de l'adaptateur etiquete", dossierAdaptateurScene + "hote_test.go", "//go:build scene3d\n\npackage scene3d\n", 0},
		{"adaptateur sans etiquette", dossierAdaptateurScene + "hote.go", "package scene3d\n", 1},
		{"etiquette niee", dossierAdaptateurScene + "hote.go", "//go:build !scene3d\n\npackage scene3d\n", 1},
		{"autre etiquette", dossierAdaptateurScene + "hote.go", "//go:build windows\n\npackage scene3d\n", 1},
		{"etiquette en commentaire apres le package", dossierAdaptateurScene + "hote.go", "package scene3d\n\n//go:build scene3d\n", 1},
		{"hors adaptateur etiquete", "apps/go-api/internal/service/x.go", "//go:build scene3d\n\npackage service\n", 1},
		{"hors adaptateur sans etiquette", "apps/go-api/cmd/server/x.go", "package main\n", 2},
		{"sous-paquet de l'adaptateur", dossierAdaptateurScene + "sous/x.go", "//go:build scene3d\n\npackage sous\n", 1},
		{"dossier voisin du meme prefixe", "apps/go-api/internal/scene3dx/x.go", "//go:build scene3d\n\npackage x\n", 1},
	}
	for _, c := range cas {
		src := parseGoSnippet(t, c.rel, c.tete+imp)
		if got := violationsImportScene(c.rel, src); len(got) != c.violations {
			t.Errorf("%s : %d violation(s) attendue(s), obtenu %v", c.nom, c.violations, got)
		}
	}
	sansImport := parseGoSnippet(t, "apps/go-api/internal/service/x.go", "package service\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint(\"github.com/llampwall/infinite-theater-3d\")\n")
	if got := violationsImportScene("apps/go-api/internal/service/x.go", sansImport); len(got) != 0 {
		t.Errorf("une chaine citee n'est pas un import : %v", got)
	}
}
