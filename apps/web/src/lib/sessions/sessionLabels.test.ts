import { describe, expect, it } from 'vitest'

import { sessionLabelText } from './sessionLabels'

const two = (n: number) => String(n).padStart(2, '0')
/** L'heure locale d'un instant UTC, calculée sans le code testé : le test vaut dans tout fuseau. */
const localTime = (iso: string) => {
  const d = new Date(iso)
  return `${two(d.getHours())}:${two(d.getMinutes())}`
}
const localDate = (iso: string) => {
  const d = new Date(iso)
  return `${two(d.getDate())}/${two(d.getMonth() + 1)}/${d.getFullYear()}`
}

describe('sessionLabelText — le label UTC du serveur à l’heure du navigateur', () => {
  it('plage : date, début, fin et nombre de matchs', () => {
    expect(sessionLabelText('23/07/2026 20:04–21:14 (4)', 'fr')).toBe(
      `${localDate('2026-07-23T20:04:00Z')} ${localTime('2026-07-23T20:04:00Z')}–${localTime('2026-07-23T21:14:00Z')} (4)`,
    )
  })

  it('une session qui passe minuit UTC finit le lendemain, même une nuit de changement d’heure', () => {
    expect(sessionLabelText('28/03/2026 23:30–01:30 (6)', 'fr')).toBe(
      `${localDate('2026-03-28T23:30:00Z')} ${localTime('2026-03-28T23:30:00Z')}–${localTime('2026-03-29T01:30:00Z')} (6)`,
    )
  })

  it('un seul horaire, sans nombre de matchs', () => {
    expect(sessionLabelText('02/01/2026 23:50', 'fr')).toBe(
      `${localDate('2026-01-02T23:50:00Z')} ${localTime('2026-01-02T23:50:00Z')}`,
    )
  })

  it('anglais : mois avant le jour, heure sur 12 h', () => {
    expect(sessionLabelText('23/07/2026 12:04 (1)', 'en')).toMatch(/^07\/2[234]\/2026 \d{2}:04\s[AP]M \(1\)$/)
  })

  it('une autre forme est rendue telle quelle', () => {
    expect(sessionLabelText('2026-S18', 'fr')).toBe('2026-S18')
    expect(sessionLabelText('', 'fr')).toBe('')
  })
})
