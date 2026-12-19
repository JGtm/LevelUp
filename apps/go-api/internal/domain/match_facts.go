package domain

// match_facts.go — CE QUE LA BASE SAIT D'UN MATCH ET QUE LE FILM NE DIT PAS.
//
// POURQUOI CE TYPE VIT DANS `domain` ET NON DANS `port`. Il a d'abord été écrit à côté de
// `ReplayFactsRepo`, l'interface qui le lit — un placement naturel tant qu'il ne servait qu'à
// traverser cette porte. Il en sort désormais par une SECONDE : `BuildQueuePayload` le
// transporte jusqu'à l'ouvrier distant, qui n'a aucune base pour le résoudre lui-même.
//
// Et `domain` n'importe JAMAIS `port` (c'est `port` qui importe `domain`) : le laisser dans
// `port` rendrait la file de construction impossible à typer sans cycle d'import. Le type est
// de toute façon un fait de DOMAINE — ce qui est vrai d'un match — pas un contrat de port.
// `port.MatchFacts` reste disponible en ALIAS, si bien qu'aucun appelant n'a changé.

// MatchPlayerFact est la ligne de match d'un joueur, telle que le constructeur d'artefact de
// rejeu en a besoin.
//
// LE TRIPLET EST UNE CLÉ, pas une statistique d'affichage : (frags, morts, assistances) est ce
// qui apparie le slot d'entité du film au xuid, et rien d'autre ne le fait — le slot d'entité
// et le slot de biped sont deux espaces différents (cf. objectives/slotidentity.go).
type MatchPlayerFact struct {
	// XUID en décimal, même forme que la base et que le rejeu.
	XUID string `json:"xuid"`
	// Kills, Deaths, Assists : le triplet d'appariement.
	Kills   int `json:"kills"`
	Deaths  int `json:"deaths"`
	Assists int `json:"assists"`
	// TeamID est le camp du joueur ; -1 quand la base ne le porte pas. Sert à rattacher les
	// slots d'entité d'équipe aux camps quand les scores du registre sont à égalité.
	TeamID int `json:"teamId"`
	// Participation (API PlayerParticipationInfo, lot sièges 2026-09-02) : QUI a rejoint ou
	// quitté EN COURS de partie, et QUAND — en millisecondes depuis le début CANONIQUE du
	// match (le même axe que le fil des morts, donc calable sur l'horloge du film par le
	// pont). C'est la source des FERMETURES PAR RELAIS : un remplaçant (bot `bid(N.0)`)
	// hérite des vies anonymes qui suivent son arrivée. Nil = colonnes absentes (matchs
	// anciens) — aucune fermeture par relais, jamais une devinette.
	JoinedInProgress bool   `json:"joinedInProgress,omitempty"`
	JoinMatchMS      *int64 `json:"joinMatchMs,omitempty"`
	LeaveMatchMS     *int64 `json:"leaveMatchMs,omitempty"`
	// LeftInProgress et PresentAtCompletion : la presence du participant a la FIN du match, telle que
	// l API la declare. TRI-ETAT : nil = colonne NULL (matchs anciens), ni « present » ni « parti ».
	// Elles decident si la derniere vie d un joueur reste affichee jusqu au bout du film
	// (replay.Participant).
	LeftInProgress      *bool `json:"leftInProgress,omitempty"`
	PresentAtCompletion *bool `json:"presentAtCompletion,omitempty"`
	// DeathsDeclared dit que `match_participants.deaths` est non NULL : `Deaths` vaut zero quand
	// la colonne est NULL, et ce zero n affirme rien.
	DeathsDeclared bool `json:"deathsDeclared,omitempty"`
}

// MatchFacts est CE QUE LA BASE SAIT DU MATCH ET QUE LE FILM NE DIT PAS.
//
// POURQUOI CE TYPE EXISTE. `replaybuild` et `games/halo_infinite/film/replay` n'ouvrent AUCUNE base — c'est leur
// contrat, et il est ce qui rend le constructeur d'artefact utilisable hors ligne. Les deux ponts
// qui manquent au film (l'identité des joueurs et celle des camps) arrivent donc en ENTRÉE, par
// ce type, résolue par l'appelant là où il sait le faire.
//
// Sa forme vide est LÉGITIME : un appelant sans base (le CLI unitaire) construit un artefact
// valide, seulement sans compteurs de joueur ni actions d'objectif. La dégradation est
// journalisée, jamais avalée.
//
// CE QUE COÛTE SON ABSENCE, MESURÉ (témoin 7344d24f, Strongholds, 2026-08-24) : actions
// d'objectif 246 -> 0, zones du mode 3 -> 0, joueurs de la courbe de score 8 -> 0, identité des
// camps `b` -> `unresolved`, points 1706 -> 612. Le film, lui, ne perd rien : trajectoires, tirs,
// grenades et roster sont identiques, et la vie des drapeaux traverse intacte (témoin 530820e5 :
// 30 portages, 3 captures, 41 vies d'objet des deux côtés). La dette porte sur ce que la BASE
// sait, jamais sur ce que le film sait.
type MatchFacts struct {
	// Players sont les lignes de match (`match_participants`).
	Players []MatchPlayerFact `json:"players,omitempty"`
	// TeamScores porte `team_0_score` / `team_1_score` du registre. Nil = absents.
	TeamScores *[2]int `json:"teamScores,omitempty"`
	// GameVariantName est le nom de variante du match : il donne la FAMILLE d'objectif
	// (`objectives.ObjectiveTypeOf`), sans laquelle aucune action ne peut être nommée.
	GameVariantName string `json:"gameVariantName,omitempty"`
	// PairName est le nom d appariement ENTIER du match (`match_registry.pair_name`, blanchi) : la regle
	// des departs aleatoires (`RegulationSet.HasRandomStarts`) le lit en entier, pas la variante.
	PairName string `json:"pairName,omitempty"`
	// MapID est l'asset UGC de la carte (`match_registry.map_id`) : la SEULE clé qui joint le
	// match au catalogue versionné d'objectifs de carte, d'où sortent les socles de drapeau
	// ET les zones du mode (KOTH / Strongholds).
	//
	// PAS LE MODULE, PAS LE NOM PUBLIC, et c'est une mesure : dans `map_objectives.json`,
	// `public_name` est vide sur la quasi-totalité des entrées, et le module n'y porte pas le
	// même nom que dans le catalogue de bornes (`ridgeline` contre `cliffhanger_ridgeline`).
	// Joindre sur l'un ou l'autre ne trouve rien, SILENCIEUSEMENT. C'est déjà par map_id que le
	// service sert le calque statique des objectifs.
	//
	// Vide = artefact sans socles du catalogue NI zones : le calque du drapeau lit alors la base et
	// le camp de chaque drapeau dans le film (`replay/flag_film_bases.go`), et ne publie les
	// portages sans équipe propriétaire ni état `home` que s'il n'en lit aucune.
	MapID string `json:"mapId,omitempty"`
}

// Empty dit qu'aucun fait n'a été fourni — l'appelant n'avait pas de base, ou le match n'est pas
// au registre.
func (f MatchFacts) Empty() bool {
	return len(f.Players) == 0 && f.TeamScores == nil && f.GameVariantName == "" && f.PairName == "" && f.MapID == ""
}
