/**
 * clipRenderSurface — L'INTERFACE ENTRE LE MOTEUR DE RENDU ET L'ENDROIT OÙ LA PAGE DE RENDU S'OUVRE, et l'adresse de cette
 * page. Le moteur ne sait rien de ce qui l'ouvre : il demande `open(task)`, lit `snapshot()` à chaque pas, et `close()`.
 *
 * AUJOURD'HUI la surface est un iframe hors écran de la même origine (`iframeSurface`). Si la mesure de cadence ou de
 * mémoire veut une fenêtre dédiée, la coquille de bureau en ouvre une et une autre implémentation de cette interface la
 * remplace : le moteur, sa machine d'états et les listes n'en changent pas.
 *
 * L'ADRESSE de la page de rendu est celle du rejeu du match (`?clip=render` et ses réglages). Les valeurs partent par le
 * sérialiseur du routeur (`defaultStringifySearch`), qui cite les chaînes : un xuid de 16 chiffres dépasse la précision d'un
 * nombre et ne se lit juste que cité.
 */
import { defaultStringifySearch } from '@tanstack/react-router'

import { playerScopedHref } from '@/lib/title-routing'

import type { ClipTask } from '../types'
import type { SurfaceSnapshot } from './clipRenderMachine'

export interface ClipRenderSurface {
  /** Ouvre la page de rendu de la tâche (hors écran). Une surface ouverte se ferme avant d'en ouvrir une autre. */
  open: (task: ClipTask) => void
  /** Ce que la page montre à cet instant ; `loading` tant qu'elle n'a rien publié. */
  snapshot: () => SurfaceSnapshot
  /** Ferme la page et libère ce qu'elle tient (la scène, la mémoire). Sans effet sur une surface fermée. */
  close: () => void
}

/** Les réglages de la page de rendu pour une tâche (paramètres de recherche de la page de rejeu). */
export function clipRenderSearch(task: ClipTask): Record<string, string> {
  return {
    clip: 'render',
    clipStart: String(task.start_replay_ms),
    clipEnd: String(task.end_replay_ms),
    clipFps: String(task.fps),
    clipRes: String(task.resolution),
    clipRules: task.rules,
    clipPov: task.xuid,
    ...(task.kind ? { clipKind: task.kind } : {}),
    ...((task.acts_ms ?? []).length > 0 ? { clipActs: (task.acts_ms ?? []).join(',') } : {}),
  }
}

/** L'adresse de la page de rendu d'une tâche : le rejeu du match du joueur suivi, avec les réglages du clip. */
export function clipRenderUrl(task: ClipTask): string {
  return playerScopedHref(
    task.title_slug,
    task.player_slug,
    `/matches/${encodeURIComponent(task.match_id)}/replay${defaultStringifySearch(clipRenderSearch(task))}`,
  )
}
