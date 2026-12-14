/**
 * Logique du bloc « Précision » d'Escouade : C17 (une fiche par joueur, lignes par rôle alignées, deux sortes de
 * lignes grisées) et contexte de l'en-tête (C22).
 */
import { describe, expect, it } from 'vitest'
import type { SquadPrecision } from '@/lib/api/types'
import { DEFAULT_PRECISION_SORT } from '@/components/precision/precisionBlock.logic'
import {
  orderSquadPrecisionPlayers,
  squadPrecisionColumns,
  squadPrecisionContext,
  squadPrecisionZonesCapable,
} from './squadPrecision.logic'

const line = (id: string | undefined, label: string, shots: number, hits: number, weapon_role?: string) => ({
  weapon_id: id,
  ...(weapon_role ? { weapon_role } : {}),
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' },
  head: { state: 'known', head_hits: 5, share: 5 / hits },
})
const block = (detail: string, weapons: ReturnType<typeof line>[], zonesCapable = true) => ({
  total: line(undefined, '', 400, 160),
  weapons,
  zones_capable: zonesCapable,
  detail,
  match_count: 14,
})

const PRECISION: SquadPrecision = {
  weapons: [{ label: 'Toutes armes' }, { weapon_id: 'br75', label: 'BR75' }, { weapon_id: 'sidekick', label: 'Sidekick' }],
  players: [
    { gamertag: 'Zed', match_count: 9, block: block('available', [line('br75', 'BR75', 200, 90, 'precision')]) },
    { gamertag: 'Main', match_count: 14, block: block('available', [line('br75', 'BR75', 212, 91, 'precision'), line('mk50', 'MK50', 60, 20, 'precision'), line('sidekick', 'Sidekick', 80, 30, 'sidearm')]) },
    { gamertag: 'Inc', match_count: 5, block: block('incomplete', []) },
  ],
}

describe('orderSquadPrecisionPlayers (C17)', () => {
  it('joueur principal d\'abord, ordre de l\'escouade, casse ignorée, inconnus à la fin', () => {
    const ordered = orderSquadPrecisionPlayers(PRECISION.players, ['main', 'zed'])
    expect(ordered.map((p) => p.gamertag)).toEqual(['Main', 'Zed', 'Inc'])
  })
})

describe('squadPrecisionColumns (C17)', () => {
  const OPTS = { sort: DEFAULT_PRECISION_SORT, expanded: new Set<string>(), locale: 'fr' as const }
  const columns = (open: string[] = []) =>
    squadPrecisionColumns(PRECISION, ['Main', 'Zed', 'Inc'], { ...OPTS, expanded: new Set(open) })

  it('une fiche par joueur dans l’ordre de l’escouade, « Toutes armes » avec « N matchs · X tirs » dessous', () => {
    const cols = columns()
    expect(cols.map((c) => c.gamertag)).toEqual(['Main', 'Zed', 'Inc'])
    expect(cols.map((c) => c.total.key)).toEqual(['total', 'total', 'total'])
    expect(cols[0].total.sub).toMatch(/^14 matchs · 400\s+tirs$/)
  })

  it('mêmes rôles sur la même ligne dans chaque fiche, le rôle que le joueur n’a pas grisé « arme non utilisée »', () => {
    const [main, zed, inc] = columns().map((c) => c.rows)
    expect(main.map((r) => r.key)).toEqual(['role:precision', 'role:sidearm'])
    expect(zed.map((r) => r.key)).toEqual(main.map((r) => r.key))
    expect(zed.find((r) => r.key === 'role:sidearm')?.off).toBe('weapon_unused')
    expect(inc.every((r) => r.off === 'film_incomplete')).toBe(true)
  })

  it('un rôle déplié l’est dans toutes les fiches, mêmes armes sur la même ligne, arme absente grisée', () => {
    const [main, zed] = columns(['role:precision']).map((c) => c.rows)
    const kids = (rows: typeof main) => {
      const row = rows.find((r) => r.key === 'role:precision')!
      return row.off ? [] : (row.group?.children ?? [])
    }
    expect(kids(main).map((r) => r.key)).toEqual(['br75', 'mk50'])
    expect(kids(zed).map((r) => r.key)).toEqual(['br75', 'mk50'])
    expect(kids(zed)[1]).toMatchObject({ off: 'weapon_unused', indent: true })
  })

  it('sans réponse : aucune fiche', () => {
    expect(squadPrecisionColumns(null, [], OPTS)).toEqual([])
  })

  it('les lignes d’une fiche ne portent pas la classe d’un joueur', () => {
    expect(columns()[0].total.weaponClass).toBeUndefined()
  })
})

describe('squadPrecisionZonesCapable (C20)', () => {
  it('Halo Infinite : la part des têtes existe ; Halo 5 : non', () => {
    expect(squadPrecisionZonesCapable(PRECISION)).toBe(true)
    const h5: SquadPrecision = {
      weapons: [{ label: 'Toutes armes' }],
      players: [{ gamertag: 'A', match_count: 3, block: block('available', [], false) }],
    }
    expect(squadPrecisionZonesCapable(h5)).toBe(false)
    expect(squadPrecisionZonesCapable(null)).toBe(false)
  })
})

describe('squadPrecisionContext (C22)', () => {
  it('période bornée, session, sessions, sans borne', () => {
    const range = { period: { start_date: '2026-11-12', end_date: '2026-12-12' } }
    expect(squadPrecisionContext(range, 'fr')).toBe('Du 12 nov. 2026 au 12 déc. 2026')
    expect(squadPrecisionContext(range, 'en')).toBe('From Nov 12, 2026 to Dec 12, 2026')
    expect(squadPrecisionContext({ sessions: { picked_sessions: ['Soirée du 10'] } }, 'fr')).toBe('Session : Soirée du 10')
    expect(squadPrecisionContext({ sessions: { picked_sessions: ['a', 'b'] } }, 'en')).toBe('2 sessions')
    expect(squadPrecisionContext({}, 'fr')).toBe('Toutes les périodes')
    expect(squadPrecisionContext({}, 'en')).toBe('All periods')
  })
})
