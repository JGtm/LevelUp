/**
 * useReplay3dPreparation — LA PRÉPARATION 3D D'UN MATCH, vue de la page de rejeu : l'état aux deux qualités (relu
 * pendant l'attente), le document complet que la scène lit (demandé dès l'état prêt, la scène se monte sans l'attendre), ce que la vue montre (`stageViewOf`), la barre de la
 * haute définition, et les gestes du joueur (générer, retirer de la file, annuler, réessayer, passer en haute
 * définition, libérer l'espace).
 *
 * Rien ne part tant que la vue 3D n'est pas voulue (`want3d` : offerte ET choisie) : un rejeu ouvert en 2D ne paie
 * aucune requête 3D. Un match construit dans un ancien format se refait tout seul, une fois, à l'ouverture de la 3D
 * (« il se régénère avant de s'ouvrir »).
 */
import { useCallback, useEffect, useRef } from 'react'

import { useReplay3DPurge, type Replay3DPurgeResult } from '@/features/_shared/replay3d/desktop'

import {
  useReplay3dCommand,
  useReplay3dDocument,
  useReplay3dState,
  type Replay3DMatchState,
  type Replay3DQuality,
} from './replay3dQueries'
import { highBarOf, stageViewOf, type DocumentStatus, type HighBar, type StageView } from './scene3dStageLogic'

/** Les gestes du joueur sur la préparation. */
export interface Replay3dCommands {
  /** Demande la génération d'une qualité (passe devant la file automatique) ; sert aussi à réessayer. */
  prepare: (quality: Replay3DQuality) => void
  /** Retire de la file, ou arrête, la génération d'une qualité. */
  cancel: (quality: Replay3DQuality) => void
  /**
   * « Libérer l'espace » : retire les plus anciennes cartes, puis redemande la génération standard quand la place est
   * retrouvée ; sinon rien n'est redemandé et `onResult` reçoit le texte qui dit ce qu'il manque. Le geste se
   * confirme avant (`Replay3dStage`), il ne s'appelle jamais sans la question.
   */
  freeSpace: (onResult?: (result: Replay3DPurgeResult) => void) => void
}

export interface Replay3dPreparation {
  state: Replay3DMatchState | undefined
  view: StageView
  /** Le document de la scène, quand la vue montre la scène. */
  document: ReturnType<typeof useReplay3dDocument>['data']
  /** La vue montre la scène et le document n'est pas encore arrivé : la scène est montée sans lui. */
  documentPending: boolean
  /** La barre sous la scène ; `null` quand la vue montre un bandeau. */
  high: HighBar | null
  commands: Replay3dCommands
}

function documentStatusOf(q: { isError: boolean; data: unknown }): DocumentStatus {
  if (q.isError) return 'error'
  return q.data ? 'ready' : 'loading'
}

export function useReplay3dPreparation(playerSlug: string, matchId: string, want3d: boolean): Replay3dPreparation {
  const stateQuery = useReplay3dState(playerSlug, matchId, want3d)
  const state = stateQuery.data
  const sceneReady = state?.standard.state === 'ready' || state?.high.state === 'ready'
  const documentQuery = useReplay3dDocument(playerSlug, matchId, want3d && !!sceneReady)
  const prepare = useReplay3dCommand(playerSlug, matchId, 'prepare')
  const cancel = useReplay3dCommand(playerSlug, matchId, 'cancel')
  const purge = useReplay3DPurge()

  // L'état illisible (scène fermée, titre sans la capacité) est « indisponible », jamais un chargement sans fin.
  const view: StageView = stateQuery.isError
    ? { kind: 'band', band: { kind: 'unavailable' } }
    : stageViewOf(state, documentStatusOf(documentQuery))

  // UN ANCIEN FORMAT SE REFAIT UNE FOIS par match ouvert : la demande part, l'état relu dit la suite.
  const refreshed = useRef<string | null>(null)
  const outdated = view.kind === 'band' && view.band.kind === 'outdated'
  const { mutate: prepareMutate } = prepare
  useEffect(() => {
    if (!want3d || !outdated || refreshed.current === matchId) return
    refreshed.current = matchId
    prepareMutate('standard')
  }, [want3d, outdated, matchId, prepareMutate])

  const { mutate: cancelMutate } = cancel
  const { mutate: purgeMutate } = purge
  const commands: Replay3dCommands = {
    prepare: useCallback((quality) => prepareMutate(quality), [prepareMutate]),
    cancel: useCallback((quality) => cancelMutate(quality), [cancelMutate]),
    freeSpace: useCallback(
      (onResult) =>
        purgeMutate(
          {},
          {
            onSuccess: (result) => onResult?.(result),
            onSettled: (result) => {
              if (result?.satisfied === false) return
              prepareMutate('standard')
            },
          },
        ),
      [purgeMutate, prepareMutate],
    ),
  }
  return {
    state,
    view,
    document: view.kind === 'scene' ? documentQuery.data : undefined,
    documentPending: view.kind === 'scene' && !documentQuery.data,
    high: view.kind === 'scene' && state ? highBarOf(state.high) : null,
    commands,
  }
}
