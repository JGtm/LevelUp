//go:build cgo

package migrations

// registre_base_neuve_test.go — les migrations d'une base partagée neuve ne produisent aucun
// avertissement de reconstruction du registre des matchs (la base ne porte aucune ligne à reconstruire).

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestBaseNeuve_AucunAvertissementDeReconstructionDuRegistre(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	ouvrirSchemaPartageReel(t)

	for _, l := range strings.Split(buf.String(), "\n") {
		if strings.Contains(l, "level=WARN") && strings.Contains(l, "match_registry reconstruite") {
			t.Errorf("avertissement sur base neuve : %s", l)
		}
	}
	if !strings.Contains(buf.String(), "migration: cycle démarré") {
		t.Error("le journal capturé ne contient pas le cycle de migration : test aveugle")
	}
}
