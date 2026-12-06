package replayshare

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprint_StableOrdreEtPublicationIgnores(t *testing.T) {
	base := map[string]string{"grammar": "grammar-1", "profile": "profile-1", "publication": "publication-80"}
	a := fingerprintOf(base)
	if !IsFingerprintDir(a) {
		t.Fatalf("empreinte %q sans la forme attendue", a)
	}
	if fingerprintOf(map[string]string{"profile": "profile-1", "publication": "publication-81", "grammar": "grammar-1"}) != a {
		t.Fatal("la publication et l'ordre des entrées ne doivent pas changer l'empreinte")
	}
	if fingerprintOf(map[string]string{"grammar": "grammar-2", "profile": "profile-1"}) == a {
		t.Fatal("une révision de grammaire différente doit changer l'empreinte")
	}
	if got := Fingerprint(); !IsFingerprintDir(got) || got != Fingerprint() {
		t.Fatalf("Fingerprint() = %q : forme ou stabilité en défaut", got)
	}
}

func write(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, n), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestScanEtRemove_GardentLEmpreinteCouranteEtLesDossiersEtrangers(t *testing.T) {
	root := t.TempDir()
	cur, old1, old2 := "couches-000000000001", "couches-000000000002", "couches-000000000003"
	write(t, filepath.Join(root, "halo_infinite", cur, "a.json.gz"), 10)
	write(t, filepath.Join(root, "halo_infinite", old1, "a.json.gz"), 100)
	write(t, filepath.Join(root, "halo_infinite", old1, "a.meta"), 20)
	write(t, filepath.Join(root, "halo_5", old2, "b.json.gz"), 7)
	write(t, filepath.Join(root, "halo_infinite", "notes", "x.txt"), 5) // dossier étranger
	write(t, filepath.Join(root, "vrac.txt"), 5)

	entries, err := Scan(context.Background(), root, cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Fingerprint != old2 || entries[1].Fingerprint != old1 {
		t.Fatalf("entrées = %+v, attendu les deux anciennes empreintes (triées par chemin)", entries)
	}
	if entries[1].Files != 2 || entries[1].Bytes != 120 {
		t.Fatalf("mesure = %d fichiers, %d octets, attendu 2 et 120", entries[1].Files, entries[1].Bytes)
	}

	if _, err := Remove(context.Background(), root, cur, []Entry{{Fingerprint: cur, Dir: filepath.Join(root, "halo_infinite", cur)}}); err == nil {
		t.Fatal("Remove doit refuser l'empreinte courante")
	}
	n, err := Remove(context.Background(), root, cur, entries)
	if err != nil || n != 2 {
		t.Fatalf("Remove = %d, %v", n, err)
	}
	for _, gone := range []string{filepath.Join(root, "halo_infinite", old1), filepath.Join(root, "halo_5", old2)} {
		if _, err := os.Stat(gone); err == nil {
			t.Fatalf("%s devait être supprimé", gone)
		}
	}
	for _, kept := range []string{filepath.Join(root, "halo_infinite", cur, "a.json.gz"), filepath.Join(root, "halo_infinite", "notes", "x.txt"), filepath.Join(root, "vrac.txt")} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("%s devait rester : %v", kept, err)
		}
	}
}

func TestRemove_RefuseUnDossierHorsDeLaRacine(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	dir := filepath.Join(other, "halo_infinite", "couches-000000000009")
	write(t, filepath.Join(dir, "a"), 1)
	if _, err := Remove(context.Background(), root, "couches-000000000001", []Entry{{Fingerprint: "couches-000000000009", Dir: dir}}); err == nil {
		t.Fatal("Remove doit refuser un dossier hors de la racine")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("le dossier étranger ne devait pas être touché : %v", err)
	}
}

func TestScan_RacineAbsenteListeVide(t *testing.T) {
	got, err := Scan(context.Background(), filepath.Join(t.TempDir(), "absent"), "couches-000000000001")
	if err != nil || len(got) != 0 {
		t.Fatalf("Scan = %v, %v", got, err)
	}
}
