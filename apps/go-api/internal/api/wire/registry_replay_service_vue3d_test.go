package wire

// registry_replay_service_vue3d_test.go — l'image « Vue 3D » ne se range que sous la capacité du bureau : la
// construction de production passe l'option du service quand `UseGameInstall` est vraie, jamais sinon.

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/port"
)

func TestReplayServiceFrom_Vue3DSeulementAuBureau(t *testing.T) {
	var corps bytes.Buffer
	if err := png.Encode(&corps, image.NewGray(image.Rect(0, 0, 1332, 1287))); err != nil {
		t.Fatal(err)
	}
	envoi := port.MapVue3DUpload{
		Calibration: port.MapVue3DCalibration{MetersPerPixel: 0.092, OriginX: 65.6, OriginY: 112.43, WidthPx: 1332, HeightPx: 1287},
		ContentType: "image/png", Data: corps.Bytes(),
	}
	cas := map[string]struct {
		bureau bool
		range_ bool
	}{"bureau": {true, true}, "hébergé": {false, false}}
	for nom, c := range cas {
		repo := t.TempDir()
		fondVersionne(t, repo)
		cfg := &config.AppConfig{RepoRoot: repo}
		cfg.Capabilities.UseGameInstall = c.bureau
		svc := replayServiceFrom(cfg, title.DefaultSlug, identitesCarte{})
		err := svc.StoreMapBackgroundVue3D(context.Background(), matchRejeuDemo, envoi)
		if (err == nil) != c.range_ {
			t.Errorf("%s : dépôt = %v, rangé attendu : %v", nom, err, c.range_)
		}
	}
}
