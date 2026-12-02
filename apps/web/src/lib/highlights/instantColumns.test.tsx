/**
 * instantColumns — les colonnes « à l'instant » : l'ordre, les formats de l'Explorer, « - » quand le serveur ne sert pas la valeur.
 */
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { HighlightMoment } from '@/lib/api/types'

import { buildInstantColumns, INSTANT_COLUMN_IDS } from './instantColumns'

const BASE: HighlightMoment = {
  id: 'a', rank: 1, kind: 'series', kind_label: 'Série', score: 1, xuid: '1', start_replay_ms: 0, end_replay_ms: 8000,
}

function textes(m: HighlightMoment, locale: 'fr' | 'en' = 'fr'): string[] {
  return buildInstantColumns(locale).map((c) => {
    const { container } = render(<>{c.cell(m)}</>)
    return container.textContent ?? ''
  })
}

describe('buildInstantColumns', () => {
  it('une colonne par identifiant, dans l’ordre du tableau', () => {
    expect(buildInstantColumns('fr').map((c) => c.id)).toEqual([...INSTANT_COLUMN_IDS])
  })

  it('chaque en-tête dit « à l’instant », dans chaque langue', () => {
    for (const [locale, suffix] of [['fr', 'à l’instant'], ['en', 'at the time']] as const) {
      for (const c of buildInstantColumns(locale)) {
        const { container } = render(<>{c.header}</>)
        expect(container.textContent).toContain(suffix)
      }
    }
  })

  it('les valeurs servies s’écrivent au format de l’Explorer ; le FDA est le net, à deux décimales', () => {
    const m: HighlightMoment = {
      ...BASE,
      instant: {
        score_own: 30, score_opponent: 25, dominance: 'own', time_left_s: 523, kills: 7, deaths: 2, assists: 4, streak: 3,
        fda: 7 + 4 / 3 - 2,
      },
    }
    expect(textes(m)).toEqual(['30-25', 'Équipe', '8:43', '7', '2', '4', '6.33', '3'])
    expect(textes({ ...m, instant: { ...m.instant, dominance: 'tie' } })[1]).toBe('Égalité')
    expect(textes(m, 'en')[1]).toBe('Team')
  })

  it('un zéro lu est un zéro ; une valeur non servie est « - »', () => {
    expect(textes({ ...BASE, instant: { kills: 0, deaths: 0, assists: 0, fda: 0, streak: 0, time_left_s: 0 } })).toEqual([
      '-', '-', '0:00', '0', '0', '0', '0.00', '0',
    ])
    expect(textes(BASE)).toEqual(['-', '-', '-', '-', '-', '-', '-', '-'])
  })
})
