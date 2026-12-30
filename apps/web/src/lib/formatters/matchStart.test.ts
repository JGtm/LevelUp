import { describe, expect, it } from 'vitest'

import { matchStartText } from './matchStart'

describe('matchStartText — date et heure du match à l’heure du navigateur', () => {
  it('vient de l’instant, jamais du libellé du serveur', () => {
    const iso = '2026-07-23T20:04:00Z'
    const hour = String(new Date(iso).getHours()).padStart(2, '0')
    const text = matchStartText({ start_time: iso, start_time_label: '23 juil. 2026, 03:33' }, 'fr')
    expect(text).toContain(`${hour}:04`)
    expect(text).not.toContain('03:33')
  })

  it('sans instant : le libellé du serveur, sinon rien', () => {
    expect(matchStartText({ start_time: null, start_time_label: 'hier' }, 'fr')).toBe('hier')
    expect(matchStartText(undefined, 'fr')).toBe('')
  })
})
