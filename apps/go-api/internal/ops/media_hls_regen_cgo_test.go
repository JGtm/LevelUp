package ops

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRegenerateHLS_ReconstruitLArbreSansToucherLaBase : un média déjà converti, dont l'original est rangé, voit son arbre
// HLS reconstruit (le fichier périmé disparaît, le master est relisible) ; la ligne de la base ne change pas. Un média
// dont l'original n'est plus rangé est compté « absent » et son arbre reste en place. Nécessite ffmpeg.
func TestRegenerateHLS_ReconstruitLArbreSansToucherLaBase(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg absent")
	}
	ctx := context.Background()
	base := t.TempDir()
	owner := filepath.Join(base, "GT")
	if err := os.MkdirAll(owner, 0o755); err != nil {
		t.Fatal(err)
	}
	genHLSSourceMKV(t, owner, "source.mkv")
	dbPath := filepath.Join(base, "shared_social.duckdb")
	setupSweepDB(t, ctx, dbPath)
	if st, err := EnsurePendingHLS(ctx, EnsureHLSParams{DBPath: dbPath, CapturesBase: base, OnlySlug: "GT"}); err != nil || st.Transcoded != 1 {
		t.Fatalf("préparation du HLS : %+v, %v", st, err)
	}
	const master = "GT/hls/source/master.m3u8"
	arbre := filepath.Join(owner, "hls", "source")
	perime := filepath.Join(arbre, "perime.txt")
	if err := os.WriteFile(perime, []byte("ancien arbre"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Sans original rangé (source_path NULL) : rien n'est régénéré, l'arbre reste.
	st, err := RegenerateHLS(ctx, RegenerateHLSParams{DBPath: dbPath, CapturesBase: base, Files: []string{master}})
	if err != nil || st.Missing != 1 || st.Transcoded != 0 {
		t.Fatalf("sans original : %+v, %v", st, err)
	}
	if _, err := os.Stat(perime); err != nil {
		t.Errorf("l'arbre doit rester en place sans original : %v", err)
	}

	// Original rangé : arbre reconstruit.
	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE media_files SET source_path = 'GT/source.mkv' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	genHLSSourceMKV(t, owner, "source.mkv")

	if _, err := RegenerateHLS(ctx, RegenerateHLSParams{DBPath: dbPath, CapturesBase: base, Files: []string{master}, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(perime); err != nil {
		t.Fatal("la simulation ne doit rien toucher")
	}
	st, err = RegenerateHLS(ctx, RegenerateHLSParams{DBPath: dbPath, CapturesBase: base, Files: []string{master}})
	if err != nil || st.Transcoded != 1 || st.Failed != 0 {
		t.Fatalf("régénération : %+v, %v", st, err)
	}
	if _, err := os.Stat(perime); !os.IsNotExist(err) {
		t.Errorf("le fichier de l'ancien arbre doit avoir disparu : %v", err)
	}
	if _, err := os.Stat(filepath.Join(arbre, "master.m3u8")); err != nil {
		t.Errorf("master absent après régénération : %v", err)
	}
	for _, d := range []string{arbre + regenSuffixNew, arbre + regenSuffixOld} {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("dossier de travail %s laissé", d)
		}
	}
	db, err = sql.Open("duckdb", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck
	var fp, hp string
	if err := db.QueryRowContext(ctx, `SELECT file_path, hls_path FROM media_files WHERE id = 1`).Scan(&fp, &hp); err != nil || fp != master || hp != master {
		t.Errorf("la ligne ne doit pas changer : (%q, %q, %v)", fp, hp, err)
	}

	// Aucun média visé : refusé.
	if _, err := RegenerateHLS(ctx, RegenerateHLSParams{DBPath: dbPath, CapturesBase: base}); err == nil {
		t.Error("une régénération sans média visé doit être refusée")
	}
}
