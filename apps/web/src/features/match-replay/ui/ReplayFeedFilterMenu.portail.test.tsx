/**
 * ReplayFeedFilterMenu — LA LISTE SORT DU CADRE : elle est rendue en portail sur `body`, hors du conteneur qui découpe
 * son contenu, en position fixe sous le déclencheur ; cocher une case marche (le geste sur la liste ne la ferme pas
 * avant le clic, et le clic la laisse ouverte), un geste hors de la liste et du déclencheur la ferme.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { FeedCategoryOption } from '../model/feedFilterLogic'
import { ReplayFeedFilterMenu } from './ReplayFeedFilterMenu'

const OPTIONS: readonly FeedCategoryOption[] = [
  { id: 'kills', count: 5, available: true },
  { id: 'objectives', count: 0, available: false },
]
const NOOP_PROPS = {
  options: OPTIONS,
  categories: { kills: true, objectives: false, pickups: true, vehicles: true, medals: true, assists: true, replies: true },
  summary: { kind: 'all' } as const,
  onSetAll: vi.fn(),
  locale: 'fr' as const,
}

function renderMenu(onToggle = vi.fn()) {
  const view = render(
    <div data-testid="cadre" className="overflow-hidden">
      <ReplayFeedFilterMenu {...NOOP_PROPS} onToggle={onToggle} />
    </div>,
  )
  fireEvent.click(screen.getByRole('button', { name: /Catégories du fil/ }))
  return { ...view, onToggle }
}

describe('ReplayFeedFilterMenu — la liste n’est pas coupée par son cadre', () => {
  it('la liste est dans `body`, pas dans le cadre qui découpe, en position fixe', () => {
    renderMenu()
    const liste = screen.getByRole('menu')
    expect(screen.getByTestId('cadre').contains(liste)).toBe(false)
    expect(liste.parentElement).toBe(document.body)
    expect(liste.className).toContain('fixed')
  })

  it('cocher une case de la liste en portail la bascule et laisse le menu ouvert', () => {
    const { onToggle } = renderMenu()
    const entree = screen.getByRole('menuitemcheckbox', { name: /Éliminations/ })
    fireEvent.pointerDown(entree)
    expect(screen.getByRole('menu')).toBeTruthy()
    fireEvent.click(entree)
    expect(onToggle).toHaveBeenCalledWith('kills')
    expect(screen.getByRole('menu')).toBeTruthy()
  })

  it('une case grisée ne bascule rien', () => {
    const { onToggle } = renderMenu()
    fireEvent.click(screen.getByRole('menuitemcheckbox', { name: /Objectifs/ }))
    expect(onToggle).not.toHaveBeenCalled()
  })

  it('un geste hors de la liste et du déclencheur la ferme', () => {
    renderMenu()
    fireEvent.pointerDown(document.body)
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('un geste sur le déclencheur ne la ferme pas avant son clic (il la referme lui-même)', () => {
    renderMenu()
    const declencheur = screen.getByRole('button', { name: /Catégories du fil/ })
    fireEvent.pointerDown(declencheur)
    expect(screen.getByRole('menu')).toBeTruthy()
    fireEvent.click(declencheur)
    expect(screen.queryByRole('menu')).toBeNull()
  })
})
