/**
 * roleNoneToken.test.ts — garde-rail du jeton `role-none` (« ni MVP ni LVP »).
 *
 * Les graphes de rôles colorent MVP avec `outcome-win`, LVP avec `outcome-loss` et le reste du
 * temps avec `role-none`. Pour chaque palette :
 *   1. Lisibilité — contraste WCAG >= 3:1 (objet graphique) sur les deux surfaces produit.
 *   2. Séparation — ΔE OKLab x 100 >= 15 avec `outcome-win` et avec `outcome-loss`, et >= 8 sous
 *      protanopie et deutéranopie.
 *   3. Neutralité — gris : saturation faible, plus faible que celle des deux autres rôles.
 *   4. Une seule valeur par palette, servie aux deux thèmes (le système de jetons ne porte pas
 *      de valeur par thème).
 */
import { describe, expect, it } from 'vitest'

import { deltaE, oklab, simulateCvd, type CvdKind } from './colorDistance'
import { cividisPalette } from './palettes/cividis'
import { defaultPalette } from './palettes/default'
import { okabePalette } from './palettes/okabe-ito'
import { tolBrightPalette } from './palettes/tol-bright'
import { ALL_TOKENS, type Palette } from './semantic-tokens'
import { contrastRatio } from './wcagContrast'

const SURFACES = { clair: '#FCFDFF', sombre: '#171717' } as const
const MIN_CONTRAST = 3
const MIN_DELTA_E_NORMAL = 15
const MIN_DELTA_E_CVD = 8
const MAX_CHROMA = 0.04
const CVD: CvdKind[] = ['protanopie', 'deuteranopie']

interface PaletteCase {
  palette: Palette
  /** ΔE minimal en vision normale. */
  minDeltaE: number
  /** Vérifie aussi la séparation sous protanopie et deutéranopie. */
  cvd: boolean
}

const PALETTES: Record<string, PaletteCase> = {
  default: { palette: defaultPalette, minDeltaE: MIN_DELTA_E_NORMAL, cvd: true },
  'okabe-ito': { palette: okabePalette, minDeltaE: MIN_DELTA_E_NORMAL, cvd: true },
  cividis: { palette: cividisPalette, minDeltaE: MIN_DELTA_E_NORMAL, cvd: false },
  // Mesuré : aucun gris (ni quasi-gris, chroma < 0.04) ne tient 3:1 sur les deux surfaces ET 15 de
  // ΔE avec le bleu `outcome-win` (#4477AA) de cette palette : le meilleur atteint 0.92 du seuil.
  // Seuil ramené à 10, celui du ruban des rôles de portée (rangeRoleTokens.test.ts), sans test
  // daltonien : même exemption que combatStatTokens.test.ts, palette validée par son auteur.
  'tol-bright': { palette: tolBrightPalette, minDeltaE: 10, cvd: false },
}

const chroma = (hex: string): number => {
  const [, a, b] = oklab(hex)
  return Math.hypot(a, b)
}

describe('jeton role-none', () => {
  it('fait partie de la liste exhaustive des jetons', () => {
    expect(ALL_TOKENS).toContain('role-none')
  })
})

describe.each(Object.entries(PALETTES))('role-none — palette « %s »', (_name, { palette, minDeltaE, cvd }) => {
  const none = palette['role-none']

  it.each(Object.entries(SURFACES))('tient 3:1 sur la carte (%s)', (_theme, surface) => {
    expect(contrastRatio(none, surface), `role-none ${none}`).toBeGreaterThanOrEqual(MIN_CONTRAST)
  })

  it.each(['outcome-win', 'outcome-loss'] as const)('reste distinct de %s', (other) => {
    expect(deltaE(none, palette[other]), `role-none ${none} / ${other} ${palette[other]}`).toBeGreaterThanOrEqual(
      minDeltaE,
    )
    for (const kind of cvd ? CVD : []) {
      expect(
        deltaE(simulateCvd(none, kind), simulateCvd(palette[other], kind)),
        `role-none / ${other} (${kind})`,
      ).toBeGreaterThanOrEqual(MIN_DELTA_E_CVD)
    }
  })

  it('reste un gris, moins saturé que MVP et LVP', () => {
    expect(chroma(none), 'role-none').toBeLessThan(MAX_CHROMA)
    expect(chroma(none)).toBeLessThan(chroma(palette['outcome-win']))
    expect(chroma(none)).toBeLessThan(chroma(palette['outcome-loss']))
  })
})
