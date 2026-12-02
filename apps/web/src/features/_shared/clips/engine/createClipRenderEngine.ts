/**
 * createClipRenderEngine — L'INTERPRÈTE DE LA MACHINE D'ÉTATS : il lit l'heure, appelle le serveur, ouvre et lit la surface de
 * rendu, et rend à `transition` ce qui est arrivé. Hors de React, avec ses dépendances en paramètre : les tests lui donnent une
 * horloge, un serveur et une surface inventés, et le font avancer pas à pas par `tick`.
 *
 * Aucun geste n'est avalé en silence : une panne de réseau ou de page est écrite dans la console (`[clip-render]`) avant que la
 * machine ne la traite. Une prise perdue (409) n'est pas une panne : le serveur a repris le clip, le moteur l'abandonne.
 */
import type { ClipEngineApi } from './clipEngineApi'
import { INITIAL_STATE, transition, type EngineEffect, type EngineEvent, type EngineState } from './clipRenderMachine'
import type { ClipRenderSurface } from './clipRenderSurface'

export interface ClipRenderEngineDeps {
  api: ClipEngineApi
  surface: ClipRenderSurface
  now: () => number
  /** Un export travaille dans cette fenêtre : aucune tâche ne se prend. */
  exportActive: () => boolean
  /** La file et la bibliothèque ont changé : les listes se relisent. */
  refresh: (playerSlug: string) => void
}

export interface ClipRenderEngine {
  /** Un pas : l'heure des demandes, la lecture de la surface. */
  tick: () => void
  /** Arrête le moteur et ferme la surface ; les réponses en vol sont ignorées. */
  stop: () => void
  state: () => EngineState
}

/** Le serveur dit que la prise n'est plus celle du moteur (annulation, partie lancée, reprise). */
function isClaimLost(err: unknown): boolean {
  return typeof err === 'object' && err !== null && (err as { status?: number }).status === 409
}

function describeError(err: unknown): string {
  if (err instanceof Error) return err.message
  if (typeof err === 'object' && err !== null && 'message' in err) return String((err as { message: unknown }).message)
  return String(err)
}

/** Fait un geste de la machine : un appel au serveur, à la surface, aux listes ; ce qui en revient est rendu par `dispatch`. */
function runEffect(deps: ClipRenderEngineDeps, dispatch: (event: EngineEvent) => void, effect: EngineEffect): void {
  switch (effect.type) {
    case 'fetch_next':
      deps.api.next().then(
        (next) => dispatch({ type: 'next_result', now: deps.now(), next }),
        (err: unknown) => {
          console.warn('[clip-render] prochaine tâche indisponible', err)
          dispatch({ type: 'next_error', now: deps.now() })
        },
      )
      return
    case 'open_surface':
      try {
        deps.surface.open(effect.task)
      } catch (err) {
        console.error('[clip-render] ouverture de la page de rendu impossible', err)
        dispatch({ type: 'surface', now: deps.now(), snapshot: { kind: 'error', reason: 'surface-open' } })
      }
      return
    case 'read_surface':
      dispatch({ type: 'surface', now: deps.now(), snapshot: deps.surface.snapshot() })
      return
    case 'close_surface':
      deps.surface.close()
      return
    case 'send_progress':
      deps.api.progress(effect.task, effect.progress).then(
        (ack) => dispatch({ type: 'progress_ack', now: deps.now(), abort: ack.abort }),
        (err: unknown) => {
          if (isClaimLost(err)) dispatch({ type: 'progress_ack', now: deps.now(), abort: true })
          else console.warn('[clip-render] avancement non transmis', err)
        },
      )
      return
    case 'upload':
      deps.api.upload(effect.task, effect.blob).then(
        () => dispatch({ type: 'upload_done', now: deps.now() }),
        (err: unknown) => {
          console.error('[clip-render] envoi du fichier refusé', err)
          dispatch({ type: 'upload_error', now: deps.now(), claimLost: isClaimLost(err), detail: describeError(err) })
        },
      )
      return
    case 'send_fail':
      deps.api.fail(effect.task, effect.detail).then(
        () => dispatch({ type: 'fail_sent', now: deps.now() }),
        (err: unknown) => {
          console.error('[clip-render] échec non transmis', err)
          dispatch({ type: 'fail_sent', now: deps.now() })
        },
      )
      return
    case 'refresh':
      deps.refresh(effect.playerSlug)
      return
  }
}

export function createClipRenderEngine(deps: ClipRenderEngineDeps): ClipRenderEngine {
  let state: EngineState = INITIAL_STATE
  let stopped = false

  const dispatch = (event: EngineEvent): void => {
    if (stopped) return
    const next = transition(state, event)
    state = next.state
    for (const effect of next.effects) runEffect(deps, dispatch, effect)
  }

  return {
    tick: () => dispatch({ type: 'tick', now: deps.now(), exportActive: deps.exportActive() }),
    stop: () => {
      if (stopped) return
      deps.surface.close()
      stopped = true
    },
    state: () => state,
  }
}
