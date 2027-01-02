/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail — UN NOMBRE À DÉCIMALES AFFICHÉ SUIT LA LANGUE.
 *
 * `toFixed(1)` écrit toujours un point (« 11.5 ») : un nombre affiché passe par `formatNumber`
 * (`lib/formatters/number.ts`) ou `tipNumber` (graphiques). Restent permis : `toFixed(0)`, un arrondi
 * relu en nombre (`Number(…)`, `parseFloat(…)`, `+x`) et les fichiers ci-dessous, qui écrivent du CSS ou
 * du SVG.
 */
import { describe, expect, it } from 'vitest'

import { SCAN_TIMEOUT_MS, scanSources } from '../archScan.testutil'

/** Fichiers dont le `toFixed` n'est jamais lu par le joueur : longueur CSS, délai d'animation, attribut SVG. */
const CSS_OU_SVG = new Set([
  'components/charts/barStackedGroups.ts',
  'components/hitzones/SpartanFigure.tsx',
  'features/compare/CompareBar.tsx',
  'features/compare/CompareMirrorRow.tsx',
  'features/match-replay/model/playerCardFx.ts',
  'features/match-replay/scene3d/Replay3dPill.tsx',
  'features/match-replay/ui/ReplayCardFx.tsx',
  'features/match-replay/ui/ReplayCardKit.tsx',
  'features/match-view/MatchHeader.perfRank.tsx',
  'features/tactical/reapparitions.logic.ts',
  'features/tactical/zone.logic.ts',
])

const AVEC_DECIMALES = /\.toFixed\((?!0\))/
const RELU_EN_NOMBRE = /(?:Number|parseFloat)\([^;]*\.toFixed\(|=> \+[\w.]+\.toFixed\(/
const COMMENTAIRE = /^\s*(?:\*|\/\/|\/\*)/

function fautives(text: string): string[] {
  return text.split('\n').filter((l) => AVEC_DECIMALES.test(l) && !RELU_EN_NOMBRE.test(l) && !COMMENTAIRE.test(l))
}

describe('garde-rail : un nombre à décimales suit la langue', () => {
  it('aucun toFixed à décimales affiché hors de lib/formatters', () => {
    const fautifs = scanSources({ includeTests: false })
      .filter((s) => !CSS_OU_SVG.has(s.rel))
      .flatMap((s) => fautives(s.text).map((l) => `${s.rel} : ${l.trim()}`))
    expect(fautifs).toEqual([])
  }, SCAN_TIMEOUT_MS)

  it('la liste CSS ou SVG ne garde aucun fichier devenu inutile', () => {
    const encore = new Set(scanSources({ includeTests: false }).filter((s) => fautives(s.text).length > 0).map((s) => s.rel))
    expect([...CSS_OU_SVG].filter((f) => !encore.has(f))).toEqual([])
  }, SCAN_TIMEOUT_MS)

  it('le motif voit un nombre affiché et laisse un arrondi', () => {
    expect(fautives('{kda.toFixed(2)}')).toHaveLength(1)
    expect(fautives('return parseFloat(v.toFixed(1))')).toHaveLength(0)
    expect(fautives('v.toFixed(0)')).toHaveLength(0)
  })
})
