package service

// replay_map_background_vue3d_publiee.go — le choix de l'image « Vue 3D » d'un fond : l'image publiée avec le fond
// d'abord, l'image locale du bureau ensuite (contrat complet : replay_map_background_vue3d.go).

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/mapfondsidecar"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// vue3dImageFile rend le chemin et le nom de l'image « Vue 3D » servable pour une clé de fond au calage `cal`, ou
// deux chaînes vides : l'image publiée (`publiee`, le champ `vue3d` du sidecar) quand elle est fraîche, sinon, avec
// l'option du bureau, l'image locale fraîche. Le nom rendu est celui qu'annonce le champ servi `vue3dImage`.
func (s *replayService) vue3dImageFile(ctx context.Context, key string, cal replay.MapBackgroundCalibration,
	publiee *mapfondsidecar.MapBackgroundVue3D) (chemin, nom string) {
	if nom := s.freshPublishedVue3DImage(ctx, key, cal, publiee); nom != "" {
		return title.NewPathResolver(s.repoRoot).MapBackgroundImageFilePath(s.titleSlug, nom), nom
	}
	if !s.vue3d {
		return "", ""
	}
	if nom := s.freshVue3DImage(ctx, key, calageDe(cal)); nom != "" {
		return filepath.Join(s.vue3dDir(), nom), nom
	}
	return "", ""
}

// freshPublishedVue3DImage rend le nom de l'image « Vue 3D » publiée d'une clé de fond quand elle est servable : nom
// simple de la forme `<cle>.vue3d.<ext>`, copie du calage égale à celui du fond, fichier présent sous le dossier des
// fonds. Vide sinon ; un champ qui manque à la règle est journalisé (le fichier du sidecar se remplace : rien n'est
// cru sur parole), une absence de champ ne l'est pas.
func (s *replayService) freshPublishedVue3DImage(ctx context.Context, key string, cal replay.MapBackgroundCalibration,
	publiee *mapfondsidecar.MapBackgroundVue3D) string {
	if publiee == nil {
		return ""
	}
	nom := publiee.Image
	if cle, ok := mapfondsidecar.CleDeImageVue3D(nom); !ok || cle != key || filepath.Base(nom) != nom {
		slog.WarnContext(ctx, "fond de carte : nom de l'image Vue 3D publiée refusé, image tenue pour absente",
			"image", nom, "cle", key, "titleSlug", s.titleSlug)
		return ""
	}
	if !publiee.Calibration.EstCelui(cal) {
		slog.WarnContext(ctx, "fond de carte : image Vue 3D publiée périmée, calage différent de celui du fond : image tenue pour absente",
			"cle", key, "calageImage", publiee.Calibration, "calageFond", calageDe(cal), "titleSlug", s.titleSlug)
		return ""
	}
	if _, err := os.Stat(title.NewPathResolver(s.repoRoot).MapBackgroundImageFilePath(s.titleSlug, nom)); err != nil {
		slog.WarnContext(ctx, "fond de carte : fichier de l'image Vue 3D publiée absent, image tenue pour absente",
			"err", err, "cle", key, "image", nom, "titleSlug", s.titleSlug)
		return ""
	}
	return nom
}
