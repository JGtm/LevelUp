// Package archlint — no_auto_replay_prune_test.go : le nettoyage du dossier partagé des rejeux 2D ne
// se lance JAMAIS tout seul. Un serveur resté sur une ancienne version du décodeur lit son dossier
// d'empreinte : une suppression automatique le viderait sous ses pieds. `replayshare.Remove` n'a, en
// production, qu'un appelant : `cmd/levelup/cmd_replay.go` (`levelup replay prune --apply`).
package archlint

import (
	"go/ast"
	"testing"
)

const appelantManuelDuNettoyageDesRejeux = "cmd/levelup/cmd_replay.go"

func TestNettoyageDesRejeuxPartagesEstManuel(t *testing.T) {
	appels := map[string]int{}
	for _, s := range goSourcesUnder(t, "cmd", "internal") {
		ast.Inspect(s.File, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "replayshare" && sel.Sel.Name == "Remove" {
				appels[s.Rel]++
			}
			return true
		})
	}
	for rel, n := range appels {
		if rel != appelantManuelDuNettoyageDesRejeux {
			t.Errorf("%s appelle replayshare.Remove (%d fois) : le nettoyage ne se lance que par "+
				"`levelup replay prune --apply`, jamais depuis un cron, une tâche de fond ou le démarrage", rel, n)
		}
	}
	if appels[appelantManuelDuNettoyageDesRejeux] == 0 {
		t.Errorf("%s n'appelle plus replayshare.Remove : retirer ce garde-rail avec le code (CLAUDE.md règle 7)",
			appelantManuelDuNettoyageDesRejeux)
	}
}
