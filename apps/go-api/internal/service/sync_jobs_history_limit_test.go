package service

import (
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/config"
)

// Le moteur de la synchronisation initiale porte la limite d'historique de la fiche du profil : la première
// synchronisation ne remonte pas au-delà, sans que l'appelant ait à la poser sur les options.
func TestNewEngineFor_PorteLaLimiteDHistorique(t *testing.T) {
	root := t.TempDir()
	profiles := filepath.Join(root, "db_profiles.json")
	if err := os.WriteFile(profiles, []byte(`{"version":"3.0","profiles":{"halo_infinite":{
		"P":{"db_path":"d","xuid":"x","history_limit":"since","history_since":"2026-03-01"},
		"Q":{"db_path":"d","xuid":"q"}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewSyncJobService(&config.AppConfig{RepoRoot: root, DBProfilesPath: profiles}, nil, nil, nil)

	if got := s.newEngineFor("halo_infinite", "P", "x", nil).HistoryLimitForTest(); got.Kind != "since" || got.Since != "2026-03-01" {
		t.Errorf("limite du moteur de P = %+v, want depuis le 2026-03-01", got)
	}
	if got := s.newEngineFor("halo_infinite", "Q", "q", nil).HistoryLimitForTest(); !got.IsAll() {
		t.Errorf("limite du moteur de Q = %+v, want tout l'historique", got)
	}
}
