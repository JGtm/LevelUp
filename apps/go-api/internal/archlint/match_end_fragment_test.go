// Package archlint — match_end_fragment_test.go : la borne de fin du JEU d'un match se lit par
// `sqlfrag.SQLMatchEndMs`, jamais par l'heure de fin du registre.
//
// L'heure de fin que l'API donne (`match_registry.end_time_utc`, `end_time`) suit l'écran de fin de la partie
// (environ 29 s plus tard sur une partie sur cinq) : une fenêtre de jeu bornée sur elle compte une queue vide. La
// durée du match, elle, dit la fin du jeu. RÈGLE, sur les fichiers Go de production sous internal/ et cmd/ (tests
// et dossiers de migration exclus, commentaires retirés) : `EPOCH_MS(<alias>.end_time…)` ne figure que dans le
// fragment. Les lectures de l'heure de fin pour un autre usage (fenêtre d'association des médias, délai du débrief,
// fenêtre de publication du film) ne passent pas par `EPOCH_MS` et ne sont pas visées.
package archlint

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var matchEndEpochRE = regexp.MustCompile(`(?i)epoch_ms\(\s*\w*\.?end_time`)

const matchEndFragmentFile = "internal/platform/duckdb/sqlfrag/sql_fragments.go"

func TestFinDuJeuParLeFragment(t *testing.T) {
	root := goAPIRoot(t)
	var violations []string
	for _, sub := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, sub), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "migrations" || d.Name() == "migration" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if rel == matchEndFragmentFile {
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if matchEndEpochRE.MatchString(stripComments(string(data))) {
				violations = append(violations, rel+" : EPOCH_MS de l'heure de fin du registre — la fin du jeu se lit par sqlfrag.SQLMatchEndMs")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s/: %v", sub, err)
		}
	}
	if len(violations) > 0 {
		t.Errorf("fin du jeu lue hors du fragment :\n  %s", strings.Join(violations, "\n  "))
	}
}
