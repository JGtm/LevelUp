package migration

// steps_shared_registry_avertissement_test.go — une reconstruction qui touche des lignes du registre des
// matchs est signalée en avertissement.

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRegistryRetrait_LignesReconstruitesAvertissent(t *testing.T) {
	db := openRegistreIntegrite(t)
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	if err := ApplyRegistryParticipantsBitRebuild(db); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "level=WARN") || !strings.Contains(buf.String(), "match_registry reconstruite") {
		t.Errorf("une reconstruction de lignes doit avertir : %s", buf.String())
	}
}
