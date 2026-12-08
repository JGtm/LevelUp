/**
 * useTacticalFondVariante — LE FOND que le plan de l'onglet Tactique pose : son URL et la variante
 * RÉELLEMENT chargée. La variante demandée est `plan` quand le réglage « Fond » du rejeu 2D le veut (ou veut le
 * `relief`, dont le plan est le fond de base : `useTacticalRelief` le remplace par la toile du relief) ET que la carte
 * en porte une ; sinon la place du rendu, tenue par `vue3d` (le satellite) quand le calage servi l'annonce, par `rendu`
 * sinon (`resolveImageVariant`). Si l'image plan ou satellite ne se charge pas, le rendu est posé en repli
 * et la variante dite est `rendu`. Le fond (`TacticalPlanFond`) et la carte (`TacticalPlanCard`) lisent la MÊME
 * décision ici — les deux appels partagent les mêmes requêtes en cache.
 *
 * Rien n'est demandé avant que le sidecar du fond ait dit si la carte a une image plan ou satellite (sinon le rendu
 * serait téléchargé pour rien).
 *
 * `pending` : l'image demandée se télécharge, le fond précédent reste posé en attendant (cf. `useTacticalMapBackgroundImage`).
 */
import { useMapViewPreferences } from '@/features/match-replay/settings/useMapViewPreferences'
import { resolveImageVariant, type MapBackgroundImageVariant } from '@/lib/replay/mapBackgroundVariant'

import { useTacticalMapBackgroundImage, useTacticalMapPlanImage } from './queries'

export function useTacticalFondVariante(
  playerSlug: string,
  mapId: string,
): { url: string | null; variante: MapBackgroundImageVariant; pending: boolean } {
  const { backgroundStyle } = useMapViewPreferences(mapId)
  const { planImage, vue3dOffered, pending } = useTacticalMapPlanImage(playerSlug, mapId)
  const demandee = resolveImageVariant(backgroundStyle, planImage, vue3dOffered)
  // Rien n'est demandé avant que le sidecar ait dit ce que la carte offre : le rendu ou le plan serait téléchargé pour rien.
  return useTacticalMapBackgroundImage(playerSlug, mapId, !pending, demandee)
}
