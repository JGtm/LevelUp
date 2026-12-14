package domain

import "time"

// PrecisionHeadState dit ce que le bloc « Précision » sait de la part des têtes d'une ligne.
type PrecisionHeadState string

// États de tête d'une ligne de précision.
const (
	// PrecisionHeadKnown : les têtes sont connues (au moins un match dont le film donne les zones).
	PrecisionHeadKnown PrecisionHeadState = "known"
	// PrecisionHeadUnknown : film incomplet ou sans zone ; jamais 0.
	PrecisionHeadUnknown PrecisionHeadState = "unknown"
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

// PrecisionZoneState dit ce que le bloc « Précision » sait des zones touchées d'une ligne.
type PrecisionZoneState string

// États des zones d'une ligne de précision.
const (
	// PrecisionZonesKnown : au moins un match du périmètre a ses zones connues.
	PrecisionZonesKnown PrecisionZoneState = "known"
	// PrecisionZonesUnknown : aucun match du périmètre aux zones connues ; jamais 0.
	PrecisionZonesUnknown PrecisionZoneState = "unknown"
	// PrecisionZonesUnavailable : le titre ne fournit pas les zones (Halo 5).
	PrecisionZonesUnavailable PrecisionZoneState = "unavailable"
)

// Clés des zones affichées, dans l'ordre de la légende et de la grille. Les deux bras n'en font qu'une,
// les deux jambes aussi : gauche et droite sont celles de la cible et dépendent de son orientation au
// moment du tir, pas de la visée. PrecisionZoneNone désigne les touches dont le film ne donne pas la zone.
const (
	PrecisionZoneHead   = "head"
	PrecisionZoneChest  = "chest"
	PrecisionZonePelvis = "pelvis"
	PrecisionZoneArms   = "arms"
	PrecisionZoneLegs   = "legs"
	PrecisionZoneNone   = "none"
)

// TrendsZoneKeys liste les six lignes de la carte « Zones touchées » de Tendances, dans leur ordre.
var TrendsZoneKeys = [6]string{
	PrecisionZoneHead, PrecisionZoneChest, PrecisionZonePelvis, PrecisionZoneArms,
	PrecisionZoneLegs, PrecisionZoneNone,
}

// PrecisionZones porte les touches par zone d'une ligne, sur les matchs aux zones connues, après le
// plafond aux tirs. Hits est la somme des huit termes ; les parts se calculent côté web (terme / Hits).
type PrecisionZones struct {
	State    PrecisionZoneState `json:"state"`
	Hits     float64            `json:"hits,omitempty"`
	Head     float64            `json:"head,omitempty"`
	Chest    float64            `json:"chest,omitempty"`
	Pelvis   float64            `json:"pelvis,omitempty"`
	LeftArm  float64            `json:"left_arm,omitempty"`
	RightArm float64            `json:"right_arm,omitempty"`
	LeftLeg  float64            `json:"left_leg,omitempty"`
	RightLeg float64            `json:"right_leg,omitempty"`
	None     float64            `json:"none,omitempty"`
}

// PrecisionHead porte la part des têtes d'une ligne de précision, lue dans la zone tête.
type PrecisionHead struct {
	State    PrecisionHeadState `json:"state"`
	HeadHits int64              `json:"head_hits,omitempty"`
	// Share : zone tête / touches aux zones connues, 0..1.
	Share *float64 `json:"share,omitempty"`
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
	Accuracy float64 `json:"accuracy"`
	// WeaponClass et WeaponRole : classe et rôle de l'arme au registre des armes, en clés (shoulder, automatic...) ;
	// le web en tire les libellés. Vides pour « Toutes armes » et pour une arme hors registre.
	WeaponClass string         `json:"weapon_class,omitempty"`
	WeaponRole  string         `json:"weapon_role,omitempty"`
	Approximate bool           `json:"approximate,omitempty"`
	Head        PrecisionHead  `json:"head"`
	Zones       PrecisionZones `json:"zones"`
}

// PrecisionMatchRef nomme un match du périmètre dans une note du bloc : la note écrit le nom de la carte.
type PrecisionMatchRef struct {
	MapLabel string `json:"map_label"`
}

// PrecisionBlock est le bloc « Précision » d'un périmètre (un match, une session, une période).
type PrecisionBlock struct {
	Total   PrecisionLine   `json:"total"`
	Weapons []PrecisionLine `json:"weapons"`
	// ZonesCapable : capacité du titre à fournir les zones touchées (la tête est une zone).
	ZonesCapable bool            `json:"zones_capable"`
	Detail       PrecisionDetail `json:"detail"`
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
	// Zones : touches par zone, brutes du décodeur (non plafonnées, comme Hits) ; nil = zones inconnues
	// (jamais 0).
	Zones *WeaponZoneHits
	// Sufficient : verdict du décodeur sur la lecture du joueur ; une ligne insuffisante ne sert pas.
	Sufficient bool
}

// WeaponZoneHits porte les touches d'une ligne par zone du corps de la cible ; Unknown = touches dont le
// film ne donne pas la zone.
type WeaponZoneHits struct {
	Head, Chest, Pelvis, LeftArm, RightArm, LeftLeg, RightLeg, Unknown float64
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
	WeaponID string `json:"weapon_id"`
	Label    string `json:"label"`
	// Role : clé du rôle de l'arme au registre ; vide pour « Toutes armes » et une arme hors registre.
	Role      string             `json:"role,omitempty"`
	HeadState PrecisionHeadState `json:"head_state"`
}

// PrecisionSeriesPoint est un match de la série (forme compacte : les pourcentages se calculent côté web).
type PrecisionSeriesPoint struct {
	MatchID   string    `json:"match_id"`
	StartTime time.Time `json:"start_time"`
	MapLabel  string    `json:"map_label"`
	Shots     int64     `json:"shots"`
	Hits      float64   `json:"hits"`
	// BaseHits : touches du match aux zones connues, présent seulement quand les zones du match sont connues et
	// qu'au moins une touche porte une zone. HeadHits = zone tête, présent seulement si au moins une zone NOMMÉE
	// (hors « sans zone ») a des touches : BaseHits sans HeadHits = toutes les touches sans zone (D-13).
	HeadHits *int64   `json:"head_hits,omitempty"`
	BaseHits *float64 `json:"base_hits,omitempty"`
}

// PrecisionSeries est la réponse « précision » des Séries temporelles : la liste des armes, la liste des
// rôles et la série d'une seule ligne : une arme (SelectedWeaponID), un rôle (SelectedRole, somme des armes
// de la liste qui ont ce rôle) ou « Toutes armes » quand les deux sont vides. Si la requête donne une arme
// et un rôle, l'arme prime et SelectedRole est vide.
type PrecisionSeries struct {
	Weapons []PrecisionSeriesWeapon `json:"weapons"`
	// Roles : clés des rôles des armes de la liste, dans l'ordre fixe precision, automatic, sniper, shotgun,
	// sidearm, power, special, puis les autres par ordre alphabétique ; le web écrit les libellés.
	Roles            []string               `json:"roles"`
	SelectedWeaponID string                 `json:"selected_weapon_id"`
	SelectedRole     string                 `json:"selected_role"`
	Points           []PrecisionSeriesPoint `json:"points"`
}

// TrendsWeaponMonthCell est une case de mois de la carte « Précision par arme » de Tendances.
// Value existe dès 5 matchs ; Shots et Hits décrivent les matchs du mois (pour une case de têtes ou de
// zone : tirs de ces matchs et touches de la zone).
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
	Days      int      `json:"days"`
	Value     *float64 `json:"value,omitempty"`
	Z         *float64 `json:"z,omitempty"`
	PrevValue *float64 `json:"prev_value,omitempty"`
	Matches   int      `json:"matches"`
	Shots     int64    `json:"shots"`
	Hits      float64  `json:"hits"`
}

// TrendsWeaponCells regroupe les 12 mois puis les 4 horizons d'une grille.
type TrendsWeaponCells struct {
	Months   []TrendsWeaponMonthCell   `json:"months"`
	Horizons []TrendsWeaponHorizonCell `json:"horizons"`
}

// TrendsWeaponRow est une ligne de la carte « Précision par arme » (WeaponID vide = « Toutes armes »).
// Heads est absent quand le titre ne sert pas les têtes (Halo 5) ; une case de Heads sans aucune zone nommée
// touchée n'a pas de valeur.
type TrendsWeaponRow struct {
	WeaponID string             `json:"weapon_id,omitempty"`
	Label    string             `json:"label"`
	Accuracy TrendsWeaponCells  `json:"accuracy"`
	Heads    *TrendsWeaponCells `json:"heads,omitempty"`
}

// TrendsZonesWeapon est une arme proposée par la liste « Arme » de la carte « Zones touchées ».
type TrendsZonesWeapon struct {
	WeaponID string `json:"weapon_id"`
	Label    string `json:"label"`
}

// TrendsZoneRow est la ligne d'une zone (clé de TrendsZoneKeys) : la case porte la part de la zone
// dans les touches des matchs aux zones connues de la période (Hits = touches de la zone).
type TrendsZoneRow struct {
	Zone  string            `json:"zone"`
	Cells TrendsWeaponCells `json:"cells"`
}

// TrendsWeaponZones est la carte « Zones touchées » de Tendances pour une arme (WeaponID vide = « Toutes
// armes »). State vaut « unknown » quand aucune case n'a de valeur faute de zones.
type TrendsWeaponZones struct {
	Weapons          []TrendsZonesWeapon `json:"weapons"`
	SelectedWeaponID string              `json:"selected_weapon_id"`
	State            PrecisionZoneState  `json:"state"`
	Rows             []TrendsZoneRow     `json:"rows"`
}
