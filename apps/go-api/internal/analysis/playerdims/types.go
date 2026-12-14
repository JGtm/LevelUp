// Package playerdims calcule le profil d'un joueur par dimensions de jeu, comparé aux autres joueurs
// HUMAINS des mêmes matchs.
//
// Une mesure est une grandeur par match et par joueur (précision, durée de vie, vengeances...). La
// position d'une mesure dit où se situe le joueur parmi les humains du même match qui ont cette mesure :
// pour chaque match, rang en pourcentage (100 = le meilleur, 0 = le dernier, 50 = la médiane), ex aequo au
// rang moyen, mesure « moins est mieux » inversée ; puis moyenne sur les matchs. Une dimension regroupe des
// mesures ; sa position est la moyenne des positions de ses mesures présentes.
//
// Le paquet est pur : aucune lecture, aucune langue, aucun titre. L'appelant lit les observations, filtre
// les mesures que le titre sait produire et traduit les clés en libellés.
package playerdims

import "time"

// DimensionKey est la clé stable d'une dimension.
type DimensionKey string

// Les six dimensions, dans l'ordre qui départage deux dimensions à égalité pour le profil type.
const (
	DimShooting  DimensionKey = "shooting"
	DimSurvival  DimensionKey = "survival"
	DimDuels     DimensionKey = "duels"
	DimTeamplay  DimensionKey = "teamplay"
	DimObjective DimensionKey = "objective"
	DimResources DimensionKey = "resources"
)

// AllDimensions rend les dimensions dans l'ordre de présentation et de départage.
func AllDimensions() []DimensionKey {
	return []DimensionKey{DimShooting, DimSurvival, DimDuels, DimTeamplay, DimObjective, DimResources}
}

// Unit est l'unité d'affichage d'une mesure ; la valeur reste brute (une fraction vaut 0..1).
type Unit string

// Unités des mesures.
const (
	UnitFraction Unit = "fraction"
	// UnitRatio : un rapport qui peut dépasser 1 (utilisations par équipement pris) ; jamais écrit en pourcentage.
	UnitRatio   Unit = "ratio"
	UnitCount   Unit = "count"
	UnitSeconds Unit = "seconds"
	UnitMeters  Unit = "meters"
	// UnitGameUnits : distance lue dans les positions du film, en unités du jeu (une unité = 3,048 m) ; le
	// lecteur la convertit en mètres à l'affichage.
	UnitGameUnits Unit = "game_units"
	UnitDamage    Unit = "damage"
)

// Source dit d'où vient une mesure : la feuille de match (tous les matchs) ou le film (matchs lus).
type Source string

// Sources des mesures.
const (
	SourceAll  Source = "all"
	SourceFilm Source = "film"
)

// Constantes de calcul.
const (
	// MinMatchesPerMeasure : en dessous, une mesure n'a pas de position et n'entre ni dans une dimension ni
	// dans les points forts ou à travailler.
	MinMatchesPerMeasure = 20
	// MinPopulation : nombre minimal de joueurs humains ayant la mesure dans un match pour que ce match
	// donne un rang (un joueur seul n'est comparé à personne).
	MinPopulation = 2
	// StrengthThreshold et WeaknessThreshold : positions à partir desquelles une mesure est un point fort
	// (>=) ou à travailler (<=).
	StrengthThreshold = 65.0
	WeaknessThreshold = 35.0
	// TrendThreshold : écart de position avec la fenêtre précédente (>=, en valeur absolue) qui fait une
	// mesure « en progression » ou « en baisse ».
	TrendThreshold = 10.0
	// MaxHighlightsPerSide : nombre maximal de points forts, et de points à travailler.
	MaxHighlightsPerSide = 3
	// MedianPosition : position d'un joueur médian ; distance de référence du classement des points.
	MedianPosition = 50.0
	// MinMatchesForProfile : en dessous, le profil est « en construction ».
	MinMatchesForProfile = 30
	// WidenedMatchCount : nombre de derniers matchs lus quand la fenêtre en contient moins que
	// MinMatchesForProfile.
	WidenedMatchCount = 50
	// MaxLookbackMonths : les mesures du film ne remontent pas au-delà.
	MaxLookbackMonths = 12
)

// MeasureDef décrit une mesure du catalogue.
type MeasureDef struct {
	Key            string
	Dimension      DimensionKey
	HigherIsBetter bool
	Unit           Unit
	Source         Source
	// Style vrai : la mesure décrit une manière de jouer plutôt qu'un niveau (distance des frags). Elle a
	// sa position parmi les joueurs humains, mais n'entre ni dans la position de sa dimension ni dans les
	// points forts et à travailler : être plus loin ou plus près que les autres n'est ni bon ni mauvais.
	Style bool
	// Guarded vrai : mesure nouvelle, servie seulement si son verdict de validité (validity.go) la garde.
	// Sans verdict, elle est écartée avant tout affichage.
	Guarded bool
}

// Observation est la valeur d'une mesure pour un joueur dans un match. Un match où la mesure n'a pas pu
// être lue n'a pas d'observation : l'absence n'est pas un zéro.
type Observation struct {
	MatchID string
	XUID    string
	Key     string
	Value   float64
}

// MatchRef désigne un match de la fenêtre du joueur.
type MatchRef struct {
	MatchID string
	// StartedAt est l'instant de début canonique, en UTC.
	StartedAt time.Time
	// Kind est la nature du match ; vide quand le stockage ne la dit pas (le match n'appartient alors qu'au
	// périmètre « all »).
	Kind MatchKind
}
