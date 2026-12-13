// Package weaponprecision calcule le bloc « Précision » (précision générale, par arme, zones touchées dont
// la tête) et ses déclinaisons par match (Séries temporelles) et par mois et horizon (Tendances, dont la
// grille « Zones touchées »).
//
// Le paquet est pur : aucune lecture de base, aucun accès réseau. Les lignes par (match, joueur, arme) et
// le compteur du jeu arrivent en entrée (types de domain) ; les libellés et la capacité du titre sont
// injectés par l'appelant.
//
// Règles de lecture :
//   - « Toutes armes » vient du compteur du jeu, match par match ; la somme des armes de ce match ne
//     sert que si le compteur manque. Jamais approximative quand elle vient du compteur.
//   - Les touches d'une ligne sont plafonnées à ses tirs ; une ligne plafonnée est approximative. Les
//     zones d'une ligne sont réduites du même facteur (touches plafonnées / touches) : leur somme égale
//     les touches plafonnées.
//   - Seules les lignes de joueurs aux données suffisantes servent ; une arme sans libellé ou d'une
//     classe sans précision (Input.Label) est écartée.
//   - Les zones se lisent dans le bilan par arme du rejeu. La part des têtes est la zone tête sur les
//     touches de toutes les armes à libellé, sur les seuls matchs aux zones connues ; un match sans zone
//     ne donne ni tête ni zone, jamais 0, et ne se replie pas sur la catégorie `Headshot`.
package weaponprecision

// Seuils du bloc.
const (
	// MinWeaponShots : tirs requis dans le périmètre pour qu'une arme ait sa ligne (D-13).
	MinWeaponShots = 5
	// TrendsMaxWeapons : armes au plus dans la carte de Tendances (D-13).
	TrendsMaxWeapons = 12
)
