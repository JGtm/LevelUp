// Package archlint — highlight_mode_sans_code_test.go : les lecteurs des temps forts « mode » ne dépendent pas
// du code de l'événement (`highlight_events.type_hint`).
//
// Un temps fort « mode » porte le code 10 ou aucun (la forme sans code est l'ancien état du flux principal) ;
// les deux formes se lisent pareil. Si un lecteur se mettait à filtrer, à regrouper ou à comparer sur le code,
// les matchs qui n'ont que la forme sans code perdraient leurs captures de zone, leur engagement ou leur
// chronologie sans qu'aucune erreur ne le dise.
//
// RÈGLE, sur les fichiers de production listés (commentaires retirés) : aucun ne nomme `type_hint` ni `TypeHint`.
// La liste est fermée : un lecteur de plus des événements « mode » s'y ajoute avec son fichier.
package archlint

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// modeEventReaders : les fichiers qui lisent les événements « mode » (relatifs à apps/go-api).
var modeEventReaders = []string{
	"internal/games/halo_infinite/citations_custom.go",
	"internal/games/halo_infinite/events.go",
	"internal/analysis/temporal/engagement_signals.go",
	"internal/analysis/temporal/engagement_calibration.go",
	"internal/sync/citations.go",
	"internal/platform/duckdb/engagement_score_repo_queries.go",
	"internal/platform/duckdb/highlight_events_repo.go",
	"internal/games/halo_5/events.go",
	"internal/games/halo_5/ingest/objective_impulses.go",
}

// modeEventCodeRE : le code d'un événement, en SQL ou en Go.
var modeEventCodeRE = regexp.MustCompile(`(?i)\btype_?hint\b`)

func TestLecteursDesTempsFortsModeIgnorentLeCode(t *testing.T) {
	root := goAPIRoot(t)
	for _, rel := range modeEventReaders {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("%s : %v (fichier retiré ou déplacé : mettre la liste à jour)", rel, err)
			continue
		}
		if loc := modeEventCodeRE.FindStringIndex(stripComments(string(data))); loc != nil {
			t.Errorf("%s : lit le code d'un événement (%q) ; les temps forts « mode » se lisent sans lui",
				rel, strings.TrimSpace(stripComments(string(data))[loc[0]:loc[1]]))
		}
	}
}

// Le type que la citation lit n'a pas de champ pour le code : elle ne peut pas le comparer.
func TestEvenementDeCitationSansCode(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(goAPIRoot(t), "internal/domain/citations.go"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	i := strings.Index(src, "type CitationEventRow struct")
	if i < 0 {
		t.Fatal("CitationEventRow introuvable")
	}
	body := src[i : i+strings.Index(src[i:], "}")]
	if modeEventCodeRE.MatchString(body) || strings.Contains(strings.ToLower(body), "hint") || strings.Contains(strings.ToLower(body), "code") {
		t.Errorf("CitationEventRow porte un code d'événement :\n%s", body)
	}
}
