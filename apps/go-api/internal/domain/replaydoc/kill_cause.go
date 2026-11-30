package replaydoc

// kill_cause.go — LA CAUSE D'UN FRAG, SERVIE AU BUREAU POUR LA SCENE 3D.

// KillCause est la cause d'un frag : la nature de la source du dégât fatal et son modificateur, lus dans
// l'état mort de la victime par le décodage de la source de dégât du film.
//
// L'instant est celui du fil des éliminations (`FeedMs`) ; le couple (`Killer`, `FeedMs`) rejoint la ligne
// du fil. `Victim` est absent pour une victime sans xuid (un bot). Seul un tueur qui a une piste publiée a
// une cause.
//
// RANGÉE À PART du document de rejeu (un fichier par match, cf. `title.PathResolver.KillCausesPath`) et
// ajoutée au document servi au bureau seulement : l'artefact n'en porte rien.
type KillCause struct {
	// FeedMs : l'instant du frag sur l'horloge du fil des éliminations, en millisecondes.
	FeedMs int `json:"feedMs"`
	// Killer : le xuid du joueur crédité ; Victim : celui de la victime, absent pour un bot.
	Killer string `json:"killer"`
	Victim string `json:"victim,omitempty"`
	// Class : la nature de la source, identifiant stable (`weapon`, `melee`, `grenade`, `vehicle`,
	// `explosive`, `environment`, `unknown`).
	Class string `json:"class"`
	// Category : le modificateur de dégât sous son nom du moteur (`Headshot`, `SilentMelee`...), absent
	// quand il vaut `None`.
	Category string `json:"category,omitempty"`
}
