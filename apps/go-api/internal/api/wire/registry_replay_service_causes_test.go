package wire

// registry_replay_service_causes_test.go — le document 2D que la page lit ne porte jamais les causes des frags,
// même au bureau : la scène 3D les lit dans le document complet de la route `replay/3d/document`.

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"
)

func TestReplayService_Bureau_LeDocument2DNePorteJamaisLesCauses(t *testing.T) {
	repo := t.TempDir()
	fondVersionne(t, repo)
	ecrireFichier(t, title.NewPathResolver(repo).ReplayArtifactPath(title.DefaultSlug, matchRejeuDemo), `{"schemaVersion":1}`)
	path := title.NewPathResolver(repo).KillCausesPath(title.DefaultSlug, matchRejeuDemo)
	causes := []replaydoc.KillCause{{FeedMs: 1200, Killer: "111", Victim: "222", Class: "weapon"}}
	if err := replayartifact.WriteKillCauses(context.Background(), path, causes); err != nil {
		t.Fatal(err)
	}
	cfg := &config.AppConfig{RepoRoot: repo}
	cfg.Capabilities.UseGameInstall = true
	r := routeurRejeu(cfg)

	w := get(r, "/players/p/matches/"+matchRejeuDemo+"/replay")
	if w.Code != http.StatusOK {
		t.Fatalf("statut %d, attendu 200 : %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "killCauses") {
		t.Errorf("le document 2D porte les causes des frags, que personne n'y lit : %s", w.Body.String())
	}
}
