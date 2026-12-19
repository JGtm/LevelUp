/**
 * queriesRelief — LES LECTURES DU RELIEF DU FOND d'une carte de l'onglet Tactique.
 *
 *   - `useTacticalMapOffers` : ce que le sidecar du fond annonce (une image plan, un relief, une image satellite) ; même requête que
 *     le calage, rien de plus n'est chargé ;
 *   - `tacticalReliefSource` : où lire les deux fichiers du relief (`…/tactical/{map}/background.relief.json` et
 *     `…/background.png?variante=relief`) et sous quelles clés, pour la lecture commune des vues 2D
 *     (`useReliefView`) ;
 *   - `useTacticalBackgroundElement` : le fond de base DÉCODÉ (un élément image), seulement quand une coupe doit le
 *     moduler — le plan lit son fond par une URL d'objet, qu'un canvas ne peut pas moduler sans l'avoir décodé.
 *
 * Tout est propre à la CARTE (clés sans joueur ni langue, figé entre deux cuissons) : une carte sans relief répond
 * 404 sur le sidecar, cas nominal, jamais une erreur affichée.
 */
import { useQuery } from '@tanstack/react-query'
import { useEffect } from 'react'

import { queryKeys } from '@/lib/query/keys'
import { backgroundImagePath, hasVue3d, reliefDataPath, type MapBackgroundImageVariant } from '@/lib/replay/mapBackgroundVariant'
import type { ReliefFilesSource } from '@/lib/replay/reliefQueries'
import { useAppShellStore } from '@/stores/appShellStore'

import { useTacticalMapBackgroundSidecarQuery } from './queries'

/** Ce que le sidecar du fond d'une carte annonce. */
export interface TacticalMapOffers {
  /** Le nom de l'image plan, ou `undefined` (carte sans plan ou sans fond figé). */
  planImage: string | undefined
  /** Le sidecar porte un relief (`reliefImage` et `reliefData`). */
  reliefOffered: boolean
  /** Le calage servi annonce l'image satellite (`vue3dImage`) : elle prend la place du rendu. */
  vue3dOffered: boolean
}

export function useTacticalMapOffers(playerSlug: string, mapId: string): TacticalMapOffers {
  const { data } = useTacticalMapBackgroundSidecarQuery(playerSlug, mapId)
  return { planImage: data?.planImage, reliefOffered: !!data?.reliefImage && !!data.reliefData, vue3dOffered: hasVue3d(data) }
}

/** Où lire le relief d'une carte du titre `titleSlug`, pour le joueur `playerSlug` (la route est derrière l'ownership). */
export function tacticalReliefSource(titleSlug: string, playerSlug: string, mapId: string): ReliefFilesSource {
  const imageBase = `/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/background.png`
  return {
    dataKey: queryKeys.tacticalMapReliefData(titleSlug, mapId),
    dataPath: reliefDataPath(imageBase),
    imageKey: queryKeys.tacticalMapReliefImage(titleSlug, mapId),
    imagePath: backgroundImagePath(imageBase, 'relief'),
  }
}

/** decodeImage rend l'élément une fois l'image RÉELLEMENT décodée. */
function decodeImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('image de fond : échec du décodage'))
    img.src = url
  })
}

/**
 * useTacticalBackgroundElement décode le fond de base posé (`url`, l'URL d'objet de `useTacticalMapBackgroundImage`) quand
 * `enabled` ; `null` sinon ou tant qu'il se décode. Un échec laisse le fond non modulé : jamais d'erreur affichée, mais journalisé une fois
 * (`failed` le dit, pour que le plan cesse d'attendre).
 */
export function useTacticalBackgroundElement(
  mapId: string,
  variante: MapBackgroundImageVariant,
  url: string | null,
  enabled: boolean,
): { element: HTMLImageElement | null; failed: boolean } {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const { data, error } = useQuery({
    queryKey: queryKeys.tacticalMapBackgroundElement(titleSlug, mapId, variante),
    queryFn: () => decodeImage(url ?? ''),
    enabled: enabled && !!url && !!mapId,
    staleTime: Infinity,
    gcTime: Infinity,
    retry: false,
  })
  useEffect(() => {
    if (error) console.warn(`[relief-view] décodage du fond de base impossible, la coupe ne module plus le fond : ${String(error)}`)
  }, [error])
  return { element: data ?? null, failed: error !== null }
}
