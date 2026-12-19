package roletimeline

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// La source des dégâts et de la précision en cours de match passe par UN SEUL point du calcul
// (late_columns.go) : c'est ce qui permet de la remplacer par des compteurs exacts sans toucher
// au reste. Ce test refuse toute lecture de `.Late` ailleurs dans le code du paquet.
func TestLateSource_LueEnUnSeulPoint(t *testing.T) {
	lecture := regexp.MustCompile(`\.Late\b`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "late_columns.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if lecture.Match(b) {
			t.Errorf("%s lit la source des colonnes estimées : seule late_columns.go le fait", f)
		}
	}
}
