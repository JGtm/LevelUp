/**
 * highlightMarks — LES TEMPS FORTS SUR LA FRISE DE LECTURE, et ce que la caméra fait quand on y saute.
 *
 * Un repère par moment, posé à l'instant de son DÉBUT sur la même échelle que les marques et les médias
 * (`trackScale`, `ratioOfMs`) : il tombe sous le centre du curseur à l'instant qu'il désigne. Les temps forts
 * viennent de l'API (`lib/highlights`), déjà sur l'axe du rejeu : ce fichier ne recale rien, il pose.
 *
 * UN MOMENT HORS DE LA FENÊTRE DE GAMEPLAY RESTE SUR LA FRISE, collé à son bord. Un temps fort est un fait du
 * match : le détecteur peut le débuter dans le préambule, et un repère de moins se lirait « aucun temps fort
 * ici ». Le saut, lui, est borné par la lecture comme tout autre (`useReplayPlayback.seekTo`).
 *
 * LE NOM ACCESSIBLE DIT TROIS CHOSES : la nature (déjà dans la langue de la requête, servie par l'API), le chrono
 * et le joueur. Le chrono est celui du match quand il est lu — la même écriture que la page du match
 * (`formatClock`, qui tronque) — sinon celui de la frise.
 */
import type { HighlightMoment } from '@/lib/api/types'
import { momentClockMs } from '@/lib/highlights/highlightsLogic'
import { formatMessage } from '@/lib/i18n/format'
import { highlightsManifest } from '@/lib/i18n/generated/highlights'
import type { Locale } from '@/lib/i18n/locale'
import { formatClock } from '@/lib/replay/replayLogic'

import { ratioOfMs, type TrackScale } from './replayTimelineTracksLogic'

/** Un temps fort posé sur la frise. */
export interface PlacedHighlight {
  id: string
  /** Le joueur du moment (clé de roster) : la caméra le suit au clic. */
  xuid: string
  /** Position sur l'échelle de la frise, dans [0, 1]. */
  ratio: number
  /** L'image de début, dans la fenêtre de la frise : celle où le clic saute. */
  frame: number
  /** Le nom accessible du repère (nature, chrono, joueur). */
  label: string
}

export interface HighlightPlacement {
  /** Le pas du document de rejeu, en ms ; 0 = inconnu, aucun repère. */
  frameIntervalMs: number
  scale: TrackScale
  /** L'instant du rejeu (ms) écrit sur la frise : sert quand le chrono du match n'est pas lu. */
  clockOf: (replayMs: number) => string
  locale: Locale
}

function labelOf(moment: HighlightMoment, clock: string, locale: Locale): string {
  const vars = { kind: moment.kind_label, clock, player: moment.gamertag ?? '' }
  const key = moment.gamertag ? 'highlights.marker.label' : 'highlights.marker.label_no_player'
  return formatMessage(highlightsManifest, key, locale, vars)
}

export function placeHighlightMarks(
  moments: readonly HighlightMoment[],
  placement: HighlightPlacement,
): PlacedHighlight[] {
  const { frameIntervalMs, scale, clockOf, locale } = placement
  if (frameIntervalMs <= 0 || scale.span <= 0) return []
  const lastFrame = scale.from + scale.span
  const byStart = [...moments].sort((a, b) => a.start_replay_ms - b.start_replay_ms)
  return byStart.map((m) => {
    const ratio = Math.min(1, Math.max(0, ratioOfMs(m.start_replay_ms, frameIntervalMs, scale)))
    const frame = Math.min(lastFrame, Math.max(scale.from, Math.round(m.start_replay_ms / frameIntervalMs)))
    const clock = m.start_match_ms !== undefined ? formatClock(momentClockMs(m)) : clockOf(m.start_replay_ms)
    return { id: m.id, xuid: m.xuid, ratio, frame, label: labelOf(m, clock, locale) }
  })
}
