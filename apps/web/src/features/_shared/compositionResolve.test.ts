import { describe, expect, it } from 'vitest'

import { lignesDeLaComposition, resoudreComposition, sessionsProposees } from './compositionResolve'

describe('sessionsProposees', () => {
  const options = [
    { label: 'Solo 1', session_id: 's1', match_count: 4, match_count_filtered: 4, is_squad: false, started_at_utc: 'A', ended_at_utc: 'B' },
    { label: 'Escouade 1', session_id: 's2', match_count: 6, match_count_filtered: 6, is_squad: true, started_at_utc: 'C', ended_at_utc: 'D' },
  ]

  it('sans composition : les sessions SOLO', () => {
    const out = sessionsProposees(options, false)
    expect(out.map((s) => s.label)).toEqual(['Solo 1'])
  })

  it('avec une composition : les sessions d’ESCOUADE', () => {
    const out = sessionsProposees(options, true)
    expect(out.map((s) => s.label)).toEqual(['Escouade 1'])
    // La forme attendue par SessionMultiSelect, pas celle de /filters/resolve.
    expect(out[0].started_at).toBe('C')
    expect(out[0].ended_at).toBe('D')
    expect(out[0].match_count).toBe(6)
  })
})

describe('resoudreComposition', () => {
  const options = [
    { gamertag: 'Ami', xuid: 'xuid(1)', encounter_count: 10 },
    { gamertag: 'SansXuid', encounter_count: 3 },
  ]

  it('traduit les gamertags en xuids, dans l’ordre de la composition', () => {
    expect(resoudreComposition(['Ami'], options)).toEqual({ xuids: ['xuid(1)'], inconnus: [] })
  })

  it('la casse ne compte pas — un gamertag se saisit comme il se prononce', () => {
    expect(resoudreComposition(['ami'], options).xuids).toEqual(['xuid(1)'])
  })

  it('un nom introuvable est SIGNALE, jamais ignore', () => {
    const { xuids, inconnus } = resoudreComposition(['Ami', 'Fantome'], options)
    expect(xuids).toEqual(['xuid(1)'])
    expect(inconnus).toEqual(['Fantome'])
  })

  it('une option SANS xuid ne resout rien : elle ne peut pas filtrer', () => {
    expect(resoudreComposition(['SansXuid'], options).inconnus).toEqual(['SansXuid'])
  })
})

describe('lignesDeLaComposition', () => {
  const annuaire = [
    { gamertag: 'Ami', xuid: 'xuid(1)', encounter_count: 10 },
    { gamertag: 'Autre', xuid: 'xuid(2)', encounter_count: 3 },
  ]

  it('rend les lignes connues dans l’ordre de la composition, casse et espaces tolérés', () => {
    expect(lignesDeLaComposition([' autre', 'AMI'], annuaire).map((l) => l.xuid)).toEqual(['xuid(2)', 'xuid(1)'])
  })

  it('omet un nom que l’annuaire ne connaît pas', () => {
    expect(lignesDeLaComposition(['Ami', 'Fantome'], annuaire).map((l) => l.gamertag)).toEqual(['Ami'])
  })
})
