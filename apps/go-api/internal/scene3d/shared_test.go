package scene3d

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShared_OuverturesCommunesDeUnDossierSansFichier(t *testing.T) {
	got, err := Shared{}.OpenedAt(t.TempDir(), []string{"carte"})
	if err != nil || len(got) != 0 {
		t.Errorf("OpenedAt sans dossier = %v, %v ; attendu une table vide", got, err)
	}
}

// Deux serveurs sur le même dossier : la date d'ouverture posée par l'un se lit par l'autre ; la date se rafraîchit à
// chaque ouverture ; une carte qui n'a jamais été ouverte n'a pas de date.
func TestShared_TouchOpenedSeLitParUnAutreServeur(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	if err := (Shared{}).TouchOpened(dir, "mp_recharge", at); err != nil {
		t.Fatal(err)
	}
	got, err := Shared{}.OpenedAt(dir, []string{"mp_recharge", "jamais-ouverte"})
	if err != nil {
		t.Fatal(err)
	}
	if !got["mp_recharge"].Equal(at) {
		t.Errorf("date lue = %v, attendue %v", got["mp_recharge"], at)
	}
	if _, ok := got["jamais-ouverte"]; ok {
		t.Error("une carte sans fichier n'a pas de date")
	}

	later := at.Add(40 * time.Minute)
	if err := (Shared{}).TouchOpened(dir, "mp_recharge", later); err != nil {
		t.Fatal(err)
	}
	if got, _ := (Shared{}).OpenedAt(dir, []string{"mp_recharge"}); !got["mp_recharge"].Equal(later) {
		t.Errorf("date rafraîchie = %v, attendue %v", got["mp_recharge"], later)
	}
	files, _ := os.ReadDir(filepath.Join(dir, openedDirName))
	if len(files) != 1 {
		t.Errorf("un fichier par carte : %d fichiers", len(files))
	}
	if info, _ := files[0].Info(); info.Size() != 0 {
		t.Errorf("le fichier d'ouverture est vide, taille %d", info.Size())
	}
}

// Les clés qui portent « : » et « . » ou qui ne diffèrent que par la casse ont chacune leur fichier.
func TestShared_ClesAvecCaracteresSpeciauxEtCasse(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	keys := []string{"variant:abc.high", "Carte", "carte"}
	for i, k := range keys {
		if err := (Shared{}).TouchOpened(dir, k, at.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatalf("TouchOpened(%q) : %v", k, err)
		}
	}
	got, err := Shared{}.OpenedAt(dir, keys)
	if err != nil {
		t.Fatal(err)
	}
	for i, k := range keys {
		if want := at.Add(time.Duration(i) * time.Hour); !got[k].Equal(want) {
			t.Errorf("%q : %v, attendu %v", k, got[k], want)
		}
	}
}

func TestShared_ForgetOpened(t *testing.T) {
	dir := t.TempDir()
	if err := (Shared{}).ForgetOpened(dir, "absente"); err != nil {
		t.Errorf("oublier une carte sans fichier n'est pas une erreur : %v", err)
	}
	if err := (Shared{}).TouchOpened(dir, "carte", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := (Shared{}).ForgetOpened(dir, "carte"); err != nil {
		t.Fatal(err)
	}
	if got, _ := (Shared{}).OpenedAt(dir, []string{"carte"}); len(got) != 0 {
		t.Errorf("la date survit à l'oubli : %v", got)
	}
}
