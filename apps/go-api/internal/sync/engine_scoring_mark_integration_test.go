//go:build integration

package sync

import (
	"fmt"
	"testing"

	"levelup/go-api/internal/domain"
)

// poserFiligraneChezLeJoueur range, par le writer du fournisseur B-swap, le filigrane LUSR du groupe
// du joueur du moteur, au-dessus de tout match du faux historique (2025).
func poserFiligraneChezLeJoueur(t *testing.T, env *e2eTestEnv) {
	t.Helper()
	w, err := env.provider.AcquireWriter(t.Context())
	if err != nil {
		t.Fatalf("AcquireWriter: %v", err)
	}
	defer w.Release()
	// Le schéma minimal de l'environnement n'a pas `sync_meta`, que les migrations créent en production.
	if _, err := w.DB().Exec(`CREATE TABLE IF NOT EXISTS sync_meta (
		key VARCHAR PRIMARY KEY, value VARCHAR, updated_at TIMESTAMP)`); err != nil {
		t.Fatalf("sync_meta: %v", err)
	}
	nouvelleFixtureMarques(t, w.DB()).filigrane(env.xuid, marqueFiligrane)
}

// Un cycle complet du moteur (engine.run, via RunDelta) qui range un match arrivé sous le filigrane
// de son groupe pose la marque de rejeu des notes dans le sync_meta de la base partagée : c'est
// engine.run qui appelle markScoringReplayForInserted, au rangement, avant le post-sync.
func TestRun_MatchAncienRange_PoseLaMarqueDeRejeuDesNotes(t *testing.T) {
	env := newE2EEnv(t)
	poserFiligraneChezLeJoueur(t, env)

	id := fmt.Sprintf("a1c1e000-0000-4000-8000-%012d", 1)
	body := makeMatchJSON(id, 4)
	players, _ := body["Players"].([]any)
	first, _ := players[0].(map[string]any)
	first["PlayerId"] = "xuid(" + env.xuid + ")"
	env.mock.history = makeHistory(id)
	env.mock.statsBody = map[string]map[string]any{id: body}

	res, err := env.engine.RunDelta(t.Context(), domain.SyncOptions{
		MatchType: "matchmaking", MaxMatches: 10, WithParticipants: true, WithMedals: true, RequestsPerSecond: 100,
	})
	if err != nil {
		t.Fatalf("RunDelta: %v", err)
	}
	if res.MatchesInserted != 1 {
		t.Fatalf("matchs insérés = %d, attendu 1 (résultat %+v)", res.MatchesInserted, res)
	}

	db, release, err := env.provider.Get(t.Context())
	if err != nil {
		t.Fatalf("provider.Get: %v", err)
	}
	defer release()
	if v := marqueDe(t, db, env.xuid); v == "" {
		t.Fatal("aucune marque scoring_replay_pending posée après le rangement d'un match sous le filigrane")
	}
}
