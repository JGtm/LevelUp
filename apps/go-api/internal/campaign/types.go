// Package campaign — la campagne d'amélioration, le « cap » du joueur.
//
// Un cap est un objectif personnel volontaire sur UNE des six dimensions du profil (playerdims) : tir,
// survie, duels, jeu d'équipe, objectif, ressources. Pas de deadline, pas de pénalité. La progression
// visible est sa propre récompense. Opt-in, jamais imposé ; pause, abandon et clôture sont libres. La
// valeur de la dimension est mesurée par match comme sur le Profil (SampleProvider).
//
// Raffinements algorithmiques :
//
//	R1 : delta lissé LOWESS (pas brut)
//	R2 : phrasing strict — pas de causalité revendiquée
//	R3 : périmètre du cap (tous les matchs, classés, hors classé)
//	R4 : test Mann-Whitney U pour milestone "progression confirmée"
//	R5 : auto-suggestion de clôture sur plateau (jamais auto-fermeture)
package campaign

import "time"

// CampaignStatus est l'état courant d'une campagne.
type CampaignStatus string

const (
	StatusActive    CampaignStatus = "active"
	StatusPaused    CampaignStatus = "paused"
	StatusCompleted CampaignStatus = "completed"
	StatusAbandoned CampaignStatus = "abandoned"
)

// Valid retourne true si le statut appartient à l'énum.
//
// La colonne `improvement_campaign.status` est un VARCHAR sans contrainte : une
// valeur inventée s'insère sans erreur et disparaît simplement des lectures, qui
// filtrent sur des littéraux ('active' pour GetActive, IN ('completed',
// 'abandoned') pour ListEnded). Tout producteur de lignes doit donc valider
// AVANT d'écrire — sinon l'invisibilité est le seul symptôme.
func (s CampaignStatus) Valid() bool {
	switch s {
	case StatusActive, StatusPaused, StatusCompleted, StatusAbandoned:
		return true
	}
	return false
}

// AxisKind est le genre d'axe rangé avec la campagne. Un cap se pose sur une dimension du profil
// (AxisKindDimension) ; les deux autres genres sont ceux des caps d'une ancienne version (axes d'un radar
// abandonné, composantes de la note), que le démarrage clôt et que seul l'historique relit.
type AxisKind string

const (
	AxisKindDimension AxisKind = "dimension"
	// AxisKindRadar et AxisKindLUSRComponent : genres des caps clos d'une ancienne version.
	AxisKindRadar         AxisKind = "radar"
	AxisKindLUSRComponent AxisKind = "lusr_component"
)

// ImprovementCampaign capture l'état d'une campagne d'amélioration.
//
// Persistance : table `improvement_campaign` dans stats.duckdb (par joueur).
type ImprovementCampaign struct {
	ID                   string         `json:"id"`
	UserID               string         `json:"user_id"`
	TitleSlug            string         `json:"title_slug"`
	Axis                 string         `json:"axis"`
	AxisKind             AxisKind       `json:"-"`
	StartedAt            time.Time      `json:"started_at"`
	EndedAt              *time.Time     `json:"ended_at,omitempty"`
	Status               CampaignStatus `json:"status"`
	PlaylistGroup        string         `json:"playlist_group"`
	SnapshotValue        float64        `json:"snapshot_value"`
	SnapshotSample       int            `json:"snapshot_sample"`
	CurrentValueRaw      *float64       `json:"current_value_raw,omitempty"`
	CurrentValueLOWESS   *float64       `json:"current_value_lowess,omitempty"`
	MatchesSinceStart    int            `json:"matches_since_start"`
	LastEvaluatedAt      *time.Time     `json:"last_evaluated_at,omitempty"`
	MannWhitneyP         *float64       `json:"mann_whitney_p,omitempty"`
	ProgressionConfirmed bool           `json:"progression_confirmed"`
	AutoClosureSuggested bool           `json:"auto_closure_suggested"`
	AutoClosureReason    string         `json:"auto_closure_reason,omitempty"`
}

// startParams rend les paramètres de mesure de l'axe de la campagne (ceux de son StartCampaign).
func (c *ImprovementCampaign) startParams() StartParams {
	return StartParams{
		UserID: c.UserID, TitleSlug: c.TitleSlug, Axis: c.Axis, PlaylistGroup: c.PlaylistGroup,
	}
}

// IsLegacy dit si la campagne vient d'une ancienne version : son axe n'est pas une dimension du profil.
func (c *ImprovementCampaign) IsLegacy() bool { return c.AxisKind != AxisKindDimension }

// IsActive retourne true si la campagne est en cours.
func (c *ImprovementCampaign) IsActive() bool { return c.Status == StatusActive }

// IsEnded retourne true si la campagne est terminée (completed ou abandoned).
func (c *ImprovementCampaign) IsEnded() bool {
	return c.Status == StatusCompleted || c.Status == StatusAbandoned
}

// FinalValue retourne la meilleure estimation de la valeur finale de l'axe :
// LOWESS lissé si disponible, sinon la valeur brute. nil si la campagne n'a
// jamais été évaluée (aucune des deux valeurs).
func (c *ImprovementCampaign) FinalValue() *float64 {
	if c.CurrentValueLOWESS != nil {
		v := *c.CurrentValueLOWESS
		return &v
	}
	if c.CurrentValueRaw != nil {
		v := *c.CurrentValueRaw
		return &v
	}
	return nil
}

// StartMeasured dit si le point de départ repose sur au moins un échantillon. SnapshotSample = 0 est un
// départ NON MESURÉ (aucun match mesuré sur l'axe avant le démarrage) : SnapshotValue, alors 0, n'est pas
// une mesure et ne sert à aucune progression chiffrée.
func (c *ImprovementCampaign) StartMeasured() bool { return c.SnapshotSample > 0 }

// Delta retourne l'écart valeur finale − snapshot de départ (progression sur
// l'axe). nil si la valeur finale est inconnue (campagne non évaluée) ou si le départ n'est pas mesuré.
func (c *ImprovementCampaign) Delta() *float64 {
	final := c.FinalValue()
	if final == nil || !c.StartMeasured() {
		return nil
	}
	d := *final - c.SnapshotValue
	return &d
}

// MinMatchesForMannWhitney est le seuil sous lequel le test stat n'est pas
// calculé. Cf. R4 — déclenche la notif "progression confirmée".
const MinMatchesForMannWhitney = 20

// MannWhitneyThreshold est le p-value en-dessous duquel on déclare
// `ProgressionConfirmed = true`. Cf. R4 — p < 0.05.
const MannWhitneyThreshold = 0.05

// LOWESSAlpha est le paramètre de lissage utilisé pour le delta.
// 0.3 = fenêtre d'environ 30 % de la série.
const LOWESSAlpha = 0.3

// PlateauWindowDays est la durée sans variation significative au-delà de
// laquelle on suggère la clôture (cf. R5).
const PlateauWindowDays = 60

// PlateauMaxDelta est l'écart, en points de la dimension (de 0 à 100), sous lequel la courbe lissée n'a pas
// bougé depuis le départ.
const PlateauMaxDelta = 1.0
