package main

// La cuisson construit un sidecar neuf : l'image « Vue 3D » publiée d'un fond, qu'elle ne produit pas, doit y survivre
// tant qu'elle se superpose encore au fond, et disparaître avec son fichier quand elle ne se superpose plus.

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/mapfondsidecar"
)

// reprendLaVue3D relit le sidecar publié de `chemin` avant que la cuisson ne l'écrase et décide du champ `vue3d` du
// sidecar neuf `meta` : repris tel quel quand le calage copié est celui du fond cuit (l'image ne bouge pas), laissé
// vide sinon. Rend le nom de l'image périmée que la cuisson doit supprimer après avoir écrit le sidecar, ou "" :
// l'image n'est jamais supprimée avant que le sidecar qui ne la nomme plus soit écrit.
func reprendLaVue3D(ctx context.Context, chemin string, meta *mapfondsidecar.MapBackground) (aSupprimer string) {
	ancien, err := mapfondsidecar.Load(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		slog.WarnContext(ctx, "mapfond: ancien sidecar illisible, image Vue 3D eventuelle non reprise", "err", err, "path", chemin)
		return ""
	}
	if ancien.Vue3D == nil {
		return ""
	}
	if ancien.Vue3D.Calibration.EstCelui(meta.Calibration) {
		meta.Vue3D = ancien.Vue3D
		return ""
	}
	slog.InfoContext(ctx, "mapfond: calage change, image Vue 3D perimee retiree du sidecar et du dossier",
		"carte", meta.Module, "image", ancien.Vue3D.Image)
	return mapfondsidecar.NomImageVue3D(meta.Module)
}

// supprimeLaVue3DPerimee supprime du dossier `dir` l'image « Vue 3D » périmée `nom` ; un échec est journalisé, la
// cuisson n'en est pas arrêtée (un fichier `.vue3d.` resté sans sidecar qui le nomme est refusé par le test des fonds
// publiés).
func supprimeLaVue3DPerimee(ctx context.Context, dir, nom string) {
	if nom == "" {
		return
	}
	if err := os.Remove(filepath.Join(dir, nom)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.WarnContext(ctx, "mapfond: image Vue 3D perimee non supprimee", "err", err, "fichier", nom)
	}
}
