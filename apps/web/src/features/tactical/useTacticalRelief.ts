/**
 * useTacticalRelief — LE FOND RELIEF, SES TRAITS ET LA COUPE PAR ÉTAGE du plan de l'onglet Tactique, en un seul
 * hook que la carte du plan (placement) et celle des réapparitions appellent chacune.
 *
 * Il branche la lecture commune des vues 2D (`useReliefView`) sur ce que la Tactique sait d'une carte : son sidecar
 * (une image plan ? un relief ?), le fond de base que `useTacticalFondVariante` charge (le plan, ou la place du rendu : le satellite annoncé, le rendu sinon), et le
 * style de fond du rejeu 2D (`useMapViewPreferences`, une seule clé lue et écrite des deux côtés) ; les traits du
 * relief sont ceux du fond Relief, sans interrupteur.
 *
 * CE QUE LA COUPE FAIT ICI : le fond la suit (relief teinté, ou plan/rendu modulé par son masque), les traits aussi,
 * et deux calques seulement portent une hauteur — les zones nommées de la lecture de placement et celles de la
 * lecture des réapparitions (`zonesInCut`). Tout autre calque reste entier, ce que la légende du plan dit.
 *
 * LE PLAN PRÉCÉDENT RESTE POSÉ pendant qu'un fond ou un étage se prépare : `pending` le dit (la coupe se calcule, le fond de base se
 * télécharge ou se décode, le relief se charge), pour que le plan s'atténue sous « Mise à jour… » au lieu de se vider ou de montrer un
 * instant le fond non modulé.
 *
 * Le fond de base n'est décodé (`useTacticalBackgroundElement`) que lorsqu'une coupe doit le moduler. La coupe est tenue par
 * la vue (elle survit au changement de lecture) ; elle repart de « Tout » pour une autre carte, et à l'ouverture de l'onglet, et n'est jamais
 * persistée.
 */
import { useEffect, useMemo } from 'react'

import { useMapViewPreferences } from '@/features/match-replay/settings/useMapViewPreferences'
import { resolveBackgroundVariant, type MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'
import type { QuarterTurns } from '@/lib/replay/orientation'
import { useReliefInks } from '@/lib/replay/useReliefInks'
import { useReliefView, type ReliefView } from '@/lib/replay/useReliefView'
import { useAppShellStore } from '@/stores/appShellStore'

import { useTacticalMapOffers, tacticalReliefSource, useTacticalBackgroundElement } from './queriesRelief'
import { useTacticalFondVariante } from './useTacticalFondVariante'

/** Ce que les commandes et le plan lisent : la vue du relief, plus le moyen de changer le fond. */
export interface TacticalRelief extends ReliefView {
  /** Change et retient le style de fond (la clé du rejeu 2D). */
  setStyle: (style: MapBackgroundVariant) => void
  /** Le calage servi annonce l'image satellite : elle tient la place du rendu dans le choix des fonds. */
  vue3dOffered: boolean
}

export function useTacticalRelief(
  playerSlug: string,
  mapId: string,
  turns: QuarterTurns,
  cut: number | null,
  onCut: (z: number | null) => void,
): TacticalRelief {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const { backgroundStyle, setBackgroundStyle } = useMapViewPreferences(mapId)
  const { planImage, reliefOffered, vue3dOffered } = useTacticalMapOffers(playerSlug, mapId)
  const planAvailable = !!planImage
  // Le fond VOULU, avant tout échec de lecture : il décide des traits et de ce qu'il faut charger.
  const wanted = resolveBackgroundVariant(backgroundStyle, planAvailable, { available: reliefOffered, failed: false }, vue3dOffered)
  const base = useTacticalFondVariante(playerSlug, mapId)
  // Le fond de base se décode pour être modulé, seulement quand une coupe est choisie sur un fond qui n'est pas le relief.
  const modulation = reliefOffered && wanted !== 'relief' && cut !== null
  const { element, failed: decodageEnEchec } = useTacticalBackgroundElement(mapId, base.variante, base.url, modulation)
  // LE FOND DE BASE EST PERDU : il n'a pas pu être décodé, ou son téléchargement est terminé sans image. La coupe ne le module plus, le fond
  // de base reste posé tel quel et le plan cesse d'attendre.
  const baseAbsente = modulation && (decodageEnEchec || (base.url === null && !base.pending))
  useEffect(() => {
    if (baseAbsente && !decodageEnEchec) console.warn('[relief-view] fond de base indisponible, la coupe ne module plus le fond')
  }, [baseAbsente, decodageEnEchec])
  const files = useMemo(
    () => (reliefOffered && playerSlug && mapId ? tacticalReliefSource(titleSlug, playerSlug, mapId) : null),
    [reliefOffered, titleSlug, playerSlug, mapId],
  )
  const ink = useReliefInks()
  const view = useReliefView({
    files,
    cut,
    onCut,
    style: backgroundStyle,
    wanted,
    planAvailable,
    vue3dOffered,
    turns,
    ink,
    baseImage: element,
    baseIsPlan: base.variante === 'plan',
    baseFailed: baseAbsente,
  })
  return { ...view, pending: view.pending || base.pending, setStyle: setBackgroundStyle, vue3dOffered }
}
