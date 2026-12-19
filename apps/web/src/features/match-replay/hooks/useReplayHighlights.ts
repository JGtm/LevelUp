/**
 * useReplayHighlights — LES TEMPS FORTS DE L'API, POSÉS SUR LA FRISE DE LECTURE, et le geste d'un clic sur un
 * repère.
 *
 * Le hook ne lit rien : les moments arrivent de la page (`lib/highlights`, une seule requête par match), le
 * document et la fenêtre de gameplay donnent l'échelle. Il rend les repères (`placeHighlightMarks`) et le geste
 * `onSelect`, que les deux barres de lecture reçoivent par l'objet de la frise.
 *
 * UN CLIC FAIT TROIS CHOSES, dans cet ordre :
 *  1. saute au début du moment (`seekToFrame`, sans mettre en pause : la lecture reprend de là) ;
 *  2. fait suivre son joueur par la caméra (`cameraFollow.onFollow`) — le même geste que « Suivre » de la fiche,
 *     donc la même chose en 2D (la carte se cadre sur lui) et en 3D (la scène reçoit `followedXuid`) ;
 *  3. met la caméra de la scène en position de le suivre (`settleCamera` : première personne si elle était en
 *     vue de dessus ou libre ; sans effet en 2D).
 *
 * UN JOUEUR QUI N'EST PAS AU ROSTER N'EST PAS SUIVI : le saut a lieu, la caméra reste où elle est — jamais un
 * joueur deviné (même règle que `followedPlayerOf`).
 */
import { useCallback, useMemo } from 'react'

import type { HighlightMoment } from '@/lib/api/types'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'
import { formatClock } from '@/lib/replay/replayLogic'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { ReplayLocale } from '../i18n/i18n'
import { placeHighlightMarks, type PlacedHighlight } from '../model/highlightMarks'
import type { CameraFollow } from '../model/cameraMenu'
import { trackScale } from '../model/replayTimelineTracksLogic'
import { displayClockMs, type ReplayWindowBounds } from '../model/replayWindow'

export interface ReplayHighlightsInput {
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs' | 'frameCount'>
  playWindow: ReplayWindowBounds | null
  moments: readonly HighlightMoment[]
  locale: ReplayLocale
  players: readonly ReplayPlayer[]
  /** Aller à une image précise, sans mettre en pause (`useReplayPlayback.seekToFrame`). */
  seekToFrame: (frame: number) => void
  cameraFollow: CameraFollow
  /** La caméra de la scène 3D se met en position de suivre (`useReplay3dLayer.settleCamera`). */
  settleCamera: () => void
}

export interface ReplayHighlights {
  highlights: readonly PlacedHighlight[]
  onSelect: (id: string) => void
}

export function useReplayHighlights(input: ReplayHighlightsInput): ReplayHighlights {
  const { doc, playWindow, moments, locale, players, seekToFrame, cameraFollow, settleCamera } = input
  const { frameIntervalMs, frameCount } = doc
  const { onFollow } = cameraFollow

  const highlights = useMemo(
    () =>
      placeHighlightMarks(moments, {
        frameIntervalMs: frameIntervalMs ?? 0,
        scale: trackScale(playWindow, frameCount),
        clockOf: (replayMs) => formatClock(displayClockMs(replayMs, playWindow)),
        locale,
      }),
    [moments, frameIntervalMs, frameCount, playWindow, locale],
  )

  const onSelect = useCallback(
    (id: string) => {
      const mark = highlights.find((h) => h.id === id)
      if (!mark) return
      seekToFrame(mark.frame)
      if (!players.some((p) => p.xuid === mark.xuid)) return
      onFollow(mark.xuid)
      settleCamera()
    },
    [highlights, players, seekToFrame, onFollow, settleCamera],
  )

  return { highlights, onSelect }
}
