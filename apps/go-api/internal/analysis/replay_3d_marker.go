package analysis

// Replay3DMarkerInput regroupe les faits d'un match pour [ReplayOpensIn3D].
type Replay3DMarkerInput struct {
	// Has2D : l'artefact de rejeu 2D du match existe.
	Has2D bool
	// SceneActive : la scène 3D est ouverte, c'est-à-dire l'application de bureau avec le réglage « Rejeu 3D »
	// actif. Faux hors bureau (serveur hébergé, démonstration) et tant que le réglage est inactif.
	SceneActive bool
	// MapRecognised : la scène a enregistré le match, donc reconnu sa carte (index de la préparation 3D). Reste
	// vrai quand le plafond du cache a retiré les fichiers de la carte : le rejeu se regénère à l'ouverture. Faux
	// pour un match ancien jamais passé par la file.
	MapRecognised bool
	// DefinitivelyFailed : la préparation Standard du match a échoué sans réessai possible : le repère
	// annoncerait une 3D qui n'ouvre pas.
	DefinitivelyFailed bool
}

// ReplayOpensIn3D dit si un match porte le repère « rejeu 3D » : il s'ouvre en 3D, carte reconnue. Règle UNIQUE du
// repère et du filtre « Avec rejeu 3D » des listes (`has_replay_3d`), appelée par le seul
// `port.Replay3DAvailability.OpensIn3D` : garde-rail `archlint/replay_3d_marker_rule_test.go`.
func ReplayOpensIn3D(in Replay3DMarkerInput) bool {
	return in.Has2D && in.SceneActive && in.MapRecognised && !in.DefinitivelyFailed
}
