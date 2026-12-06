/**
 * matchPageAntagonists — porte d'entrée de la page du match vers le calcul des antagonistes du rejeu.
 *
 * La page du match lit ses némésis et souffre-douleur par le MÊME modèle, le MÊME fil et la MÊME fabrique que la
 * page de rejeu (`buildReplayModel`, `createReplayAntagonists`) : le rejeu est la source unique de l'équipe d'un bot,
 * que la base n'écrit pas. Les bots comptent donc dans les deux rôles et la page rend le même titulaire que le rejeu.
 * Le module n'expose que cette lecture : la page du match n'importe rien d'autre du rejeu pour ce calcul.
 */
import type { Locale } from '@/lib/i18n/locale'
import type { ReplayMatchContext } from '@/lib/replay/replayMatchContext'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'

import { REPLAY_TEXT } from './i18n/i18n'
import { antagonistNameOf } from './model/antagonistNames'
import { antagonistSubjectKey, createReplayAntagonists } from './model/replayAntagonists'
import { buildReplayModel } from './model/replayModel'

export interface FilmAntagonist {
  xuid: string
  gamertag: string
  count: number
}

export interface FilmAntagonistsReading {
  nemesis: FilmAntagonist | null
  bully: FilmAntagonist | null
}

/**
 * readFilmAntagonists — les antagonistes du joueur `meXUID`, lus comme le rejeu, depuis le document du film.
 *
 * Rend `null` quand le joueur n'est pas au roster du film (ou n'est pas connu) : l'appelant retombe alors sur sa
 * lecture sans film. Les noms sont ceux du rejeu (`antagonistNameOf`).
 */
export function readFilmAntagonists(
  doc: ReplayDocumentReady,
  context: ReplayMatchContext,
  meXUID: string | null,
  locale: Locale,
): FilmAntagonistsReading | null {
  if (!meXUID) return null
  const model = buildReplayModel(doc, context, { locale }, meXUID)
  const subject = antagonistSubjectKey(meXUID, model.players)
  if (subject === null) return null
  const at = createReplayAntagonists(model.feed, model.players).forSubject(subject).at(Number.POSITIVE_INFINITY)
  const nameOf = antagonistNameOf(model.players, REPLAY_TEXT[locale])
  const named = (key: string, count: number): FilmAntagonist => ({ xuid: key, gamertag: nameOf(key), count })
  return {
    nemesis: at.nemesis ? named(at.nemesis.holder, at.nemesis.count) : null,
    bully: at.victim ? named(at.victim.holder, at.victim.count) : null,
  }
}
