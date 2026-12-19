/**
 * clipWindow.ts — LA FENÊTRE DE FILM D'UN CLIP, à partir d'un moment fort : les règles de durée tranchées en C.0
 * (2026-12-02), en logique pure. Aucun React, aucune scène, aucun encodeur.
 *
 * LES RÈGLES, DANS L'ORDRE OÙ ELLES S'APPLIQUENT :
 *  1. un moment de plus de 20 s garde les 20 secondes les mieux notées, pas son début : la note d'une fenêtre est le
 *     nombre d'actes du moment qu'elle contient (le moment ne porte qu'une note d'ensemble ; les actes sont ce qui
 *     se voit), à égalité la plus précoce ;
 *  2. le clip s'arrête au plus tard 1,5 s après la mort du joueur suivi, quand le document la donne (une
 *     élimination dont il est la victime). Seule compte la première mort qui suit le dernier acte : une mort au
 *     milieu d'une série est montrée, le clip continue ;
 *  3. un clutch ou un acte d'objectif commence 3 s plus tôt ([clipLeadMs], D-9), sans dépasser 20 s ni le début du film ;
 *  4. le clip dure au moins 8 s. Le complément se prend à parts égales avant et après le moment ; un côté que le
 *     document refuse (début du film, fin du film, mort du joueur plus 1,5 s) reporte sa part sur l'autre.
 *
 * « SI LE DOCUMENT LE PERMET » : sans joueur suivi, sans élimination lisible ou sur un film trop court pour 8 s, la règle
 * qui manque de matière ne s'applique pas et la fenêtre reste plus courte, jamais inventée.
 *
 * LES INSTANTS SONT CEUX DU FILM : `frameToMs(image, doc)`, l'axe du document que l'export lit (`replayExportPlan`).
 */
import { CLIP_MAX_MS, CLIP_MIN_MS, clipLeadMs } from '../../../lib/highlights/clipDuration'
import { frameToMs, msToFrames } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'

/** Ce que le clip garde après la mort du joueur suivi. */
export const CLIP_DEATH_TAIL_MS = 1_500
/** L'amorce que la fenêtre de 20 s prend avant un acte pour le montrer venir. */
const BEST_WINDOW_LEAD_MS = 1_500

/** Un moment fort tel que le détecteur le publie : ses bornes en images du document, et ses actes. */
export interface ClipMoment {
  startFrame: number
  endFrame: number
  /** La nature du moment (`kind` de l'API) : un clutch ou un objectif reçoit une marge d'avant ; absente, aucune. */
  kind?: string
  /** Les actes du moment (éliminations, actes d'objectif) : l'image de chacun. */
  acts?: readonly { frame: number }[]
}

/** Ce que la fenêtre lit du document : le pas, la longueur et les éliminations. */
export type ClipWindowDoc = Pick<ReplayDocumentReady, 'frameIntervalMs' | 'frameCount'> & {
  eliminations: readonly { t: number; victim?: string }[]
}

/** La fenêtre du clip, sur l'axe du film. */
export interface ClipWindow {
  startMs: number
  endMs: number
  durationMs: number
  /** Les mêmes bornes en images du document (fractionnaires). */
  startFrame: number
  endFrame: number
  /** Le moment dépassait 20 s : la fenêtre en garde les 20 s les mieux notées. */
  windowed: boolean
  /** La mort du joueur suivi a raccourci la fin. */
  cutByDeath: boolean
  /** Le moment était trop court : la fenêtre a été allongée. */
  extended: boolean
}

/** Le début de la fenêtre de 20 s qui contient le plus d'actes ; `from` si aucun acte. */
function bestWindowStart(from: number, to: number, actsMs: readonly number[]): number {
  const latest = to - CLIP_MAX_MS
  const clamp = (v: number) => Math.min(Math.max(v, from), latest)
  const candidates = new Set<number>([from])
  for (const a of actsMs) {
    candidates.add(clamp(a - BEST_WINDOW_LEAD_MS))
    candidates.add(clamp(a + BEST_WINDOW_LEAD_MS - CLIP_MAX_MS))
  }
  let best = from
  let bestCount = -1
  for (const s of [...candidates].sort((a, b) => a - b)) {
    const count = actsMs.filter((a) => a >= s && a <= s + CLIP_MAX_MS).length
    if (count > bestCount) {
      best = s
      bestCount = count
    }
  }
  return best
}

/** L'instant de la première mort du joueur à partir de `fromMs`, ou `null`. */
function deathAfter(doc: ClipWindowDoc, pov: string | null, fromMs: number): number | null {
  if (!pov) return null
  let first: number | null = null
  for (const e of doc.eliminations) {
    if (e.victim !== pov) continue
    const ms = frameToMs(e.t, doc)
    if (ms >= fromMs && (first === null || ms < first)) first = ms
  }
  return first
}

/** Complète `missing` ms autour de [start, end] : moitié chaque côté, le reste reporté sur le côté qui a de la place. */
function pad(start: number, end: number, missing: number, roomBefore: number, roomAfter: number): [number, number] {
  let before = Math.min(missing / 2, roomBefore)
  let after = Math.min(missing / 2, roomAfter)
  let rest = missing - before - after
  const moreBefore = Math.min(rest, roomBefore - before)
  before += moreBefore
  rest -= moreBefore
  after += Math.min(rest, roomAfter - after)
  return [start - before, end + after]
}

/**
 * clipWindow rend la fenêtre de film du clip d'un moment, vue par `pov` (le joueur suivi, `null` : aucun).
 */
export function clipWindow(moment: ClipMoment, doc: ClipWindowDoc, pov: string | null): ClipWindow {
  const docEnd = frameToMs(Math.max(doc.frameCount - 1, 0), doc)
  const clamp = (ms: number) => Math.min(Math.max(ms, 0), docEnd)
  const a = clamp(frameToMs(moment.startFrame, doc))
  const b = clamp(frameToMs(moment.endFrame, doc))
  let start = Math.min(a, b)
  let end = Math.max(a, b)
  const actsMs = (moment.acts ?? []).map((act) => frameToMs(act.frame, doc)).filter((ms) => ms >= start && ms <= end)

  const windowed = end - start > CLIP_MAX_MS
  if (windowed) {
    start = bestWindowStart(start, end, actsMs)
    end = start + CLIP_MAX_MS
  }

  const inWindow = actsMs.filter((ms) => ms >= start && ms <= end)
  const lastAct = inWindow.length > 0 ? Math.max(...inWindow) : end
  const death = deathAfter(doc, pov, lastAct)
  const cap = death === null ? docEnd : Math.min(docEnd, death + CLIP_DEATH_TAIL_MS)
  const cutByDeath = death !== null && end > cap
  if (cutByDeath) end = cap

  const beforeLead = start
  start -= Math.min(clipLeadMs(moment.kind), start, Math.max(CLIP_MAX_MS - (end - start), 0))

  const missing = CLIP_MIN_MS - (end - start)
  const [paddedStart, paddedEnd] = missing > 0 ? pad(start, end, missing, start, cap - end) : [start, end]
  const extended = paddedStart !== beforeLead || paddedEnd !== end
  start = paddedStart
  end = paddedEnd

  const startMs = Math.round(start)
  const endMs = Math.round(end)
  return {
    startMs,
    endMs,
    durationMs: endMs - startMs,
    startFrame: msToFrames(startMs, doc),
    endFrame: msToFrames(endMs, doc),
    windowed,
    cutByDeath,
    extended,
  }
}
