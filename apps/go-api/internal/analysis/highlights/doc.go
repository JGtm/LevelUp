// Package highlights repère les temps forts de chaque joueur d'un match : des enchaînements d'actes
// (éliminations, actes d'objectif) qui portent au moins un signal retenu, notés, bornés et classés.
//
// PUR : aucune I/O, aucun SQL, aucun import du décodeur de film ni d'un paquet de titre. L'appelant
// traduit son document dans [Input] (les noms du jeu, médailles et actions de score, y deviennent
// des classes : [MedalFlags], [ObjectiveKind]) et reçoit un [PlayerMoments] par joueur nommé du film.
//
// CE QUI FAIT UN MOMENT. Un enchaînement d'actes d'un même joueur devient un moment s'il porte au
// moins un signal : clutch, fin serrée marquée, série d'éliminations, médaille d'adresse, tir à
// [Params.LongShotM] ou plus, tir de précision (arme de rang sniper ou médaille de précision),
// médaille d'objectif, acte de fin de temps réglementaire. Une élimination seule sans médaille, une
// médaille de cumul ou de réaction seule, un bouclier à zéro seul, une arme de puissance seule ne
// suffisent pas : le bouclier à zéro ne compte que combiné à une série ou à un acte d'objectif qui
// sécurise ou marque ([Weights.ShieldZeroCombo]).
//
// SANS REMPLISSAGE. Un joueur reçoit de 0 à [Params.MaxMoments] moments : un match sans enchaînement
// notable n'en rend aucun.
//
// HORLOGE. Une image `t` du document tombe sur l'horloge du match à `t × FrameMs + ClockOffsetMs`
// (originMs − t0FilmMs, l'écart entre l'axe des images et le coup d'envoi lu dans le film).
//
// Les valeurs de [DefaultParams] viennent de deux sources, citées à leur déclaration : les
// propositions retenues par le user (série, geste, tir lointain, précision, objectif, fin de temps,
// clutch, fin serrée, écart très serré, combinaison du bouclier) et le détecteur de mesure du
// 2026-11-30 (regroupement des actes, distance, arme, vie), dont les analyses de LevelUp
// (`analysis/gameunits`, `analysis/leadshare`) fournissent les unités et la lecture du score.
// Tout changement d'une valeur ou d'une règle se paie d'une montée de [Revision].
package highlights
