/**
 * Tests composant — MediaToolbar : bouton « Fichiers introuvables » (masqué à zéro, nombre
 * affiché, clic, libellé FR et EN).
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import { getMediaText } from './i18n'
import { MediaToolbar } from './MediaToolbar'

vi.mock('./queries', () => ({
  useMediaAudioConfig: () => ({ data: { mode: 'auto' as const } }),
  useUpdateMediaAudioConfig: () => ({ mutate: vi.fn(), isPending: false, isError: false, error: null }),
}))

function renderToolbar(missingCount: number, onOpenMissing = vi.fn()) {
  const text = getMediaText(useAppShellStore.getState().locale)
  renderWithProviders(
    <MediaToolbar
      text={text}
      playerSlug="p"
      kindFilter=""
      authorSlugs={[]}
      authors={[]}
      playlistFilter=""
      mapFilter=""
      modeFilter=""
      groupBy=""
      sortKey="date_desc"
      likedOnly={false}
      unassignedOnly={false}
      totalUnassigned={0}
      missingCount={missingCount}
      onOpenMissing={onOpenMissing}
      playlistOptions={[]}
      mapOptions={[]}
      modeOptions={[]}
      onKindChange={vi.fn()}
      onAuthorSlugsChange={vi.fn()}
      onPlaylistChange={vi.fn()}
      onMapChange={vi.fn()}
      onModeChange={vi.fn()}
      onSortChange={vi.fn()}
      onGroupByChange={vi.fn()}
      onLikedOnlyChange={vi.fn()}
      onUnassignedOnlyChange={vi.fn()}
    />,
  )
  return onOpenMissing
}

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr' })
})

describe('MediaToolbar — fichiers introuvables', () => {
  it('bouton masqué quand aucun fichier n’est introuvable', () => {
    renderToolbar(0)
    expect(screen.queryByRole('button', { name: 'Afficher les fichiers introuvables' })).not.toBeInTheDocument()
  })

  it('bouton visible avec le nombre, et un clic ouvre la fenêtre', () => {
    const onOpen = renderToolbar(3)
    const button = screen.getByRole('button', { name: 'Afficher les fichiers introuvables' })
    expect(button).toHaveTextContent('!')
    expect(button).toHaveTextContent('3')
    fireEvent.click(button)
    expect(onOpen).toHaveBeenCalledTimes(1)
  })

  it('libellé en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderToolbar(2)
    expect(screen.getByRole('button', { name: 'Show missing files' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Afficher les fichiers introuvables' })).not.toBeInTheDocument()
  })
})

describe('MediaToolbar — fermeture de la liste des auteurs', () => {
  function ouvre() {
    renderToolbar(0)
    const declencheur = screen.getByRole('button', { name: getMediaText('fr').toolbar.authorsAriaLabel })
    fireEvent.click(declencheur)
    expect(screen.getByRole('listbox')).toBeInTheDocument()
    return declencheur
  }

  it('Échap ferme la liste et rend le focus au bouton', () => {
    const declencheur = ouvre()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(document.activeElement).toBe(declencheur)
  })

  it('un clic hors du sélecteur ferme la liste', () => {
    ouvre()
    fireEvent.mouseDown(document.body)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('un clic dans la liste ne la ferme pas', () => {
    ouvre()
    fireEvent.mouseDown(screen.getByRole('listbox'))
    expect(screen.getByRole('listbox')).toBeInTheDocument()
  })
})

describe('MediaToolbar — la sélection choisie garde son nom', () => {
  const GRAND_COMBAT = '2825d417-93e6-4366-98f9-839a2dc41fe4'

  function props(playlistFilter: string, playlistOptions: { value: string; label: string; count: number }[]) {
    return {
      text: getMediaText('fr'),
      playerSlug: 'p',
      kindFilter: '',
      authorSlugs: [],
      authors: [],
      playlistFilter,
      mapFilter: '',
      modeFilter: '',
      groupBy: '',
      sortKey: 'date_desc',
      likedOnly: false,
      unassignedOnly: false,
      totalUnassigned: 0,
      missingCount: 0,
      onOpenMissing: vi.fn(),
      playlistOptions,
      mapOptions: [],
      modeOptions: [],
      onKindChange: vi.fn(),
      onAuthorSlugsChange: vi.fn(),
      onPlaylistChange: vi.fn(),
      onMapChange: vi.fn(),
      onModeChange: vi.fn(),
      onSortChange: vi.fn(),
      onGroupByChange: vi.fn(),
      onLikedOnlyChange: vi.fn(),
      onUnassignedOnlyChange: vi.fn(),
    }
  }

  it('quand un autre filtre retire la sélection de la liste, le menu écrit son nom et non son identifiant', () => {
    const grand = { value: GRAND_COMBAT, label: 'Grand combat en équipe', count: 4 }
    const { rerender } = renderWithProviders(<MediaToolbar {...props('', [grand])} />)
    const select = screen.getByLabelText(getMediaText('fr').toolbar.playlistAriaLabel) as HTMLSelectElement
    fireEvent.change(select, { target: { value: GRAND_COMBAT } })
    // Un mode est choisi : le serveur ne propose plus cette sélection.
    rerender(<MediaToolbar {...props(GRAND_COMBAT, [])} />)
    const after = screen.getByLabelText(getMediaText('fr').toolbar.playlistAriaLabel) as HTMLSelectElement
    expect(after.options[after.selectedIndex].text).toBe('Grand combat en équipe')
    expect(after.textContent).not.toContain(GRAND_COMBAT)
  })
})
