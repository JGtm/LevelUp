package scene3d

import (
	"os"
	"path/filepath"
	"testing"
)

func presenceFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, lockDirName))
	if err != nil {
		t.Fatalf("ReadDir : %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestHostPresent_DossierSansVerrous(t *testing.T) {
	held, err := HostPresent(t.TempDir())
	if err != nil || held {
		t.Fatalf("HostPresent = %v, %v ; attendu faux sans erreur", held, err)
	}
}

// Un hôte qui tient sa présence se voit ; sa fermeture retire le fichier et la présence.
func TestHostPresent_VoitUnHoteOuvertPuisFerme(t *testing.T) {
	dir := t.TempDir()
	hold, err := takePresence(dir)
	if err != nil {
		t.Fatalf("takePresence : %v", err)
	}
	held, err := HostPresent(dir)
	if err != nil || !held {
		t.Fatalf("HostPresent = %v, %v ; attendu vrai", held, err)
	}
	if n := len(presenceFiles(t, dir)); n != 1 {
		t.Fatalf("%d fichiers pendant la présence, attendu 1 (la demande ne supprime pas un hôte vivant)", n)
	}

	hold.release()
	hold.release() // idempotent
	if held, err := HostPresent(dir); err != nil || held {
		t.Fatalf("après fermeture : HostPresent = %v, %v ; attendu faux", held, err)
	}
	if n := len(presenceFiles(t, dir)); n != 0 {
		t.Errorf("%d fichiers après fermeture, attendu 0", n)
	}
}

// Deux hôtes ont chacun leur fichier ; la présence dure tant que l'un des deux est ouvert.
func TestHostPresent_DeuxHotes(t *testing.T) {
	dir := t.TempDir()
	a, err := takePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := takePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a.path == b.path {
		t.Fatal("deux hôtes doivent avoir deux fichiers de présence")
	}
	a.release()
	if held, _ := HostPresent(dir); !held {
		t.Fatal("l'hôte b est ouvert : présence attendue")
	}
	b.release()
	if held, _ := HostPresent(dir); held {
		t.Fatal("aucun hôte : pas de présence")
	}
}

// Le fichier d'un hôte mort (verrou rendu par le noyau) est un reste : il ne compte pas et se supprime. Les
// verrous de construction et tout autre fichier ne sont jamais touchés.
func TestHostPresent_SupprimeLesRestes(t *testing.T) {
	dir := t.TempDir()
	g := newTestGate(t, dir)
	release, ok := g.TryAcquire("weapons")
	if !ok {
		t.Fatal("TryAcquire")
	}
	defer release()
	lockDir := filepath.Join(dir, lockDirName)
	reste := filepath.Join(lockDir, presenceFilePrefix+"mort"+lockFileSuffix)
	autre := filepath.Join(lockDir, "notes.txt")
	for _, p := range []string{reste, autre} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	held, err := HostPresent(dir)
	if err != nil || held {
		t.Fatalf("HostPresent = %v, %v ; attendu faux (un reste n'est pas un hôte)", held, err)
	}
	if _, err := os.Stat(reste); !os.IsNotExist(err) {
		t.Errorf("le reste devait être supprimé (Stat : %v)", err)
	}
	if _, err := os.Stat(autre); err != nil {
		t.Errorf("un fichier étranger ne se touche pas : %v", err)
	}
	if _, err := os.Stat(g.pathOf("weapons")); err != nil {
		t.Errorf("un verrou de construction ne se supprime pas : %v", err)
	}
}

// OtherHostPresent ne compte pas la présence du demandeur : un hôte seul sur le dossier n'a pas de voisin, un second
// hôte (autre fichier) s'en fait un, et il cesse de l'être à sa fermeture. Sans nom, tout hôte compte.
func TestOtherHostPresent_ExclutLaPresenceDuDemandeur(t *testing.T) {
	dir := t.TempDir()
	a, err := takePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	own := filepath.Base(a.path)
	if other, err := OtherHostPresent(dir, own); err != nil || other {
		t.Fatalf("hôte seul : OtherHostPresent = %v, %v ; attendu faux", other, err)
	}
	if held, err := OtherHostPresent(dir, ""); err != nil || !held {
		t.Fatalf("sans nom : OtherHostPresent = %v, %v ; attendu vrai (tout hôte compte)", held, err)
	}

	b, err := takePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := OtherHostPresent(dir, own); err != nil || !other {
		t.Fatalf("second hôte : OtherHostPresent = %v, %v ; attendu vrai", other, err)
	}
	if other, err := OtherHostPresent(dir, filepath.Base(b.path)); err != nil || !other {
		t.Fatalf("vu du second hôte : OtherHostPresent = %v, %v ; attendu vrai (le premier)", other, err)
	}

	b.release()
	if other, err := OtherHostPresent(dir, own); err != nil || other {
		t.Fatalf("second hôte fermé : OtherHostPresent = %v, %v ; attendu faux", other, err)
	}
	if n := len(presenceFiles(t, dir)); n != 1 {
		t.Errorf("%d fichiers de présence, attendu 1 : la demande ne retire jamais celui du demandeur", n)
	}
	a.release()
}
