/**
 * Tests — vitalityEvents : ce que la vitalité a fait de neuf, lu dans les deux dernières mesures.
 *
 * Le flux est différentiel : la dernière mesure date du changement, la précédente dit son sens. Une perte est un coup
 * reçu, un bouclier à zéro est un bris, un bouclier qui remonte est une recharge ; sans deux mesures, rien.
 */
import { describe, expect, it } from 'vitest'

import { NO_VITALITY_EVENTS, vitalityEventsAt, type VitalityWindows } from './vitalityEvents'
import type { ReplayTrackReady } from '../../../lib/replay/replayNormalize'

const WINDOWS: VitalityWindows = { hit: 5, brk: 5, recharge: 8 }

type Pt = { t: number; sh?: number; hp?: number }

/** Une vie dont les points portent les mesures données ; seul `points` est lu. */
function life(points: Pt[]): ReplayTrackReady {
  return { points } as unknown as ReplayTrackReady
}

/** L'état à `frame` : la dernière mesure de chaque grandeur, avec son âge. */
function state(points: Pt[], frame: number) {
  const held = (k: 'sh' | 'hp') => {
    const p = [...points].reverse().find((x) => x.t <= frame && x[k] !== undefined)
    return p ? { value: p[k] as number, age: frame - p.t } : null
  }
  return { alive: true, life: life(points), shield: held('sh'), health: held('hp') }
}

describe('vitalityEventsAt', () => {
  it('une perte de bouclier récente est un coup reçu, daté du changement', () => {
    const pts: Pt[] = [{ t: 0, sh: 1 }, { t: 10, sh: 0.6 }]
    expect(vitalityEventsAt(state(pts, 12), 12, WINDOWS)).toEqual({ hitAge: 2, breakAge: -1, recharging: false })
  })

  it('au-delà de la fenêtre, le coup n’est plus un événement', () => {
    const pts: Pt[] = [{ t: 0, sh: 1 }, { t: 10, sh: 0.6 }]
    expect(vitalityEventsAt(state(pts, 40), 40, WINDOWS)).toBe(NO_VITALITY_EVENTS)
  })

  it('un bouclier tombé à zéro est un bris, en plus du coup', () => {
    const pts: Pt[] = [{ t: 0, sh: 1 }, { t: 10, sh: 0.3 }, { t: 14, sh: 0 }]
    expect(vitalityEventsAt(state(pts, 15), 15, WINDOWS)).toEqual({ hitAge: 1, breakAge: 1, recharging: false })
  })

  it('une perte de santé seule est un coup reçu', () => {
    const pts: Pt[] = [{ t: 0, sh: 0, hp: 1 }, { t: 20, sh: 0, hp: 0.7 }]
    expect(vitalityEventsAt(state(pts, 22), 22, WINDOWS)).toEqual({ hitAge: 2, breakAge: -1, recharging: false })
  })

  it('un bouclier qui remonte sans être plein se recharge ; plein, il ne se recharge plus', () => {
    const pts: Pt[] = [{ t: 0, sh: 1 }, { t: 5, sh: 0 }, { t: 30, sh: 0.4 }]
    expect(vitalityEventsAt(state(pts, 32), 32, WINDOWS)).toEqual({ hitAge: -1, breakAge: -1, recharging: true })
    const plein: Pt[] = [...pts, { t: 40, sh: 1 }]
    expect(vitalityEventsAt(state(plein, 41), 41, WINDOWS)).toBe(NO_VITALITY_EVENTS)
  })

  it('sans mesure plus ancienne, le joueur est apparu plein : une première mesure basse est un coup', () => {
    const pts: Pt[] = [{ t: 10, sh: 0.5 }]
    expect(vitalityEventsAt(state(pts, 11), 11, WINDOWS).hitAge).toBe(1)
  })

  it('aucune mesure, ou un joueur mort : aucun événement', () => {
    expect(vitalityEventsAt({ alive: true, life: life([]), shield: null, health: null }, 5, WINDOWS)).toBe(NO_VITALITY_EVENTS)
    expect(vitalityEventsAt({ alive: false, life: null, shield: null, health: null }, 5, WINDOWS)).toBe(NO_VITALITY_EVENTS)
  })
})
