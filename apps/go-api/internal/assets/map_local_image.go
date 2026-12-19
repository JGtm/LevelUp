package assets

// map_local_image.go — l'image locale curée d'une carte, source prioritaire de la vignette
// (KindMapThumb) : map_images_registry.local_path désigne un fichier sous static/maps/, livré avec
// le programme. Elle sert la démo et le hors ligne, sans appel à Discovery.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/assets/static"
	"levelup/go-api/internal/platform/duckdb"
)

// MapLocalImageReader rend les octets de l'image locale curée d'une carte. (nil, nil) dit qu'il n'y
// en a pas (carte absente du registre, chemin vide, fichier absent) : l'appelant passe à la source
// distante. Une erreur dit que la lecture a échoué (registre illisible, fichier illisible).
type MapLocalImageReader func(ctx context.Context, titleID, mapID string) ([]byte, error)

const qMapLocalPath = `SELECT local_path FROM map_images_registry WHERE title_id = ? AND map_id = ? AND TRIM(local_path) != '' LIMIT 1`

// NewRegistryMapImageReader construit le lecteur sur le registre d'images de cartes de store et la
// racine des fichiers statiques staticRoot (celle que sert la route /static). Le chemin du registre
// est une URL (/static/maps/{titre}/{nom}.png) : il est ramené sous staticRoot, et un chemin qui en
// sortirait est refusé.
func NewRegistryMapImageReader(store *DuckDBIndexStore, staticRoot string) MapLocalImageReader {
	return func(ctx context.Context, titleID, mapID string) ([]byte, error) {
		urlPath, ok, err := store.QueryString(ctx, qMapLocalPath, titleID, mapID)
		if err != nil {
			if duckdb.IsCatalogError(err) {
				return nil, nil
			}
			return nil, err
		}
		if !ok {
			return nil, nil
		}
		rel, found := strings.CutPrefix(strings.TrimSpace(urlPath), static.MountPoint+"/")
		if !found || !filepath.IsLocal(filepath.FromSlash(rel)) {
			return nil, fmt.Errorf("assets: chemin d'image de carte hors de %s : %q", static.MountPoint, urlPath)
		}
		data, err := os.ReadFile(filepath.Join(staticRoot, filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("assets: lecture de l'image locale de carte : %w", err)
		}
		return data, nil
	}
}
