/**
 * Logique du bloc « Précision » d'Escouade : C17 (une ligne par joueur, liste « Arme », deux sortes de
 * lignes grisées) et contexte de l'en-tête (C22).
 */
import { describe, expect, it } from 'vitest'
import type { SquadPrecision } from '@/lib/api/types'
import { getSquadText } from './i18n'
import {
  orderSquadPrecisionPlayers,
  resolveWeaponChoice,
  squadPrecisionContext,
  squadPrecisionHeadCapable,
  squadPrecisionRows,
  squadWeaponOptions,
} from './squadPrecision.logic'

const line = (id: string | undefined, label: string, shots: number, hits: number) => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  head: { state: 'known', head_hits: 5, base_hits: hits, share: 5 / hits, bar_share: 5 / hits },
})
const block = (detail: string, weapons: ReturnType<typeof line>[], headCapable = true) => ({
  total: line(undefined, '', 400, 160),
  weapons,
  head_capable: headCapable,
  detail,
  match_count: 14,
})

const PRECISION: SquadPrecision = {
  weapons: [{ label: 'Toutes armes' }, { weapon_id: 'br75', label: 'BR75' }, { weapon_id: 'sidekick', label: 'Sidekick' }],
  players: [
    { gamertag: 'Zed', match_count: 9, block: block('available', [line('br75', 'BR75', 200, 90)]) },
    { gamertag: 'Main', match_count: 14, block: block('available', [line('br75', 'BR75', 212, 91), line('sidekick', 'Sidekick', 80, 30)]) },
    { gamertag: 'Inc', match_count: 5, block: block('incomplete', []) },
  ],
}

describe('squadWeaponOptions', () => {
  it('« Toutes armes » (identifiant vide) puis les armes', () => {
    expect(squadWeaponOptions(PRECISION)).toEqual([
      { id: '', label: 'Toutes armes' },
      { id: 'br75', label: 'BR75' },
      { id: 'sidekick', label: 'Sidekick' },
    ])
    expect(squadWeaponOptions(null)).toEqual([])
  })
  it('un choix qui a disparu retombe sur « Toutes armes »', () => {
    const options = squadWeaponOptions(PRECISION)
    expect(resolveWeaponChoice(options, 'br75')).toBe('br75')
    expect(resolveWeaponChoice(options, 'plasma')).toBe('')
  })
})

describe('orderSquadPrecisionPlayers (C17)', () => {
  it('joueur principal d\'abord, ordre de l\'escouade, casse ignorée, inconnus à la fin', () => {
    const ordered = orderSquadPrecisionPlayers(PRECISION.players, ['main', 'zed'])
    expect(ordered.map((p) => p.gamertag)).toEqual(['Main', 'Zed', 'Inc'])
  })
})

describe('squadPrecisionRows (C17)', () => {
  it('Toutes armes : une ligne par joueur sur son total, libellé gamertag, « 14 matchs » dessous, aucune ligne totale', () => {
    const rows = squadPrecisionRows(PRECISION, '', ['Main', 'Zed', 'Inc'], 'fr')
    expect(rows.map((r) => r.key)).toEqual(['Main', 'Zed', 'Inc'])
    expect(rows.map((r) => r.label)).toEqual(['Main', 'Zed', 'Inc'])
    expect(rows[0].sub).toBe('14 matchs')
    expect(rows.every((r) => !r.off && r.line?.shots === 400)).toBe(true)
  })
  it('arme choisie : la ligne de l\'arme dans le bloc du joueur', () => {
    const rows = squadPrecisionRows(PRECISION, 'br75', ['Main', 'Zed', 'Inc'], 'fr')
    expect(rows[0].line?.shots).toBe(212)
    expect(rows[1].line?.shots).toBe(200)
  })
  it('joueur sans l\'arme : ligne grisée « arme non utilisée »', () => {
    const rows = squadPrecisionRows(PRECISION, 'sidekick', ['Main', 'Zed', 'Inc'], 'fr')
    expect(rows[1]).toMatchObject({ key: 'Zed', off: 'weapon_unused', sub: '9 matchs' })
  })
  it('joueur sans film complet : ligne grisée « film incomplet »', () => {
    const rows = squadPrecisionRows(PRECISION, 'br75', ['Main', 'Zed', 'Inc'], 'fr')
    expect(rows[2]).toMatchObject({ key: 'Inc', off: 'film_incomplete' })
  })
  it('anglais : « 14 matches »', () => {
    expect(squadPrecisionRows(PRECISION, '', ['Main'], 'en')[0].sub).toBe('14 matches')
  })
})

describe('squadPrecisionHeadCapable (C20)', () => {
  it('Halo Infinite : la part des têtes existe ; Halo 5 : non', () => {
    expect(squadPrecisionHeadCapable(PRECISION)).toBe(true)
    const h5: SquadPrecision = {
      weapons: [{ label: 'Toutes armes' }],
      players: [{ gamertag: 'A', match_count: 3, block: block('available', [], false) }],
    }
    expect(squadPrecisionHeadCapable(h5)).toBe(false)
    expect(squadPrecisionHeadCapable(null)).toBe(false)
  })
})

describe('squadPrecisionContext (C22)', () => {
  const tfr = getSquadText('fr').precision
  const ten = getSquadText('en').precision
  it('période bornée, session, sessions, sans borne', () => {
    const range = { period: { start_date: '2026-11-12', end_date: '2026-12-12' } }
    expect(squadPrecisionContext(range, 'fr', tfr)).toBe('Du 12 nov. 2026 au 12 déc. 2026')
    expect(squadPrecisionContext(range, 'en', ten)).toBe('From Nov 12, 2026 to Dec 12, 2026')
    expect(squadPrecisionContext({ sessions: { picked_sessions: ['Soirée du 10'] } }, 'fr', tfr)).toBe('Session : Soirée du 10')
    expect(squadPrecisionContext({ sessions: { picked_sessions: ['a', 'b'] } }, 'en', ten)).toBe('2 sessions')
    expect(squadPrecisionContext({}, 'fr', tfr)).toBe('Toutes les périodes')
    expect(squadPrecisionContext({}, 'en', ten)).toBe('All periods')
  })
})
