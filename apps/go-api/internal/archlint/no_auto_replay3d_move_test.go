// Package archlint — no_auto_replay3d_move_test.go : le déplacement du dossier des fichiers 3D ne se lance JAMAIS tout
// seul (plan du dossier 3D commun, `levelup replay3d move`).
//
// POURQUOI. Déplacer ou adopter le dossier réécrit des gigaoctets que deux serveurs peuvent partager, et exige que
// la scène soit fermée dans tous les serveurs : c'est une commande que l'utilisateur lance lui-même, serveur arrêté.
// Un démarrage, une tâche de fond ou un gestionnaire HTTP qui l'appellerait ferait de ce geste un comportement par
// défaut.
//
// RÈGLE. `replay3dmove.Deplacer` et `replay3dmove.Adopter` n'ont, en production, qu'un appelant :
// `cmd/levelup/cmd_replay3d.go`. Le garde-rail balaie `cmd` et `internal` ; les `_test.go` sont exclus.
package archlint

import (
	"go/ast"
	"testing"
)

// gestesManuelsDuDossier3D : les fonctions de `replay3dmove` réservées à l'utilisateur.
var gestesManuelsDuDossier3D = map[string]bool{"Deplacer": true, "Adopter": true}

// appelantsManuelsDuDossier3D : les seuls fichiers de production qui les appellent.
var appelantsManuelsDuDossier3D = map[string]bool{"cmd/levelup/cmd_replay3d.go": true}

func TestDeplacementDuDossier3DEstManuel(t *testing.T) {
	sources := goSourcesUnder(t, "cmd", "internal")
	appels := map[string]int{}
	for _, s := range sources {
		ast.Inspect(s.File, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if ok && pkg.Name == "replay3dmove" && gestesManuelsDuDossier3D[sel.Sel.Name] {
				appels[s.Rel]++
			}
			return true
		})
	}
	for rel, n := range appels {
		if !appelantsManuelsDuDossier3D[rel] {
			t.Errorf("%s appelle replay3dmove.Deplacer/Adopter (%d fois) : ces gestes ne se lancent que par "+
				"`levelup replay3d move`, jamais depuis un démarrage, une tâche de fond ou un gestionnaire HTTP", rel, n)
		}
	}
	for rel := range appelantsManuelsDuDossier3D {
		if appels[rel] == 0 {
			t.Errorf("%s n'appelle plus replay3dmove.Deplacer/Adopter : retirer l'entrée de ce garde-rail avec le code "+
				"(CLAUDE.md règle 7)", rel)
		}
	}
}
