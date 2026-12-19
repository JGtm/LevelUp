/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : la position d'une valeur sur une piste de barres (`clampPct`) a une seule copie,
 * `components/charts/barPct.ts`. Trois copies identiques (`pct`, `clampPct`) vivaient dans PositionRows,
 * RangeBars et ReferenceBars ; une quatrième redéfinition re-divergerait.
 *
 * Plafond 0, sans allowlist. Périmètre : tout `src/`, tests compris.
 */
import { describe, expect, it } from 'vitest'
import { formatHits, scanSources, SCAN_TIMEOUT_MS, type ScanHit } from '@/lib/archScan.testutil'

const DEFINITION = /\b(?:const|let|function)\s+clampPct\b/
const SHARED_FILE = 'components/charts/barPct.ts'

describe('garde-rail : une seule copie de clampPct', () => {
  it('aucune redéfinition de clampPct hors de barPct.ts', () => {
    const hits: ScanHit[] = []
    for (const source of scanSources({ includeTests: true })) {
      if (source.rel === SHARED_FILE || source.rel.endsWith('clampPctSingleCopy.guard.test.ts')) continue
      source.text.split('\n').forEach((line, i) => {
        if (DEFINITION.test(line)) hits.push({ file: source.rel, line: i + 1, detail: 'redéfinit clampPct' })
      })
    }
    expect(hits, formatHits(hits, "Importer clampPct depuis '@/components/charts/barPct'.")).toEqual([])
  }, SCAN_TIMEOUT_MS)
})
