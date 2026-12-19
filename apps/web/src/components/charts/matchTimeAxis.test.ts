/**
 * matchTimeAxis — l'axe du temps et la grille que partagent les graphiques empilés de l'onglet
 * Chronologie : une même abscisse doit tomber à la même verticale dans les trois.
 */
import { describe, expect, it } from 'vitest'

import type { EChartsThemeColors } from './_utils'
import { matchTimeAxis, matchTimeGrid, sharedMatchEndMs } from './matchTimeAxis'

const TC: EChartsThemeColors = {
  axisLabel: 'LABEL',
  axisLine: 'LINE',
  splitLine: 'SPLIT',
  splitAreaA: 'A',
  splitAreaB: 'B',
  text: 'TEXT',
  tooltipBg: 'BG',
  tooltipBorder: 'BORDER',
  card: 'CARD',
  isDark: false,
}

describe('matchTimeAxis', () => {
  it('court de 0 à la fin du match, sans que les barres élargissent l’étendue (containShape)', () => {
    const axis = matchTimeAxis(TC, 141_000)
    expect(axis).toMatchObject({ type: 'value', min: 0, max: 141_000, containShape: false })
    expect(axis.splitLine.show).toBe(false)
  })

  it('écrit les graduations en M:SS à l’encre du thème', () => {
    const axis = matchTimeAxis(TC, 141_000)
    expect(axis.axisLabel.formatter(65_000)).toBe('1:05')
    expect(axis.axisLabel.color).toBe('LABEL')
  })
})

describe('matchTimeGrid', () => {
  it('fixe la marge gauche : les libellés de l’axe vertical ne la font pas varier d’un graphique à l’autre', () => {
    const grille = matchTimeGrid(44)
    expect(grille).toMatchObject({ bottom: 44, left: 56, right: 16, top: 12, containLabel: false })
  })

  it('ne change que la réserve de pied entre deux graphiques', () => {
    const { bottom: a, ...resteA } = matchTimeGrid(44)
    const { bottom: b, ...resteB } = matchTimeGrid(52)
    expect([a, b]).toEqual([44, 52])
    expect(resteA).toEqual(resteB)
  })
})

describe('sharedMatchEndMs', () => {
  it('prend la fin du film quand elle dépasse les données du graphique : les cinq graphiques ont la même fin', () => {
    expect(sharedMatchEndMs(480_000, 612_000)).toBe(612_000)
  })

  it('ne rogne jamais une donnée du graphique qui dépasse la fin du film', () => {
    expect(sharedMatchEndMs(700_000, 612_000)).toBe(700_000)
  })

  it('retombe sur la fin propre du graphique sans film', () => {
    expect(sharedMatchEndMs(480_000, undefined)).toBe(480_000)
  })
})
