/**
 * zoneRamp.test.ts — garde-fou de la rampe « Zones touchées » (plan zones, 4.7 et ligne Z3, Z4) : pour
 * chaque palette et chaque thème, chaque palier tient 3:1 contre la carte et la piste, deux paliers
 * voisins sont séparés (ΔE OKLab >= 8,5, aussi sous protanopie et deutéranopie), et l'encre posée sur
 * un palier tient 4,5:1.
 */
import { describe, expect, it } from 'vitest'

import { deltaE, simulateCvd, type CvdKind } from './colorDistance'
import {
  ZONE_PALETTE_KEYS,
  zoneRampColor,
  zoneRampInk,
  zoneStepOf,
  type ZoneStep,
  type ZoneTheme,
} from './zoneRamp'
import { contrastRatio } from './wcagContrast'

const THEMES: ZoneTheme[] = ['light', 'dark']
const STEPS: ZoneStep[] = [0, 1, 2, 3, 4]
const VISIONS: (CvdKind | 'normale')[] = ['normale', 'protanopie', 'deuteranopie']

/** Carte et piste de barre (`bg-muted`) de chaque thème, valeurs de la maquette validée. */
const SURFACE: Record<ZoneTheme, { card: string; track: string }> = {
  light: { card: '#FCFDFF', track: '#EEF2F7' },
  dark: { card: '#171717', track: '#262626' },
}

const MIN_SURFACE_CONTRAST = 3
const MIN_STEP_DELTA_E = 8.5
const MIN_INK_CONTRAST = 4.5

const seen = (hex: string, v: CvdKind | 'normale') => (v === 'normale' ? hex : simulateCvd(hex, v))

describe('zoneStepOf (Z3)', () => {
  it('découpe aux bornes 10, 20, 30 et 40 %', () => {
    expect(zoneStepOf(0)).toBe(0)
    expect(zoneStepOf(0.099)).toBe(0)
    expect(zoneStepOf(0.1)).toBe(1)
    expect(zoneStepOf(0.199)).toBe(1)
    expect(zoneStepOf(0.2)).toBe(2)
    expect(zoneStepOf(0.299)).toBe(2)
    expect(zoneStepOf(0.3)).toBe(3)
    expect(zoneStepOf(0.399)).toBe(3)
    expect(zoneStepOf(0.4)).toBe(4)
    expect(zoneStepOf(1)).toBe(4)
  })

  it('ramène une valeur non finie ou négative au palier 0', () => {
    expect(zoneStepOf(Number.NaN)).toBe(0)
    expect(zoneStepOf(-0.2)).toBe(0)
    expect(zoneStepOf(Number.POSITIVE_INFINITY)).toBe(0)
  })
})

describe('rampe des zones (Z4) : 40 valeurs', () => {
  it('porte quatre palettes, deux thèmes, cinq paliers distincts', () => {
    expect(ZONE_PALETTE_KEYS).toEqual(['default', 'okabe-ito', 'cividis', 'tol-bright'])
    const all = new Set<string>()
    for (const p of ZONE_PALETTE_KEYS)
      for (const th of THEMES)
        for (const s of STEPS) {
          const c = zoneRampColor(p, th, s)
          expect(c).toMatch(/^#[0-9a-f]{6}$/)
          all.add(`${p}/${th}/${c}`)
        }
    expect(all.size).toBe(40)
  })

  for (const palette of ZONE_PALETTE_KEYS) {
    for (const theme of THEMES) {
      describe(`${palette}, thème ${theme}`, () => {
        it('chaque palier tient 3:1 contre la carte et la piste', () => {
          for (const s of STEPS) {
            const c = zoneRampColor(palette, theme, s)
            expect(contrastRatio(c, SURFACE[theme].card), `palier ${s} / carte`).toBeGreaterThanOrEqual(
              MIN_SURFACE_CONTRAST,
            )
            expect(contrastRatio(c, SURFACE[theme].track), `palier ${s} / piste`).toBeGreaterThanOrEqual(
              MIN_SURFACE_CONTRAST,
            )
          }
        })

        it('deux paliers voisins sont séparés, sous chaque vision', () => {
          for (const v of VISIONS)
            for (let s = 0; s < 4; s++) {
              const a = seen(zoneRampColor(palette, theme, s as ZoneStep), v)
              const b = seen(zoneRampColor(palette, theme, (s + 1) as ZoneStep), v)
              expect(deltaE(a, b), `${v}, paliers ${s} et ${s + 1}`).toBeGreaterThanOrEqual(MIN_STEP_DELTA_E)
            }
        })

        it("l'encre posée sur un palier tient 4,5:1", () => {
          for (const s of STEPS) {
            const ink = zoneRampInk(palette, theme, s)
            expect(['#000000', '#ffffff']).toContain(ink)
            expect(contrastRatio(zoneRampColor(palette, theme, s), ink), `palier ${s}`).toBeGreaterThanOrEqual(
              MIN_INK_CONTRAST,
            )
          }
        })
      })
    }
  }
})
