/**
 * feedLifeEnds.ts — LES FINS DE VIE DES PISTES, et leur appariement aux kills du fil.
 *
 * Une fin de vie qu'aucun kill ne revendique est une mort que le fil doit dire ; un kill à victime nommée
 * consomme la fin de vie de sa victime la plus proche. Partagé par les deux recalages du fil
 * (`killFeedLogic`) : la définition d'une fin de vie ne dépend pas du chemin qui la lit.
 *
 * Pur : ni React ni DOM.
 */
import { departuresOf, documentHorizonFrame, SURVIVOR_GRACE_MS } from './departureLogic'
import type { ReplayKill } from './killFeedLogic'
import { countdownStartsByXuid, deadLivesOf, lifeEndProof } from './lifeEndProof'
import { frameToMs, msToFrames, trackWindow } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'

/**
 * Tolérance d'appariement d'un kill à une fin de vie de sa victime, en ms, APRÈS
 * correction du décalage médian mesuré. Les paires justes se groupent à ±150 ms de la
 * médiane (87/91 sur 000d5950) et deux vies d'un même joueur sont séparées d'au moins un
 * délai de réapparition (~8 s mesurés) : 2 s ne peut ni rater une vraie paire ni en
 * confondre deux.
 */
export const KILL_MATCH_TOL_MS = 2_000

/** Une fin de vie candidate à l'appariement. */
export interface LifeEnd {
  xuid: string
  endMs: number
  /** Close AVANT l'horizon du document : une vraie mort, pas un survivant. */
  closed: boolean
  /** Le film prouve que cette fin de vie est une mort (`lifeEndProof` non nul). */
  proven: boolean
  /** Dernière vie d'un joueur parti (`model/departureLogic`) : une fin de vie qui n'est pas une mort, jamais « close ». */
  departure: boolean
  used: boolean
}


/**
 * lifeEndsOf relit les fins de vie des pistes et dit lesquelles sont CLOSES avant
 * l'horizon du document (une vie qui se ferme dans les dernières secondes est un survivant
 * de fin de partie, pas une mort), lesquelles le film PROUVE comme des morts (`lifeEndProof`) et
 * lesquelles sont le DÉPART d'un joueur (`model/departureLogic` : jamais closes, donc jamais une
 * ligne de mort). Partagé par les deux recalages : la définition d'une
 * fin de vie ne doit pas dépendre du chemin qui la lit.
 */
export function lifeEndsOf(doc: ReplayDocumentReady): LifeEnd[] {
  const ends: LifeEnd[] = []
  const { starts } = countdownStartsByXuid(doc)
  const dead = deadLivesOf(doc)
  const departures = departuresOf(doc)
  for (const tr of doc.tracks) {
    if (!tr.xuid || tr.points.length === 0) continue
    const proven = lifeEndProof(tr, doc, starts, dead) !== null
    const left = departures.get(tr.xuid)
    const departure = left?.deletedBody === true && left.life === tr
    const endMs = frameToMs(trackWindow(tr).end, doc)
    ends.push({ xuid: tr.xuid, endMs, closed: false, proven, departure, used: false })
  }
  const graceFrame = Math.max(0, documentHorizonFrame(doc) - msToFrames(SURVIVOR_GRACE_MS, doc))
  const graceMs = frameToMs(graceFrame, doc)
  for (const e of ends) e.closed = e.endMs < graceMs && !e.departure
  return ends
}

/**
 * claimLifeEnds consomme, pour chaque kill à victime nommée, la fin de vie de cette victime la plus proche de lui
 * (à `KILL_MATCH_TOL_MS` près) : une mort déjà servie par une ligne de kill n'en refait jamais une seconde.
 */
export function claimLifeEnds(kills: readonly ReplayKill[], ends: readonly LifeEnd[]): void {
  for (const k of kills) {
    if (!k.victimXuid) continue
    let best: LifeEnd | null = null
    let bestScore = Number.POSITIVE_INFINITY
    for (const e of ends) {
      if (e.used || e.xuid !== k.victimXuid) continue
      const score = Math.abs(k.replayMs - e.endMs)
      if (score < bestScore) {
        bestScore = score
        best = e
      }
    }
    if (best && bestScore <= KILL_MATCH_TOL_MS) best.used = true
  }
}
