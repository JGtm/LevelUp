package highlights

import "levelup/go-api/internal/analysis/leadshare"

// types.go — L'ENTRÉE ET LA SORTIE DU DÉTECTEUR. L'entrée est celle que l'appelant tire de son
// document : des images (`T`, au pas FrameMs), des identités de joueur en xuid décimal, des classes
// de médaille et d'action d'objectif à la place de leurs noms du jeu.

// MedalFlags classe une médaille pour le détecteur. Les classes ne s'excluent pas : une médaille de
// tir précis est aussi une médaille d'adresse.
type MedalFlags uint8

const (
	// MedalGesture : médaille de style ou d'adresse, hors réactions.
	MedalGesture MedalFlags = 1 << iota
	// MedalPrecision : médaille de tir précis.
	MedalPrecision
	// MedalObjective : médaille de mode (porteur de drapeau arrêté, etc.).
	MedalObjective
	// MedalSeries : médaille de multi-élimination ; la série la porte déjà, elle ne fait rien de plus.
	MedalSeries
)

// ObjectiveKind classe une action de score d'objectif d'un joueur.
type ObjectiveKind uint8

const (
	// ObjectiveNone : l'action de score n'est pas un acte d'objectif.
	ObjectiveNone ObjectiveKind = iota
	ObjectiveFlagCapture
	ObjectiveFlagReturn
	ObjectiveCarrierKill
	ObjectiveFlagSteal
	ObjectiveZoneTake
	ObjectiveZoneSecure
	ObjectiveVehicleDestroy
	ObjectiveVehicleHijack
)

// Input est le match tel que le détecteur le lit.
type Input struct {
	// FrameMs : durée d'une image du document, en millisecondes (0 ou moins : 33).
	FrameMs int
	// ClockOffsetMs : l'écart entre l'axe des images et l'horloge du match (originMs − t0FilmMs).
	ClockOffsetMs int64
	// Roster : les joueurs du film ; seuls ceux qui portent un xuid reçoivent des moments.
	Roster []Participant
	// Tracks : une entrée par vie d'un joueur.
	Tracks       []Track
	Eliminations []Elimination
	Medals       []Medal
	// Damage et Hits : les tirs touchés, pour lire l'arme d'une élimination.
	Damage []Damage
	Hits   []Hit
	// Vitals : bouclier et santé par slot, à chaque changement.
	Vitals       []Vital
	ScoreActions []ScoreAction
	// TeamScores : le score cumulé de chaque camp, par paliers.
	TeamScores []TeamScore
	// TargetScore : le score qui finit le match (0 : le plus haut score final).
	TargetScore int
	// Clock : l'horloge de manche du film, par échantillons.
	Clock []ClockSample
	// KillsScore : une élimination fait monter le score de son camp (faux en modes à zones, où le score
	// vient du contrôle).
	KillsScore bool
	// PrecisionWeapons : les identifiants d'arme dont le rôle est la précision (sniper). Une arme absente
	// de la table n'est pas de précision.
	PrecisionWeapons map[string]bool
}

// Participant est un joueur du roster du film.
type Participant struct {
	XUID string
	// Team : le camp écrit par le film ; nil = inconnu.
	Team *int
	// Presence : les intervalles d'images pendant lesquels il tient sa place ; vide = non renseigné.
	Presence []Interval
}

// Interval est un intervalle d'images, bornes incluses.
type Interval struct{ From, To int }

// Track est une vie d'un joueur : ses positions, avec bouclier et santé quand le document les porte.
type Track struct {
	Slot       uint32
	Team       int
	XUID       string
	Start, End int
	Points     []Point
}

// Point est une position à l'image T ; Sh et Hp sont des fractions (1 = plein), nil = non lu à cette image.
type Point struct {
	T       int
	X, Y, Z float32
	Sh, Hp  *float32
}

// Elimination : l'image où le compteur d'éliminations de Killer monte ; Victim est vide quand le film
// ne nomme pas la victime.
type Elimination struct {
	T        int
	Killer   string
	Victim   string
	Headshot bool
}

// Medal est une médaille gagnée, déjà classée.
type Medal struct {
	T     int
	XUID  string
	Flags MedalFlags
}

// Damage : un tir touché, lu par les slots de l'auteur et de la cible.
type Damage struct {
	T        int
	By, Slot uint32
	Weapon   string
}

// Hit : un tir touché, lu par les xuid de l'auteur et de la cible.
type Hit struct {
	T       int
	Shooter string
	Victim  string
	Weapon  string
}

// Vital : bouclier et santé d'un slot à l'image T.
type Vital struct {
	T      int
	Slot   uint32
	Sh, Hp float32
}

// ScoreAction est une action de score d'un joueur, déjà classée ; les actions qui ne sont pas des actes
// d'objectif n'ont pas lieu d'être transmises.
type ScoreAction struct {
	T    int
	XUID string
	Kind ObjectiveKind
}

// TeamScore est le score cumulé d'un camp.
type TeamScore struct {
	Team  int
	Ticks []leadshare.Tick
}

// ClockSample est un échantillon de l'horloge de manche : temps restant et limite, en secondes.
type ClockSample struct {
	T           int
	Left, Limit float64
}

// Kind est la nature dominante d'un moment : celle de son signal le plus fort.
type Kind string

// Les natures de moment.
const (
	KindClutch      Kind = "clutch"
	KindSeries      Kind = "series"
	KindGesture     Kind = "gesture"
	KindLongShot    Kind = "long_shot"
	KindObjective   Kind = "objective"
	KindEndOfTime   Kind = "end_of_time"
	KindTightFinish Kind = "tight_finish"
	KindPrecision   Kind = "precision"
)

// Signal est un fait lu sur un moment. Un moment en porte un ou plusieurs.
type Signal string

// Les signaux d'un moment, dans l'ordre où ils désignent sa nature ([Kind]).
const (
	SignalClutch          Signal = "clutch"
	SignalSeries          Signal = "series"
	SignalGesture         Signal = "gesture"
	SignalLongShotFar     Signal = "long_shot_far"
	SignalObjectiveMedal  Signal = "objective_medal"
	SignalEndOfTime       Signal = "end_of_time"
	SignalTightFinish     Signal = "tight_finish"
	SignalPrecision       Signal = "precision"
	SignalLongShot        Signal = "long_shot"
	SignalShieldZeroCombo Signal = "shield_zero_combo"
	SignalTightGap        Signal = "tight_gap"
)

// Moment est un temps fort d'un joueur. Les balises JSON sont celles du fichier de temps forts d'un match.
type Moment struct {
	// Rank : 1 pour le mieux noté du joueur.
	Rank int  `json:"rank"`
	Kind Kind `json:"kind"`
	// Signals : les signaux portés, par ordre de force décroissante.
	Signals []Signal `json:"signals"`
	Score   float64  `json:"score"`
	// StartMs et EndMs : les bornes sur l'horloge du match, en millisecondes. StartFrame et EndFrame : les
	// mêmes bornes sur l'axe des images du document.
	StartMs    int64 `json:"start_ms"`
	EndMs      int64 `json:"end_ms"`
	StartFrame int   `json:"start_frame"`
	EndFrame   int   `json:"end_frame"`
	// FocusFrame : l'image du premier acte, ce que le moment montre.
	FocusFrame int `json:"focus_frame"`
	// Kills : le nombre d'éliminations de l'enchaînement.
	Kills int `json:"kills"`
}

// PlayerMoments : les moments d'un joueur, du mieux noté au moins bien noté.
type PlayerMoments struct {
	XUID    string   `json:"xuid"`
	Moments []Moment `json:"moments"`
}
