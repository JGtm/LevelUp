// Package weaponprecision calcule le bloc « Précision » (précision générale, par arme, part des têtes)
// et ses déclinaisons par match (Séries temporelles) et par mois et horizon (Tendances).
//
// Le paquet est pur : aucune lecture de base, aucun accès réseau. Les lignes par (match, joueur, arme) et
// le compteur du jeu arrivent en entrée (types de domain) ; les libellés, la liste des armes sans tête et
// la capacité du titre sont injectés par l'appelant.
//
// Règles de lecture :
//   - « Toutes armes » vient du compteur du jeu, match par match ; la somme des armes de ce match ne
//     sert que si le compteur manque. Jamais approximative quand elle vient du compteur.
//   - Les touches d'une ligne sont plafonnées à ses tirs ; une ligne plafonnée est approximative. Les
//     têtes d'une ligne sont bornées par ses touches plafonnées.
//   - Seules les lignes de joueurs aux données suffisantes servent ; une arme sans libellé ou d'une
//     classe sans précision (Input.Label) est écartée.
//   - La part des têtes divise les têtes par les touches du bilan des armes à tête, sur les seuls matchs
//     aux têtes connues ; jamais par le nombre de touches du document de rejeu.
package weaponprecision

// Seuils du bloc.
const (
	// MinWeaponShots : tirs requis dans le périmètre pour qu'une arme ait sa ligne (D-13).
	MinWeaponShots = 5
	// TrendsMaxWeapons : armes au plus dans la carte de Tendances (D-13).
	TrendsMaxWeapons = 12
)
