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
	// LoadWeaponAccuracyByMatch charge les lignes (match, joueur, arme) du périmètre, identifiants d'une même arme réunis. Aucun plafond ni arrondi : le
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
}
