package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
)

func cfgWithProfiles(t *testing.T, content string) *AppConfig {
	t.Helper()
	p := filepath.Join(t.TempDir(), "db_profiles.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return &AppConfig{DBProfilesPath: p}
}

// La limite d'historique se range par couple (joueur, titre) : l'un a une date, l'autre des matchs, un
// troisième rien (tout l'historique) ; une fiche illisible ne restreint pas.
func TestHistoryLimitFor_ParCoupleJoueurTitre(t *testing.T) {
	cfg := cfgWithProfiles(t, `{"version":"3.0","profiles":{
		"halo_infinite":{
			"A":{"db_path":"d","xuid":"1","history_limit":"since","history_since":"2026-03-01"},
			"B":{"db_path":"d","xuid":"2"},
			"C":{"db_path":"d","xuid":"3","history_limit":"last","history_last_matches":-4}
		},
		"halo_5":{"A":{"db_path":"d5","xuid":"1","history_limit":"last","history_last_matches":120}}
	}}`)
	all := domain.HistoryLimit{Kind: domain.HistoryLimitAll}
	for _, c := range []struct {
		title, gt string
		want      domain.HistoryLimit
	}{
		{"halo_infinite", "A", domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-03-01"}},
		{"halo_5", "A", domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 120}},
		{"halo_infinite", "b", all}, // sans choix : tout, casse indifférente
		{"halo_infinite", "C", all}, // fiche illisible : tout, jamais une restriction
		{"halo_infinite", "Inconnu", all},
		{"", "A", domain.HistoryLimit{Kind: domain.HistoryLimitSince, Since: "2026-03-01"}}, // sans titre : le titre par défaut, pas celui de halo_5
	} {
		if got := cfg.HistoryLimitFor(c.title, c.gt); got != c.want {
			t.Errorf("%s/%s : %+v, want %+v", c.title, c.gt, got, c.want)
		}
	}
}

// La limite n'est pas servie dans la liste des joueurs de l'amorçage : l'écran la lit dans l'état de
// l'historique.
func TestPlayerSummary_LimiteAbsenteDuJSON(t *testing.T) {
	cfg := cfgWithProfiles(t, `{"version":"3.0","profiles":{"halo_infinite":{"A":{"db_path":"d","xuid":"1","history_limit":"last","history_last_matches":5}}}}`)
	players, err := cfg.LoadPlayers()
	if err != nil || len(players) != 1 || players[0].HistoryLimit.Matches != 5 {
		t.Fatalf("players = %+v, %v", players, err)
	}
	raw, err := json.Marshal(players[0])
	if err != nil || strings.Contains(string(raw), "history_limit") {
		t.Errorf("la limite est servie dans le JSON du joueur : %s (%v)", raw, err)
	}
}
