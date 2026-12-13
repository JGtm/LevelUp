/**
 * precisionTokens.test.ts — garde-fou des trois jetons de la barre des tirs du bloc « Précision » :
 * `precision-head` (touches à la tête, rose), `precision-body` (touches au corps, bleu),
 * `precision-unknown` (touches dont la zone est inconnue, gris).
 *
 * Les segments se posent sur la piste (`bg-muted`, qui figure le manqué) et la légende sur la carte.
 * Une palette sert les deux thèmes (un jeton n'a qu'une valeur par palette). Propriétés vérifiées, pour
 * chaque palette :
 *   1. Contraste — chaque teinte tient 3:1 (objet graphique) sur la carte ET sur la piste, en clair et
 *      en sombre : un segment se distingue du manqué.
 *   2. Séparation — ΔE OKLab × 100 ≥ 15 entre les trois teintes en vision normale, ≥ 8 sous
 *      protanopie et deutéranopie : la tête et le corps se touchent dans la barre.
 */
import { describe, expect, it } from 'vitest'

import { deltaE, simulateCvd, type CvdKind } from './colorDistance'
import { cividisPalette } from './palettes/cividis'
import { defaultPalette } from './palettes/default'
import { okabePalette } from './palettes/okabe-ito'
import { tolBrightPalette } from './palettes/tol-bright'
import type { Palette, SemanticToken } from './semantic-tokens'
import { contrastRatio } from './wcagContrast'

const PRECISION_TOKENS: readonly SemanticToken[] = ['precision-head', 'precision-body', 'precision-unknown']

// `--card` et `--muted` des deux thèmes (`styles/globals.css`) : oklch(0.995 0.002 255) et
// oklch(0.96 0.008 255) en clair, oklch(0.205 0 0) et oklch(0.269 0 0) en sombre, convertis en hex.
const SURFACES = {
  'carte claire': '#FCFDFF',
  'piste claire': '#EEF2F7',
  'carte sombre': '#171717',
  'piste sombre': '#262626',
} as const

const MIN_CONTRAST = 3
const MIN_DELTA_E_NORMAL = 15
const MIN_DELTA_E_CVD = 8
const CVD: CvdKind[] = ['protanopie', 'deuteranopie']

const PALETTES: Record<string, Palette> = {
  default: defaultPalette,
  'okabe-ito': okabePalette,
  cividis: cividisPalette,
  'tol-bright': tolBrightPalette,
}

describe.each(Object.entries(PALETTES))('jetons de la précision — palette « %s »', (_name, palette) => {
  it.each(Object.entries(SURFACES))('chaque teinte tient 3:1 sur la %s', (_surface, hex) => {
    for (const token of PRECISION_TOKENS) {
      const ratio = contrastRatio(palette[token], hex)
      expect(ratio, `${token} ${palette[token]} : ${ratio.toFixed(2)}:1`).toBeGreaterThanOrEqual(MIN_CONTRAST)
    }
  })

  it('les trois teintes sont séparées deux à deux, en vision normale et sous daltonisme', () => {
    for (let i = 0; i < PRECISION_TOKENS.length; i++) {
      for (let j = i + 1; j < PRECISION_TOKENS.length; j++) {
        const [a, b] = [PRECISION_TOKENS[i], PRECISION_TOKENS[j]]
        const d = deltaE(palette[a], palette[b])
        expect(d, `${a} / ${b} : ΔE ${d.toFixed(1)}`).toBeGreaterThanOrEqual(MIN_DELTA_E_NORMAL)
        for (const kind of CVD) {
          const dc = deltaE(simulateCvd(palette[a], kind), simulateCvd(palette[b], kind))
          expect(dc, `${a} / ${b} (${kind}) : ΔE ${dc.toFixed(1)}`).toBeGreaterThanOrEqual(MIN_DELTA_E_CVD)
        }
      }
    }
  })
})
