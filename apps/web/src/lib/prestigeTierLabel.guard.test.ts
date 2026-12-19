/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail — libellé de palier de défi : les dictionnaires `TIER_LABELS*` ne se lisent que dans
 * `lib/prestigeTierLabel.ts`. Un composant passe par `useTierLabel`, qui rend le repli dans la langue de
 * l'interface ; relire `TIER_LABELS_FR` (ou un dictionnaire) à la main figeait le repli en français
 * (le motif était copié dans quatre composants du Prestige). Plafond 0.
 */
import { describe, expect, it } from 'vitest'

import { formatOverflow, scanLines, TREE_SCAN_TIMEOUT_MS } from './i18n/localeScan.testutil'

const HELPER = 'lib/prestigeTierLabel.ts'
const TIER_LABELS_READ = /\bTIER_LABELS(_FR|_EN)?\b/
const CEILING = 0

describe('garde-rail libellé de palier', () => {
  it('aucune lecture des dictionnaires TIER_LABELS hors de useTierLabel', () => {
    const hits = scanLines(TIER_LABELS_READ).filter((h) => h.file !== HELPER)
    expect(hits.length, formatOverflow(hits, CEILING, 'Passer par useTierLabel(tier) de @/lib/prestigeTierLabel.')).toBeLessThanOrEqual(CEILING)
  }, TREE_SCAN_TIMEOUT_MS)

  it('auto-preuve : la détection voit les trois formes du dictionnaire', () => {
    for (const code of ['TIER_LABELS_FR[tier]', 'TIER_LABELS[locale][tier]', 'TIER_LABELS_EN.heroic']) expect(TIER_LABELS_READ.test(code)).toBe(true)
    expect(TIER_LABELS_READ.test('useTierLabel(tier)')).toBe(false)
  })
})
