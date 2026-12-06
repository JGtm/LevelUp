package highlights

// params.go — LA TABLE NOMMÉE DES POIDS ET DES SEUILS. Aucune autre constante numérique ne décide d'un
// moment : tout ce que le détecteur compare ou additionne se lit ici, et `params_test.go` la fige.

// Revision est la révision du détecteur : elle se range en tête de chaque fichier de temps forts, et
// un fichier d'une autre révision se recalcule. Elle monte à chaque changement d'une valeur de
// [DefaultParams], d'une règle de ce paquet ou d'une table de classes de l'appelant. La montée est
// imposée aux paramètres par l'empreinte de `TestRevisionTientLesParametres`.
const Revision = 4

// Weights : ce que chaque signal ajoute à la note d'un moment. Deux signaux s'additionnent. Les
// valeurs rangent les signaux en quatre paliers (clutch ; série, geste, tir à 50 m ; objectif, fin de
// temps, fin serrée ; tir à 30 m, précision) ; les écarts de valeur n'ont pas d'autre sens que cet ordre.
type Weights struct {
	// Clutch : un acte qui égalise, prend l'avantage ou marque le point de la victoire dans la dernière
	// minute d'une partie serrée.
	Clutch float64
	// SeriesBase : une série de deux éliminations ; chaque élimination de plus ajoute SeriesPerExtraKill,
	// jusqu'à SeriesMaxExtraKills éliminations en plus.
	SeriesBase          float64
	SeriesPerExtraKill  float64
	SeriesMaxExtraKills int
	// Gesture : médaille de style ou d'adresse, hors réactions.
	Gesture float64
	// LongShot50 : élimination à LongShotFarM ou plus.
	LongShot50 float64
	// ObjectiveGesture : médaille de mode (porteur de drapeau arrêté, etc.).
	ObjectiveGesture float64
	// EndOfTime : acte d'objectif ou acte qui marque dans la dernière minute du temps réglementaire, ou en
	// prolongation.
	EndOfTime float64
	// TightFinish : acte qui marque dans la dernière minute d'une partie serrée, sans être un clutch.
	TightFinish float64
	// LongShot30 : élimination à LongShotM ou plus (moins de LongShotFarM).
	LongShot30 float64
	// Precision : élimination à l'arme de précision, ou médaille de tir précis.
	Precision float64
	// ShieldZeroCombo : bouclier à zéro à une élimination, quand le moment porte une série ou un acte
	// d'objectif qui sécurise ou marque. Jamais seul.
	ShieldZeroCombo float64
	// TightGap : écart très serré au moment du coup ; départage deux moments proches, n'en crée aucun.
	TightGap float64
	// MergeBonus : ajouté à la note la plus haute de deux moments fusionnés, à chaque fusion.
	MergeBonus float64
}

// Params est la table complète du détecteur.
type Params struct {
	Weights Weights

	// MaxMoments : plafond de moments par joueur et par match. Aucun remplissage en dessous.
	MaxMoments int
	// MinSpacingS : deux moments d'un joueur dont les débuts sont plus proches que cet écart, ou dont les
	// fenêtres se chevauchent, sont FUSIONNÉS en un seul (début du premier, fin du dernier, signaux réunis,
	// note la plus haute plus Weights.MergeBonus), tant que le moment fusionné dure au plus MaxMergedS.
	MinSpacingS float64
	// MaxMergedS : durée maximale, en secondes, d'un moment issu d'une fusion ; au-delà, la coupure est gardée
	// et les deux moments restent séparés.
	MaxMergedS float64

	// LongShotM et LongShotFarM : seuils de distance, en mètres (analysis/gameunits).
	LongShotM    float64
	LongShotFarM float64

	// GapBaseS : écart maximal entre deux actes d'un même enchaînement ; GapMaxS son plafond quand la
	// valeur de l'acte précédent le rallonge de GapExtendHigh (valeur >= ActValueHigh) ou GapExtendMid
	// (valeur >= ActValueMid).
	GapBaseS      float64
	GapMaxS       float64
	GapExtendHigh float64
	GapExtendMid  float64
	ActValueHigh  int
	ActValueMid   int

	// Valeur d'un acte, qui ne sert qu'à rallonger l'écart du regroupement.
	ActValues ActValues

	// PreMarginS et PostMarginS : marge avant le premier acte et après le dernier, en secondes.
	PreMarginS  float64
	PostMarginS float64
	// MedalBeforeS et MedalAfterS : une médaille appartient à l'enchaînement si elle tombe de MedalBeforeS
	// avant son premier acte à MedalAfterS après son dernier.
	MedalBeforeS float64
	MedalAfterS  float64
	// WeaponWindowS : l'arme d'une élimination est celle du dernier tir de l'auteur sur la victime dans
	// cette fenêtre qui la précède.
	WeaponWindowS float64

	// KillerPointMaxAgeFrames : au-delà, la dernière position connue d'un joueur n'est plus lue.
	KillerPointMaxAgeFrames int
	// KillerTrackToleranceFrames et VictimTrackToleranceFrames : tolérance d'appartenance d'une image à
	// une vie.
	KillerTrackToleranceFrames int
	VictimTrackToleranceFrames int

	// ShieldZero : bouclier au plus égal à cette fraction = à zéro (un surbouclier, au-dessus de 1, n'y est
	// donc jamais). LowHealth : la santé sous laquelle un bouclier à zéro vaut plus au regroupement.
	ShieldZero float64
	LowHealth  float64

	// EndWindowS : un acte compte dans la fin de partie s'il tombe à cette durée ou moins de la fin du match
	// (mesurée depuis l'acte plus sa marge d'après).
	EndWindowS float64
	// EndOfTimeWindowS : durée avant la fin du temps réglementaire (horloge à zéro) à partir de laquelle un
	// acte compte dans la fin de temps ; la prolongation en fait partie.
	EndOfTimeWindowS float64
	// RegulationEndLeftS : l'horloge a atteint zéro quand son temps restant tombe à cette valeur ou moins.
	RegulationEndLeftS float64
	// RoundResetJumpS : un saut de l'horloge vers le haut de plus que cette valeur ouvre une manche (ou la
	// prolongation) : aucun enchaînement ne la traverse.
	RoundResetJumpS float64
	// ScoreAfterS : un acte marque si le score de son camp monte dans cette durée après lui.
	ScoreAfterS float64
	// TightFinishGapRatio : écart maximal, en part de l'objectif de score, d'une partie serrée (clutch et
	// fin serrée). TightGapRatio : écart d'un « écart très serré » (2 points sur 50).
	TightFinishGapRatio float64
	TightGapRatio       float64
}

// ActValues : la valeur d'un acte pour le regroupement (reprise du détecteur de mesure du 2026-11-30,
// elle-même tirée du principe de csstat : un acte de valeur rallonge le délai toléré vers le suivant).
type ActValues struct {
	Kill           int
	Headshot       int
	LongShotFar    int
	LongShotFarter int
	LongShot       int
	LowShield      int
	LowShieldHP    int
	FlagCapture    int
	FlagReturn     int
	CarrierKill    int
	FlagSteal      int
	ZoneTake       int
	ZoneSecure     int
	VehicleDestroy int
	VehicleHijack  int
	// FarterM : distance à partir de laquelle un tir vaut LongShotFarter.
	FarterM float64
}

// DefaultParams rend la table du détecteur. Chaque valeur dit d'où elle vient.
func DefaultParams() Params {
	return Params{
		Weights: Weights{
			Clutch:              100,
			SeriesBase:          50,
			SeriesPerExtraKill:  15,
			SeriesMaxExtraKills: 3,
			Gesture:             50,
			LongShot50:          50,
			ObjectiveGesture:    30,
			EndOfTime:           30,
			TightFinish:         30,
			LongShot30:          20,
			Precision:           20,
			ShieldZeroCombo:     10,
			TightGap:            5,
			MergeBonus:          5,
		},
		MaxMoments:  5,  // plafond de moments par match retenu avec le user
		MinSpacingS: 12, // écart entre deux débuts de moment au-dessous duquel ils fusionnent
		MaxMergedS:  20, // durée maximale d un moment fusionné (borne des clips)

		LongShotM:    30, // seuil « tir à 30 m ou plus » (proposition tir à 30 m)
		LongShotFarM: 50, // seuil « tir à 50 m ou plus » (proposition tir lointain)

		GapBaseS:      6,    // écart de base entre deux éliminations d'une série
		GapMaxS:       12,   // plafond de l'écart rallongé
		GapExtendHigh: 1.5,  // acte de valeur >= ActValueHigh : écart x 1,5
		GapExtendMid:  1.25, // acte de valeur >= ActValueMid : écart x 1,25
		ActValueHigh:  50,
		ActValueMid:   30,

		ActValues: ActValues{
			Kill: 10, Headshot: 3, LongShotFar: 15, LongShotFarter: 22, LongShot: 8, LowShield: 4, LowShieldHP: 10,
			FlagCapture: 40, FlagReturn: 12, CarrierKill: 15, FlagSteal: 6, ZoneTake: 5, ZoneSecure: 8,
			VehicleDestroy: 12, VehicleHijack: 8, FarterM: 60,
		},

		PreMarginS:    3,
		PostMarginS:   2,
		MedalBeforeS:  1,
		MedalAfterS:   2,
		WeaponWindowS: 2,

		KillerPointMaxAgeFrames:    60,
		KillerTrackToleranceFrames: 3,
		VictimTrackToleranceFrames: 6,

		ShieldZero: 0.02,
		LowHealth:  0.5,

		EndWindowS:         60,
		EndOfTimeWindowS:   60,
		RegulationEndLeftS: 0.5,
		RoundResetJumpS:    1,
		ScoreAfterS:        0.5,

		TightFinishGapRatio: 0.10, // « écart de 10 % ou moins » de l'objectif
		TightGapRatio:       0.04, // « 2 points ou moins sur 50 »
	}
}
