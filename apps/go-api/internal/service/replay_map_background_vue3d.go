package service

// replay_map_background_vue3d.go — L'IMAGE « VUE 3D » D'UN FOND DE CARTE (bureau seulement).
//
// L'image « Vue 3D » est la carte vue de dessus par la scène 3D (matières du jeu, lumière à plat, teinte par hauteur),
// rendue dans le navigateur du poste au calage du fond publié et remise au serveur par la page : le serveur ne sait
// pas la fabriquer (elle demande une carte graphique et la carte construite depuis le jeu installé). Elle se range
// avec le fond :
//
//	<Data>/titles/{titre}/map_vue3d/<cle>.webp|.png        l'image, telle que la page l'a envoyée
//	<Data>/titles/{titre}/map_vue3d/<cle>.calage.json      sa copie du calage et le nom de l'image
//
// ELLE NE SE RANGE JAMAIS DANS L'ARBRE DES FONDS PUBLIÉS (`MapBackgroundDir`) : c'est un fichier dérivé du jeu
// installé, qui n'entre pas dans le dépôt (ADR 0051 D-8), et tout `.json` de cet arbre serait pris pour un sidecar par
// l'index des fonds du décodeur (ADR 0049 D-6).
//
// UN FOND PÉRIMÉ EST UN FOND ABSENT (règle de l'ADR 0049 D-15, reprise du relief). La copie du calage rangée avec
// l'image est comparée, à chaque lecture, au calage du sidecar publié : différente, illisible ou absente, l'image est
// absente pour la route et pour le champ `vue3dImage` du calage servi ; le web pose le Plan, et la scène refait
// l'image à l'ouverture suivante de la carte en 3D. Une recuisson du fond qui change ses dimensions ou son origine
// périme donc l'image sans que personne n'ait à la retirer.
//
// CAPACITÉ. Le service ne range ni ne sert rien sans l'option [WithReplayMapVue3D], que le câblage ne passe que sous
// la capacité de déploiement `UseGameInstall` (le bureau) : l'hébergé n'a ni la scène ni le dossier.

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
	"levelup/go-api/internal/port"
)

// versionSchemaVue3D est la seule version du fichier de calage de l'image « Vue 3D » que le service lit : une autre
// version est une image que ce serveur ne sait pas contrôler, tenue pour absente.
const versionSchemaVue3D = 1

// suffixeCalageVue3D est le suffixe du fichier qui porte la copie du calage, à côté de l'image (`<cle>.calage.json`).
const suffixeCalageVue3D = ".calage.json"

// extensionsVue3D associe le type MIME d'une image « Vue 3D » à l'extension de son fichier : liste blanche, un autre
// type est refusé.
var extensionsVue3D = map[string]string{mimeImagePNG: ".png", mimeImageWebP: ".webp"}

// ecritureVue3D sérialise les écritures : l'image et son calage se rangent en deux fichiers, et deux envois de la
// même carte ne doivent pas s'entrecroiser.
var ecritureVue3D sync.Mutex

// calageVue3D est le fichier `<cle>.calage.json` : le nom de l'image rangée et le calage auquel elle a été rendue.
type calageVue3D struct {
	SchemaVersion int          `json:"schemaVersion"`
	Image         string       `json:"image"`
	Calibration   calageDeFond `json:"calibration"`
}

// WithReplayMapVue3D donne au service la capacité de ranger et de servir l'image « Vue 3D » des cartes (bureau).
func WithReplayMapVue3D() ReplayOption {
	return func(s *replayService) { s.vue3d = true }
}

// MapBackgroundVue3DImage retourne les octets de l'image « Vue 3D » de la carte du match et son type MIME.
func (s *replayService) MapBackgroundVue3DImage(ctx context.Context, matchID string) ([]byte, string, error) {
	if !s.vue3d {
		return nil, "", port.ErrMapBackgroundNotAvailable
	}
	key, err := s.resolveBackgroundKey(ctx, matchID)
	if err != nil {
		return nil, "", err
	}
	full, err := s.loadFullSidecar(ctx, key)
	if err != nil {
		return nil, "", err
	}
	nom := s.freshVue3DImage(ctx, key, calageDe(full.Calibration))
	if nom == "" {
		return nil, "", port.ErrMapBackgroundNotAvailable
	}
	mime := mimeParExtensionDeFond[strings.ToLower(filepath.Ext(nom))]
	return lisFichierImage(filepath.Join(s.vue3dDir(), nom), mime, key)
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

// vue3dImageName rend le nom de l'image « Vue 3D » à annoncer dans le calage servi de la carte du match : celui de
// l'image rangée quand elle est fraîche au calage `cal`, vide sinon (et toujours vide sans la capacité).
func (s *replayService) vue3dImageName(ctx context.Context, key string, cal calageDeFond) string {
	if !s.vue3d {
		return ""
	}
	return s.freshVue3DImage(ctx, key, cal)
}

func (s *replayService) vue3dDir() string {
	return title.NewPathResolver(s.repoRoot).MapVue3DDir(s.titleSlug)
}

// freshVue3DImage rend le nom du fichier de l'image « Vue 3D » d'une clé de fond quand elle est servable : calage
// copié lisible, de version connue, au calage du fond, image présente. Vide sinon ; un contenu qui manque à la règle est
// journalisé, une absence franche ne l'est qu'au niveau debug.
func (s *replayService) freshVue3DImage(ctx context.Context, key string, fond calageDeFond) string {
	chemin := filepath.Join(s.vue3dDir(), key+suffixeCalageVue3D)
	blob, err := os.ReadFile(chemin) //nolint:gosec // fichier rangé par ce service, clé validée par cleDeFondSure
	if errors.Is(err, os.ErrNotExist) {
		slog.DebugContext(ctx, "rejeu 2D : pas d'image Vue 3D pour cette clé", "cle", key, "titleSlug", s.titleSlug)
		return ""
	}
	var rec calageVue3D
	if err == nil {
		err = json.Unmarshal(blob, &rec)
	}
	if err != nil {
		slog.WarnContext(ctx, "rejeu 2D : calage de l'image Vue 3D illisible, image tenue pour absente",
			"err", err, "cle", key, "path", chemin, "titleSlug", s.titleSlug)
		return ""
	}
	if rec.SchemaVersion != versionSchemaVue3D || !nomImageVue3DSur(key, rec.Image) {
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

// nomImageVue3DSur dit si `nom`, lu dans un fichier, est le nom d'une image « Vue 3D » de la clé : `<cle>` suivi d'une
// extension de la liste blanche, sans séparateur. Le fichier se remplace : le nom n'est jamais cru sur parole.
func nomImageVue3DSur(key, nom string) bool {
	if nom == "" || filepath.Base(nom) != nom || strings.ContainsAny(nom, `/\`) {
		return false
	}
	ext := filepath.Ext(nom)
	for _, e := range extensionsVue3D {
		if ext == e {
			return nom == key+e
		}
	}
	return false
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
	rec, err := json.Marshal(calageVue3D{SchemaVersion: versionSchemaVue3D, Image: nom, Calibration: fond})
	if err != nil {
		return err
	}
	if err := ecrisAtomiquement(ctx, filepath.Join(dir, key+suffixeCalageVue3D), rec); err != nil {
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
