/**
 * « Autres armes » de la carte « Précision par arme » : huit armes d'abord, le reste derrière un bouton replié
 * par défaut, absent à huit armes ou moins, déplié d'office quand l'arme de « Zones touchées » s'y trouve.
 */
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'

import type { TrendsWeaponRow } from '@/lib/api/types'
import { renderWithProviders } from '@/test/render-utils'

import { response } from './tendances.fixture'
import { TendancesWeaponPrecision } from './TendancesWeaponPrecision'
import { weaponRows } from './tendancesWeaponPrecision.fixture'
import { VISIBLE_WEAPON_ROWS } from './tendancesWeaponPrecision.logic'
import { weaponZones } from './tendancesZones.fixture'

vi.mock('echarts-for-react', () => ({
  default: ({ option }: { option: unknown }) => <div data-testid="echarts-stub">{JSON.stringify(option)}</div>,
}))

function rowsOf(n: number): TrendsWeaponRow[] {
  const base = weaponRows()
  return [base[0], ...Array.from({ length: n }, (_, i) => ({ ...base[1], weapon_id: `w${i + 1}`, label: `Arme ${i + 1}` }))]
}

async function labelsOf(testId: string): Promise<string[]> {
  const stub = await within(screen.getByTestId(testId)).findByTestId('echarts-stub')
  return (JSON.parse(stub.textContent ?? '{}') as { yAxis: { data: string[] } }).yAxis.data
}

function dataOf(n: number, zonesWeaponId?: string) {
  const rows = rowsOf(n)
  const weapons = [{ weapon_id: '', label: 'Toutes armes' }, ...rows.slice(1).map((r) => ({ weapon_id: r.weapon_id ?? '', label: r.label }))]
  return response({ weapon_precision: { rows }, weapon_zones: weaponZones({ weapons, selected_weapon_id: zonesWeaponId ?? '' }) })
}

const card = (n: number, zonesWeaponId?: string) => (
  <TendancesWeaponPrecision locale="fr" data={dataOf(n, zonesWeaponId)} view="solo" zonesWeaponId={zonesWeaponId} onZonesWeaponChange={() => {}} />
)

function render(n: number, zonesWeaponId?: string) {
  return renderWithProviders(card(n, zonesWeaponId))
}

describe('« Autres armes »', () => {
  it('replié par défaut : huit armes dans les deux grilles, bouton « Autres armes (N) »', async () => {
    render(11)
    expect(await labelsOf('tendances-weapons-accuracy')).toHaveLength(1 + VISIBLE_WEAPON_ROWS)
    expect(await labelsOf('tendances-weapons-heads')).toHaveLength(1 + VISIBLE_WEAPON_ROWS)
    const button = screen.getByRole('button', { name: 'Autres armes (3)' })
    expect(button).toHaveAttribute('aria-expanded', 'false')
  })

  it('déplier montre les armes restantes dans les deux grilles ; replier les retire', async () => {
    render(11)
    const button = screen.getByRole('button', { name: 'Autres armes (3)' })
    fireEvent.click(button)
    expect(button).toHaveAttribute('aria-expanded', 'true')
    expect(await labelsOf('tendances-weapons-accuracy')).toHaveLength(12)
    expect(await labelsOf('tendances-weapons-heads')).toHaveLength(12)
    fireEvent.click(button)
    expect(button).toHaveAttribute('aria-expanded', 'false')
    expect(await labelsOf('tendances-weapons-accuracy')).toHaveLength(1 + VISIBLE_WEAPON_ROWS)
  })

  it('huit armes ou moins : pas de bouton', async () => {
    render(VISIBLE_WEAPON_ROWS)
    expect(screen.queryByTestId('tendances-weapons-others')).toBeNull()
    expect(await labelsOf('tendances-weapons-accuracy')).toHaveLength(1 + VISIBLE_WEAPON_ROWS)
  })

  it('l arme de « Zones touchées » rangée parmi les autres déplie la liste d elle-même', async () => {
    render(11, 'w10')
    expect(screen.getByRole('button', { name: 'Autres armes (3)' })).toHaveAttribute('aria-expanded', 'true')
    expect(await labelsOf('tendances-weapons-accuracy')).toContain('Arme 10')
  })

  it('chaque changement vers une arme repliée redéplie ; un repli manuel tient tant que l arme ne change pas', () => {
    const { rerender } = render(11, 'w9')
    const button = () => screen.getByRole('button', { name: 'Autres armes (3)' })
    expect(button()).toHaveAttribute('aria-expanded', 'true')
    fireEvent.click(button())
    expect(button()).toHaveAttribute('aria-expanded', 'false')
    rerender(card(11, 'w9'))
    expect(button()).toHaveAttribute('aria-expanded', 'false')
    rerender(card(11, 'w10'))
    expect(button()).toHaveAttribute('aria-expanded', 'true')
  })

  it('une arme parmi les huit premières laisse la liste repliée', async () => {
    render(11, 'w2')
    expect(screen.getByRole('button', { name: 'Autres armes (3)' })).toHaveAttribute('aria-expanded', 'false')
  })

  it('le bouton se lit en anglais', async () => {
    const rows = rowsOf(10)
    renderWithProviders(
      <TendancesWeaponPrecision locale="en" data={response({ weapon_precision: { rows } })} view="solo" />,
    )
    expect(screen.getByRole('button', { name: 'Other weapons (2)' })).toBeInTheDocument()
  })
})
