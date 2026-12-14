// Package archlint — desktop_server_build_test.go : garde-rail de la compilation du serveur du bureau.
//
// INVARIANT PROTÉGÉ : le serveur du bureau (étiquette `scene3d`, CGO, version et empreinte du paquet
// dans les -ldflags) se compile en UN seul endroit, apps/desktop/scripts/build-server.ps1, que
// l'installeur, le rafraîchissement d'une installation et le poste de développement appellent. Une
// seconde ligne `go build ... scene3d` dans un script, un workflow ou le Makefile re-diverge
// (gcc, drapeaux, empreinte) sans que rien ne le signale.
//
// PÉRIMÈTRE : scripts/, apps/desktop/scripts/, .github/workflows/ et le Makefile. Une ligne de
// commentaire (`#`) n'est pas une compilation. Exception : ci.yml, dont l'étape « Build du serveur du
// bureau » ne fait que vérifier que le code sous l'étiquette compile (aucun `-o`, aucun binaire livré).
// Le garde-rail exige aussi que build-server.ps1 porte encore la ligne : sans elle il aurait perdu sa cible.
package archlint

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const serverBuildScript = "apps/desktop/scripts/build-server.ps1"

// serverBuildExemptions — fichiers (chemins relatifs à la racine, séparateur `/`) autorisés à
// compiler sous l'étiquette sans passer par le script.
var serverBuildExemptions = map[string]bool{
	".github/workflows/ci.yml": true, // 2026-12-14 : vérification de compilation, pas de binaire livré
}

// serverBuildLines renvoie les numéros (base 1) des lignes non commentaires de text qui
// compilent sous l'étiquette scene3d.
//
// Une commande coupée par une continuation de ligne (`\` en bash et en YAML, accent grave en
// PowerShell) est lue d'un seul tenant et signalée à sa première ligne. `go install` compte
// comme `go build` : il produit aussi un binaire.
func serverBuildLines(text string) []int {
	var hits []int
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		first := i
		command := strings.TrimSpace(lines[i])
		if strings.HasPrefix(command, "#") {
			continue
		}
		for i+1 < len(lines) && (strings.HasSuffix(command, "\\") || strings.HasSuffix(command, "`")) {
			i++
			command = command[:len(command)-1] + " " + strings.TrimSpace(lines[i])
		}
		builds := strings.Contains(command, "go build") || strings.Contains(command, "go install")
		if builds && strings.Contains(command, "scene3d") {
			hits = append(hits, first+1)
		}
	}
	return hits
}

func TestServerBuildAnalysisDetectsDefects(t *testing.T) {
	if got := serverBuildLines("# go build -tags=scene3d\nfoo"); len(got) != 0 {
		t.Errorf("une ligne commentée ne doit pas compter, obtenu %v", got)
	}
	if got := serverBuildLines("a\n  & go build '-tags=scene3d' -o x ./cmd/server"); len(got) != 1 || got[0] != 2 {
		t.Errorf("la compilation sous l'étiquette doit être vue en ligne 2, obtenu %v", got)
	}
	if got := serverBuildLines("go build ./cmd/server"); len(got) != 0 {
		t.Errorf("sans l'étiquette, ce n'est pas le serveur du bureau, obtenu %v", got)
	}
	if got := serverBuildLines("run: |\n  go build \\\n    -tags=scene3d \\\n    ./cmd/server"); len(got) != 1 || got[0] != 2 {
		t.Errorf("une commande coupée par `\\` doit être vue à sa première ligne (2), obtenu %v", got)
	}
	if got := serverBuildLines("& go install `\n  '-tags=scene3d' ./cmd/server"); len(got) != 1 || got[0] != 1 {
		t.Errorf("`go install` coupé par un accent grave doit être vu en ligne 1, obtenu %v", got)
	}
}

// TestServerDuBureauSeCompileDansUnSeulScript — aucun script, workflow ni Makefile (hors
// exceptions) ne compile sous l'étiquette scene3d ; build-server.ps1 le fait.
func TestServerDuBureauSeCompileDansUnSeulScript(t *testing.T) {
	root := repoRootForWorkflows(t)

	anchor, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(serverBuildScript)))
	if err != nil {
		t.Fatalf("%s illisible : %v", serverBuildScript, err)
	}
	if len(serverBuildLines(string(anchor))) == 0 {
		t.Errorf("%s ne compile plus sous l'étiquette scene3d : le garde-rail a perdu sa cible", serverBuildScript)
	}

	roots := []string{"scripts", "apps/desktop/scripts", ".github/workflows", "Makefile"}
	for _, rel := range roots {
		start := filepath.Join(root, filepath.FromSlash(rel))
		err := filepath.WalkDir(start, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			name, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return relErr
			}
			name = filepath.ToSlash(name)
			if name == serverBuildScript || serverBuildExemptions[name] {
				return nil
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, line := range serverBuildLines(string(data)) {
				t.Errorf("%s:%d compile le serveur du bureau (go build + scene3d) : passer par %s", name, line, serverBuildScript)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("parcours de %s : %v", rel, err)
		}
	}
}
