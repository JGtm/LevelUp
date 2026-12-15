/**
 * Tests de rendu du bloc « Précision » : pastille de classe d'arme, rangée « classes » de la légende, petit texte
 * tronqué, lignes dépliables et leurs lignes en retrait.
 */
import { fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import type { PrecisionLine } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { PrecisionBlock } from './PrecisionBlock'
import { precisionLineRow, precisionOffRow, type PrecisionRow } from './precisionBlock.logic'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const BR75: PrecisionLine = {
  weapon_id: 'br75',
  label: 'BR75',
  shots: 212,
  hits: 91,
  accuracy: 91 / 212,
  head: { state: 'known', head_hits: 26, share: 26 / 91 },
  zones: { state: 'known', hits: 91, head: 26, chest: 30, pelvis: 5, left_arm: 6, right_arm: 6, left_leg: 5, right_leg: 5, none: 8 },
}
const TOTAL: PrecisionLine = { ...BR75, weapon_id: undefined, label: '', shots: 1840, hits: 758, accuracy: 758 / 1840 }

describe('pastille de classe et lignes dépliables', () => {
  const withClass = (id: string, label: string, weapon_class?: string): PrecisionLine => ({ ...BR75, weapon_id: id, label, weapon_class })

  it('un carré nommé par la classe devant le nom ; rien pour une classe absente, inconnue ou résiduelle', () => {
    const rows = [
      precisionLineRow(withClass('a', 'A', 'shoulder'), 'fr'),
      precisionLineRow(withClass('b', 'B', undefined), 'fr'),
      precisionLineRow(withClass('c', 'C', 'inconnue'), 'fr'),
      precisionLineRow(withClass('d', 'D', 'unattributed'), 'fr'),
    ]
    render(<PrecisionBlock zonesCapable total={precisionLineRow(TOTAL, 'fr', { key: 'total' })} rows={rows} />)
    const swatch = (id: string) => screen.getByTestId(`precision-row-${id}`).querySelector('[data-class-swatch]')
    expect(swatch('a')?.getAttribute('aria-label')).toBe('Arme d\'épaule')
    expect(swatch('a')?.getAttribute('title')).toBe('Arme d\'épaule')
    expect((swatch('a') as HTMLElement).style.backgroundColor).toContain('var(--')
    expect(swatch('b')).toBeNull()
    expect(swatch('c')).toBeNull()
    expect(swatch('d')).toBeNull()
    expect(swatch('total' as never)).toBeNull()
  })

  it('la légende gagne une rangée des classes présentes, dans l’ordre des classes', () => {
    const rows = [precisionLineRow(withClass('a', 'A', 'heavy'), 'fr'), precisionLineRow(withClass('b', 'B', 'shoulder'), 'fr')]
    render(<PrecisionBlock zonesCapable rows={rows} />)
    const legend = screen.getByTestId('precision-class-legend')
    expect(within(legend).getAllByRole('listitem').map((i) => [i.getAttribute('data-class-key'), i.textContent])).toEqual([
      ['shoulder', 'Arme d\'épaule'],
      ['heavy', 'Lourde'],
    ])
  })

  it('aucune classe servie : pas de rangée', () => {
    render(<PrecisionBlock zonesCapable rows={[precisionLineRow(withClass('b', 'B'), 'fr')]} />)
    expect(screen.queryByTestId('precision-class-legend')).toBeNull()
  })

  it('le petit texte se tronque avec le texte complet en title', () => {
    render(<PrecisionBlock zonesCapable rows={[precisionLineRow(BR75, 'fr', { sub: 'Un petit texte très long' })]} />)
    const sub = screen.getByText('Un petit texte très long')
    expect(sub.className).toContain('truncate')
    expect(sub.getAttribute('title')).toBe('Un petit texte très long')
  })

  const group = (expanded: boolean): PrecisionRow => ({
    ...precisionLineRow(BR75, 'fr', { key: 'role:precision', label: 'Précision', sub: '2 armes · 300 tirs' }),
    group: {
      expanded,
      children: [
        precisionLineRow(withClass('br75', 'BR75', 'shoulder'), 'fr', { indent: true }),
        precisionOffRow('mk50', 'MK50', 'not_in_session', '—', true),
      ],
    },
  })

  it('une ligne dépliable : bouton aria-expanded, armes en retrait seulement quand elle est dépliée', () => {
    const toggled: string[] = []
    const { rerender } = render(<PrecisionBlock zonesCapable rows={[group(false)]} onToggleGroup={(k) => toggled.push(k)} />)
    const button = screen.getByTestId('precision-toggle-role:precision')
    expect(button.getAttribute('aria-expanded')).toBe('false')
    expect(screen.queryByTestId('precision-row-br75')).toBeNull()
    fireEvent.click(button)
    expect(toggled).toEqual(['role:precision'])
    rerender(<PrecisionBlock zonesCapable rows={[group(true)]} onToggleGroup={(k) => toggled.push(k)} />)
    expect(screen.getByTestId('precision-toggle-role:precision').getAttribute('aria-expanded')).toBe('true')
    expect(screen.getByTestId('precision-row-br75').className).toContain('ps-6')
    expect(screen.getByTestId('precision-row-mk50').className).toContain('ps-6')
    expect(screen.getByTestId('precision-row-mk50').getAttribute('data-off')).toBe('not_in_session')
  })
})
