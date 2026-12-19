package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/filmcache"

	"levelup/go-api/internal/domain/title"
)

// TestStageFilmLitLArchiveDeplaceeDuParc — un parc dont l'archive des films est déplacée par le réglage
// `film_archive_dir` est lu à cet emplacement, et le film est posé dans l'archive par défaut de la racine de travail.
func TestStageFilmLitLArchiveDeplaceeDuParc(t *testing.T) {
	for _, k := range []string{"LEVELUP_RESOURCES_DIR", "LEVELUP_REPO_ROOT", "LEVELUP_DATA_DIR", "LEVELUP_LOGS_DIR", "LEVELUP_APP_SETTINGS"} {
		t.Setenv(k, "")
	}
	parcRoot := t.TempDir()
	workRoot := t.TempDir()
	externe := filepath.Join(t.TempDir(), "archive")
	reglages, err := json.Marshal(map[string]string{"film_archive_dir": externe})
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(parcRoot, "app_settings.json"), string(reglages))
	const short = "aaaaaaaa"
	mustWriteFile(t, filmcache.ManifestPath(externe, short), "{}")
	mustWriteFile(t, filepath.Join(filmcache.ChunkDir(externe, short), "0.chunk"), "octets")

	if err := stageFilm(parcRoot, workRoot, short); err != nil {
		t.Fatalf("stageFilm : %v", err)
	}
	dst := title.NewPathResolver(workRoot).FilmArchiveDir()
	if _, err := os.Stat(filmcache.ManifestPath(dst, short)); err != nil {
		t.Errorf("manifeste absent de la racine de travail : %v", err)
	}
	if _, err := os.Stat(filepath.Join(filmcache.ChunkDir(dst, short), "0.chunk")); err != nil {
		t.Errorf("chunk absent de la racine de travail : %v", err)
	}
}
