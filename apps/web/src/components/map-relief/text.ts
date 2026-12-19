/**
 * Textes des commandes du fond Relief des vues 2D sans panneau « Vue » (onglet Tactique, « Occupation du
 * terrain ») — dictionnaire partagé par ces deux vues : chaque langue de `config/locales.toml` figure ici
 * (parité par typage). Le rejeu a le sien (`features/match-replay/i18n/relief.i18n.ts`), qui y ajoute le langage des
 * anneaux des marqueurs.
 *
 * LES ÉTAGES SONT DES RANGS, JAMAIS DES HAUTEURS (décision D-14) : une unité du jeu vaut environ 3 m. Le rang 0 est
 * « Bas », les suivants « Étage 1 », « Étage 2 »…
 */
import type { Locale } from '@/lib/i18n/locale'

export interface ReliefViewText {
  /** La pilule « Fond » et ses trois valeurs. */
  backgroundLabel: string
  plan: string
  render: string
  relief: string
  /** La valeur « Satellite » (variante `vue3d`) : offerte à la place du rendu quand le calage servi l'annonce, et son infobulle. */
  vue3d: string
  vue3dHint: string
  /** Infobulle de la valeur « Relief ». */
  reliefHint: string
  /** La part du relief tirée du maillage de navigation (D-16), ajoutée à l'infobulle de « Relief » quand elle est connue. */
  reliefMeshFmt: (percent: number) => string
  /** La pilule « Étage » : étiquette, infobulle de l'étiquette, « Tout » et son infobulle. */
  floorLabel: string
  floorInfo: string
  floorAll: string
  floorAllHint: string
  /** Le libellé d'un étage par son rang : 0 = « Bas », puis « Étage 1 »… */
  floorRankFmt: (rank: number) => string
  /** Nom accessible du curseur de hauteur. */
  floorHeightAria: string
  /** Le libellé du curseur de hauteur (panneau des réglages), et pourquoi il est grisé quand aucune coupe n'est choisie. */
  floorHeight: string
  floorHeightNeedsCut: string
}

export const RELIEF_VIEW_TEXT: Record<Locale, ReliefViewText> = {
  fr: {
    backgroundLabel: 'Fond',
    plan: 'Plan',
    render: 'Rendu',
    relief: 'Relief',
    vue3d: 'Satellite',
    vue3dHint: 'La carte vue de dessus avec ses textures, rendue par la scène 3D.',
    reliefHint:
      'Le terrain vu de dessus : plus clair plus haut, ombré depuis le haut à gauche de l’écran, découpé à la zone jouable.',
    reliefMeshFmt: (percent) => `Relief tiré du maillage de navigation sur ${percent} % de la carte.`,
    floorLabel: 'Étage',
    floorInfo:
      'Coupe du terrain par hauteur : l’étage choisi s’affiche en plein, les étages du dessous pâles, ceux du dessus presque effacés.',
    floorAll: 'Tout',
    floorAllHint: 'Aucune coupe : tous les étages en plein.',
    floorRankFmt: (rank) => (rank === 0 ? 'Bas' : `Étage ${rank}`),
    floorHeightAria: 'Hauteur de la coupe',
    floorHeight: 'Hauteur',
    floorHeightNeedsCut: 'Choisissez un étage pour régler la hauteur.',
  },
  en: {
    backgroundLabel: 'Background',
    plan: 'Plan',
    render: 'Render',
    relief: 'Relief',
    vue3d: 'Satellite',
    vue3dHint: 'The map seen from above with its textures, rendered by the 3D scene.',
    reliefHint:
      'The terrain seen from above: lighter where higher, shaded from the upper left of the screen, cut to the playable area.',
    reliefMeshFmt: (percent) => `Relief taken from the navigation mesh on ${percent}% of the map.`,
    floorLabel: 'Floor',
    floorInfo:
      'Terrain cut by height: the chosen floor is drawn in full, floors below pale, floors above almost erased.',
    floorAll: 'All',
    floorAllHint: 'No cut: every floor drawn in full.',
    floorRankFmt: (rank) => (rank === 0 ? 'Low' : `Floor ${rank}`),
    floorHeightAria: 'Cut height',
    floorHeight: 'Height',
    floorHeightNeedsCut: 'Choose a floor to set the height.',
  },
}
