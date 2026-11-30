package title

// registry_kill_causes.go — LE CHEMIN DES CAUSES DES FRAGS D'UN MATCH.
//
// Un fichier à part plutôt qu'une ligne de plus dans `registry.go`, que la baseline gèle au-delà du seuil.

import "path/filepath"

// SousDossierCausesDesFrags est le segment de chemin des fichiers de causes des frags, SOUS le dossier des
// artefacts d'un titre : data/cache/replays/halo_infinite/killcauses/. Un sous-dossier pour la même raison que
// [SousDossierRasters] : les parcours du dossier d'artefacts ne comptent que les fichiers de premier niveau et
// sautent les répertoires.
const SousDossierCausesDesFrags = "killcauses"

// KillCausesPath retourne le chemin du fichier des causes des frags d'un match.
// Ex: data/cache/replays/halo_infinite/killcauses/000d5950.json.gz
//
// MÊME CLÉ QUE L'ARTEFACT : la forme COURTE (cf. FilmShortMatchID). Le fichier est un dérivé du film rangé à
// côté du rejeu, que l'artefact ne contient pas.
func (p *PathResolver) KillCausesPath(titleSlug, matchID string) string {
	return KillCausesFileIn(p.ReplayArtifactsDir(titleSlug), FilmShortMatchID(matchID))
}

// KillCausesFileIn rend le chemin du fichier des causes de la forme courte `short` sous le dossier d'artefacts
// `artifactsDir`. [PathResolver.KillCausesPath] le porte ; le service de rejeu et la purge, qui ne tiennent que
// le dossier, l'appellent directement.
func KillCausesFileIn(artifactsDir, short string) string {
	return filepath.Join(artifactsDir, SousDossierCausesDesFrags, short+ReplaySidecarExt)
}
