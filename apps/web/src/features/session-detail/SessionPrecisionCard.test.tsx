/**
 * Tests de rendu — le bloc « Précision » d'une colonne de la page Sessions (plan de l'affichage de la précision,
 * 4.3) : contexte (C22), note des films incomplets (C14), ligne grisée sans infobulle (C12), tri seulement dans la
 * colonne principale et mêmes lignes des deux côtés (C15), Halo 5 sans tête (C20).
 */
import { fireEvent, render, screen, within } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it } from 'vitest'

import { DEFAULT_PRECISION_SORT, type PrecisionSort } from '@/components/precision/precisionBlock.logic'
import { NO_ZONES_BLOCK, ZONED_BLOCK } from '@/components/precision/precisionZones.testutil'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { SessionPrecisionCard } from './SessionPrecisionCard'
import { toggleExpanded } from '@/components/precision/precisionRoles.logic'
import type { SessionPrecisionBinding } from './sessionPrecision.logic'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

const known = (hits: number, heads: number) => ({
  state: 'known',
  head_hits: heads,
  share: heads / hits,
})
const w = (id: string, label: string, shots: number, hits: number, heads = 1): PrecisionLine => ({
  weapon_id: id,
  label,
  shots,
  hits,
  accuracy: hits / shots,
  zones: { state: 'unknown' }, head: known(hits, heads),
})
const block = (weapons: PrecisionLine[], over: Partial<PrecisionBlock> = {}): PrecisionBlock => ({
  total: { label: 'Toutes armes', shots: 600, hits: 240, accuracy: 0.4, zones: { state: 'unknown' }, head: known(240, 30) },
  weapons,
  zones_capable: true,
  detail: 'available',
  match_count: 6,
  ...over,
})

const role = (l: PrecisionLine, weapon_role: string): PrecisionLine => ({ ...l, weapon_role })
const A = block([role(w('br75', 'BR75', 200, 90), 'precision'), role(w('sidekick', 'Sidekick', 100, 50), 'sidearm')])
const B = block([role(w('sidekick', 'Sidekick', 300, 120), 'sidearm'), role(w('mk50', 'MK50', 80, 20), 'precision')])

const START = '2026-12-10T12:00:00Z'
const rowIds = (root: HTMLElement) =>
  [...root.querySelectorAll<HTMLElement>('[data-testid^="precision-row-"]')].map((n) => n.dataset.testid)

function Column({ block: b, binding, compact = false }: { block: PrecisionBlock; binding: SessionPrecisionBinding; compact?: boolean }) {
  return <SessionPrecisionCard block={b} binding={binding} startTime={START} compact={compact} locale="fr" />
}

describe('pleine page', () => {
  function Page() {
    const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
    return <Column block={A} binding={{ sort, onSortChange: setSort, isMain: true }} />
  }

  it('C22 : contexte « session du 10 décembre »', () => {
    render(<Page />)
    expect(screen.getByText('session du 10 décembre')).toBeInTheDocument()
  })

  it('« Toutes armes » puis une ligne par rôle, repliée, avec « 6 matchs · 3 720 tirs » sous le total', () => {
    render(<Page />)
    expect(rowIds(screen.getByTestId('session-precision'))).toEqual(['precision-row-total', 'precision-row-role:precision', 'precision-row-role:sidearm'])
    expect(screen.getByTestId('precision-row-total').textContent).toContain('6 matchs · 600 tirs')
    expect(screen.getByTestId('precision-row-role:precision').textContent).toMatch(/1 arme · 200\s+tirs/)
    expect(screen.getByTestId('precision-toggle-role:precision').getAttribute('aria-expanded')).toBe('false')
  })

  it('le chevron déplie le rôle sur ses armes, en retrait, avec la pastille de classe ; un second clic le replie', () => {
    render(<Page />)
    fireEvent.click(screen.getByTestId('precision-toggle-role:precision'))
    expect(screen.getByTestId('precision-toggle-role:precision').getAttribute('aria-expanded')).toBe('true')
    expect(rowIds(screen.getByTestId('session-precision'))).toEqual(['precision-row-total', 'precision-row-role:precision', 'precision-row-br75', 'precision-row-role:sidearm'])
    expect(screen.getByTestId('precision-row-br75').className).toContain('ps-6')
    fireEvent.click(screen.getByTestId('precision-toggle-role:precision'))
    expect(rowIds(screen.getByTestId('session-precision'))).toHaveLength(3)
  })

  it('le tri de l’en-tête range les rôles', () => {
    render(<Page />)
    fireEvent.click(screen.getByRole('button', { name: /Décroissant, passer en croissant/ }))
    expect(rowIds(screen.getByTestId('session-precision'))).toEqual(['precision-row-total', 'precision-row-role:sidearm', 'precision-row-role:precision'])
  })

  it('C14 : note des films incomplets sous les lignes', () => {
    const b = block(A.weapons ?? [], { incomplete_matches: [{ map_label: 'Streets' }, { map_label: 'Live Fire' }] })
    render(<Column block={b} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} />)
    expect(screen.getByTestId('precision-footnote').textContent).toBe(
      'Streets, Live Fire : film incomplet, compté dans « Toutes armes » seulement.',
    )
  })

  it('C14 : plus de trois matchs, un compte', () => {
    const refs = ['a', 'b', 'c', 'd'].map((m) => ({ match_id: m, map_label: m.toUpperCase() }))
    render(<Column block={block(A.weapons ?? [], { incomplete_matches: refs })} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} />)
    expect(screen.getByTestId('precision-footnote').textContent).toBe(
      '4 matchs au film incomplet, comptés dans « Toutes armes » seulement.',
    )
  })

  it('pas de note quand tous les films sont lus', () => {
    render(<Column block={A} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} />)
    expect(screen.queryByTestId('precision-footnote')).toBeNull()
  })
})

describe('comparaison', () => {
  function Both({ other = B }: { other?: PrecisionBlock }) {
    const [sort, setSort] = useState<PrecisionSort>(DEFAULT_PRECISION_SORT)
    const [expanded, setExpanded] = useState<ReadonlySet<string>>(new Set())
    const onToggleRole = (key: string) => setExpanded((open) => toggleExpanded(open, key))
    return (
      <>
        <div data-testid="left">
          <Column block={A} binding={{ sort, onSortChange: setSort, counterpart: other, isMain: true, expanded, onToggleRole }} compact />
        </div>
        <div data-testid="right">
          <Column block={other} binding={{ sort, counterpart: A, isMain: false, expanded, onToggleRole }} compact />
        </div>
      </>
    )
  }

  it('C15 : les mêmes rôles dans le même ordre des deux côtés, celui de la session principale', () => {
    render(<Both />)
    const left = rowIds(screen.getByTestId('left'))
    const right = rowIds(screen.getByTestId('right'))
    expect(left).toEqual(right)
    // Session principale : précision 200 tirs, arme de poing 100.
    expect(left).toEqual(['precision-row-total', 'precision-row-role:precision', 'precision-row-role:sidearm'])
  })

  it('C15 : la commande de tri n’est que dans la colonne principale, et elle range les deux colonnes', () => {
    render(<Both />)
    expect(within(screen.getByTestId('left')).getByLabelText('Trier par')).toBeInTheDocument()
    expect(within(screen.getByTestId('right')).queryByLabelText('Trier par')).toBeNull()
    expect(screen.getAllByLabelText('Trier par')).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: /Décroissant, passer en croissant/ }))
    const expected = ['precision-row-total', 'precision-row-role:sidearm', 'precision-row-role:precision']
    expect(rowIds(screen.getByTestId('left'))).toEqual(expected)
    expect(rowIds(screen.getByTestId('right'))).toEqual(expected)
  })

  it('déplier un rôle le déplie des deux côtés ; l’arme absente reste à sa place, grisée « non utilisée dans cette session », sans infobulle (C12)', () => {
    render(<Both />)
    fireEvent.click(within(screen.getByTestId('right')).getByTestId('precision-toggle-role:precision'))
    expect(within(screen.getByTestId('left')).getByTestId('precision-toggle-role:precision').getAttribute('aria-expanded')).toBe('true')
    expect(rowIds(screen.getByTestId('left'))).toEqual(rowIds(screen.getByTestId('right')))
    const off = within(screen.getByTestId('left')).getByTestId('precision-row-mk50')
    expect(off.dataset.off).toBe('not_in_session')
    expect(within(off).getByText('non utilisée dans cette session')).toBeInTheDocument()
    expect(off.querySelector('[role="img"]')).toBeNull()
    const offRight = within(screen.getByTestId('right')).getByTestId('precision-row-br75')
    expect(offRight.dataset.off).toBe('not_in_session')
    // Une arme utilisée garde sa barre.
    expect(within(screen.getByTestId('left')).getByTestId('precision-bar-br75')).toBeInTheDocument()
  })

  it('un rôle absent de l’autre session : ligne grisée, non dépliable', () => {
    render(<Both other={block([role(w('mk50', 'MK50', 80, 20), 'precision')])} />)
    const off = within(screen.getByTestId('right')).getByTestId('precision-row-role:sidearm')
    expect(off.dataset.off).toBe('not_in_session')
    expect(within(screen.getByTestId('right')).queryByTestId('precision-toggle-role:sidearm')).toBeNull()
    expect(rowIds(screen.getByTestId('left'))).toEqual(rowIds(screen.getByTestId('right')))
  })

  it('la vue compacte pose la grille de comparaison (7.5em / 8.8em)', () => {
    render(<Both />)
    expect(within(screen.getByTestId('left')).getByTestId('precision-row-total').className).toContain('grid-cols-[minmax(0,7.5em)_minmax(0,1fr)_8.8em]')
  })
})

describe('C20 — Halo 5', () => {
  it('même bloc, sans tête : légende Touché / Manqué, aucune part des têtes', () => {
    const h5 = (l: PrecisionLine): PrecisionLine => ({ ...l, zones: { state: 'unavailable' }, head: { state: 'unavailable' } })
    const b = block([h5(w('br', 'BR', 200, 90))], { zones_capable: false, total: h5(block([]).total) })
    render(<Column block={b} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} />)
    const card = screen.getByTestId('session-precision')
    expect(card.querySelector('[data-segment="head"]')).toBeNull()
    expect(within(card).queryByTestId('precision-caption-br')).toBeNull()
    expect([...card.querySelectorAll('[data-legend-key]')].map((n) => (n as HTMLElement).dataset.legendKey)).toEqual(['hit', 'miss'])
  })
})

describe('anglais', () => {
  it('contexte et note en anglais américain', () => {
    useAppShellStore.setState({ locale: 'en' })
    const b0 = block(A.weapons ?? [], { incomplete_matches: [{ map_label: 'Streets' }] })
    const b = { ...b0, total: { ...b0.total, label: 'All weapons' } }
    render(<SessionPrecisionCard block={b} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} startTime={START} compact={false} locale="en" />)
    expect(screen.getByText('session on December 10')).toBeInTheDocument()
    expect(screen.getByTestId('precision-footnote').textContent).toBe('Streets: incomplete film, counted in “All weapons” only.')
  })
})

describe('Z22 / Z23 — barre décomposée, pas de silhouette', () => {
  const noSilhouette = () => {
    expect(screen.queryByTestId('hit-zones-card')).toBeNull()
    expect(document.querySelectorAll('[aria-pressed]')).toHaveLength(0)
  }

  it.each([false, true])('zones lues (comparaison : %s) : segments par zone dans l’ordre, aucune carte ni sélection', (compact) => {
    render(<Column block={ZONED_BLOCK} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} compact={compact} />)
    fireEvent.click(screen.getByTestId('precision-toggle-role:__other'))
    const kinds = [...screen.getByTestId('precision-bar-br75').querySelectorAll<HTMLElement>('[data-segment]')].map((s) => s.dataset.segment)
    expect(kinds).toEqual(['head', 'chest', 'pelvis', 'arms', 'legs', 'none'])
    noSilhouette()
  })

  it('comparaison : l’ordre commun et les lignes grisées restent', () => {
    const b = block([w('br75', 'BR75', 200, 90)])
    render(<Column block={b} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: false, counterpart: A }} compact />)
    expect(rowIds(screen.getByTestId('session-precision'))).toEqual(['precision-row-total', 'precision-row-role:precision', 'precision-row-role:sidearm', 'precision-row-role:__other'])
    expect(screen.getByTestId('precision-row-role:sidearm').getAttribute('data-off')).not.toBeNull()
    noSilhouette()
  })

  it('titre sans zones : barre bleue, aucune carte', () => {
    render(<Column block={NO_ZONES_BLOCK} binding={{ sort: DEFAULT_PRECISION_SORT, isMain: true }} />)
    expect(document.querySelector('[data-segment="hit"]')).not.toBeNull()
    noSilhouette()
  })
})
