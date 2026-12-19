/**
 * Tests de rendu — la Synthèse : une ligne par rôle dépliable sur ses armes (comme la page Sessions), et la carte
 * « Zones touchées » qui suit la ligne choisie, rôle ou arme.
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
  L('mk50', 'MK50', 'shoulder', 'precision', 150, 30, 6),
  L('sidekick', 'Sidekick', 'sidearm', 'sidearm', 100, 50, 5),
])

const show = () => {
  useAppShellStore.setState({ locale: 'fr' })
  return render(<SynthesisPrecisionCard block={BLOCK} period={undefined} locale="fr" />)
}
const rowIds = () =>
  [...document.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => n.dataset.testid!.replace('precision-row-', ''))
const selected = () =>
  [...document.querySelectorAll<HTMLElement>('[data-selected="true"]')].map((n) => n.dataset.testid!.replace('precision-row-', ''))
const toggle = (role: string) => screen.getByTestId(`precision-toggle-role:${role}`)
const context = () => screen.getByTestId('hit-zones-context').textContent
const list = () => screen.getByRole('combobox', { name: 'Arme' }) as HTMLSelectElement

describe('lignes par rôle', () => {
  it('repliées au départ : « Toutes armes » puis un rôle par ligne, aucune puce de filtre', () => {
    show()
    expect(rowIds()).toEqual(['total', 'role:precision', 'role:automatic', 'role:sidearm'])
    expect(toggle('precision').getAttribute('aria-expanded')).toBe('false')
    expect(screen.queryByRole('group', { name: /rôle/i })).toBeNull()
  })

  it('un clic déplie le rôle sur ses armes, avec leur pastille de classe ; un second le replie', () => {
    show()
    fireEvent.click(toggle('precision'))
    expect(rowIds()).toEqual(['total', 'role:precision', 'br75', 'mk50', 'role:automatic', 'role:sidearm'])
    expect(screen.getByTestId('precision-row-br75').querySelector('[data-class-swatch="shoulder"]')).not.toBeNull()
    fireEvent.click(toggle('precision'))
    expect(rowIds()).toEqual(['total', 'role:precision', 'role:automatic', 'role:sidearm'])
  })
})

describe('silhouette liée', () => {
  it('cliquer un rôle le choisit : la carte montre la somme de ses armes', () => {
    show()
    expect(selected()).toEqual(['total'])
    fireEvent.click(toggle('precision'))
    expect(selected()).toEqual(['role:precision'])
    expect(toggle('precision').getAttribute('aria-pressed')).toBe('true')
    expect(context()).toBe('120 touches')
    expect(list().value).toBe('role:precision')
  })

  it('cliquer une arme dépliée la choisit ; replier son rôle rend le choix au rôle', () => {
    show()
    fireEvent.click(toggle('precision'))
    fireEvent.click(screen.getByTestId('precision-row-br75'))
    expect(selected()).toEqual(['br75'])
    expect(context()).toBe('90 touches')
    fireEvent.click(toggle('precision'))
    expect(selected()).toEqual(['role:precision'])
    expect(context()).toBe('120 touches')
  })

  it('la liste range les armes en retrait sous leur rôle ; choisir une arme repliée déplie son rôle', () => {
    show()
    expect([...list().options].map((o) => o.value)).toEqual([
      '', 'role:precision', 'br75', 'mk50', 'role:automatic', 'ar', 'role:sidearm', 'sidekick',
    ])
    expect(list().options[2].text.trim()).toBe('BR75')
    fireEvent.change(list(), { target: { value: 'sidekick' } })
    expect(rowIds()).toContain('sidekick')
    expect(selected()).toEqual(['sidekick'])
    expect(context()).toBe('50 touches')
    fireEvent.change(list(), { target: { value: '' } })
    expect(selected()).toEqual(['total'])
  })

  it('la silhouette est au milieu de la hauteur de sa carte', () => {
    show()
    const center = within(screen.getByTestId('hit-zones-card')).getByTestId('hit-zones-center')
    expect(center.className).toContain('flex-1')
    expect(center.className).toContain('justify-center')
    expect(within(center).getByTestId('hit-zones-figure-box')).toBeInTheDocument()
    expect(within(center).queryByTestId('hit-zones-legend')).toBeNull()
  })
})
