package analysis

// Replay3DMarkerInput regroupe les faits d'un match pour [ReplayOpensIn3D].
type Replay3DMarkerInput struct {
	// Has2D : l'artefact de rejeu 2D du match existe.
	Has2D bool
	// SceneActive : la scène 3D est ouverte, c'est-à-dire l'application de bureau avec le réglage « Rejeu 3D »
	// actif. Faux hors bureau (serveur hébergé, démonstration) et tant que le réglage est inactif.
	SceneActive bool
	// StandardReady : la préparation Standard du match est prête et ses fichiers sont encore là, selon l'index de la
	// préparation 3D. Faux pour un match en file, en préparation, en échec (définitif ou réessayable), refusé faute
	// de place, annulé, jamais passé par la file, ou dont les fichiers ont été retirés (plafond du cache, libération).
	StandardReady bool
}

// ReplayOpensIn3D dit si un match porte le repère « rejeu 3D » : son rejeu 2D existe, la scène est ouverte et son
// rejeu 3D est prêt, donc s'ouvre sans préparation. Règle UNIQUE du repère et du filtre « Avec rejeu 3D » des listes
// (`has_replay_3d`), appelée par le seul `port.Replay3DAvailability.OpensIn3D` : garde-rail
// `archlint/replay_3d_marker_rule_test.go`.
func ReplayOpensIn3D(in Replay3DMarkerInput) bool {
	return in.Has2D && in.SceneActive && in.StandardReady
}
