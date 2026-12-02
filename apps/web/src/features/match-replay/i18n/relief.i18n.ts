/**
 * relief.i18n.ts — LES TEXTES DU FOND « RELIEF » ET DE LA COUPE PAR ÉTAGE du panneau de la vue du
 * rejeu : le contrat (`ReliefText`) et ses deux langues. Le fond lui-même, l'interrupteur des traits du
 * relief et le groupe « Étage » (pastilles, curseur, état d'une carte sans maillage).
 *
 * UN SOUS-DICTIONNAIRE À PART, comme `lives.i18n.ts` : `fr.ts` et `en.ts` sont au plafond de taille
 * du dépôt, et ces textes forment un tout. Servis par `REPLAY_TEXT[locale].relief` ; la parité FR/EN est
 * tenue par le typage (`satisfies ReliefText` dans chaque langue).
 *
 * « SUIVRE LE JOUEUR OUVERT » (item D.6) : l'interrupteur du groupe « Étage », son infobulle et ses deux notes —
 * sans joueur ouvert (interrupteur désactivé et expliqué) et suivi allumé (le rang de l'étage suivi).
 *
 * LES ÉTAGES SONT DES RANGS, JAMAIS DES HAUTEURS (décision D-14) : une unité du jeu vaut environ 3 m,
 * un « +2,2 m » serait faux. Le rang 0 est « Bas », les suivants « Étage 1 », « Étage 2 »… Le nombre
 * d'anneaux que porte un pion à cet étage (le langage d'étage des marqueurs) se dit à l'infobulle.
 */

export interface ReliefText {
  /** Le fond « Relief » : le terrain vu de dessus, en gris teinté (option du segmenté « Fond »). */
  background: string
  backgroundHint: string
  /** L'infobulle du fond Relief quand la part tirée du maillage de navigation est connue : une seule phrase, qui remplace `backgroundHint`. */
  backgroundMeshFmt: (percent: number) => string
  /** Le fond « Vue 3D » (bureau seulement) : la carte vue de dessus par la scène 3D, option du segmenté « Fond ». */
  vue3d: string
  vue3dHint: string
  /** Le groupe « Étage » : titre, (i), « Tout » et ses infobulles. */
  floorTitle: string
  floorInfo: string
  floorAll: string
  floorAllHint: string
  /** Le libellé d'un étage par son rang : 0 = « Bas », puis « Étage 1 »… */
  floorRankFmt: (rank: number) => string
  /** L'infobulle d'une pastille : le libellé de l'étage et le nombre d'anneaux d'un pion à cet étage. */
  floorChipHintFmt: (label: string, rings: number) => string
  /** Le curseur de hauteur : libellé visible et nom accessible. */
  floorHeight: string
  floorHeightAria: string
  /** Pourquoi le curseur de hauteur est grisé : aucune coupe choisie, ou la coupe suit la fiche ouverte. */
  floorHeightNeedsCut: string
  floorHeightFollowing: string
  /** « Suivre le joueur ouvert » : l'interrupteur et son infobulle. */
  floorFollow: string
  floorFollowHint: string
  /** La note sous l'interrupteur allumé : le libellé du rang de l'étage suivi (« Bas », « Étage 1 »…). */
  floorFollowOnFmt: (label: string) => string
}

export const FR_RELIEF = {
  background: 'Relief',
  backgroundHint: 'Le terrain vu de dessus, ombré depuis le haut à gauche de l’écran.',
  backgroundMeshFmt: (percent) => `Le terrain vu de dessus, ombré depuis le haut à gauche de l’écran ; ${percent} % tiré du maillage de navigation.`,
  vue3d: 'Vue 3D',
  vue3dHint: 'La carte vue de dessus par la scène 3D, avec ses matières, produite à la première ouverture de la carte en 3D.',
  floorTitle: 'Étage',
  floorInfo: 'Coupe la carte par hauteur : l’étage choisi en plein, les autres atténués.',
  floorAll: 'Tout',
  floorAllHint: 'Aucune coupe : tous les étages en plein.',
  floorRankFmt: (rank) => (rank === 0 ? 'Bas' : `Étage ${rank}`),
  floorChipHintFmt: (label, rings) =>
    `${label} : ${rings === 0 ? 'aucun anneau' : `${rings} anneau${rings > 1 ? 'x' : ''}`}`,
  floorHeight: 'Hauteur',
  floorHeightAria: 'Hauteur de la coupe',
  floorHeightNeedsCut: 'Choisissez un étage pour régler la hauteur.',
  floorHeightFollowing: 'L’étage suit la fiche ouverte : éteignez ce suivi pour régler la hauteur.',
  floorFollow: 'Étage de la fiche ouverte',
  floorFollowHint: 'La coupe suit l’étage du joueur dont la fiche est ouverte.',
  floorFollowOnFmt: (label) => `Étage suivi : ${label}`,
} satisfies ReliefText

export const EN_RELIEF = {
  background: 'Relief',
  backgroundHint: 'The terrain seen from above, shaded from the upper left of the screen.',
  backgroundMeshFmt: (percent) => `The terrain seen from above, shaded from the upper left of the screen; ${percent}% taken from the navigation mesh.`,
  vue3d: '3D view',
  vue3dHint: 'The map seen from above by the 3D scene, with its materials, made the first time the map is opened in 3D.',
  floorTitle: 'Floor',
  floorInfo: 'Cuts the map by height: the chosen floor in full, the others faded.',
  floorAll: 'All',
  floorAllHint: 'No cut: every floor drawn in full.',
  floorRankFmt: (rank) => (rank === 0 ? 'Low' : `Floor ${rank}`),
  floorChipHintFmt: (label, rings) => `${label}: ${rings === 0 ? 'no rings' : `${rings} ring${rings > 1 ? 's' : ''}`}`,
  floorHeight: 'Height',
  floorHeightAria: 'Cut height',
  floorHeightNeedsCut: 'Choose a floor to set the height.',
  floorHeightFollowing: 'The floor follows the open card: turn that off to set the height.',
  floorFollow: 'Floor of the open card',
  floorFollowHint: 'The cut follows the floor of the player whose card is open.',
  floorFollowOnFmt: (label) => `Followed floor: ${label}`,
} satisfies ReliefText
