/**
 * useCadrageDuPlan — le cadrage du plan de l'onglet Tactique : la SCÈNE (le repère de la lecture,
 * sinon le calage du fond), l'état du zoom du rejeu 2D (`useReplayZoom` : paliers 1x à 3x, centre
 * reborné) et la FENÊTRE visible qui en sort (`visibleBounds`). Tout ce qui se pose sur le fond s'y
 * projette (`TacticalPlanCalque`, `cadrageDuFond`).
 *
 * LA CARTE TOURNÉE (`turns`, l'orientation retenue pour la carte) : le repère reçu est déjà celui de la
 * carte tournée (`repereDuPlan`) ; sans lecture, le calage du fond est tourné ici. Changer d'orientation
 * ramène le zoom à la carte entière (règle partagée, `useZoomResetOnTurns`).
 */
import { useEffect, useMemo, useRef, type MutableRefObject } from 'react'

import { useReplayZoom, type ReplayZoom } from '@/features/match-replay/hooks/useReplayZoom'
import type { ReplayBounds } from '@/lib/api/types'
import type { MapFrame } from '@/lib/replay/heatPaint'
import { orientBounds, type QuarterTurns } from '@/lib/replay/orientation'
import { visibleBounds } from '@/lib/replay/replayLogic'
import { useZoomResetOnTurns } from '@/lib/replay/useZoomResetOnTurns'

import type { RepereTactique } from './tacticalView.logic'

/** Une scène neutre tant que ni le fond ni la lecture ne disent où est la carte. */
const SCENE_NEUTRE: ReplayBounds = { minX: 0, maxX: 1, minY: 0, maxY: 1, minZ: 0, maxZ: 0 }

/** useCadrageDuPlan — la scène, le zoom et la fenêtre visible du plan. */
export function useCadrageDuPlan(repere: RepereTactique | null, cadreFond: MapFrame | null, turns: QuarterTurns = 0) {
  const scene = useMemo<ReplayBounds>(() => {
    if (repere) return { minX: repere.minX, maxX: repere.maxX, minY: repere.minY, maxY: repere.maxY, minZ: 0, maxZ: 0 }
    if (cadreFond && cadreFond.widthM > 0 && cadreFond.heightM > 0) {
      return orientBounds(
        {
          minX: cadreFond.originX,
          maxX: cadreFond.originX + cadreFond.widthM,
          minY: cadreFond.originY - cadreFond.heightM,
          maxY: cadreFond.originY,
          minZ: 0,
          maxZ: 0,
        },
        turns,
      )
    }
    return SCENE_NEUTRE
  }, [repere, cadreFond, turns])
  const zoom = useReplayZoom(scene)
  useZoomResetOnTurns(turns, zoom.reset)
  const fenetre = useMemo<ReplayBounds>(
    () => visibleBounds(scene, zoom.level, zoom.center.x, zoom.center.y),
    [scene, zoom.level, zoom.center],
  )
  return { scene, zoom, fenetre }
}


/** Le cadrage retenu quand le plan de placement est quitté pour une autre lecture : le palier et le centre du zoom ; `null` = la carte entière. */
export type MemoireDuCadrage = MutableRefObject<{ level: ReplayZoom['level']; center: ReplayZoom['center'] } | null>

/**
 * useMemoireDuCadrage — LE ZOOM SURVIT AU CHANGEMENT DE LECTURE. Le plan de placement est remplacé par celui des réapparitions (et
 * inversement) : il range son palier et son centre dans `memoireRef`, tenue par la vue, et les retrouve à son retour, dès que la scène est
 * connue (`sceneConnue` : un centre posé avant elle serait borné à une scène vide). Le rangement ne commence qu'une fois le retour fait.
 */
export function useMemoireDuCadrage(zoom: ReplayZoom, sceneConnue: boolean, memoireRef: MemoireDuCadrage): void {
  const retrouve = useRef(false)
  const { focusOn } = zoom
  useEffect(() => {
    if (retrouve.current) return
    if (memoireRef.current === null) {
      retrouve.current = true
      return
    }
    if (!sceneConnue) return
    retrouve.current = true
    focusOn(memoireRef.current.center, memoireRef.current.level)
  }, [sceneConnue, focusOn, memoireRef])
  useEffect(() => {
    if (retrouve.current) memoireRef.current = zoom.level > 1 ? { level: zoom.level, center: zoom.center } : null
  }, [zoom.level, zoom.center, memoireRef])
}
