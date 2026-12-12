package port

import (
	"context"
	"errors"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
)

// WeaponAccuracyFilters paramètre la lecture agrégée de la précision par arme
// (table weapon_accuracy : tirs tirés / tirs au but par (xuid, weapon_id)).
//
// Garde-fou identique à WeaponKillFilters : la requête SQL agrège sur la table
// weapon_accuracy partagée. Sans MatchIDs ni (Gamertag/XUIDs), scan complet →
// rejeté par Validate().
type WeaponAccuracyFilters struct {
	// MatchIDs ne garde que les rows de ces matchs (scope filtré de la Synthèse).
	MatchIDs []string

	// Gamertag filtre les tirs attribués à ce joueur (résolu via xuid_aliases).
	Gamertag string

	// XUIDs filtre par xuids (alternative à Gamertag pour multi-joueurs).
	XUIDs []string
}

// ErrWeaponAccuracyFiltersInvalid est retournée par Validate() pour combinaisons
// rejetées.
var ErrWeaponAccuracyFiltersInvalid = errors.New("port: invalid WeaponAccuracyFilters")

// ErrWeaponAccuracyFiltersTooBroad est retournée si scan complet.
var ErrWeaponAccuracyFiltersTooBroad = errors.New("port: WeaponAccuracyFilters too broad (provide MatchIDs and (Gamertag or XUIDs))")

// Validate vérifie que les filtres sont cohérents (mêmes règles que
// WeaponKillFilters) :
//   - MatchIDs requis (sinon scan complet)
//   - Ni Gamertag ni XUIDs renseigné → rejeté
func (f WeaponAccuracyFilters) Validate() error {
	if len(f.MatchIDs) == 0 {
		return ErrWeaponAccuracyFiltersTooBroad
	}
	if f.Gamertag == "" && len(f.XUIDs) == 0 {
		return ErrWeaponAccuracyFiltersTooBroad
	}
	return nil
}

// WeaponAccuracyRow est une ligne agrégat (xuid, weapon_id, Σ shots_fired,
// Σ shots_landed). L'agrégation est faite côté DuckDB (GROUP BY xuid, weapon_id).
// La précision (shots_landed/shots_fired) et le Label EN/FR sont calculés/résolus
// côté service après chargement (le repo reste agnostique).
type WeaponAccuracyRow struct {
	XUID        string `json:"xuid"`
	WeaponID    int64  `json:"weapon_id"`
	ShotsFired  int    `json:"shots_fired"`
	ShotsLanded int    `json:"shots_landed"`
	// Label EN ou FR résolu côté service. Vide côté repo.
	Label string `json:"label,omitempty"`
	// Class = classe d'arme (registre, axe manipulation) résolue côté repo via
	// resolveWeaponMeta. Sert à EXCLURE du graphe « Précision par arme » les classes sans
	// précision pertinente (grenade/mêlée/capacités : pas de « tir au but »). Vide si non résolue.
	Class string `json:"class,omitempty"`
	// Role = rôle d'arme du registre (precision/automatic/sniper/…) résolu côté repo via
	// resolveWeaponMeta. Sert à AGRÉGER PAR RÔLE la précision de l'Escouade (les ~30 armes
	// sont regroupées par rôle pour la lisibilité). Vide si non résolue.
	Role string `json:"role,omitempty"`
	// Approximate : la précision de cette arme vient, en tout ou partie, d'une règle ajustée ou d'un
	// repli du décodeur de film (précision par arme d'Infinite, lue du rejeu). Toujours faux sur une
	// lecture native (Halo 5 : compteurs de tirs du jeu). Lu par les services, qui le servent dans les
	// entrées de précision par arme ; l'affichage de la Synthèse, des sessions et de l'Escouade le lit
	// pour marquer la valeur comme approximative.
	Approximate bool `json:"approximate,omitempty"`
	// HeadHits : touches à la tête, sommées sur les seules lignes aux têtes connues (colonne
	// head_hits non nulle) ; nil quand aucune ligne de la somme n'a de têtes connues. Toujours nil
	// sur une lecture native (Halo 5 : aucune catégorie de touche).
	HeadHits *int64 `json:"head_hits,omitempty"`
	// HeadKnownHits : touches (plafonnées aux tirs, ligne par ligne) de ces mêmes lignes aux têtes
	// connues — le dénominateur de HeadHits ; 0 quand HeadHits est nil.
	HeadKnownHits float64 `json:"head_known_hits,omitempty"`
}

// WeaponAccuracyMatchRow est une ligne par (match, joueur, arme) de la précision par arme : la ligne
// d'entrée du calcul de analysis/weaponprecision (WeaponPrecisionRow), plus le libellé et la classe que
// le dépôt résout au registre. WeaponID porte la clé de l'arme (clé du registre quand elle existe, sinon
// l'identifiant du film en 0x + 16 chiffres) : les identifiants d'une même arme du registre sont déjà
// réunis. Les lignes insuffisantes sont transmises (Sufficient faux) : le calcul s'en sert pour savoir
// qu'un film existe sans les compter. Label est dans la langue de la requête, vide si l'arme n'a pas de
// nom ; Class est la classe du registre, vide si l'arme n'y est pas.
type WeaponAccuracyMatchRow struct {
	domain.WeaponPrecisionRow
	Label string
	Class string
}

// WeaponAccuracyRepository expose les loaders de la précision par arme.
//
// Deux sources, une par famille de titre, jamais mélangées pour un même titre : la table native
// weapon_accuracy (Halo 5) et la précision lue du film (Halo Infinite, vue
// match_weapon_accuracy_latest).
//
// Capability gating : retourne games.ErrCapabilityNotSupported si AUCUNE des deux sources n'existe
// dans la base → dégradation gracieuse côté service (best-effort nil).
type WeaponAccuracyRepository interface {
	// LoadWeaponAccuracyByMatch charge les lignes (match, joueur, arme) du périmètre, mêmes filtres que
	// LoadWeaponAccuracyAggregated, identifiants d'une même arme réunis. Aucun plafond ni arrondi : le
	// calcul plafonne et somme. Le service appelant doit appeler filters.Validate() avant.
	LoadWeaponAccuracyByMatch(
		ctx context.Context,
		slug string,
		filters WeaponAccuracyFilters,
	) ([]WeaponAccuracyMatchRow, error)

	// LoadWeaponHeadTotals charge, sur TOUTE la base du titre (aucun filtre), les totaux de touches et de
	// têtes par arme (identifiants réunis, lignes suffisantes aux têtes connues seulement) : l'entrée de
	// weaponprecision.HeadCapableWeapons. WeaponID = clé de l'arme, comme WeaponAccuracyMatchRow.
	LoadWeaponHeadTotals(ctx context.Context, slug string) ([]weaponprecision.WeaponHeadTotal, error)

	// LoadMatchShotCounters charge le compteur du jeu (tirs et touches de la feuille du match) par
	// (match, joueur) : la source unique de « Toutes armes ». Mêmes filtres que ci-dessus.
	LoadMatchShotCounters(
		ctx context.Context,
		slug string,
		filters WeaponAccuracyFilters,
	) ([]domain.MatchShotCounter, error)

	// LoadWeaponAccuracyAggregated charge la précision agrégée par (xuid,
	// weapon_id) du titre indiqué, filtrée par WeaponAccuracyFilters. Le service
	// appelant doit appeler filters.Validate() avant.
	LoadWeaponAccuracyAggregated(
		ctx context.Context,
		slug string,
		filters WeaponAccuracyFilters,
	) ([]WeaponAccuracyRow, error)
}
