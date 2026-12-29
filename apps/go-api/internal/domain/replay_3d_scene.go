package domain

// replay_3d_scene.go — ce que la scène 3D rend à l'orchestration, sans type de la scène : l'état d'une
// construction, la place occupée par le dossier des fichiers 3D et le match à lui enregistrer.

// Replay3DBuildStatus est l'état d'une construction dans la scène. `State` prend les valeurs
// Replay3DBuild* (absent, queued, building, ready, outdated, failed, unavailable) ; `Error` est le texte
// anglais de la scène, qui se journalise et ne s'affiche jamais. `Err` est la cause typée d'un échec quand la
// scène en donne une ([ErrReplay3DGameNotFound], [ErrReplay3DGameDownloading]) : elle fixe le texte affiché, sans lire `Error`.
type Replay3DBuildStatus struct {
	State    string
	Progress float64
	Error    string
	Err      error
}

// Replay3DUsage est la place occupée par le dossier des fichiers 3D, en octets.
type Replay3DUsage struct {
	// Libraries : les bibliothèques communes, jamais supprimées.
	Libraries int64
	// Maps : une entrée par carte construite ou portant un match enregistré.
	Maps []Replay3DMapUsage
	// Other : tout le reste du dossier.
	Other int64
}

// Replay3DMapUsage est la part d'une carte : ses fichiers, les calques de ses matchs enregistrés et leurs copies.
type Replay3DMapUsage struct {
	MapKey string
	Bytes  int64
	// MapBytes : les fichiers de la carte elle-même (maillage et index de rayons). Zéro quand elle a été retirée.
	MapBytes int64
	// LayerBytes : les calques d'objets des matchs de la carte, copies communes comprises (compris dans Bytes). Zéro
	// quand aucun match de la carte n'a de rejeu 3D construit.
	LayerBytes int64
	// MatchIDs : les matchs ENREGISTRÉS auprès de la scène sur cette carte, qu'ils aient ou non des fichiers construits.
	MatchIDs []string
}

// Replay3DMatch est un match à enregistrer auprès de la scène.
type Replay3DMatch struct {
	ID       string
	MapName  string
	ModeName string
	// Chunk0 : le premier morceau du film, décompressé.
	Chunk0 []byte
}
