package archlint

// desktop_notes_de_version_test.go — LE MOTEUR DU BUREAU LIVRE LES NOTES DE VERSION ET LE JOURNAL DES CHANGEMENTS.
//
// En mode bureau la racine de ressources du serveur est le dossier d'installation, et ReleaseNotesService y lit
// docs/RELEASE_NOTES.md et docs/<LANGUE>/RELEASE_NOTES.md, et ChangelogHandler docs/CHANGELOG.md. Si l'assemblage (stage-bundle.ps1) ne les y met pas, la
// page des notes de version ou du journal répond en erreur sur l'application installée. Le test relie les trois maillons : les
// fichiers que le service lit, ce que l'assemblage en copie et en exige, ce que le contrôle d'installation vérifie.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktop_LeMoteurLivreLesNotesDeVersionEtLeJournal(t *testing.T) {
	racine := repoRootForWorkflows(t)
	lire := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(racine, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	service := lire("apps/go-api/internal/service/release_notes_service.go")
	for _, chemin := range []string{`"docs/RELEASE_NOTES.md"`, `"docs/" + strings.ToUpper(string(l)) + "/RELEASE_NOTES.md"`} {
		if !strings.Contains(service, chemin) {
			t.Fatalf("le service ne lit plus %s : mettre à jour l'assemblage du bureau ET ce test", chemin)
		}
	}
	// Les fichiers que le service lit existent dans le dépôt (sinon l'assemblage n'a rien à copier).
	changelog := lire("apps/go-api/internal/api/handlers/changelog.go")
	if !strings.Contains(changelog, `"docs", "CHANGELOG.md"`) {
		t.Fatal(`le gestionnaire du journal ne lit plus docs/CHANGELOG.md : mettre à jour l'assemblage du bureau ET ce test`)
	}
	for _, rel := range []string{"docs/RELEASE_NOTES.md", "docs/FR/RELEASE_NOTES.md", "docs/CHANGELOG.md"} {
		if _, err := os.Stat(filepath.Join(racine, filepath.FromSlash(rel))); err != nil {
			t.Errorf("%s absent du dépôt : %v", rel, err)
		}
	}

	assemblage := lire("apps/desktop/scripts/stage-bundle.ps1")
	controle := lire("apps/desktop/scripts/e2e-install.ps1")
	for _, rel := range []string{`docs\RELEASE_NOTES.md`, `docs\FR\RELEASE_NOTES.md`, `docs\CHANGELOG.md`} {
		if !strings.Contains(assemblage, "'"+rel+"'") {
			t.Errorf("stage-bundle.ps1 n'exige pas %s dans le moteur", rel)
		}
		if !strings.Contains(controle, "'"+rel+"'") {
			t.Errorf("e2e-install.ps1 ne vérifie pas %s dans l'installation", rel)
		}
	}
	if !strings.Contains(assemblage, "$Out $relative") {
		t.Error("stage-bundle.ps1 ne copie plus les notes de version dans le moteur ($Out)")
	}
}
