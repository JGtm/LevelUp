/**
 * cotesFicheInstant.ts — LES COTES DES SECTIONS DE LA FICHE DU JOUEUR « À L'INSTANT » : l'identité, les lignes
 * libellé / valeur, le tableau des éliminations, le tableau de l'équipement, la rangée
 * des médailles, les groupes séparés d'un filet. Source unique : les composants de `ui/fiche/` les lisent
 * ici, jamais un nombre écrit dans le rendu.
 *
 * Elles sont relevées sur la maquette de la fiche détaillée. Le bloc « À l'instant » (`ReplayPlayerNow`) a
 * les siennes (`COTES_BLOC_INSTANT`, `cotesBlocInstant.ts`) ; l'écart entre les sections de la fiche est celui de la colonne du
 * Standard et de la fenêtre (`COTES_FICHE_STANDARD`, `COTES_FENETRE_FICHE`), source unique de chaque surface.
 */
import { COTES_FENETRE_FICHE } from './cotesFenetreFiche'
import { COTES_FICHE_STANDARD } from './cotesFicheStandard'

/** Qui fait défiler la fiche : la colonne du Standard (`outer`) ou la fenêtre du Cinéma (`internal`). */
export type FicheSurface = 'outer' | 'internal'

export const COTES_FICHE_INSTANT = Object.freeze({
  /** L'écart entre deux sections du corps, selon la surface qui le porte. */
  ecartSectionsPx: { outer: COTES_FICHE_STANDARD.ecartBlocsPx, internal: COTES_FENETRE_FICHE.ecartBlocsPx },
  /**
   * La rangée d'identité, collée en haut dans les deux cadres : sa hauteur, l'écart entre ses éléments, le nom du
   * joueur qui ouvre la liste (hauteur, marge intérieure, rayon, écart, chevron), la pastille de camp, le corps du nom,
   * du camp et du triplet, la marge d'une barre oblique, et les boutons carrés (flèches, croix : côté, rayon, icône).
   */
  identite: Object.freeze({
    hauteurPx: 40,
    ecartPx: 6,
    declencheur: Object.freeze({ hauteurPx: 32, margeIntPx: 6, rayonPx: 7, ecartPx: 7, chevronPx: 12 }),
    pastillePx: 9,
    pastilleRayonPx: 2,
    nomPx: 15.5,
    campPx: 12,
    triplePx: 14,
    separateurMargePx: 2,
    bouton: Object.freeze({ cotePx: 26, rayonPx: 6, iconePx: 14 }),
    /** Le filet qui apparaît sous la rangée dès que le corps a défilé de plus de ce nombre de pixels. */
    filetApresPx: 4,
  }),
  /**
   * La liste des joueurs sous la rangée : deux colonnes égales (un camp chacune), son rayon, sa marge, son écart, sa
   * hauteur maximale (au-delà, elle défile), le titre d'un camp, et une entrée (hauteur, écart, marge, rayon, corps
   * du nom et du triplet, pastille, estompe d'un joueur mort).
   */
  selecteur: Object.freeze({
    ecartSousRangeePx: 2,
    rayonPx: 10,
    margeIntPx: 6,
    ecartColonnesPx: 6,
    hauteurMaxPx: 420,
    titre: Object.freeze({ taillePx: 11, ecartPx: 6, margeIntPx: 6, margeHautePx: 3, margeBassePx: 4, pastillePx: 8 }),
    entree: Object.freeze({
      hauteurPx: 28, ecartPx: 6, margeIntPx: 6, rayonPx: 5, nomPx: 12, triplePx: 10.5, pastillePx: 7, mortOpacite: 0.42,
    }),
  }),
  /**
   * Les deux actions de la fiche, côte à côte : hauteur, rayon, marges de part et d'autre, écart entre l'icône et le
   * texte, corps du texte et de l'icône, écart entre les deux boutons, estompe d'une action indisponible.
   */
  actions: Object.freeze({
    hauteurPx: 24,
    rayonPx: 6,
    margeGauchePx: 7,
    margeDroitePx: 9,
    ecartIconePx: 5,
    taillePx: 11.5,
    iconePx: 12,
    ecartPx: 6,
    indisponibleOpacite: 0.45,
  }),
  /** Une barre d'équilibre entre deux valeurs opposées (infligés / subis) : hauteur, rayon, écart, largeur minimale d'un côté, part de l'encre du thème dans sa piste (en pour-cent). */
  equilibre: Object.freeze({ hauteurPx: 4, rayonPx: 2, ecartPx: 2, minPx: 2, pistePct: 11 }),
  /** Une section : l'écart entre son titre et ses lignes, et entre ses lignes ; corps de son titre. */
  section: Object.freeze({
    ecartPx: 8,
    titrePx: 11.5,
    titreGroupePx: 11,
    /** Un groupe séparé d'un filet (« Totaux du match », « Gestes ») : l'espace entre le filet et son titre. */
    groupeMargeHautePx: 12,
    /** L'écart entre le titre et la capsule « estimation » qui le suit. */
    titreEcartPx: 8,
  }),
  /** La capsule « estimation » : hauteur, marge intérieure, rayon, corps du texte. */
  capsule: Object.freeze({ hauteurPx: 16, margeIntPx: 5, rayonPx: 4, taillePx: 10.5 }),
  /** Une rangée libellé / valeur : écart entre les rangées, entre le libellé et la valeur ; corps du texte. */
  ligne: Object.freeze({ ecartRangeesPx: 5, ecartColonnesPx: 10, taillePx: 12, ecartLibellePx: 6 }),
  /** Le tableau des éliminations : colonnes (libellé souple, à l'instant, part, match), écart, corps, pastille, retrait d'une arme. */
  tableauKills: Object.freeze({
    colonnes: 'minmax(0, 1fr) 62px 40px 40px',
    ecartPx: 8,
    taillePx: 12,
    tailleEntetePx: 10.5,
    tailleArmePx: 11.5,
    pastillePx: 9,
    pastilleRayonPx: 2,
    pastilleEcartPx: 7,
    armeRetraitPx: 28,
  }),
  /** Le tableau de l'équipement : colonnes (famille souple, pris, utilisé, perdu), écart, corps du texte et de l'en-tête. */
  tableauEquipement: Object.freeze({
    colonnes: 'minmax(0, 1fr) 44px 44px 44px',
    ecartPx: 8,
    taillePx: 12,
    tailleEntetePx: 10.5,
  }),
  /** Les médailles : écart entre deux rangées, écart entre deux colonnes, marge haute ; largeur d'une médaille, côté de l'icône, corps du compte. */
  medailles: Object.freeze({
    ecartPx: 10,
    ecartColonnePx: 8,
    margeHautePx: 2,
    largeurPx: 44,
    iconePx: 32,
    ecartVerticalPx: 1,
    taillePx: 11,
    /** Le corps du nom écrit à la place de l'icône d'une médaille sans visuel. */
    nomSansVisuelPx: 9,
  }),
})
