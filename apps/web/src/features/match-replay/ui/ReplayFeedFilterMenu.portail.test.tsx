/**
 * ReplayFeedFilterMenu — LA LISTE SORT DU CADRE : elle est rendue en portail sur `body`, hors du conteneur qui découpe
 * son contenu, en position fixe sous le déclencheur ; choisir une entrée marche (le geste sur la liste ne la ferme pas
 * avant le clic), un geste hors de la liste et du déclencheur la ferme.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { FeedFilterOption } from '../model/feedFilterLogic'
import { ReplayFeedFilterMenu } from './ReplayFeedFilterMenu'

const OPTIONS: readonly FeedFilterOption[] = [
  { id: 'tout', count: 12 },
  { id: 'kills', count: 5 },
]

function renderMenu(onChange = vi.fn()) {
  const view = render(
    <div data-testid="cadre" className="overflow-hidden">
      <ReplayFeedFilterMenu options={OPTIONS} active="tout" onChange={onChange} locale="fr" />
    </div>,
  )
  fireEvent.click(screen.getByRole('button', { name: /Filtrer le fil/ }))
  return { ...view, onChange }
}

describe('ReplayFeedFilterMenu — la liste n’est pas coupée par son cadre', () => {
  it('la liste est dans `body`, pas dans le cadre qui découpe, en position fixe', () => {
    renderMenu()
    const liste = screen.getByRole('menu')
    expect(screen.getByTestId('cadre').contains(liste)).toBe(false)
    expect(liste.parentElement).toBe(document.body)
    expect(liste.className).toContain('fixed')
  })

  it('choisir une entrée de la liste en portail la choisit et ferme le menu', () => {
    const { onChange } = renderMenu()
    const entree = screen.getByRole('menuitemradio', { name: /Éliminations/ })
    fireEvent.pointerDown(entree)
    expect(screen.getByRole('menu')).toBeTruthy()
    fireEvent.click(entree)
    expect(onChange).toHaveBeenCalledWith('kills')
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('un geste hors de la liste et du déclencheur la ferme', () => {
    renderMenu()
    fireEvent.pointerDown(document.body)
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('un geste sur le déclencheur ne la ferme pas avant son clic (il la referme lui-même)', () => {
    renderMenu()
    const declencheur = screen.getByRole('button', { name: /Filtrer le fil/ })
    fireEvent.pointerDown(declencheur)
    expect(screen.getByRole('menu')).toBeTruthy()
    fireEvent.click(declencheur)
    expect(screen.queryByRole('menu')).toBeNull()
  })
})
