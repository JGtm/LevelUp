/**
 * useVue3dBackground — PRODUIT L'IMAGE SATELLITE (`vue3d`) d'une carte, en arrière-plan, à la première ouverture de la carte en 3D
 * (bureau seulement, ADR 0051).
 *
 * La RÈGLE vit dans `vue3dBackgroundLogic` (`topViewToProduce`) : ce hook lui donne ce que la page sait (capacité du
 * bureau, scène prête, page au repos, fond posé avec son calage servi, bornes des sols du relief que la vue du relief a déjà
 * lues : aucune lecture de plus) et exécute son verdict : demander
 * l'image à la scène (`renderTopDownImage`), l'envoyer au serveur (`putMapVue3d`), puis relire le calage du fond, qui
 * annonce alors l'image : le satellite prend la place du rendu dans le rejeu 2D, « Occupation du terrain » et la Tactique. Ces
 * deux dernières vues lisent les mêmes calages et images (par match ou par carte) : leurs clés sont invalidées avec celles du rejeu.
 *
 * AU REPOS, SANS GÊNER L'AFFICHAGE : le rendu attend un temps mort du navigateur (`requestIdleCallback`) et ne part jamais
 * pendant que la page n'est pas au repos (`idle`) ; une page qui cesse d'être au repos avant le départ annule l'attente
 * (le verdict redevient `null`), et le rendu repart quand elle y revient. UN ESSAI PAR CARTE ET PAR SESSION : l'essai est
 * noté AVANT le rendu, un échec se journalise et ne boucle pas.
 */
import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useMemo, useRef } from 'react'

import type { SceneHandle } from '@jgtm/infinite-theater-3d-scene'

import { putMapVue3d } from '@/lib/replay/queries'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import { floorBoundsOf, topViewToProduce, type TopViewBackground } from './vue3dBackgroundLogic'

/** Le temps que la page laisse au navigateur pour trouver un temps mort, avant de rendre quand même (ms). */
const IDLE_TIMEOUT_MS = 4000

/** Les cartes déjà essayées dans cette session (`topViewKey`) : une carte n'est produite qu'une fois, même après un retour sur la page. */
const attempted = new Set<string>()

/** Ce que la couche 3D donne : la scène a-t-elle chargé sa carte, et la poignée pour lui demander l'image. */
export interface Vue3dScene {
  ready: boolean
  handle: () => SceneHandle | null
}

export interface Vue3dBackgroundInput {
  playerSlug: string | undefined
  matchId: string | undefined
  scene: Vue3dScene
  /** La page est au repos : ni export, ni enregistrement, ni lecture. */
  idle: boolean
  /** Le fond posé par la page (son calage servi, et s'il annonce déjà l'image) ; `null` : pas de fond. */
  background: TopViewBackground | null
  /**
   * Le relief du fond tel que `useReplayRelief` le rend : la commande d'étage porte les bornes des sols (la coupe), et
   * `settled` dit que le relief est lu, illisible ou absent (faux tant qu'il est en vol : la coupe n'est pas connue).
   */
  relief: { settled: boolean; floor: { state: Parameters<typeof floorBoundsOf>[0] } }
}

/** Attend un temps mort du navigateur ; `setTimeout` là où l'API manque. Rend l'annulation. */
function whenIdle(run: () => void): () => void {
  if (typeof window.requestIdleCallback === 'function') {
    const id = window.requestIdleCallback(run, { timeout: IDLE_TIMEOUT_MS })
    return () => window.cancelIdleCallback(id)
  }
  const id = window.setTimeout(run, 250)
  return () => window.clearTimeout(id)
}

export function useVue3dBackground(input: Vue3dBackgroundInput): void {
  const { playerSlug = '', matchId = '', scene, idle, background, relief } = input
  const floors = floorBoundsOf(relief.floor.state)
  const reliefSettled = relief.settled
  const capable = useDeploymentCapability('can_use_game_install')
  const queryClient = useQueryClient()
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const floorMin = floors?.min ?? null
  const floorMax = floors?.max ?? null
  const hasFloors = floors !== null

  const job = useMemo(
    () =>
      topViewToProduce({
        capable,
        sceneReady: scene.ready,
        idle,
        background,
        reliefSettled,
        floors: hasFloors ? { min: floorMin, max: floorMax } : null,
        done: attempted,
      }),
    [capable, scene.ready, idle, background, reliefSettled, hasFloors, floorMin, floorMax],
  )

  const sceneRef = useRef(scene)
  const idleRef = useRef(idle)
  const jobRef = useRef(job)
  useEffect(() => {
    sceneRef.current = scene
    idleRef.current = idle
    jobRef.current = job
  })

  // L'attente est liée à la CLÉ du verdict, pas à son identité : un nouveau rendu de la page ne la recommence pas.
  const jobKey = job?.key ?? null
  useEffect(() => {
    if (jobKey === null) return undefined
    return whenIdle(() => {
      const job = jobRef.current
      if (!job || job.key !== jobKey) return
      const handle = sceneRef.current.handle()
      if (!handle || !idleRef.current || attempted.has(job.key)) return
      attempted.add(job.key)
      void (async () => {
        try {
          const image = await handle.renderTopDownImage(job.request)
          await putMapVue3d(playerSlug, matchId, image, job.calibration)
          // L'image existe : les calages déjà lus (celui-ci et ceux des autres matchs de la carte) l'annoncent maintenant,
          // et une image de la même adresse déjà en mémoire est celle d'avant.
          const isVue3d = (q: { queryKey: readonly unknown[] }) => q.queryKey.at(-1) === 'vue3d'
          queryClient.removeQueries({ queryKey: queryKeys.matchReplayBackgroundImages(playerSlug, titleSlug), predicate: isVue3d })
          queryClient.removeQueries({ queryKey: queryKeys.tacticalMapBackgrounds(titleSlug), predicate: isVue3d })
          queryClient.removeQueries({ queryKey: queryKeys.tacticalMapBackgroundElements(titleSlug), predicate: isVue3d })
          await Promise.all([
            queryClient.invalidateQueries({ queryKey: queryKeys.matchReplayBackgrounds(playerSlug, titleSlug) }),
            queryClient.invalidateQueries({ queryKey: queryKeys.tacticalMapBackgroundFrames(titleSlug) }),
          ])
        } catch (error) {
          console.warn(`[vue3d] image satellite non produite pour ${job.key}, le rejeu 2D garde ses fonds`, error)
        }
      })()
    })
  }, [jobKey, playerSlug, matchId, queryClient, titleSlug])
}
