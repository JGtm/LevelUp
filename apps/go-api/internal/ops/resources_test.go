// Package ops — resources_test.go : helpers purs du monitoring ressources (A5).
package ops

import (
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/domain"
)

func TestEvaluateDiskStatus(t *testing.T) {
	const total100G = uint64(100) << 30
	const total1T = uint64(1000) << 30
	cases := []struct {
		name  string
		free  uint64
		total uint64
		want  string
	}{
		// Seuils absolus (total inconnu → % ignoré).
		{"confortable (10 Go, total inconnu)", 10 << 30, 0, domain.FreshnessStatusOK},
		{"juste au seuil warn (2 Go)", DiskFreeWarnBytes, 0, domain.FreshnessStatusOK},
		{"sous le seuil warn (1 Go)", 1 << 30, 0, domain.FreshnessStatusWarn},
		{"juste au seuil critical (500 Mo)", DiskFreeCriticalBytes, 0, domain.FreshnessStatusWarn},
		{"sous le seuil critical (100 Mo)", 100 << 20, 0, domain.FreshnessStatusCritical},
		// Seuils pourcentage (disque 100 Go : l'absolu est loin, le % déclenche).
		{"50 % utilisé (50 Go libres)", 50 << 30, total100G, domain.FreshnessStatusOK},
		{"82 % utilisé (18 Go libres) — profil incident VPS", 18 << 30, total100G, domain.FreshnessStatusWarn},
		{"91 % utilisé (9 Go libres)", 9 << 30, total100G, domain.FreshnessStatusCritical},
		// Le pourcentage seul n'alerte pas : il faut aussi peu d'espace libre en Go (disque de 1 To).
		{"83 % utilisé mais 170 Go libres (1 To)", 170 << 30, total1T, domain.FreshnessStatusOK},
		{"86 % utilisé mais 140 Go libres (1 To)", 140 << 30, total1T, domain.FreshnessStatusOK},
		{"91 % utilisé mais 90 Go libres (1 To)", 90 << 30, total1T, domain.FreshnessStatusOK},
		{"95 % utilisé et 50 Go libres (1 To) : le pourcentage seul ne suffit pas", 50 << 30, total1T, domain.FreshnessStatusOK},
		{"83 % utilisé et 17 Go libres (100 Go)", 17 << 30, total100G, domain.FreshnessStatusWarn},
		{"80 % utilisé et 20 Go libres (100 Go) : au seuil, pas d'alerte", DiskPercentWarnFreeBelowBytes, 100 << 30, domain.FreshnessStatusOK},
		{"91 % utilisé et 9 Go libres (100 Go)", 9 << 30, total100G, domain.FreshnessStatusCritical},
		{"92 % utilisé et 10 Go libres (125 Go) : warn, pas critical", DiskPercentCriticalFreeBelowBytes, 125 << 30, domain.FreshnessStatusWarn},
		// Combiné : le pire des deux gagne (75 % utilisé = ok en %, mais 1 Go libre = warn absolu).
		{"75 % utilisé MAIS 1 Go libre (petit disque)", 1 << 30, 4 << 30, domain.FreshnessStatusWarn},
	}
	for _, tc := range cases {
		if got := EvaluateDiskStatus(tc.free, tc.total); got != tc.want {
			t.Errorf("%s : EvaluateDiskStatus(%d, %d) = %q, attendu %q", tc.name, tc.free, tc.total, got, tc.want)
		}
	}
}

func TestDBFileSize_WithWAL(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.duckdb")
	if err := os.WriteFile(dbPath, make([]byte, 1234), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath+".wal", make([]byte, 56), 0o600); err != nil {
		t.Fatal(err)
	}
	got := DBFileSize("t/test", dbPath)
	if got.SizeBytes != 1234 || got.WalBytes != 56 {
		t.Errorf("DBFileSize = %+v, attendu size=1234 wal=56", got)
	}
	// Base absente : zéros, pas d'erreur.
	missing := DBFileSize("t/missing", filepath.Join(dir, "absent.duckdb"))
	if missing.SizeBytes != 0 || missing.WalBytes != 0 {
		t.Errorf("base absente : %+v, attendu zéros", missing)
	}
}

func TestDirTotalSize(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "player1")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "stats.duckdb"), make([]byte, 100), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "root.bin"), make([]byte, 20), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := DirTotalSize(dir); got != 120 {
		t.Errorf("DirTotalSize = %d, attendu 120", got)
	}
	if got := DirTotalSize(filepath.Join(dir, "absent")); got != 0 {
		t.Errorf("répertoire absent : %d, attendu 0", got)
	}
}
