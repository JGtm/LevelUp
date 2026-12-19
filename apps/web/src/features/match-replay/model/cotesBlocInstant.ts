/**
 * cotesBlocInstant.ts — LES COTES DU BLOC « À L'INSTANT » (`ui/ReplayPlayerNow.tsx`), en pixels : la boîte, la zone
 * fixe des deux jauges et les cases nommées de l'inventaire (deux armes, grenades, équipement). Source unique : le
 * composant les lit ici, jamais un nombre écrit dans le rendu.
 *
 * LE BLOC NE CHANGE JAMAIS DE TAILLE : la zone des jauges a une hauteur fixe (elle porte le décompte de réapparition à
 * la place des barres) et chaque case a la sienne, vivant ou mort. Les cotes sont relevées sur la maquette de la
 * fiche détaillée et appliquées en `style`.
 */
export const COTES_BLOC_INSTANT = Object.freeze({
  /** La boîte : rayon, marge intérieure et écart entre ses trois zones (jauges, armes, grenades et équipement). */
  boite: Object.freeze({ rayonPx: 10, margeIntPx: 10, ecartPx: 10 }),
  /** La zone des deux jauges : hauteur fixe, hauteur d'une rangée, colonnes (libellé, piste, valeur) et leur écart. */
  jauges: Object.freeze({
    zonePx: 34,
    rangeePx: 15,
    libelleW: 54,
    valeurW: 52,
    ecartColonnesPx: 8,
    taillePx: 11.5,
    boucliersPx: 8,
    santePx: 6,
    rayonPx: 2,
    /** Part de l'encre du thème dans la piste, en pour-cent : la même que la piste des petites fiches. */
    pistePct: 10,
  }),
  /** Le décompte de réapparition, qui prend la place des barres : corps du texte. */
  decompte: Object.freeze({ taillePx: 12.5 }),
  /** Les cases : écart entre deux, rayon, marges intérieures, corps du nom et de la mention (« en main »). */
  cases: Object.freeze({
    ecartPx: 6,
    rayonPx: 8,
    margeVerticalePx: 7,
    margeLateralePx: 8,
    nomPx: 11.5,
    mentionPx: 10,
    /** Part du premier plan du thème dans le fond d'une case désignée (en main, grenade prête), et dans son contour. */
    designeeFondPct: 8,
    designeeContourPct: 38,
    /** Part du premier plan du thème dans le fond d'une case au repos, et dans la piste de la barre de chargeur, en pour-cent. */
    reposFondPct: 3,
    pistePct: 13,
    /** L'estompe de l'arme en réserve, d'un équipement sans charge, et de toutes les cases d'un joueur éliminé. */
    reserveOpacite: 0.5,
    equipementVideOpacite: 0.55,
    eteinteOpacite: 0.34,
  }),
  /** Une case d'arme : hauteur, vignette (largeur, hauteur), corps des munitions et de la réserve, hauteur de la barre de chargeur. */
  arme: Object.freeze({ hauteurPx: 66, iconeW: 50, iconeH: 17, munitionsPx: 14, reservePx: 10.5, barrePx: 3 }),
  /** Une case de grenade ou d'équipement : hauteur, côté de la vignette, corps du stock, pastilles de charge (côté, écart). */
  objet: Object.freeze({ hauteurPx: 54, iconePx: 18, stockPx: 14, pastillePx: 7, pastilleEcartPx: 4, pastillesMax: 6 }),
})
