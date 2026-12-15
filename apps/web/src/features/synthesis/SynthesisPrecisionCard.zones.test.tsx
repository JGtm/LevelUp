/**
 * Tests de rendu — la Synthèse à deux cartes (plan des zones, 4.3) : Z20 (deux cartes liées, liste et clic
 * synchrones, épingle retirée au changement), Z23 (titre sans zones : bloc seul, barre bleue), Z28 (largeur étroite :
 * cartes l'une sous l'autre). Le bloc et la carte sont RÉELS.
 */
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { NO_ZONES_BLOCK, ZONED_BLOCK } from '@/components/precision/precisionZones.testutil'
import type { PrecisionBlock } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { SynthesisPrecisionCard } from './SynthesisPrecisionCard'

afterEach(() => {
  cleanup()
  useAppShellStore.setState({ locale: 'fr' })
})

const show = (block: PrecisionBlock) => {
  useAppShellStore.setState({ locale: 'fr' })
  return render(<SynthesisPrecisionCard block={block} period={undefined} locale="fr" />)
}
const list = () => screen.getByRole('combobox', { name: 'Arme' }) as HTMLSelectElement
const selectedRows = () =>
  [...document.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"][data-selected="true"]')].map((r) => r.dataset.testid)
/** Les armes de `ZONED_BLOCK` n'ont pas de rôle servi : une seule ligne dépliable. */
const openOthers = () => fireEvent.click(screen.getByTestId('precision-toggle-role:__other'))
const context = () => screen.getByTestId('hit-zones-context').textContent

describe('Z20 — deux cartes liées', () => {
  it('le bloc et la carte « Zones touchées » sont côte à côte, « Toutes armes » choisie par défaut', () => {
    show(ZONED_BLOCK)
    const grid = screen.getByTestId('synthesis-precision-grid')
    expect(within(grid).getByTestId('hit-zones-card')).toBeInTheDocument()
    expect(within(grid).getByTestId('precision-row-total')).toBeInTheDocument()
    expect(selectedRows()).toEqual(['precision-row-total'])
    expect(list().value).toBe('')
    expect(context()).toBe('200 touches')
  })

  it('cliquer une ligne du bloc change l’arme de la liste et la silhouette', () => {
    show(ZONED_BLOCK)
    openOthers()
    fireEvent.click(screen.getByTestId('precision-row-needler'))
    expect(selectedRows()).toEqual(['precision-row-needler'])
    expect(list().value).toBe('needler')
    expect(context()).toBe('60 touches')
  })

  it('choisir une arme dans la liste choisit la ligne du bloc ; « Toutes armes » revient au total', () => {
    show(ZONED_BLOCK)
    fireEvent.change(list(), { target: { value: 'br75' } })
    expect(selectedRows()).toEqual(['precision-row-br75'])
    expect(context()).toBe('120 touches')
    fireEvent.change(list(), { target: { value: '' } })
    expect(selectedRows()).toEqual(['precision-row-total'])
    expect(context()).toBe('200 touches')
  })

  it('la liste porte « Toutes armes », le groupe puis ses armes, dans l’ordre du bloc', () => {
    show(ZONED_BLOCK)
    expect([...list().options].map((o) => o.text.trim())).toEqual(['Toutes armes', 'Autres', 'BR75', 'Needler', 'MK50'])
  })

  it('changer d’arme retire la zone épinglée', () => {
    show(ZONED_BLOCK)
    openOthers()
    fireEvent.click(document.querySelector('g[data-zone="head"]')!)
    expect(screen.getByTestId('hit-zones-pinned').textContent).toContain('Tête')
    fireEvent.click(screen.getByTestId('precision-row-needler'))
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('')
  })
})

describe('Z23 — titre sans zones', () => {
  it('pas de carte « Zones touchées », bloc seul sans sélection, barre bleue', () => {
    show(NO_ZONES_BLOCK)
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
    expect(screen.queryByTestId('synthesis-precision-grid')).toBeNull()
    expect(screen.queryByRole('combobox', { name: 'Arme' })).toBeNull()
    expect(document.querySelectorAll('[aria-pressed]')).toHaveLength(0)
    expect(document.querySelector('[data-segment="hit"]')).not.toBeNull()
    expect(document.querySelector('[data-segment="head"]')).toBeNull()
  })
})

describe('Z28 — largeur étroite', () => {
  it('colonnes d’au moins 380 px qui se replient : les cartes passent l’une sous l’autre', () => {
    show(ZONED_BLOCK)
    expect(screen.getByTestId('synthesis-precision-grid').className).toContain('grid-cols-[repeat(auto-fit,minmax(min(100%,380px),1fr))]')
  })
})
