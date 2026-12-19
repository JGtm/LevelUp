package domain

import "time"

// ascension_profile.go — le profil par dimensions de la page Ascension : la position du joueur parmi les
// joueurs humains des mêmes matchs, par mesure et par dimension, ses points forts et à travailler, le
// prochain palier, ses contextes marquants et sa courbe de session. Tous les libellés sont résolus dans la
// langue de la requête.

// AscensionWindow est la fenêtre effectivement analysée.
type AscensionWindow struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// Matches est le nombre de matchs du joueur retenus ; FilmMatches, ceux dont le film est lu.
	Matches     int `json:"matches"`
	FilmMatches int `json:"film_matches"`
	// Widened est vrai quand la fenêtre demandée comptait trop peu de matchs et a été élargie.
	Widened bool `json:"widened"`
}

// AscensionLabeled est une clé stable et son libellé.
type AscensionLabeled struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// AscensionMeasure est le résultat d'une mesure. Position est absente quand la mesure n'a pas assez de
// matchs ou aucune référence parmi les autres joueurs.
type AscensionMeasure struct {
	Key            string   `json:"key"`
	Label          string   `json:"label"`
	Value          float64  `json:"value"`
	Reference      *float64 `json:"reference,omitempty"`
	Unit           string   `json:"unit" doc:"Unit of value and reference; game_units is a distance in game units (1 unit = 3.048 m), to convert to meters for display."`
	HigherIsBetter bool     `json:"higher_is_better"`
	Position       *float64 `json:"position,omitempty"`
	Matches        int      `json:"matches"`
	// Source dit d'où vient la mesure : "all" (tous les matchs) ou "film" (matchs dont le film est lu).
	Source string `json:"source"`
}

// AscensionDimension regroupe les mesures d'une dimension.
type AscensionDimension struct {
	Key              string             `json:"key"`
	Label            string             `json:"label"`
	Position         *float64           `json:"position,omitempty"`
	PreviousPosition *float64           `json:"previous_position,omitempty"`
	Measures         []AscensionMeasure `json:"measures"`
}

// AscensionHighlight est un point fort ou à travailler. Kind vaut "level" (position haute ou basse) ou
// "trend" (écart avec la fenêtre précédente).
type AscensionHighlight struct {
	MeasureKey string   `json:"measure_key"`
	Label      string   `json:"label"`
	Value      float64  `json:"value"`
	Reference  *float64 `json:"reference,omitempty"`
	Kind       string   `json:"kind"`
}

// AscensionTierRef est un palier : son libellé et la valeur de son seuil d'entrée.
type AscensionTierRef struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

// AscensionComponentGain est le gain de note attendu, en points de note par match, en rejoignant le haut de ses propres résultats sur
// une composante de la note.
type AscensionComponentGain struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Gain  float64 `json:"gain"`
	// Matches est le nombre de matchs, à ce gain par match, qui comblent l'écart au palier suivant (arrondi au
	// supérieur) ; absent sans gain positif.
	Matches *int `json:"matches,omitempty"`
}

// AscensionSubLever est une mesure du profil qui sert un levier de la note : une sous-dimension du levier. Elle
// n'est servie que si le joueur y est positionné sous le seuil de point fort ; Position (0 à 100, parmi les
// joueurs des mêmes matchs) ne sert qu'à ordonner les sous-leviers d'un même levier, la plus basse d'abord.
type AscensionSubLever struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Dimension string   `json:"dimension"`
	Value     float64  `json:"value"`
	Reference *float64 `json:"reference,omitempty"`
	Position  float64  `json:"position"`
	// ToImproveKind est le genre ("level" ou "trend") de la mesure quand le profil la classe déjà « à travailler »
	// par ses seuils (champ `to_improve`) ; vide sinon. Un sous-levier ainsi classé passe avant les autres de son
	// levier, et le client ne le répète pas dans la liste des mesures classées.
	ToImproveKind string `json:"to_improve_kind,omitempty"`
}

// AscensionLever est un levier de la note : une composante, son gain de note par match, et les mesures du
// profil qui la servent (au plus trois, la position la plus basse d'abord ; vide sans mesure positionnée).
type AscensionLever struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Gain  float64 `json:"gain"`
	// Matches : voir AscensionComponentGain.Matches.
	Matches   *int                `json:"matches,omitempty"`
	SubLevers []AscensionSubLever `json:"sub_levers"`
}

// AscensionNextTier est le prochain palier de la note. Scale vaut "lusr" (le rang CSR n'est pas servi : la
// route n'a pas de filtre de liste de parties).
type AscensionNextTier struct {
	Scale      string                   `json:"scale"`
	Current    AscensionTierRef         `json:"current"`
	Next       AscensionTierRef         `json:"next"`
	Gap        float64                  `json:"gap"`
	Components []AscensionComponentGain `json:"components"`
}

// AscensionRankedTier est le prochain sous-palier de CSR du joueur dans la playlist classée qu'il a le plus
// jouée sur la fenêtre. Gap est l'écart en points de CSR jusqu'à l'entrée du sous-palier suivant.
type AscensionRankedTier struct {
	PlaylistLabel string           `json:"playlist_label"`
	Current       AscensionTierRef `json:"current"`
	Next          AscensionTierRef `json:"next"`
	Gap           float64          `json:"gap"`
}

// AscensionContext est une carte ou un mode où le taux de victoire du joueur s'écarte de son niveau global.
type AscensionContext struct {
	Kind       string  `json:"kind"`
	Key        string  `json:"key"`
	Label      string  `json:"label"`
	Matches    int     `json:"matches"`
	WinRateGap float64 `json:"win_rate_gap"`
}

// AscensionSessionPoint est le FDA net moyen du match de rang `Rank` d'une session.
type AscensionSessionPoint struct {
	Rank int     `json:"rank"`
	FDA  float64 `json:"fda"`
}

// AscensionScopeCounts donne, pour chaque périmètre, le nombre de matchs de la période choisie, sans
// élargissement : les trois comptes portent sur la même période. Un périmètre à 0 est grisé ; un nombre sous
// le seuil de profil dit un périmètre en construction (son profil peut alors s'ouvrir sur une période
// élargie, voir AscensionWindow.Widened).
type AscensionScopeCounts struct {
	All    int `json:"all"`
	Ranked int `json:"ranked"`
	Social int `json:"social"`
}

// AscensionHistoryPoint est la valeur d'une dimension sur une tranche de la fenêtre : de `from` (inclus) à
// `to` (exclu, sauf pour la dernière tranche). `value` est la position de la dimension (0 à 100), calculée
// sur les matchs de la tranche comme la position de la dimension sur la fenêtre ; `matches` est le nombre
// de matchs de la tranche.
type AscensionHistoryPoint struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Value   float64   `json:"value"`
	Matches int       `json:"matches"`
}

// AscensionDimensionHistory est l'évolution d'une dimension : une valeur par tranche. La fenêtre servie est
// découpée en N tranches de durée égale, N étant le plus grand nombre au plus égal au plafond de la fenêtre
// (6 pour 30 et 90 jours, 12 pour la saison et 12 mois) tel que N x 20 <= nombre de matchs de la fenêtre
// dans le périmètre, avec 2 tranches au minimum ; sous 40 matchs, `points` est vide. Une tranche qui
// compte moins de 20 matchs pour les mesures de la dimension n'a pas de point.
type AscensionDimensionHistory struct {
	Dimension AscensionLabeled        `json:"dimension"`
	Points    []AscensionHistoryPoint `json:"points" doc:"N equal slices, N <= 6 (30d, 90d) or 12 (season, 12m) and N x 20 <= matches in scope, 2 at least; under 40 matches: empty. A slice under 20 matches has no point."`
}

// AscensionProfile est la réponse de la route de profil par dimensions. Sans assez de matchs
// (EnoughData faux), seules la fenêtre et ce drapeau sont renseignés.
type AscensionProfile struct {
	// Scope est le périmètre servi : "all", "ranked" ou "social". Toutes les parties de la réponse, sauf les
	// paliers suivants (next_tier, next_tier_ranked), sont calculées sur les seuls matchs de ce périmètre.
	Scope        string               `json:"scope" enum:"all,ranked,social"`
	ScopeMatches AscensionScopeCounts `json:"scope_matches"`
	Window       AscensionWindow      `json:"window"`
	EnoughData   bool                 `json:"enough_data"`
	Type         *AscensionLabeled    `json:"type,omitempty"`
	Dimensions   []AscensionDimension `json:"dimensions"`
	Strengths    []AscensionHighlight `json:"strengths"`
	ToImprove    []AscensionHighlight `json:"to_improve"`
	// Levers range les composantes de la note par gain décroissant (toutes celles dont le haut des résultats du
	// joueur dépasse sa moyenne) : la première est le levier principal, la deuxième le deuxième levier. Vide
	// sans note fiable, au sommet de l'échelle ou sans composante lisible. La page « À travailler » montre les
	// deux premières ; le coach essaie, levier par levier, ses sous-leviers puis le levier lui-même.
	Levers   []AscensionLever   `json:"levers"`
	NextTier *AscensionNextTier `json:"next_tier,omitempty"`
	// NextTierRanked est absent sans CSR dans une playlist classée jouée sur la fenêtre.
	NextTierRanked *AscensionRankedTier    `json:"next_tier_ranked,omitempty"`
	Contexts       []AscensionContext      `json:"contexts"`
	SessionCurve   []AscensionSessionPoint `json:"session_curve"`
	// DimensionHistory porte une entrée par dimension du profil, dans l'ordre des dimensions.
	DimensionHistory []AscensionDimensionHistory `json:"dimension_history"`
	// WeaponRanges porte, pour les armes avec lesquelles le joueur a le plus de frags à distance mesurée dans
	// la fenêtre (8 au plus), la distribution de la distance de ses frags. Vide sans capacité de film.
	WeaponRanges []AscensionWeaponRange `json:"weapon_ranges"`
}

// AscensionWeapon désigne une arme : clé du référentiel, libellé résolu dans la langue de la requête,
// image du pictogramme quand le titre en a une.
type AscensionWeapon struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Image string `json:"image,omitempty"`
}

// AscensionWeaponRange est la distance des frags d'un joueur avec une arme : nombre de frags à distance
// mesurée de la fenêtre, médiane et quartiles, en unités du jeu (unité `game_units` de la mesure `kill_distance`).
type AscensionWeaponRange struct {
	Weapon AscensionWeapon `json:"weapon"`
	Kills  int             `json:"kills"`
	Median float64         `json:"median"`
	P25    float64         `json:"p25"`
	P75    float64         `json:"p75"`
}
