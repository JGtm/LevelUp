/**
 * cardGabarit.ts — LES COTES DE LA FICHE DE JOUEUR, une seule fiche en trois formes.
 *
 * UNE FICHE, TROIS FORMES. La ligne (`'ligne'`, colonne du Standard), la tuile (`'tuile'`, rangée du
 * Cinéma) et la mini (`'mini'`, grandes équipes) partagent le même squelette : un nom, des cellules
 * d'équipement, les compteurs F / M / A, une colonne d'actions, et le bouclier au-dessus de la santé sur toute
 * la largeur. Seules les cotes changent d'une forme à l'autre : elles sont ici, en nombres, et la fiche les pose en
 * variables CSS (`ui/ficheVars.ts`) que la feuille `styles/replay-card.css` lit. Les composants reçoivent des
 * nombres et des booléens, jamais un mot de densité, et aucune cote ne revient en constante locale d'un composant
 * (`ui/cardGabarit.guard.test.ts`).
 *
 * `minW` est la largeur MINIMALE de la fiche ; la rangée et la colonne la font grandir (la colonne du nom absorbe
 * l'excédent), jamais rétrécir. `heightPx` est sa hauteur, la même vivante, morte, sélectionnée, suivie, masquée
 * ou en attente : tout emplacement est réservé.
 */

/** Les trois formes de la fiche. */
export type FicheForme = 'ligne' | 'tuile' | 'mini'

export interface FicheGabarit {
  forme: FicheForme
  /** Largeur minimale, bordures et marges comprises, px. */
  minW: number
  /** Hauteur, bordures comprises, px. */
  heightPx: number
  /** Marges intérieures, px. */
  padTop: number
  padBottom: number
  padLeft: number
  padRight: number
  /** Écart entre colonnes et entre rangées, px. */
  colGapPx: number
  rowGapPx: number
  /** Largeur minimale de la colonne du nom, du bloc F / M / A (0 : absent) et de la colonne des actions (boutons et marge droite comprises). */
  nameColW: number
  kdaColW: number
  actionsColW: number
  /** Hauteur de la rangée du nom, des cellules d'équipement (0 : absentes ; sur la ligne elles partagent la rangée du nom) et de la zone des barres. */
  nameRowPx: number
  kitRowPx: number
  barsPx: number
  /** Hauteur du bouclier (au-dessus) et de la santé. */
  shieldPx: number
  healthPx: number
  /** Tailles de texte : nom, F / M / A, compte à rebours, états des places en attente. */
  namePx: number
  kdaPx: number
  respawnPx: number
  seatTextPx: number
  /** Côté d'un bouton d'action, de son icône, écart entre les deux boutons. */
  actionBtnPx: number
  actionIconPx: number
  actionGapPx: number
  /** Marge intérieure à droite des boutons d'action : la même que la marge gauche de la fiche. */
  actionsMarginPx: number
  /** Vrai = le compte à rebours s'écrit sous sa forme courte (« Réapp. 4,2 s »). */
  respawnShort: boolean
}

/** Bordure et rayon communs aux trois formes. */
const BORDURE_PX = 1
export const RAYON_FICHE_PX = 8

/** Côté de la pastille de camp devant le nom. */
export const PASTILLE_CAMP_PX = 7

/**
 * Les cellules d'équipement (ligne et tuile), 95 px en tout : arme en main, seconde arme, grenade, équipement,
 * objectif porté, séparées de `ecartPx`. La grenade et l'équipement portent leur icône et un nombre (stock,
 * charges) ; la seconde arme est une vignette discrète.
 */
export const COTES_KIT = Object.freeze({
  mainW: 25,
  mainIconH: 10,
  secondeW: 12,
  secondeIconH: 5,
  grenadeW: 18,
  equipementW: 18,
  objectifW: 10,
  iconPx: 11,
  objectifIconPx: 10,
  nombrePx: 10,
  ecartPx: 3,
  hauteurPx: 16,
  /** Opacité de la seconde arme. */
  secondeOpacite: 0.45,
} as const)

/** La largeur du bloc des cellules : cinq cellules et quatre écarts. */
export const LARGEUR_KIT_PX =
  COTES_KIT.mainW + COTES_KIT.secondeW + COTES_KIT.grenadeW + COTES_KIT.equipementW + COTES_KIT.objectifW +
  4 * COTES_KIT.ecartPx

/** Ce que chaque forme a de propre ; le reste est calculé (`fiche`). */
type CotesDeForme = Omit<FicheGabarit, 'minW' | 'heightPx' | 'padLeft' | 'padRight' | 'colGapPx' | 'actionsMarginPx' | 'forme'>

function fiche(forme: FicheForme, c: CotesDeForme): FicheGabarit {
  // La marge à droite des boutons est celle de la marge gauche : les boutons ne collent pas à la bordure.
  const padLeft = 6
  const padRight = 3
  const actionsMarginPx = padLeft
  const colGapPx = 4
  const avecKit = forme === 'tuile'
  const heightPx =
    2 * BORDURE_PX + c.padTop + c.nameRowPx + c.rowGapPx + (avecKit ? c.kitRowPx + c.rowGapPx : 0) + c.barsPx + c.padBottom
  // La ligne met nom, cellules et F / M / A sur une rangée ; la tuile range les cellules sous le nom ; la mini n'a que le nom.
  const contenu =
    forme === 'ligne'
      ? c.nameColW + colGapPx + LARGEUR_KIT_PX + colGapPx + c.kdaColW
      : forme === 'tuile'
        ? LARGEUR_KIT_PX
        : c.nameColW
  const minW = 2 * BORDURE_PX + padLeft + padRight + contenu + c.actionsColW
  return Object.freeze({ forme, minW, heightPx, padLeft, padRight, colGapPx, actionsMarginPx, ...c })
}

export const GABARIT_FICHE: Readonly<Record<FicheForme, FicheGabarit>> = Object.freeze({
  ligne: fiche('ligne', {
    padTop: 7, padBottom: 6, rowGapPx: 4,
    nameColW: 84, kdaColW: 54, actionsColW: 22,
    nameRowPx: 16, kitRowPx: 16, barsPx: 12, shieldPx: 4, healthPx: 3,
    namePx: 12.5, kdaPx: 12, respawnPx: 10.5, seatTextPx: 9.5,
    actionBtnPx: 16, actionIconPx: 11, actionGapPx: 3, respawnShort: false,
  }),
  tuile: fiche('tuile', {
    padTop: 7, padBottom: 6, rowGapPx: 4,
    nameColW: 54, kdaColW: 38, actionsColW: 22,
    nameRowPx: 14, kitRowPx: 16, barsPx: 12, shieldPx: 4, healthPx: 3,
    namePx: 11.5, kdaPx: 10.5, respawnPx: 10, seatTextPx: 9.5,
    actionBtnPx: 16, actionIconPx: 11, actionGapPx: 3, respawnShort: true,
  }),
  mini: fiche('mini', {
    padTop: 6, padBottom: 5, rowGapPx: 3,
    nameColW: 54, kdaColW: 0, actionsColW: 19,
    nameRowPx: 14, kitRowPx: 0, barsPx: 9, shieldPx: 3, healthPx: 2,
    namePx: 11, kdaPx: 0, respawnPx: 10, seatTextPx: 9.5,
    actionBtnPx: 13, actionIconPx: 9, actionGapPx: 2, respawnShort: true,
  }),
})

/**
 * L'OURLET EXTÉRIEUR à réserver autour d'une fiche : les anneaux (translocation, capteur, éclairs de l'écran)
 * se dessinent jusqu'à 5 px hors du bord, et l'anneau de focus à 6 px. Un conteneur qui défile (la colonne du
 * Standard) le garde en marge intérieure pour ne pas les rogner.
 */
export const OURLET_FICHE_PX = 6

/**
 * LES COTES DE LA RANGÉE (Cinéma) : deux camps de fiches autour du bandeau de score.
 * Ce sont des cotes de mise en page, pas de fiche : `model/rowLayout.ts` les lit, et rien ne les
 * recopie. `ficheMinW` est le MINIMUM d'une tuile de rangée (celui de la forme `'tuile'`) ; au-delà, la rangée
 * répartit la place du corps à parts égales. `scoreCellW` est la largeur de la cellule du score. `ecartFiches`
 * sépare deux fiches voisines. La marge latérale du corps, de chaque côté, est une cote PAR CADRE
 * (`cotesCorps.ts`).
 */
export const COTES_RANGEE = Object.freeze({
  ficheMinW: GABARIT_FICHE.tuile.minW,
  ecartFiches: 6,
  scoreCellW: 270,
} as const)

/**
 * LES COTES DE LA RANGÉE EN GRANDE ÉQUIPE : par camp, des EMPLACEMENTS de deux fiches mini empilées au lieu
 * d'une tuile par place. `emplacementsParCamp` est le nombre d'emplacements que la règle de tenue
 * (`model/rowLayout.ts`) compte par camp, `fichesParEmplacement` le nombre de fiches empilées dans chacun : un
 * camp se range donc jusqu'à leur produit, au-delà la rangée cède la place à la colonne. `ficheMinW` est le
 * MINIMUM d'une mini (celui de la forme `'mini'`) ; au-delà, les emplacements se partagent la place à parts
 * égales. `ecartEmplacementPx` sépare deux fiches d'un même emplacement. L'écart entre emplacements, le score et
 * les marges sont ceux de `COTES_RANGEE`.
 */
export const COTES_RANGEE_GRANDE_EQUIPE = Object.freeze({
  emplacementsParCamp: 6,
  fichesParEmplacement: 2,
  ficheMinW: GABARIT_FICHE.mini.minW,
  ecartEmplacementPx: 6,
} as const)

/**
 * LES COTES DE LA COLONNE DU STANDARD pour la fiche : écart entre deux lignes et entre deux minis d'une paire,
 * écart entre les camps, et l'en-tête d'un camp (hauteur, pastille, écart, texte).
 */
export const COTES_COLONNE_FICHES = Object.freeze({
  ecartLignesPx: 6,
  ecartPairesPx: 6,
  ecartCampsPx: 14,
  enteteCampPx: 20,
  pastilleEnteteCampPx: 8,
  ecartEnteteCampPx: 8,
  enteteCampTextePx: 12,
  /** Hauteur et taille de texte de l'en-tête de colonnes (F / M / A) sous le premier camp. */
  enteteColonnesPx: 16,
  enteteColonnesTextePx: 10.5,
} as const)

/**
 * LES COTES DU BLOC « À L'INSTANT » de la fiche du joueur (`ui/ReplayPlayerNow.tsx`), en px. Le bloc
 * est une pile de rangées à écart constant : une rangée de jauge est une grille de trois colonnes
 * (libellé, piste, valeur), une rangée d'arme, de grenade ou d'équipement porte une vignette suivie
 * de son texte.
 */
export const COTES_BLOC_INSTANT = Object.freeze({
  /** Écart entre deux rangées, et entre les colonnes d'une rangée. */
  ecart: 8,
  /** Hauteur de la piste d'une jauge et rayon de ses coins. */
  jaugePx: 5,
  jaugeRayonPx: 3,
  /** Largeur de la colonne du libellé d'une jauge, et de celle de sa valeur. */
  jaugeLibelleW: 62,
  jaugeValeurW: 30,
  /** Part de l'encre du thème dans la piste d'une jauge, en pour-cent. */
  pistePct: 10,
  /** Largeur et hauteur de la vignette d'une arme. */
  armeIconeW: 24,
  armeIconeH: 11,
  /** Côté de la vignette d'une grenade et de celle de l'équipement. */
  grenadeIconePx: 13,
  equipementIconePx: 13,
  /** Hauteur du corps de l'encadré « Éliminé » du bloc, sur une ligne. */
  corpsEliminePx: 35,
} as const)
