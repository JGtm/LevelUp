/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail — CHAQUE FOND DE CARTE NE GARDE QUE CE QUI LUI EST PROPRE.
 *
 * Le fond Plan porte ses murs dans son image, le fond Relief ses traits du relief, le fond Rendu rien de plus :
 * aucune des trois vues 2D (rejeu, Tactique, « Occupation du terrain ») ne trace de plan des murs vectoriel
 * par-dessus un fond. Ce garde-rail interdit le retour du calque, de son prédicat, de son réglage et de ses modules.
 */
import { existsSync } from 'node:fs'
import { readFileSync } from '@/lib/srcFs.testutil'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const SRC = resolve(__dirname, '../..')
const VUES = [
  'features/match-replay/ui/ReplayCanvas.tsx',
  'features/match-replay/layers/replayCompose.ts',
  'features/match-replay/layers/useReplayStaticLayers.ts',
  'features/tactical/TacticalPlanCard.tsx',
  'features/tactical/planPaint.ts',
  'features/match-view/MatchPositionsHeatmap.tsx',
  'features/match-view/_positionsPaint.ts',
  'lib/replay/mapBackgroundVariant.ts',
]
const MODULES_RETIRES = [
  'lib/replay/wallPlan.ts',
  'lib/replay/wallPlanPaint.ts',
  'features/match-replay/layers/wallPlanLayer.ts',
]

describe('garde-rail : aucun plan des murs vectoriel par-dessus un fond de carte', () => {
  it.each(VUES)('%s ne trace ni ne décide aucun plan des murs', (vue) => {
    const source = readFileSync(resolve(SRC, vue), 'utf8')
    expect(source).not.toMatch(/WallPlan|wallPlan|plan-murs/)
  })

  it.each(MODULES_RETIRES)('%s n’existe plus', (module) => {
    expect(existsSync(resolve(SRC, module))).toBe(false)
  })
})
