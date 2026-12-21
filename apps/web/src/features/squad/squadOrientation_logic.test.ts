import { describe, it, expect } from 'vitest'
import type { SquadOrientation } from '@/lib/api/types'
import { buildOrientationView, type OrientationTexts } from './squadOrientation_logic'

const texts: OrientationTexts = {
  work: 'À travailler',
  strong: 'Point fort',
  squadTip: ({ label, value }) => `${label} ${value}`,
  memberTip: ({ player, value }) => `${player} ${value}`,
  notRankedTip: ({ label }) => `${label} n/a`,
}
const fmt = (v: number) => String(Math.round(v))
const inkOf = (gamertag: string) => `ink-${gamertag}`

const orientation = (over: Partial<SquadOrientation> = {}): SquadOrientation => ({
  axis: 'survival',
  strongest: 'shooting',
  dimensions: [
    {
      key: 'shooting',
      label: 'Tir',
      value: 70.4,
      members: [
        { xuid: '1', gamertag: 'A', value: 80 },
        { xuid: '2', gamertag: 'B', value: 60 },
        { xuid: '3', gamertag: 'C', value: null },
      ],
    },
    {
      key: 'survival',
      label: 'Survie',
      value: 30,
      members: [
        { xuid: '1', gamertag: 'A', value: 20 },
        { xuid: '2', gamertag: 'B', value: 40 },
        { xuid: '3', gamertag: 'C', value: null },
      ],
    },
    { key: 'duels', label: 'Duels', value: null, members: [{ xuid: '3', gamertag: 'C', value: null }] },
  ],
  ...over,
})

describe('buildOrientationView', () => {
  it('une ligne par dimension dans l ordre servi, repères des seuls membres mesurés', () => {
    const v = buildOrientationView(orientation(), texts, fmt, inkOf)
    expect(v.rows.map((r) => r.key)).toEqual(['shooting', 'survival', 'duels'])
    expect(v.rows[0].position).toBe(70.4)
    expect(v.rows[0].valueText).toBe('70')
    expect(v.rows[0].markers?.map((m) => [m.key, m.position])).toEqual([['1', 80], ['2', 60]])
    expect(v.rows[0].markers?.[0].tooltip).toBe('A 80')
    expect(v.rows[0].tooltip).toBe('Tir 70 ; A 80 ; B 60')
  })

  it('chaque membre mesuré garde sa couleur de joueur, sur ses points et dans la légende', () => {
    const v = buildOrientationView(orientation(), texts, fmt, inkOf)
    expect(v.rows.slice(0, 2).map((r) => r.markers?.map((m) => m.color))).toEqual([['ink-A', 'ink-B'], ['ink-A', 'ink-B']])
    expect(v.members).toEqual([
      { key: '1', name: 'A', color: 'ink-A' },
      { key: '2', name: 'B', color: 'ink-B' },
    ])
  })

  it('marque par un texte la dimension à travailler et la dimension forte', () => {
    const v = buildOrientationView(orientation(), texts, fmt, inkOf)
    expect(v.rows[0].badge).toBe('Point fort')
    expect(v.rows[1].badge).toBe('À travailler')
    expect(v.rows[2].badge).toBeUndefined()
  })

  it('axe et dimension forte vides : aucune marque', () => {
    const v = buildOrientationView(orientation({ axis: '', strongest: '' }), texts, fmt, inkOf)
    expect(v.rows.every((r) => r.badge === undefined)).toBe(true)
  })

  it('liste sans point le membre sans valeur sur toutes les dimensions', () => {
    const v = buildOrientationView(orientation(), texts, fmt, inkOf)
    expect(v.unmeasured).toEqual(['C'])
    expect(v.measured).toBe(true)
    expect(v.rows[2].position).toBeNull()
    expect(v.rows[2].tooltip).toBe('Duels n/a')
  })

  it('aucune dimension mesurée, ou réponse absente', () => {
    const none = orientation({ dimensions: [{ key: 'shooting', label: 'Tir', value: null, members: [{ xuid: '1', value: null }] }] })
    const v = buildOrientationView(none, texts, fmt, inkOf)
    expect(v.measured).toBe(false)
    expect(v.unmeasured).toEqual(['1'])
    expect(buildOrientationView(undefined, texts, fmt, inkOf)).toEqual({ rows: [], members: [], unmeasured: [], measured: false })
  })
})
