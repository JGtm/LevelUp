package service

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replaybuild"
)

// TestRejeuDUnSchemaAnterieurSeSertEncore : un rejeu rangé au schéma 157 (décodeur v1.12.2) se lit et se sert avec sa
// propre version et ses calques ; il se lit « en retard » (ses révisions de couche ne sont plus les courantes), ce qui
// ne déclenche rien à lui seul.
func TestRejeuDUnSchemaAnterieurSeSertEncore(t *testing.T) {
	const doc157 = `{"schemaVersion":157,"matchId":"abc123","titleSlug":"halo_infinite","frameCount":2,` +
		`"frameIntervalMs":100,"bounds":{"minX":0,"minY":0,"maxX":1,"maxY":1},` +
		`"tracks":[{"slot":1,"points":[{"t":0,"x":0,"y":0},{"t":1,"x":1,"y":1}]}],` +
		`"shots":[{"t":1,"slot":1}],"damage":[{"t":1}],` +
		`"layers":{"tracks":"grammar-2026-12-12","shots":"publication-157"}}`
	root := artefactAt(t, title.DefaultSlug, "abc123", doc157)
	path := title.NewPathResolver(root).ReplayArtifactPath(title.DefaultSlug, "abc123")

	served, err := NewReplayService(title.DefaultSlug, root, nil, nil).GetReplay(context.Background(), "abc123")
	if err != nil {
		t.Fatalf("GetReplay : %v", err)
	}
	if served.SchemaVersion != 157 || len(served.Tracks) != 1 || len(served.Tracks[0].Points) != 2 ||
		len(served.Shots) != 1 || len(served.Damage) != 1 {
		t.Errorf("document servi : schéma %d, %d pistes, %d tirs, %d dégâts",
			served.SchemaVersion, len(served.Tracks), len(served.Shots), len(served.Damage))
	}
	if replaybuild.ArtifactUpToDate(path) {
		t.Error("un artefact 157 ne doit pas se lire à jour sous le décodeur courant")
	}
}
