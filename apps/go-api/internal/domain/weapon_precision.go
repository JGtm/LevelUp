package domain

import "time"

// PrecisionHeadState dit ce que le bloc « Précision » sait de la part des têtes d'une ligne.
type PrecisionHeadState string

// États de tête d'une ligne de précision.
const (
	// PrecisionHeadKnown : les têtes sont connues (au moins un match au film lu avec catégories).
	PrecisionHeadKnown PrecisionHeadState = "known"
	// PrecisionHeadUnknown : film incomplet ou sans catégorie de touche ; jamais 0.
	PrecisionHeadUnknown PrecisionHeadState = "unknown"
	// PrecisionHeadNone : arme sans tir à la tête (ou, pour « Toutes armes », aucune touche d'arme à tête).
	PrecisionHeadNone PrecisionHeadState = "no_head"
	// PrecisionHeadUnavailable : le titre ne fournit pas la tête (Halo 5).
	PrecisionHeadUnavailable PrecisionHeadState = "unavailable"
)

// PrecisionDetail dit si le détail par arme du film est servi pour un périmètre.
type PrecisionDetail string

// États du détail par arme.
const (
	// PrecisionDetailAvailable : au moins un match du périmètre a un film lu entièrement.
	PrecisionDetailAvailable PrecisionDetail = "available"
	// PrecisionDetailIncomplete : des lignes existent mais la lecture est insuffisante partout.
	PrecisionDetailIncomplete PrecisionDetail = "incomplete"
	// PrecisionDetailUnread : aucune ligne de précision par arme, film non lu.
	PrecisionDetailUnread PrecisionDetail = "unread"
)

// PrecisionHead porte la part des têtes d'une ligne de précision.
type PrecisionHead struct {
	State    PrecisionHeadState `json:"state"`
	HeadHits int64              `json:"head_hits,omitempty"`
	// BaseHits : touches des armes à tête, sur les seuls matchs aux têtes connues (dénominateur).
	BaseHits float64 `json:"base_hits,omitempty"`
	// Share : HeadHits / BaseHits, 0..1.
	Share *float64 `json:"share,omitempty"`
	// BarShare : part rose de la partie touchée de la barre, 0..1 (têtes / touches de toutes les armes).
	BarShare *float64 `json:"bar_share,omitempty"`
}

// PrecisionLine est une ligne du bloc « Précision ». WeaponID vide = « Toutes armes ».
type PrecisionLine struct {
	// WeaponID : clé de l'arme (clé du registre d'armes quand elle existe, sinon l'identifiant du
	// film en 0x + 16 chiffres). Chaîne, jamais un nombre : les identifiants dépassent 2^53.
	WeaponID string `json:"weapon_id,omitempty"`
	// Label : libellé résolu dans la langue de la requête.
	Label string  `json:"label"`
	Shots int64   `json:"shots"`
	Hits  float64 `json:"hits"` // peut être fractionnaire (parts estimées du décodeur)
	// Accuracy : touches / tirs, 0..1 (ADR 0006).
	Accuracy    float64       `json:"accuracy"`
	Approximate bool          `json:"approximate,omitempty"`
	Head        PrecisionHead `json:"head"`
}

// PrecisionMatchRef nomme un match du périmètre dans une note du bloc.
type PrecisionMatchRef struct {
	MatchID  string `json:"match_id"`
	MapLabel string `json:"map_label"`
}

// PrecisionBlock est le bloc « Précision » d'un périmètre (un match, une session, une période).
type PrecisionBlock struct {
	Total   PrecisionLine   `json:"total"`
	Weapons []PrecisionLine `json:"weapons"`
	// HeadCapable : capacité du titre à fournir la tête.
	HeadCapable bool            `json:"head_capable"`
	Detail      PrecisionDetail `json:"detail"`
	// MatchCount : matchs du périmètre comptés dans « Toutes armes ».
	MatchCount int `json:"match_count"`
	// IncompleteMatches : matchs sans film lu entièrement, comptés dans « Toutes armes » seulement.
	IncompleteMatches []PrecisionMatchRef `json:"incomplete_matches,omitempty"`
}

// WeaponPrecisionRow est une ligne d'entrée par (match, joueur, arme) de la précision lue du film.
// Aucune lecture de base ici : le dépôt remplit la ligne, le paquet analysis/weaponprecision calcule.
type WeaponPrecisionRow struct {
	MatchID  string
	XUID     string
	WeaponID string
	Shots    int64
	// Hits : touches du bilan, au centième (non plafonnées ; le calcul plafonne aux tirs).
	Hits float64
	// Approx : tirs ou touches d'origine approximative (règle ajustée ou repli du décodeur).
	Approx bool
	// HeadHits : touches à la tête ; nil = têtes inconnues (jamais 0).
	HeadHits *int64
	// Sufficient : verdict du décodeur sur la lecture du joueur ; une ligne insuffisante ne sert pas.
	Sufficient bool
}

// MatchShotCounter est le compteur du jeu d'un joueur pour un match (tirs et touches de la feuille du
// match). Un champ nil = compteur absent.
type MatchShotCounter struct {
	MatchID    string
	XUID       string
	ShotsFired *int64
	ShotsHit   *int64
}

// PrecisionSeriesWeapon est une arme proposée par la liste « Arme » des Séries temporelles.
type PrecisionSeriesWeapon struct {
	WeaponID  string             `json:"weapon_id"`
	Label     string             `json:"label"`
	HeadState PrecisionHeadState `json:"head_state"`
}

// PrecisionSeriesPoint est un match de la série (forme compacte : les pourcentages se calculent côté web).
type PrecisionSeriesPoint struct {
	MatchID   string    `json:"match_id"`
	StartTime time.Time `json:"start_time"`
	MapLabel  string    `json:"map_label"`
	Shots     int64     `json:"shots"`
	Hits      float64   `json:"hits"`
	// HeadHits et BaseHits : présents seulement quand les têtes du match sont connues et qu'au moins
	// une touche d'arme à tête existe.
	HeadHits *int64   `json:"head_hits,omitempty"`
	BaseHits *float64 `json:"base_hits,omitempty"`
}

// PrecisionSeries est la réponse « précision » des Séries temporelles : la liste des armes et la série
// d'une seule ligne (« Toutes armes » quand SelectedWeaponID est vide).
type PrecisionSeries struct {
	Weapons          []PrecisionSeriesWeapon `json:"weapons"`
	SelectedWeaponID string                  `json:"selected_weapon_id"`
	Points           []PrecisionSeriesPoint  `json:"points"`
}

// TrendsWeaponMonthCell est une case de mois de la carte « Précision par arme » de Tendances.
// Value existe dès 5 matchs ; Shots et Hits décrivent les matchs du mois (pour une case de têtes :
// tirs de ces matchs et touches des armes à tête).
type TrendsWeaponMonthCell struct {
	Value   *float64 `json:"value,omitempty"`
	Z       *float64 `json:"z,omitempty"`
	Matches int      `json:"matches"`
	Shots   int64    `json:"shots"`
	Hits    float64  `json:"hits"`
}

// TrendsWeaponHorizonCell est une case d'horizon : valeur dès 1 match, comparaison (PrevValue, Z) dès
// 10 matchs de part et d'autre.
type TrendsWeaponHorizonCell struct {
	Days        int      `json:"days"`
	Value       *float64 `json:"value,omitempty"`
	Z           *float64 `json:"z,omitempty"`
	PrevValue   *float64 `json:"prev_value,omitempty"`
	Matches     int      `json:"matches"`
	PrevMatches int      `json:"prev_matches"`
	Shots       int64    `json:"shots"`
	Hits        float64  `json:"hits"`
}

// TrendsWeaponCells regroupe les 12 mois puis les 4 horizons d'une grille.
type TrendsWeaponCells struct {
	Months   []TrendsWeaponMonthCell   `json:"months"`
	Horizons []TrendsWeaponHorizonCell `json:"horizons"`
}

// TrendsWeaponRow est une ligne de la carte « Précision par arme » (WeaponID vide = « Toutes armes »).
// Heads est absent quand HeadState vaut no_head ou unavailable.
type TrendsWeaponRow struct {
	WeaponID  string             `json:"weapon_id,omitempty"`
	Label     string             `json:"label"`
	HeadState PrecisionHeadState `json:"head_state"`
	Accuracy  TrendsWeaponCells  `json:"accuracy"`
	Heads     *TrendsWeaponCells `json:"heads,omitempty"`
}
