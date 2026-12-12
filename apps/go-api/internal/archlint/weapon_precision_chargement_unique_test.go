// weapon_precision_chargement_unique_test.go — le chargement de la précision par arme est UN seul : le
// paquet service/weaponprecisionload (règle 6 de CLAUDE.md).
//
// Contrat : hors de ce paquet, du paquet qui implémente les lectures (platform/duckdb) et de leur déclaration
// (port), aucun fichier de production n'appelle LoadWeaponAccuracyAggregated, LoadWeaponAccuracyByMatch,
// LoadMatchShotCounters ni LoadWeaponHeadTotals. Les six pages (match, Sessions, Synthèse, Escouade, Séries,
// Tendances) passent par weaponprecisionload.Load, qui porte la journalisation de la dégradation best-effort
// et la porte de titre des têtes. Une septième page n'ajoute pas un septième chargement : elle appelle le
// helper. Le parcours lit l'AST : un commentaire ou une chaîne qui cite un nom ne compte pas.
//
// Mutation qui doit le faire rougir : appeler `repo.LoadWeaponAccuracyByMatch(...)` depuis un service.
package archlint

import (
	"go/ast"
	"sort"
	"strings"
	"testing"
)

// lecturesDePrecisionParArme : les méthodes de port.WeaponAccuracyRepository dont l'appel est réservé.
var lecturesDePrecisionParArme = map[string]bool{
	"LoadWeaponAccuracyAggregated": true,
	"LoadWeaponAccuracyByMatch":    true,
	"LoadMatchShotCounters":        true,
	"LoadWeaponHeadTotals":         true,
}

// cheminsDeChargementDePrecision : les dossiers (chemins de garde-rail) autorisés à les appeler.
var cheminsDeChargementDePrecision = []string{
	"internal/service/weaponprecisionload/",
	"internal/platform/duckdb/",
	"internal/port/",
}

// appelsDeLectureDePrecision rend, triés, les noms des lectures réservées que `src` appelle. Fonction pure.
func appelsDeLectureDePrecision(src goSource) []string {
	seen := map[string]bool{}
	ast.Inspect(src.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && lecturesDePrecisionParArme[sel.Sel.Name] {
			seen[sel.Sel.Name] = true
		}
		return true
	})
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func chargementDePrecisionAutorise(rel string) bool {
	for _, prefixe := range cheminsDeChargementDePrecision {
		if strings.HasPrefix(rel, prefixe) {
			return true
		}
	}
	return false
}

func TestChargementDePrecisionUnique(t *testing.T) {
	var ecarts []string
	for _, f := range workspaceGoSources(t, "apps/go-api") {
		if strings.HasSuffix(f.Rel, "_test.go") {
			continue
		}
		rel := cheminDeGardeRail(t, f.Chemin)
		if chargementDePrecisionAutorise(rel) {
			continue
		}
		src, err := parseFichierGo(f.Chemin)
		if err != nil {
			t.Fatalf("%s : %v", rel, err)
		}
		if noms := appelsDeLectureDePrecision(src); len(noms) > 0 {
			ecarts = append(ecarts, rel+" : appelle "+strings.Join(noms, ", ")+" — passer par weaponprecisionload.Load")
		}
	}
	if len(ecarts) > 0 {
		t.Errorf("chargement de la précision par arme hors de service/weaponprecisionload (règle 6 de CLAUDE.md) :\n  %s",
			strings.Join(ecarts, "\n  "))
	}
}

func TestChargementDePrecisionUnique_AutoPreuve(t *testing.T) {
	avec := parseGoSnippet(t, "internal/service/x.go",
		"package service\nfunc f(r R) { r.LoadWeaponAccuracyByMatch(); _ = r.LoadMatchShotCounters }\nfunc g(r R) { r.LoadWeaponHeadTotals() }\n")
	sans := parseGoSnippet(t, "internal/service/y.go",
		"package service\n// r.LoadWeaponAccuracyByMatch()\nfunc LoadWeaponAccuracyAggregated() {}\nvar s = \"r.LoadWeaponHeadTotals()\"\nfunc h() { LoadWeaponAccuracyAggregated() }\n")
	if got := strings.Join(appelsDeLectureDePrecision(avec), ","); got != "LoadWeaponAccuracyByMatch,LoadWeaponHeadTotals" {
		t.Errorf("appels relevés = %q", got)
	}
	if got := appelsDeLectureDePrecision(sans); len(got) != 0 {
		t.Errorf("ni commentaire, ni chaîne, ni fonction libre ne comptent : %v", got)
	}
	if !chargementDePrecisionAutorise("internal/service/weaponprecisionload/load.go") ||
		!chargementDePrecisionAutorise("internal/platform/duckdb/weapon_accuracy_repo.go") ||
		chargementDePrecisionAutorise("internal/service/synthesis_service.go") {
		t.Error("dossiers autorisés mal jugés")
	}
}
