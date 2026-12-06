/**
 * Tests — LA TAILLE DE LA LÉGENDE de la probabilité de réapparition.
 *
 * Elle se peint dans la toile, en pixels CSS : ni la largeur de la toile (fenêtre maximisée) ni sa densité (`k`) ne
 * l'agrandissent, et sur une petite toile elle se réduit pour ne pas la couvrir. Comme les autres cadres posés sur la
 * carte (légende de la chaleur, commande de zoom), c'est un cadre de lecture de taille bornée.
 */
import { describe, expect, it } from 'vitest'

import type { CalloutZoneReady } from '@/lib/replay/calloutsPaint'

import {
  momentsAt,
  normalizeSpawnForecast,
  primaryMoment,
  type ForecastDraw,
} from '../model/respawnForecast.logic'
import type { CanvasView } from '../model/replayView'
import { recordingContext } from '../test/recordingContext'
import { drawForecastLegend } from './respawnForecastLegend'
import type { ForecastPaint, ForecastWording } from './respawnForecastPaint'
import { writingsOf } from './writingBoard'

const FRAME_MS = 100
const ZONE: CalloutZoneReady = {
  names: {}, x: 0, y: 0, z: 0, zBottom: -1, zTop: 1, volumeIndex: 3, big: true,
  polygon: [{ x: 0, y: 0 }, { x: 30, y: 0 }, { x: 30, y: 30 }, { x: 0, y: 30 }],
  parts: [], holes: [], labelX: 15, labelY: 15,
}

const WORDING: ForecastWording = {
  title: 'Probabilité de réapparition',
  chip: (name, s) => `${name} · ${s} s`,
  rank: (r) => `${r}e choix`,
  share: (p) => `${Math.round(p * 100)} %`,
  legendCountdown: (name, s) => `${name} réapparaît dans ${s} s`,
  appearedIn: (name, zone) => `${name} apparu en ${zone}`,
  appearedOutside: (name) => `${name} apparu hors zone nommée`,
  appearedRank: (rank, share) => `${rank} · ${share}`,
  appearedUnlikely: 'hors des zones probables',
  legendPoints: 'Disque : probabilité du point',
  legendTintUnderPoints: 'Teinte légère : probabilité de la zone',
  legendScale: 'Teinte : probabilité de la zone',
  legendFooter: 'Mise à jour chaque seconde',
}

/** Un joueur mort à l'image 100, qui réapparaît à 130 : à 105, la légende raconte son compte à rebours. */
const FORECAST = normalizeSpawnForecast({
  status: 'ready',
  zones: [{ volume_index: 3, name: 'Fosse' }],
  points: [{ x: 10, y: 10, zone_index: 0 }],
  deaths: [{
    xuid: 'xuid(a)', death_frame: 100, respawn_frame: 130, death: { x: 10, y: 20 }, actual: { x: 10, y: 10 }, actual_zone: 3,
    samples: [{ frame: 100, points_p: [1], zones: [{ zone: 3, p: 1 }] }],
  }],
})
if (!FORECAST) throw new Error('prévision attendue prête')

const viewOf = (width: number, height: number): CanvasView => ({
  bounds: { minX: 0, maxX: 100, minY: 0, maxY: 100 } as CanvasView['bounds'], width, height, pad: 0,
})

/** Le cadre de la légende, tel qu'il est déposé sur la planche des écrits (zone interdite). */
function panel(view: CanvasView, k: number, draw: ForecastDraw = 'both', bottomInsetPx?: number) {
  const { ctx } = recordingContext({ charWidth: 6 })
  const board = writingsOf(ctx)
  board.begin()
  const paint: ForecastPaint = {
    k, draw, wording: WORDING, bottomInsetPx, corner: 'bas', cornerOffset: 0,
    ink: { panel: 'p', onPanel: 'o', underlay: 'u', neutral: 'n', plate: { fill: 'f', text: 't', casing: 'c' } },
    zones: new Map([[3, { name: 'Fosse', shape: ZONE }]]),
    colorOf: () => 'c', nameOf: () => 'Brume',
  }
  drawForecastLegend(ctx, primaryMoment(momentsAt(FORECAST!, 105, FRAME_MS, undefined)), view, paint)
  return board.obstacles[0]
}

describe('la légende de la probabilité de réapparition : une taille bornée', () => {
  it('toile large : la même taille de 960 à 3840 px de large, densité de 1 à 3', () => {
    const base = panel(viewOf(1920, 1080), 1)
    for (const [w, h, k] of [[960, 720, 1], [1920, 1080, 2], [3840, 2160, 2.5], [3840, 2160, 3]] as const) {
      const got = panel(viewOf(w, h), k)
      expect(got.w).toBeCloseTo(base.w, 6)
      expect(got.h).toBeCloseTo(base.h, 6)
    }
  })

  it('reste un cadre de lecture : au plus 236 px de large, et il ne grandit pas avec la densité', () => {
    for (const draw of ['both', 'zones', 'points'] as const) {
      for (const k of [1, 1.5, 2, 3]) {
        const got = panel(viewOf(1920, 1080), k, draw)
        expect(got.w).toBeLessThanOrEqual(236)
        expect(got.h).toBeLessThanOrEqual(260)
      }
    }
  })

  it('petite toile : il ne couvre jamais plus de 45 % de la largeur ni 60 % de la hauteur', () => {
    for (const [w, h] of [[400, 400], [520, 360], [320, 300]] as const) {
      const got = panel(viewOf(w, h), 1)
      expect(got.w).toBeLessThanOrEqual(w * 0.45 + 1e-6)
      expect(got.h).toBeLessThanOrEqual(h * 0.6 + 1e-6)
    }
  })

  it('reste posé dans le coin bas gauche de la toile', () => {
    const view = viewOf(1920, 1080)
    const got = panel(view, 2)
    expect(got.x).toBeGreaterThan(0)
    expect(got.x).toBeLessThanOrEqual(12)
    expect(got.y + got.h).toBeLessThan(view.height)
    expect(got.y + got.h).toBeGreaterThan(view.height - 12)
  })

  it('au Cinéma la barre de lecture couvre le bas de la toile : la légende se pose au-dessus, dernière ligne comprise', () => {
    const view = viewOf(1920, 1080)
    const sans = panel(view, 1)
    for (const inset of [57, 77]) {
      const got = panel(view, 1, 'both', inset)
      expect(got.y + got.h, `inset=${inset}`).toBeLessThanOrEqual(view.height - inset)
      expect(got.y + got.h, `inset=${inset}`).toBeGreaterThan(view.height - inset - 12)
      expect(got.x).toBe(sans.x)
      expect(got.w).toBeCloseTo(sans.w, 6)
      expect(got.h).toBeCloseTo(sans.h, 6)
    }
  })

  it('sans barre (inset absent ou 0) : la place d avant, au bas de la toile', () => {
    const view = viewOf(1920, 1080)
    expect(panel(view, 1, 'both', 0)).toEqual(panel(view, 1))
  })

  it('petite toile avec une barre : le cadre se réduit pour tenir dans ce que la barre laisse, jamais sous elle', () => {
    const view = viewOf(520, 360)
    const got = panel(view, 1, 'both', 57)
    expect(got.y + got.h).toBeLessThanOrEqual(view.height - 57)
    expect(got.y).toBeGreaterThanOrEqual(0)
    expect(got.h).toBeLessThanOrEqual((view.height - 57) * 0.6 + 1e-6)
  })
})

describe('la légende de la probabilité de réapparition : un fond opaque', () => {
  it('le cadre est rempli à l’encre du voile sans transparence : ni la carte ni les noms de zone ne se lisent au travers', () => {
    const { ctx, ops } = recordingContext({ charWidth: 6 })
    writingsOf(ctx).begin()
    const paint: ForecastPaint = {
      k: 1, draw: 'both', wording: WORDING, corner: 'bas', cornerOffset: 0,
      ink: { panel: 'p', onPanel: 'o', underlay: 'u', neutral: 'n', plate: { fill: 'f', text: 't', casing: 'c' } },
      zones: new Map([[3, { name: 'Fosse', shape: ZONE }]]),
      colorOf: () => 'c', nameOf: () => 'Brume',
    }
    const moment = primaryMoment(momentsAt(FORECAST!, 105, FRAME_MS, undefined))
    expect(moment?.opacity).toBe(1)
    drawForecastLegend(ctx, moment, viewOf(1920, 1080), paint)
    const fill = ops.findIndex((o) => o.op === 'fill')
    const alphaBefore = ops.slice(0, fill).filter((o) => o.op === 'set globalAlpha').at(-1)
    const inkBefore = ops.slice(0, fill).filter((o) => o.op === 'set fillStyle').at(-1)
    expect(inkBefore?.args).toEqual(['p'])
    expect(alphaBefore?.args).toEqual([1])
  })
})
