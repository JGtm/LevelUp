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

// detachSansBudgetAutorises : fichiers de `internal/` qui appellent `context.WithoutCancel` sans passer par
// `readbudget.Detach`, avec la date et la raison. Un travail détaché d'une requête qui lit la base partagée
// par le fournisseur doit partir d'un budget d'attente de swap neuf (`readbudget.Detach`) : un
// `context.WithoutCancel` seul lui laisse le budget déjà entamé, voire échu, de la requête. Une entrée ne
// s'ajoute que pour un site qui ne lit pas la base partagée par le fournisseur.
var detachSansBudgetAutorises = map[string]string{
	"assets/fetcher_discovery_map_variants.go": "2026-12-08 : téléchargement HTTP d'images, aucune lecture de la base partagée",
	"migration/killer_victim_pairs_swap.go":    "2026-12-08 : nettoyage de tables de travail sur une connexion déjà tenue",
	"notifications/external/dispatcher.go":     "2026-12-08 : envoi réseau des notifications, aucune lecture de la base partagée",
	"ops/media_clip.go":                        "2026-12-08 : point de contrôle d'un fichier média",
	"ops/media_reveal_win.go":                  "2026-12-08 : lancement de l'explorateur de fichiers",
	"platform/readbudget/readbudget.go":        "2026-12-08 : définition de Detach",
	"sync/snapshot/snapshot_shared_reader.go":  "2026-12-08 : la construction lit les fichiers Parquet de l'instantané, jamais le fournisseur partagé",
}

// TestDetacherPasseParReadbudget : tout `context.WithoutCancel` de `internal/` (hors tests) est dans
// `detachSansBudgetAutorises` ; les autres travaux détachés passent par `readbudget.Detach`.
func TestDetacherPasseParReadbudget(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a échoué")
	}
	internalRoot := filepath.Dir(filepath.Dir(thisFile))
	vus := map[string]bool{}
	err := filepath.WalkDir(internalRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		rel, _ := filepath.Rel(internalRoot, path)
		rel = filepath.ToSlash(rel)
		ast.Inspect(f, func(n ast.Node) bool {
			call, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}
			sel, isSel := call.Fun.(*ast.SelectorExpr)
			if !isSel || sel.Sel.Name != "WithoutCancel" {
				return true
			}
			if pkg, isIdent := sel.X.(*ast.Ident); !isIdent || pkg.Name != "context" {
				return true
			}
			vus[rel] = true
			if _, permis := detachSansBudgetAutorises[rel]; !permis {
				t.Errorf("%s : context.WithoutCancel hors allowlist — un travail détaché d'une requête passe par "+
					"readbudget.Detach (budget d'attente de swap neuf)", rel)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for rel := range detachSansBudgetAutorises {
		if !vus[rel] {
			t.Errorf("allowlist périmée : %s n'appelle plus context.WithoutCancel, retirer l'entrée", rel)
		}
	}
}
