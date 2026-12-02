/**
 * useOrientationDuPlan — L'ORIENTATION D'UN PLAN DE L'ONGLET TACTIQUE, sur SA zone d'affichage.
 *
 * Les deux plans (placement et réapparitions) lisent les préférences de carte du rejeu
 * (`useMapViewPreferences`) : le choix retenu pour la carte prime toujours ; sans choix (Auto), la règle du rejeu
 * s'applique à la carte et à la zone que le plan occupe. Cette zone est la largeur utile du conteneur du cadre
 * (`zoneRef` : sa largeur moins la marge de la légende) par la hauteur que la fenêtre lui laisse
 * (`useHauteurDuPlan`, la règle de la toile du rejeu) : l'une et l'autre ne dépendent pas de l'orientation, donc
 * la règle ne court pas après sa propre sortie. Le choix se lit ET s'écrit (`orientation`) : la clé est celle du rejeu.
 *
 * AU PLEIN CADRE la zone n'est plus bornée par la fenêtre vue depuis la barre d'onglets : elle prend toute la place que lui
 * laisse la page, et c'est sa hauteur MESURÉE (au pas de 8 px, comme la règle du rejeu) qui borne le cadre. Le plan se redessine
 * à sa nouvelle taille. Tant que la zone n'est pas mesurée, la règle de la fenêtre s'applique.
 *
 * Rend aussi `hauteurMax` : la même mesure sert à poser le cadre (`boiteDuPlan`).
 */
import { useCallback, type RefObject } from 'react'

import { useMapViewPreferences, type MapViewPreferences } from '@/features/match-replay/settings/useMapViewPreferences'
import { useObservedWidth } from '@/lib/layout/useObservedWidth'
import type { Dimensions } from '@/lib/replay/orientation'
import { useContentWidth } from '@/lib/replay/useContentWidth'

import { useHauteurDuPlan } from './useHauteurDuPlan'

/** Le pas de la hauteur mesurée au plein cadre : celui de la règle du rejeu. Une variation plus fine ne redessine rien. */
const PAS_HAUTEUR_PX = 8
/** En dessous, un plan ne se lit plus : la page défile plutôt que de le rétrécir. */
const HAUTEUR_MIN_PX = 240

/** L'orientation retenue pour la carte, lue et écrite : `retained` vaut `null` pour « Auto ». */
export type OrientationReglable = Pick<MapViewPreferences, 'retained' | 'setTurns'>

export interface OrientationDuPlan extends Pick<MapViewPreferences, 'turns'> {
  /** La hauteur que la fenêtre (ou, au plein cadre, la zone) laisse au cadre du plan, en px. */
  hauteurMax: number
  /** À poser sur le conteneur du cadre : c'est sa largeur utile (et, au plein cadre, sa hauteur) qu'on mesure. */
  zoneRef: (el: HTMLElement | null) => void
  orientation: OrientationReglable
}

/** La hauteur du contenu de `el` : sa hauteur sans les bordures ni les marges intérieures, en pixels entiers. */
function contentHeightOf(el: HTMLElement): number {
  const style = getComputedStyle(el)
  const inner = el.clientHeight - (parseFloat(style.paddingTop) || 0) - (parseFloat(style.paddingBottom) || 0)
  return Math.max(Math.floor(inner), 0)
}

/**
 * @param mapId  la carte (clé du choix retenu) ; vide = aucune carte connue.
 * @param carte  la carte posée droite, en unités monde (`dimensionsDuPlan`) ; `null` = inconnue.
 * @param carteRef  l'élément qui porte le plan ET son chrome (`useHauteurDuPlan`).
 * @param cadreRef  le cadre du fond.
 * @param pleinCadre  le plan occupe toute la page : sa hauteur est celle de sa zone.
 */
export function useOrientationDuPlan(
  mapId: string,
  carte: Dimensions | null,
  carteRef: RefObject<HTMLElement | null>,
  cadreRef: RefObject<HTMLElement | null>,
  pleinCadre = false,
): OrientationDuPlan {
  const hauteurFenetre = useHauteurDuPlan(carteRef, cadreRef)
  const { width, ref: largeurRef } = useContentWidth()
  // `useObservedWidth` rend ce que sa mesure lit : ici une hauteur, rangée sous le nom de ce qu'elle est.
  const { width: hauteurDeLaZone, ref: hauteurRef } = useObservedWidth(contentHeightOf)
  const zoneRef = useCallback(
    (el: HTMLElement | null) => {
      largeurRef(el)
      hauteurRef(pleinCadre ? el : null)
    },
    [largeurRef, hauteurRef, pleinCadre],
  )
  const hauteurMax =
    pleinCadre && hauteurDeLaZone > 0
      ? Math.max(Math.floor(hauteurDeLaZone / PAS_HAUTEUR_PX) * PAS_HAUTEUR_PX, HAUTEUR_MIN_PX)
      : hauteurFenetre
  const { turns, retained, setTurns } = useMapViewPreferences(mapId, { carte, boite: { largeur: width, hauteur: hauteurMax } })
  return { turns, hauteurMax, zoneRef, orientation: { retained, setTurns } }
}
