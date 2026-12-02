// Package archlint — replay_3d_marker_rule_test.go : le repère « rejeu 3D » des listes (`has_replay_3d`) et le filtre
// « Avec rejeu 3D » n'ont QU'UNE règle, `analysis.ReplayOpensIn3D`.
//
// RÈGLES, sur les fichiers Go de production sous internal/ et cmd/ (tests exclus) :
//
//  1. `ReplayOpensIn3D` et `Replay3DMarkerInput` ne s'emploient que dans le paquet `analysis` et dans
//     internal/port/replay_3d_availability.go, qui l'applique seul (`Replay3DAvailability.OpensIn3D`) ;
//  2. toute affectation d'un champ `HasReplay3D` hors du domaine prend sa valeur d'un appel à `OpensIn3D`,
//     `Opens3D` ou `hasReplay3DFor`, ou d'une copie d'un autre champ `HasReplay3D` (projection de ligne) :
//     un `HasReplay3D: has2D && registered` recalculerait la règle ailleurs.
package archlint

import (
	"go/ast"
	"sort"
	"strings"
	"testing"
)

const replay3DMarkerPortFile = "internal/port/replay_3d_availability.go"

// replay3DMarkerSources : les appels dont la valeur peut poser HasReplay3D.
var replay3DMarkerSources = map[string]bool{"OpensIn3D": true, "Opens3D": true, "hasReplay3DFor": true}

func TestReplay3DMarkerRuleIsSingle(t *testing.T) {
	var violations []string
	for _, src := range goSourcesUnder(t, "internal", "cmd") {
		if strings.HasPrefix(src.Rel, "internal/domain/") {
			continue
		}
		ast.Inspect(src.File, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if (x.Sel.Name == "ReplayOpensIn3D" || x.Sel.Name == "Replay3DMarkerInput") &&
					src.Rel != replay3DMarkerPortFile && !strings.HasPrefix(src.Rel, "internal/analysis/") {
					violations = append(violations, src.Rel+" : "+x.Sel.Name+" hors de port.Replay3DAvailability.OpensIn3D")
				}
			case *ast.KeyValueExpr:
				if id, ok := x.Key.(*ast.Ident); ok && id.Name == "HasReplay3D" && !fromMarkerRule(x.Value) {
					violations = append(violations, src.Rel+" : HasReplay3D posé sans passer par la règle unique")
				}
			case *ast.AssignStmt:
				for i, lhs := range x.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "HasReplay3D" || i >= len(x.Rhs) {
						continue
					}
					if !fromMarkerRule(x.Rhs[i]) {
						violations = append(violations, src.Rel+" : HasReplay3D posé sans passer par la règle unique")
					}
				}
			}
			return true
		})
	}
	sort.Strings(violations)
	for _, v := range violations {
		t.Error(v)
	}
}

// fromMarkerRule dit si l'expression est un appel de la règle ou la copie d'un champ HasReplay3D.
func fromMarkerRule(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			return replay3DMarkerSources[sel.Sel.Name]
		}
		if id, ok := x.Fun.(*ast.Ident); ok {
			return replay3DMarkerSources[id.Name]
		}
	case *ast.SelectorExpr:
		return x.Sel.Name == "HasReplay3D"
	case *ast.ParenExpr:
		return fromMarkerRule(x.X)
	}
	return false
}
