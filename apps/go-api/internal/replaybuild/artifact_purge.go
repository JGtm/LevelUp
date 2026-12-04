package replaybuild

// artifact_purge.go — RETIRER LES FICHIERS DE REJEU D'UN MATCH, et eux seuls.
//
// Un match a, sur disque, six fichiers de rejeu : l'artefact (`<short8>.json.gz`), sa marque de
// dérivation (`<short8>.derived.json`), son en-tête (`<short8>.meta`, artifact_meta.go), le sidecar de
// raster tactique (`rasters/<short8>.json.gz`), le fichier des causes des frags
// (`killcauses/<short8>.json.gz`, kill_causes.go) et son fichier de temps forts (`highlights/<short8>.json.gz`).
// Le `rasters/<short8>.json` brut d'une version ancienne et le `<short8>.json` brut de l'artefact d'une
// version ancienne, jamais lus, partent avec eux ; un retrait de ce dernier en échec est journalisé et ne
// fait pas échouer la purge (cf. retirerBrutAncien).
// Le film (`film_chunks/`, `film_manifests/`) et les faits persistés (`film_facts/`) ne sont PAS
// des fichiers de rejeu : ils ne sont jamais touchés ici (le film expire côté serveur Halo,
// l'archive est irremplaçable).
//
// Premier appelant : `levelup backfill-replay --purge-non-geres`, qui retire les artefacts déjà
// cuits d'un mode que le rejeu ne gère pas ([ErrModeNonGere]).

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	titlePkg "levelup/go-api/internal/domain/title"
)

// PurgeMatchFiles retire les fichiers de rejeu d'UN match et rend les chemins qui existaient
// (supprimés, ou qui l'auraient été si `dryRun`). Un fichier absent n'est pas une erreur ; la
// première suppression en échec arrête le match et remonte l'erreur nommée, SAUF celle du fichier brut
// d'une version ancienne, qui est journalisée et laisse la purge se poursuivre.
func PurgeMatchFiles(ctx context.Context, pr *titlePkg.PathResolver, titleSlug, matchID string, dryRun bool) ([]string, error) {
	artefact := pr.ReplayArtifactPath(titleSlug, matchID)
	brut := titlePkg.ReplayArtifactLegacyOf(artefact)
	candidats := []string{artefact, DerivationsMarkPath(artefact), MetaPath(artefact),
		pr.TacticalRasterPath(titleSlug, matchID), pr.TacticalRasterLegacyPath(titleSlug, matchID),
		pr.KillCausesPath(titleSlug, matchID), pr.HighlightsPath(titleSlug, matchID), brut}
	var touches []string
	for _, path := range candidats {
		existait, err := purgerFichier(path, dryRun)
		if err != nil && path == brut {
			// Le brut n'est jamais lu : son échec se dit, il n'arrête pas la purge.
			slog.WarnContext(ctx, "purge du rejeu : fichier brut d'une version ancienne non retiré",
				"path", path, "err", err)
			continue
		}
		if err != nil {
			return touches, fmt.Errorf("purge du rejeu %s : %w", path, err)
		}
		if existait {
			touches = append(touches, path)
		}
	}
	return touches, nil
}

// retirerFichier supprime un fichier ; variable pour qu'un test provoque l'échec d'un retrait (qu'un système de
// fichiers ne fait pas échouer de la même façon partout).
var retirerFichier = os.Remove

// purgerFichier supprime `path` (sauf `dryRun`) et dit s'il existait. Un fichier absent et un dossier ne sont pas touchés.
func purgerFichier(path string, dryRun bool) (existait bool, err error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.IsDir() {
		return false, nil
	}
	if !dryRun {
		if err := retirerFichier(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return true, nil
}
