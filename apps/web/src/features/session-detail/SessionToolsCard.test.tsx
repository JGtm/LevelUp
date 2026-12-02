/**
 * SessionToolsCard.test.tsx — « Outils de destruction » de Sessions (carte B) : tous les outils et
 * leurs comptes, dans la pleine page comme dans chaque moitié de la comparaison.
 */
import { describe, expect, it, vi } from 'vitest'
import { render } from '@testing-library/react'

import type { SquadBarRows } from '@/features/squad/charts/squadWeaponKillsChart'

import { ME_GAMERTAG, session2209 } from './sessionEmprise.fixtures'
import { SESSION_CARD_TEXT } from './sessionEmpriseText'
import { SessionToolsCard } from './SessionToolsCard'

interface Captured {
  data: SquadBarRows | null
  valueLabel?: string
  soloByClass?: boolean
}

const captured: Captured[] = []

vi.mock('@/features/squad/SquadWeaponKillsChart', () => ({
  SquadWeaponKillsChart: (props: Captured) => {
    captured.push(props)
    return null
  },
}))

function monter(): Captured {
  captured.length = 0
  render(
    <SessionToolsCard tools={session2209().entry?.weapon_tools} player={ME_GAMERTAG} locale="fr" texts={SESSION_CARD_TEXT.fr} />,
  )
  return captured[captured.length - 1]
}

describe('SessionToolsCard', () => {
  it('tous les outils, « Non attribué » compris, le compte au bout', () => {
    const p = monter()
    expect(p.data?.rows).toHaveLength(8)
    expect(p.data?.rows.map((r) => r.key)).toContain('unattributed')
    expect(p.valueLabel).toBeUndefined()
  })

  it('barres à la couleur de la classe, sans gamertag (un seul joueur sur la page)', () => {
    expect(monter().soloByClass).toBe(true)
  })
})
