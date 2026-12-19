import { describe, expect, it } from 'vitest'

import { roleStackedPoints } from './stacked'
import type { RoleLabels } from './model'

const LABELS: RoleLabels = { mvp: 'MVP', none: 'Aucun des deux', lvp: 'LVP' }

describe('roleStackedPoints', () => {
  it('chaque barre somme à 100 et nomme ses composantes par libellé de rôle', () => {
    const [p] = roleStackedPoints(
      [{ category: 'janv.', served: { mvp_ms: 100_000, lvp_ms: 100_000, ranked_ms: 300_000 } }],
      LABELS,
    )
    expect(p.category).toBe('janv.')
    expect(Object.values(p.components).reduce((a, b) => a + b, 0)).toBe(100)
    expect(Object.keys(p.components)).toEqual(['MVP', 'Aucun des deux', 'LVP'])
    for (const v of Object.values(p.components)) expect([33, 34]).toContain(v)
  })

  it('une catégorie sans mesure est absente, un zéro mesuré reste une barre', () => {
    const pts = roleStackedPoints(
      [
        { category: 'a', served: null },
        { category: 'b', served: { mvp_ms: 0, lvp_ms: 0, ranked_ms: 0 } },
        { category: 'c', served: { mvp_ms: 0, lvp_ms: 0, ranked_ms: 60_000 } },
      ],
      LABELS,
    )
    expect(pts.map((p) => p.category)).toEqual(['c'])
    expect(pts[0].components['Aucun des deux']).toBe(100)
  })

  it('ordre des catégories conservé', () => {
    const served = { mvp_ms: 1000, lvp_ms: 1000, ranked_ms: 10_000 }
    const pts = roleStackedPoints([{ category: 'x', served }, { category: 'y', served }], LABELS)
    expect(pts.map((p) => p.category)).toEqual(['x', 'y'])
  })
})
