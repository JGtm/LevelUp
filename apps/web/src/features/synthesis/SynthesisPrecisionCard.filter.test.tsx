/**
 * Tests de rendu — la Synthèse : pastille de classe et rôle sous chaque arme, rangée de puces par rôle, ligne de tête
 * qui suit le filtre, carte « Zones touchées » qui suit la ligne de tête, sélection qui revient à la tête.
 */
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { blockOf, classedLine } from '@/components/precision/precisionZones.testutil'
import { useAppShellStore } from '@/stores/appShellStore'

import { SynthesisPrecisionCard } from './SynthesisPrecisionCard'

afterEach(() => {
  cleanup()
  useAppShellStore.setState({ locale: 'fr' })
})

const L = classedLine
const BLOCK = blockOf([
  L('ar', 'AR', 'shoulder', 'automatic', 300, 120, 12),
  L('br75', 'BR75', 'shoulder', 'precision', 200, 90, 30),
  L('mk50', 'MK50', 'shoulder', 'precision', 100, 30, 6),
  L('sidekick', 'Sidekick', 'sidearm', 'sidearm', 100, 50, 5),
])

const show = (locale: 'fr' | 'en' = 'fr') => {
  useAppShellStore.setState({ locale })
  return render(<SynthesisPrecisionCard block={BLOCK} period={undefined} locale={locale} />)
}
const chips = () => within(screen.getByRole('group', { name: /rôle|role/i })).getAllByRole('button')
const chip = (name: string) => chips().find((b) => b.textContent === name)!
const rowIds = () =>
  [...document.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => n.dataset.testid)

describe('rangée de puces', () => {
  it('« Tous » (pressée) puis les rôles présents dans l’ordre fixe, aria-pressed sur chaque puce', () => {
    show()
    expect(chips().map((b) => b.textContent)).toEqual(['Tous', 'Précision', 'Automatique', 'Arme de poing'])
    expect(chips()).toHaveLength(4)
    expect(chips()[0].getAttribute('aria-pressed')).toBe('true')
    expect(chips().slice(1).every((b) => b.getAttribute('aria-pressed') === 'false')).toBe(true)
    expect(rowIds()).toEqual(['precision-row-total', 'precision-row-ar', 'precision-row-br75', 'precision-row-mk50', 'precision-row-sidekick'])
  })

  it('anglais : « All »', () => {
    show('en')
    expect(chips()[0].textContent).toBe('All')
  })

  it('sous le nom : le rôle puis les tirs, tronqués proprement avec le texte complet en title', () => {
    show()
    const sub = within(screen.getByTestId('precision-row-br75')).getByText(/200/)
    expect(sub.textContent).toMatch(/ · 200\s+tirs$/)
    expect(sub.className).toContain('truncate')
    expect(sub.getAttribute('title')).toBe(sub.textContent)
  })
})

describe('pastille de classe', () => {
  it('un carré nommé par la classe devant chaque arme, aucun devant « Toutes armes »', () => {
    show()
    const swatch = within(screen.getByTestId('precision-row-br75')).getByRole('img', { name: 'Arme d\'épaule' })
    expect(swatch.getAttribute('data-class-swatch')).toBe('shoulder')
    expect(within(screen.getByTestId('precision-row-total')).queryAllByRole('img').filter((n) => n.hasAttribute('data-class-swatch'))).toHaveLength(0)
  })

  it('la légende gagne une rangée « classes » : celles des lignes affichées, dans l’ordre des classes', () => {
    show()
    const legend = screen.getByTestId('precision-class-legend')
    expect(within(legend).getAllByRole('listitem').map((i) => i.dataset.classKey)).toEqual(['shoulder', 'sidearm'])
    fireEvent.click(chip(chips()[3].textContent!))
    expect(within(screen.getByTestId('precision-class-legend')).getAllByRole('listitem').map((i) => i.dataset.classKey)).toEqual(['sidearm'])
  })
})

describe('filtre par rôle', () => {
  const precisionChip = () => chips()[1]

  it('la ligne de tête devient la somme des armes du rôle, nommée du rôle ; les zones suivent', () => {
    show()
    fireEvent.click(precisionChip())
    expect(precisionChip().getAttribute('aria-pressed')).toBe('true')
    expect(rowIds()).toEqual(['precision-row-total', 'precision-row-br75', 'precision-row-mk50'])
    const total = screen.getByTestId('precision-row-total')
    expect(total.textContent).toContain(precisionChip().textContent!)
    expect(screen.getByTestId('precision-value-total').textContent).toMatch(/^40,0/)
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('120 touches')
  })

  it('la liste « Arme » de la carte nomme son entrée de tête du rôle filtré, « Toutes armes » sans filtre', () => {
    show()
    const first = () => within(screen.getByTestId('hit-zones-card').parentElement!).getAllByRole('option')[0].textContent
    expect(first()).toBe('Toutes armes')
    fireEvent.click(precisionChip())
    expect(first()).toBe(precisionChip().textContent)
    fireEvent.click(chips()[0])
    expect(first()).toBe('Toutes armes')
  })

  it('sans filtre : « Toutes armes » du serveur, inchangée', () => {
    show()
    expect(screen.getByTestId('precision-row-total').textContent).toContain('Toutes armes')
    expect(screen.getByTestId('precision-value-total').textContent).toMatch(/^40,0/)
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('400 touches')
  })

  it('une arme choisie qui sort du filtre : la sélection revient à la ligne de tête', () => {
    show()
    fireEvent.click(screen.getByTestId('precision-row-ar'))
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('120 touches')
    fireEvent.click(chips()[3])
    expect(screen.getByTestId('precision-row-total').getAttribute('data-selected')).toBe('true')
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('50 touches')
    // Revenir à « Tous » ne ressuscite pas l'ancienne sélection.
    fireEvent.click(chips()[0])
    expect(screen.getByTestId('precision-row-total').getAttribute('data-selected')).toBe('true')
  })
})
