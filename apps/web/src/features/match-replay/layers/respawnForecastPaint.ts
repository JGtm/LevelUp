/**
 * respawnForecastPaint.ts — CE QUE PARTAGENT LES PEINTRES DE LA PROBABILITÉ DE RÉAPPARITION : les
 * types de leurs entrées (encres, textes, zones), les libellés posés sur la planche des écrits et le tracé d'une zone.
 *
 * AUCUN TEXTE ET AUCUNE COULEUR ÉCRITS ICI : les textes arrivent résolus dans la langue de la page
 * (`ForecastWording`, bâti par `useReplayRespawnForecast`), les encres des jetons (`ForecastInk`,
 * `useReplayInks`) et la couleur d'un joueur est celle de son pion (`colorOf`). Les tailles sont en
 * pixels d'écran multipliées par la densité `k`, comme celles des autres calques.
 */
import type { CalloutZoneReady } from '@/lib/replay/calloutsPaint'
import { zoneHasShape } from '@/lib/replay/calloutShape'
import { CANVAS_FONT_FAMILY } from '@/lib/replay/canvasFont'

import type { XY } from '../../../lib/replay/replayLogic'
import { projectTo, type CanvasView } from '../model/replayView'
import type { LegendCorner } from '../model/planLayout'
import type { ForecastDraw } from '../model/respawnForecast.logic'
import type { LabelDraw, PlateInk } from './writingPaint'

/** Une zone nommée de la probabilité : son nom dans la langue de la page et sa forme (`volume_index`). */
export interface ForecastZone {
  name: string
  shape: CalloutZoneReady
}

/** Les encres du calque : la légende et son texte (voile et texte sur voile), le liseré, le repli, et les plaques des libellés. */
export interface ForecastInk {
  /** Les plaques des libellés posés par la planche des écrits : fond de la carte, texte, contour sombre. */
  plate: PlateInk
  panel: string
  onPanel: string
  underlay: string
  neutral: string
}

/** Tous les textes que le calque écrit sur la carte, déjà résolus dans la langue de la page. */
export interface ForecastWording {
  title: string
  chip: (name: string, seconds: number) => string
  rank: (rank: number) => string
  /** Une probabilité, `0.35` -> « 35 % ». */
  share: (p: number) => string
  /** « Disque : probabilité du point · étiquette : somme de la zone ». */
  legendPoints: string
  /** « Teinte légère : probabilité de la zone » (sous les points). */
  legendTintUnderPoints: string
  legendCountdown: (name: string, seconds: number) => string
  appearedIn: (name: string, zone: string) => string
  appearedOutside: (name: string) => string
  appearedRank: (rank: string, share: string) => string
  appearedUnlikely: string
  legendScale: string
  legendFooter: string
}

/** Ce que tous les peintres reçoivent, en plus des morts actives et de la vue. */
export interface ForecastPaint {
  /** Densité du canevas. */
  k: number
  /** Ce que le calque dessine : zones et points, zones seules, points seuls. */
  draw: ForecastDraw
  /** Le coin gauche de la toile où se pose la légende : en haut quand le bas porte la barre de lecture posée sur le plan. */
  corner: LegendCorner
  /** Écart au bord ajouté à la légende dans son coin, en pixels de référence : la place qu'y prend la légende de la chaleur. */
  cornerOffset: number
  ink: ForecastInk
  wording: ForecastWording
  /** Les zones du document par `volume_index`, nom et forme. */
  zones: ReadonlyMap<number, ForecastZone>
  /** La couleur du pion du joueur mort (équipe, ou série distincte) ; le repli neutre sinon. */
  colorOf: (xuid: string) => string
  nameOf: (xuid: string) => string
  /**
   * La hauteur du bas de la toile que la barre de lecture posée dessus (Cinéma) peut cacher : la légende se pose au-dessus.
   * Absente = 0 (barre sous la scène, ou export).
   */
  bottomInsetPx?: number
}

/** La police d'un texte du calque, à la densité du canevas. */
export function forecastFont(px: number, weight: number, k: number): string {
  return `${weight} ${px * k}px ${CANVAS_FONT_FAMILY}`
}

/** Le tracé d'une zone : contour, parties supplémentaires et trous (remplissage pair-impair). */
export function traceZone(ctx: CanvasRenderingContext2D, zone: CalloutZoneReady, view: CanvasView): void {
  ctx.beginPath()
  const ring = (pts: readonly XY[]) => {
    pts.forEach((p, i) => {
      const c = projectTo(view, p)
      if (i === 0) ctx.moveTo(c.x, c.y)
      else ctx.lineTo(c.x, c.y)
    })
    ctx.closePath()
  }
  ring(zone.polygon)
  for (const part of zone.parts) ring(part)
  for (const hole of zone.holes) ring([...hole].reverse())
}

/** La zone se dessine-t-elle : elle a une forme (`zoneHasShape`). */
export function hasShape(zone: CalloutZoneReady | undefined): zone is CalloutZoneReady {
  return !!zone && zoneHasShape(zone)
}

/**
 * forecastLabel : le libellé d'un lieu de la probabilité de réapparition (puce du compte à rebours, étiquette d'apparition,
 * étiquette de zone) tel que la planche des écrits le place — une plaque au fond de la carte, liseré à la couleur du joueur,
 * texte centré. `gap` et `endR` sont en pixels d'écran.
 */
export function forecastLabel(
  p: Pick<ForecastPaint, 'k' | 'ink'>,
  at: XY,
  spec: Pick<LabelDraw, 'key' | 'anchor' | 'lines' | 'fontPx' | 'border' | 'alpha'> & { gapPx: number; endRPx: number },
): LabelDraw {
  const { gapPx, endRPx, ...rest } = spec
  return { ...rest, x: at.x, y: at.y, gap: gapPx * p.k, endR: endRPx * p.k, k: p.k, ink: p.ink.plate }
}
