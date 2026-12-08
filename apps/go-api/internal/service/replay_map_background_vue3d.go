package service

// replay_map_background_vue3d.go — L'IMAGE « VUE 3D » D'UN FOND DE CARTE : lecture partout, production au bureau.
//
// L'image « Vue 3D » est la carte vue de dessus par la scène 3D (matières du jeu, lumière à plat, teinte par hauteur),
// rendue dans le navigateur du poste au calage du fond publié et remise au serveur par la page : le serveur ne sait
// pas la fabriquer (elle demande une carte graphique et la carte construite depuis le jeu installé). Elle a deux
// sources, dans cet ordre (voir replay_map_background_vue3d_publiee.go pour la première) :
//
//  1. l'image PUBLIÉE avec le fond (`<cle>.vue3d.webp` du dossier des fonds publiés, nommée par le champ `vue3d` du
//     sidecar), servie par toute instance, hors de toute capacité ;
//  2. l'image LOCALE du poste, seulement avec l'option [WithReplayMapVue3D], que le câblage ne passe que sous la
//     capacité de déploiement `UseGameInstall` (le bureau) :
//
//	<Data>/titles/{titre}/map_vue3d/<cle>.webp|.png        l'image, telle que la page l'a envoyée
//	<Data>/titles/{titre}/map_vue3d/<cle>.calage.json      sa copie du calage et le nom de l'image
//
// L'image locale ne se range JAMAIS dans l'arbre des fonds publiés (`MapBackgroundDir`) : tout `.json` de cet arbre
// serait pris pour un sidecar par l'index des fonds du décodeur (ADR 0049 D-6). Seul le versement des images dans le
// dépôt (`mapfond-build --vue3d-seul`) écrit dans cet arbre.
//
// UN FOND PÉRIMÉ EST UN FOND ABSENT (règle de l'ADR 0049 D-15, reprise du relief), pour les deux sources : la copie
// du calage rangée avec l'image est comparée, à chaque lecture, au calage du sidecar publié ; différente, illisible
// ou absente, l'image est absente pour la route et pour le champ `vue3dImage` du calage servi, et la source suivante
// prend la main. Une recuisson du fond qui change ses dimensions ou son origine périme donc l'image sans que
// personne n'ait à la retirer.
//
// ÉCRITURE. Seul le dépôt de la page ([StoreMapBackgroundVue3D]) écrit, et seulement avec l'option du bureau ; lire
// l'image publiée ne crée aucun fichier.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/image/webp"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/mapfondsidecar"
	"levelup/go-api/internal/port"
)

// extensionsVue3D associe le type MIME d'une image « Vue 3D » à l'extension de son fichier : liste blanche, un autre
// type est refusé.
var extensionsVue3D = map[string]string{mimeImagePNG: ".png", mimeImageWebP: ".webp"}

// ecritureVue3D sérialise les écritures : l'image et son calage se rangent en deux fichiers, et deux envois de la
// même carte ne doivent pas s'entrecroiser.
var ecritureVue3D sync.Mutex

// WithReplayMapVue3D donne au service la capacité de ranger et de servir l'image « Vue 3D » des cartes (bureau).
func WithReplayMapVue3D() ReplayOption {
	return func(s *replayService) { s.vue3d = true }
}

// MapBackgroundVue3DImage retourne les octets de l'image « Vue 3D » de la carte du match et son type MIME.
func (s *replayService) MapBackgroundVue3DImage(ctx context.Context, matchID string) ([]byte, string, error) {
	key, err := s.resolveBackgroundKey(ctx, matchID)
	if err != nil {
		return nil, "", err
	}
	return s.readVue3DImage(ctx, key)
}

// MapBackgroundVue3DImageForMap est la jumelle de MapBackgroundVue3DImage keyée par CARTE (map_id).
func (s *replayService) MapBackgroundVue3DImageForMap(ctx context.Context, mapID string) ([]byte, string, error) {
	key, err := s.resolveBackgroundKeyForMap(ctx, mapID)
	if err != nil {
		return nil, "", err
	}
	return s.readVue3DImage(ctx, key)
}

// readVue3DImage lit l'image « Vue 3D » d'une clé de fond : publiée si elle est fraîche, sinon locale (bureau).
func (s *replayService) readVue3DImage(ctx context.Context, key string) ([]byte, string, error) {
	full, err := s.loadFullSidecar(ctx, key)
	if err != nil {
		return nil, "", err
	}
	chemin, nom := s.vue3dImageFile(ctx, key, full.Calibration, full.Vue3D)
	if nom == "" {
		return nil, "", port.ErrMapBackgroundNotAvailable
	}
	return lisFichierImage(chemin, mimeParExtensionDeFond[strings.ToLower(filepath.Ext(nom))], key)
}

// StoreMapBackgroundVue3D range l'image « Vue 3D » rendue pour la carte du match, avec la copie du calage utilisé.
func (s *replayService) StoreMapBackgroundVue3D(ctx context.Context, matchID string, up port.MapVue3DUpload) error {
	if !s.vue3d {
		return port.ErrMapBackgroundNotAvailable
	}
	key, err := s.resolveBackgroundKey(ctx, matchID)
	if err != nil {
		return err
	}
	full, err := s.loadFullSidecar(ctx, key)
	if err != nil {
		return err
	}
	fond := calageDe(full.Calibration)
	envoye := calageDeFond(up.Calibration)
	if envoye != fond {
		slog.WarnContext(ctx, "image Vue 3D : calage envoyé différent de celui du fond, image non rangée",
			"cle", key, "calageEnvoye", envoye, "calageFond", fond, "titleSlug", s.titleSlug)
		return port.ErrMapVue3DStale
	}
	ext, ok := extensionsVue3D[up.ContentType]
	if !ok {
		slog.WarnContext(ctx, "image Vue 3D : type de contenu refusé",
			"type", up.ContentType, "cle", key, "titleSlug", s.titleSlug)
		return port.ErrMapVue3DInvalid
	}
	if err := controleImageVue3D(up.Data, up.ContentType, fond); err != nil {
		slog.WarnContext(ctx, "image Vue 3D : image refusée",
			"err", err, "cle", key, "octets", len(up.Data), "titleSlug", s.titleSlug)
		return port.ErrMapVue3DInvalid
	}
	if err := s.rangeVue3D(ctx, key, ext, up.Data, fond); err != nil {
		return fmt.Errorf("image Vue 3D de %s : %w", key, err)
	}
	slog.InfoContext(ctx, "image Vue 3D rangée",
		"cle", key, "octets", len(up.Data), "type", up.ContentType, "titleSlug", s.titleSlug)
	return nil
}

func (s *replayService) vue3dDir() string {
	return title.NewPathResolver(s.repoRoot).MapVue3DDir(s.titleSlug)
}

// freshVue3DImage rend le nom du fichier de l'image « Vue 3D » d'une clé de fond quand elle est servable : calage
// copié lisible, de version connue, au calage du fond, image présente. Vide sinon ; un contenu qui manque à la règle est
// journalisé, une absence franche ne l'est qu'au niveau debug.
func (s *replayService) freshVue3DImage(ctx context.Context, key string, fond calageDeFond) string {
	chemin := filepath.Join(s.vue3dDir(), key+mapfondsidecar.SuffixeCalageLocalVue3D)
	blob, err := os.ReadFile(chemin) //nolint:gosec // fichier rangé par ce service, clé validée par cleDeFondSure
	if errors.Is(err, os.ErrNotExist) {
		slog.DebugContext(ctx, "rejeu 2D : pas d'image Vue 3D pour cette clé", "cle", key, "titleSlug", s.titleSlug)
		return ""
	}
	var rec mapfondsidecar.CalageLocalVue3D
	if err == nil {
		err = json.Unmarshal(blob, &rec)
	}
	if err != nil {
		slog.WarnContext(ctx, "rejeu 2D : calage de l'image Vue 3D illisible, image tenue pour absente",
			"err", err, "cle", key, "path", chemin, "titleSlug", s.titleSlug)
		return ""
	}
	if rec.SchemaVersion != mapfondsidecar.VersionSchemaCalageLocalVue3D || !mapfondsidecar.NomImageLocaleVue3DSur(key, rec.Image) {
		slog.WarnContext(ctx, "rejeu 2D : calage de l'image Vue 3D inconnu, image tenue pour absente",
			"version", rec.SchemaVersion, "image", rec.Image, "cle", key, "titleSlug", s.titleSlug)
		return ""
	}
	if rec.Calibration != fond {
		slog.WarnContext(ctx, "rejeu 2D : image Vue 3D périmée, calage différent de celui du fond : image tenue pour absente",
			"cle", key, "calageImage", rec.Calibration, "calageFond", fond, "titleSlug", s.titleSlug)
		return ""
	}
	if _, err := os.Stat(filepath.Join(s.vue3dDir(), rec.Image)); err != nil {
		slog.WarnContext(ctx, "rejeu 2D : fichier de l'image Vue 3D absent, image tenue pour absente",
			"err", err, "cle", key, "image", rec.Image, "titleSlug", s.titleSlug)
		return ""
	}
	return rec.Image
}

// controleImageVue3D vérifie que les octets sont bien une image du type annoncé, aux dimensions du calage du fond.
func controleImageVue3D(data []byte, mime string, fond calageDeFond) error {
	var cfg image.Config
	var err error
	switch mime {
	case mimeImagePNG:
		cfg, err = png.DecodeConfig(bytes.NewReader(data))
	case mimeImageWebP:
		cfg, err = webp.DecodeConfig(bytes.NewReader(data))
	default:
		err = fmt.Errorf("type %q hors liste blanche", mime)
	}
	if err != nil {
		return err
	}
	if cfg.Width != fond.WidthPx || cfg.Height != fond.HeightPx {
		return fmt.Errorf("dimensions %dx%d, calage %dx%d", cfg.Width, cfg.Height, fond.WidthPx, fond.HeightPx)
	}
	return nil
}

// rangeVue3D écrit l'image puis son calage (le calage en dernier : sans lui l'image est absente), retire l'image de
// l'autre extension quand le format change, le tout sous le verrou d'écriture.
func (s *replayService) rangeVue3D(ctx context.Context, key, ext string, data []byte, fond calageDeFond) error {
	ecritureVue3D.Lock()
	defer ecritureVue3D.Unlock()
	dir := s.vue3dDir()
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // dossier de données de l'utilisateur
		return err
	}
	nom := key + ext
	if err := ecrisAtomiquement(ctx, filepath.Join(dir, nom), data); err != nil {
		return err
	}
	rec, err := json.Marshal(mapfondsidecar.CalageLocalVue3D{SchemaVersion: mapfondsidecar.VersionSchemaCalageLocalVue3D, Image: nom, Calibration: fond})
	if err != nil {
		return err
	}
	if err := ecrisAtomiquement(ctx, filepath.Join(dir, key+mapfondsidecar.SuffixeCalageLocalVue3D), rec); err != nil {
		return err
	}
	for _, autre := range extensionsVue3D {
		if autre == ext {
			continue
		}
		if err := os.Remove(filepath.Join(dir, key+autre)); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "image Vue 3D : ancienne image non retirée", "err", err, "cle", key, "titleSlug", s.titleSlug)
		}
	}
	return nil
}

// ecrisAtomiquement écrit `data` dans un fichier voisin puis le renomme sur `chemin` : un lecteur voit l'ancien
// contenu ou le nouveau, jamais un fichier à moitié écrit.
func ecrisAtomiquement(ctx context.Context, chemin string, data []byte) error {
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil { //nolint:gosec // donnée de l'utilisateur
		return err
	}
	if err := os.Rename(tmp, chemin); err != nil {
		if rmErr := os.Remove(tmp); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			slog.WarnContext(ctx, "image Vue 3D : fichier temporaire non retiré", "err", rmErr, "path", tmp)
		}
		return err
	}
	return nil
}
