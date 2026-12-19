package title

// registry_highlights.go — LE CHEMIN DES TEMPS FORTS D'UN MATCH.

import "path/filepath"

// SousDossierHighlights est le segment de chemin des fichiers de temps forts (les moments que le détecteur
// repère dans le rejeu d'un match), SOUS le dossier des artefacts d'un titre :
// data/cache/replays/halo_infinite/highlights/.
//
// EN SOUS-DOSSIER, pour la raison des rasters ([SousDossierRasters]) : un fichier `{short8}.json.gz` posé à
// plat serait lu comme l'artefact d'un match inexistant par les listages du dossier d'artefacts
// ([IsReplayArtifactFile]) et supprimé comme un artefact indatable par la purge récurrente. Le sous-dossier
// est sauté par ces parcours (ils ne comptent que les fichiers de premier niveau).
//
// EXPORTÉ parce que la purge récurrente ne tient que le dossier d'artefacts, jamais un PathResolver : elle
// appelle [HighlightsFileIn].
const SousDossierHighlights = "highlights"

// HighlightsPath retourne le chemin du fichier de temps forts d'un match.
// Ex: data/cache/replays/halo_infinite/highlights/000d5950.json.gz
//
// MÊME CLÉ QUE L'ARTEFACT : la forme COURTE (cf. FilmShortMatchID), donc le match_id complet et sa forme
// courte donnent le MÊME chemin.
func (p *PathResolver) HighlightsPath(titleSlug, matchID string) string {
	return HighlightsFileIn(p.ReplayArtifactsDir(titleSlug), FilmShortMatchID(matchID))
}

// HighlightsFileIn rend le chemin du fichier de temps forts de la forme courte `short` sous le dossier
// d'artefacts `artifactsDir`. Seule construction de ce chemin : [PathResolver.HighlightsPath] la porte, la
// purge récurrente, qui ne tient que le dossier, l'appelle directement.
func HighlightsFileIn(artifactsDir, short string) string {
	return filepath.Join(artifactsDir, SousDossierHighlights, short+ReplaySidecarExt)
}

// HighlightsCalibrationTablePath retourne le chemin de la TABLE DE CORRESPONDANCE du calibrage des temps forts : les clés
// anonymes de la vérité terrain du détecteur (`M08`, `J01`) face aux vrais matchs et joueurs (ADR 0052, D-21).
// Ex: data/titles/halo_infinite/highlights_calibration/correspondance.json
//
// LOCALE : sous data/, jamais versionnée (le dépôt est public). La perdre rend illisibles les clés déjà versées ; elle se
// sauvegarde avec le reste de data/titles.
func (p *PathResolver) HighlightsCalibrationTablePath(titleSlug string) string {
	return filepath.Join(p.TitleDataDir(titleSlug), "highlights_calibration", "correspondance.json")
}
