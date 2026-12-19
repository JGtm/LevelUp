package replayshare

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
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
	if len(entries) != 2 {
		t.Fatalf("entrées = %+v, attendu les deux autres empreintes", entries)
	}
	for _, e := range entries {
		if e.Fingerprint == old1 && (e.Files != 2 || e.Bytes != 120) {
			t.Fatalf("mesure = %d fichiers, %d octets, attendu 2 et 120", e.Files, e.Bytes)
		}
	}

	if _, _, err := Remove(context.Background(), root, cur, []Entry{{Fingerprint: cur, Dir: filepath.Join(root, "halo_infinite", cur)}}, true); err == nil {
		t.Fatal("Remove doit refuser l'empreinte courante")
	}
	n, _, err := Remove(context.Background(), root, cur, entries, true)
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
	if _, _, err := Remove(context.Background(), root, "couches-000000000001", []Entry{{Fingerprint: "couches-000000000009", Dir: dir}}, true); err == nil {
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

func touch(t *testing.T, path string, at time.Time) {
	t.Helper()
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// Trois empreintes : une plus ancienne que la courante, la courante, une plus récente (un autre serveur).
func fixtureTroisEmpreintes(t *testing.T) (root, cur, older, newer string) {
	t.Helper()
	root = t.TempDir()
	cur, older, newer = "couches-0000000000c0", "couches-0000000000a0", "couches-0000000000e0"
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for dir, at := range map[string]time.Time{older: base.Add(-48 * time.Hour), cur: base, newer: base.Add(48 * time.Hour)} {
		f := filepath.Join(root, "halo_infinite", dir, "a.json.gz")
		write(t, f, 10)
		touch(t, f, at)
	}
	return root, cur, older, newer
}

func TestScan_TriePlusAncienDAbordEtSignaleLePlusRecent(t *testing.T) {
	root, cur, older, newer := fixtureTroisEmpreintes(t)
	entries, err := Scan(context.Background(), root, cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Fingerprint != older || entries[1].Fingerprint != newer {
		t.Fatalf("entrées = %+v, attendu [plus ancienne, plus récente]", entries)
	}
	if entries[0].Newer || !entries[1].Newer {
		t.Fatalf("Newer = %v / %v, attendu false / true", entries[0].Newer, entries[1].Newer)
	}
	if entries[0].Latest.IsZero() || entries[0].Files != 1 {
		t.Fatalf("date ou compte absents : %+v", entries[0])
	}
}

func TestRemove_GardeLaPlusRecenteSansOptionLaSupprimeAvec(t *testing.T) {
	root, cur, older, newer := fixtureTroisEmpreintes(t)
	entries, _ := Scan(context.Background(), root, cur)
	n, kept, err := Remove(context.Background(), root, cur, entries, false)
	if err != nil || n != 1 || kept != 1 {
		t.Fatalf("sans option : supprimés=%d gardés=%d err=%v, attendu 1, 1", n, kept, err)
	}
	for dir, want := range map[string]bool{older: false, cur: true, newer: true} {
		_, err := os.Stat(filepath.Join(root, "halo_infinite", dir))
		if (err == nil) != want {
			t.Fatalf("%s présent=%v, attendu %v", dir, err == nil, want)
		}
	}
	entries, _ = Scan(context.Background(), root, cur)
	n, kept, err = Remove(context.Background(), root, cur, entries, true)
	if err != nil || n != 1 || kept != 0 {
		t.Fatalf("avec option : supprimés=%d gardés=%d err=%v, attendu 1, 0", n, kept, err)
	}
	if _, err := os.Stat(filepath.Join(root, "halo_infinite", cur)); err != nil {
		t.Fatal("l'empreinte courante ne se supprime jamais")
	}
}

func TestScan_SansEmpreinteCouranteToutEstProtege(t *testing.T) {
	root, _, _, _ := fixtureTroisEmpreintes(t)
	entries, _ := Scan(context.Background(), root, "couches-ffffffffffff")
	if len(entries) != 3 {
		t.Fatalf("entrées = %d, attendu 3", len(entries))
	}
	for _, e := range entries {
		if !e.Newer {
			t.Fatalf("%s : sans dossier courant rien ne se compare, tout doit être protégé", e.Fingerprint)
		}
	}
}
