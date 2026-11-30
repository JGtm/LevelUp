/**
 * useMatchNavigation — un seul écouteur de clavier par montage du hook, et les valeurs que la ligne du fil et la
 * barre repliée affichent. Le comportement fin (contexte typé, placeholder, sortie du contexte) est couvert par
 * `MatchHeader.test.tsx` à travers `MatchNavigationBar`.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { renderHook } from '@testing-library/react'
import { useMatchNavigation } from './useMatchNavigation'

const navigateToMatch = vi.fn()
vi.mock('@/lib/match-nav/useNavigateToMatch', () => ({ useNavigateToMatch: () => navigateToMatch }))
vi.mock('@/lib/match-nav/navContext', () => ({ clearNavContext: vi.fn() }))
vi.mock('@/lib/match-nav/useMatchNeighborsResolved', () => ({
  useMatchNeighborsResolved: () => ({
    data: { previous_match_id: 'prev', next_match_id: null, current_index: 11, total_matches: 48 },
    isPending: false,
    source: 'api',
  }),
}))

afterEach(() => {
  vi.restoreAllMocks()
  navigateToMatch.mockClear()
})

describe('useMatchNavigation', () => {
  it('un seul écouteur de clavier par montage, retiré au démontage', () => {
    const add = vi.spyOn(window, 'addEventListener')
    const remove = vi.spyOn(window, 'removeEventListener')
    const { unmount } = renderHook(() => useMatchNavigation('MonGT', 'm1', 'fr'))
    expect(add.mock.calls.filter(([type]) => type === 'keydown')).toHaveLength(1)
    unmount()
    expect(remove.mock.calls.filter(([type]) => type === 'keydown')).toHaveLength(1)
  })

  it('rend le compteur, le compteur court et les pas possibles', () => {
    const { result } = renderHook(() => useMatchNavigation('MonGT', 'm1', 'fr'))
    expect(result.current?.counter).toBe('Match 12/48')
    expect(result.current?.shortCounter).toBe('12/48')
    expect(result.current?.canPrevious).toBe(true)
    expect(result.current?.canNext).toBe(false)
    expect(result.current?.showExit).toBe(false)
  })

  it('la flèche gauche va au match précédent, la droite ne va nulle part sans voisin', () => {
    renderHook(() => useMatchNavigation('MonGT', 'm1', 'fr'))
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft' }))
    expect(navigateToMatch).toHaveBeenCalledWith('prev', undefined)
    navigateToMatch.mockClear()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight' }))
    expect(navigateToMatch).not.toHaveBeenCalled()
  })
})
