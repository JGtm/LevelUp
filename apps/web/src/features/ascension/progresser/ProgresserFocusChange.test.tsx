/**
 * Fenêtre « Changer de cap » : le profil n'est lu qu'à l'ouverture (même clé que le Profil, donc son cache quand
 * il existe) ; un profil illisible ou sans dimension mesurée donne un message et aucun bouton « Démarrer » ; le
 * refus du serveur se lit dans la langue de l'application.
 */
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'

const mockShellState = { currentTitleSlug: 'halo_infinite', locale: 'fr' as 'fr' | 'en' }
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

const toastError = vi.hoisted(() => vi.fn())
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: toastError, info: vi.fn() } }))

const apiGet = vi.hoisted(() => vi.fn())
const apiPost = vi.hoisted(() => vi.fn())
vi.mock('@/lib/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/client')>()),
  api: { get: apiGet, post: apiPost },
}))

import { queryKeys } from '@/lib/query/keys'
import { DEFAULT_WINDOW } from '../profil/profil_logic'
import { DEFAULT_FOCUS_SCOPE } from './progresser_logic'
import { ProgresserFocusChange } from './ProgresserFocusChange'

const profile = (dimensions: unknown[]) => ({ dimensions })
const shooting = { key: 'shooting', label: 'Tir', measures: null, position: 60 }
const resources = { key: 'resources', label: 'Ressources', measures: null }

function renderChange(open: boolean, client = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
  const view = render(<ProgresserFocusChange playerSlug="demo" hasFocus open={open} onOpenChange={vi.fn()} />, { wrapper })
  return { client, view, wrapper }
}

beforeEach(() => {
  apiGet.mockReset()
  apiPost.mockReset()
  toastError.mockReset()
  mockShellState.locale = 'fr'
})
afterEach(cleanup)

describe('ProgresserFocusChange', () => {
  it('fenêtre fermée : le profil n\'est pas lu', () => {
    apiGet.mockResolvedValue(profile([shooting]))
    renderChange(false)
    expect(apiGet).not.toHaveBeenCalled()
  })

  it('fenêtre fermée : le profil déjà en cache (page Profil) n\'est pas relu à l\'ouverture', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    client.setQueryData(
      queryKeys.ascensionProfile('demo', 'halo_infinite', DEFAULT_WINDOW, DEFAULT_FOCUS_SCOPE, 'fr'),
      profile([shooting]),
    )
    renderChange(true, client)
    expect(await screen.findByRole('button', { name: 'Démarrer' })).toBeInTheDocument()
    expect(apiGet).not.toHaveBeenCalled()
  })

  it('ouverte : lit le profil puis propose les dimensions mesurées seulement', async () => {
    apiGet.mockResolvedValue(profile([shooting, resources]))
    renderChange(true)
    const dialog = await screen.findByRole('alertdialog')
    await waitFor(() => expect(within(dialog).getByRole('button', { name: 'Démarrer' })).toBeInTheDocument())
    expect(apiGet).toHaveBeenCalledTimes(1)
    expect(within(dialog).getByRole('option', { name: 'Tir' })).toBeInTheDocument()
    expect(within(dialog).queryByRole('option', { name: 'Ressources' })).toBeNull()
  })

  it('profil illisible : message clair, aucun bouton Démarrer, la fenêtre se ferme', async () => {
    apiGet.mockRejectedValue({ status: 500, code: 'ascension_profile_error', message: 'x' })
    renderChange(true)
    await waitFor(() => expect(screen.getByTestId('focus-change-notice')).toHaveTextContent('Le profil n\'a pas pu être lu'))
    expect(screen.queryByRole('button', { name: 'Démarrer' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Annuler' })).toBeEnabled()
  })

  it('profil sans dimension mesurée : message clair, aucun bouton Démarrer', async () => {
    apiGet.mockResolvedValue(profile([resources]))
    renderChange(true)
    await waitFor(() =>
      expect(screen.getByTestId('focus-change-notice')).toHaveTextContent('Aucune dimension du profil n\'est encore mesurée'),
    )
    expect(screen.queryByRole('button', { name: 'Démarrer' })).toBeNull()
  })

  it('pendant la lecture : message de lecture, jamais un Démarrer en attente', () => {
    apiGet.mockReturnValue(new Promise(() => {}))
    renderChange(true)
    expect(screen.getByTestId('focus-change-notice')).toHaveTextContent('Lecture des dimensions du profil')
    expect(screen.queryByRole('button', { name: 'Démarrer' })).toBeNull()
  })

  it.each([
    ['fr', 'Cette dimension ne peut pas servir de cap'],
    ['en', 'This dimension cannot be a focus'],
  ] as const)('refus « dimension sans mesure » du serveur : message en %s', async (locale, text) => {
    mockShellState.locale = locale
    apiGet.mockResolvedValue(profile([shooting]))
    apiPost.mockRejectedValue({ status: 409, code: 'dimension_without_measure', message: 'dimension without measure' })
    renderChange(true)
    fireEvent.click(await screen.findByRole('button', { name: locale === 'fr' ? 'Démarrer' : 'Start' }))
    await waitFor(() => expect(toastError).toHaveBeenCalled())
    expect(toastError.mock.calls[0][0]).toContain(text)
  })
})
