/**
 * Tests composant — le réglage de la profondeur d'historique, sous l'état de l'historique d'un titre
 * (Réglages › Synchronisation) : la limite servie s'affiche, le choix se valide avant l'envoi, le serveur
 * range la limite puis l'état se relit.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { toast } from 'sonner'

import { renderWithProviders } from '@/test/render-utils'
import { testCapabilities } from '@/test/capabilities'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'

import { SyncNowCard } from './SyncNowCard'

vi.mock('sonner', () => ({ toast: { info: vi.fn(), error: vi.fn(), success: vi.fn() } }))

const API = '/api/v1'
const JOUEUR = { player_slug: 'JGtm', gamertag: 'JGtm' } as unknown as ReturnType<typeof useAppShellStore.getState>['currentPlayer']

type Limite = { kind: 'all' | 'since' | 'last'; since?: string; matches?: number }

const titre = (limit: Limite, limitLabel: string, over: Record<string, unknown> = {}) => ({
  title_slug: 'halo_infinite',
  title_name: 'Halo Infinite',
  state: 'complete',
  state_label: 'Complet',
  match_count: 40,
  films_pending: false,
  limit,
  limit_label: limitLabel,
  ...over,
})

let patches: Array<{ url: string; body: unknown }> = []
let etat: ReturnType<typeof titre>

function serveur(opts: { refus?: boolean } = {}) {
  server.use(
    http.get(`${API}/sync/cycle`, () => HttpResponse.json({ running: false })),
    http.get(`${API}/players/JGtm/sync/history`, () => HttpResponse.json({ auto_sync_enabled: true, titles: [etat] })),
    http.patch(`${API}/profiles/JGtm/titles/halo_infinite/history-limit`, async ({ request }) => {
      const body = (await request.json()) as Limite
      patches.push({ url: request.url, body })
      if (opts.refus) {
        return HttpResponse.json({ code: 'history_limit_invalid', message: 'x', retryable: false }, { status: 400 })
      }
      etat = titre(body, body.kind === 'last' ? `Les ${body.matches} derniers matchs` : 'Tout l’historique')
      return HttpResponse.json({ gamertag: 'JGtm', title_slug: 'halo_infinite', limit: body })
    }),
  )
}

describe('Réglage de la profondeur d’historique', () => {
  beforeEach(() => {
    patches = []
    etat = titre({ kind: 'all' }, 'Tout l’historique')
    vi.clearAllMocks()
    useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities({ can_run_sync: true }), currentPlayer: JOUEUR })
  })
  afterEach(() => {
    useAppShellStore.setState({ locale: 'fr', capabilities: null, currentPlayer: null, writablePlayerSlugs: null })
  })

  it('montre la limite servie et le choix en cours, « Enregistrer » inactif tant que rien ne change', async () => {
    etat = titre({ kind: 'last', matches: 200 }, 'Les 200 derniers matchs')
    serveur()
    renderWithProviders(<SyncNowCard />)
    expect(await screen.findByTestId('history-limit')).toHaveTextContent('Les 200 derniers matchs')
    expect(screen.getByRole('radio', { name: 'Les … derniers matchs' })).toBeChecked()
    expect(screen.getByLabelText('Nombre de matchs')).toHaveValue(200)
    expect(screen.getByRole('button', { name: 'Enregistrer' })).toBeDisabled()
  })

  it('range une limite en nombre de matchs, puis relit l’état', async () => {
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))

    await waitFor(() => expect(patches).toHaveLength(1))
    expect(patches[0].body).toEqual({ kind: 'last', matches: 75 })
    expect(patches[0].url).toContain('/profiles/JGtm/titles/halo_infinite/history-limit')
    await waitFor(() => expect(toast.success).toHaveBeenCalledWith('Profondeur de l’historique enregistrée.'))
    await waitFor(() => expect(screen.getByTestId('history-limit')).toHaveTextContent('Les 75 derniers matchs'))
  })

  it('range une limite « depuis le » avec sa date, sans nombre', async () => {
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Depuis le…' }))
    fireEvent.change(screen.getByLabelText('Date de début'), { target: { value: '2026-03-01' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    await waitFor(() => expect(patches).toHaveLength(1))
    expect(patches[0].body).toEqual({ kind: 'since', since: '2026-03-01' })
  })

  it('une saisie invalide n’est pas envoyée : le champ le dit', async () => {
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Depuis le…' }))
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Choisir une date de début.')
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '0' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('entier de 1 à 50 000')
    expect(patches).toHaveLength(0)
  })

  it('une date de début postérieure à aujourd’hui n’est pas envoyée ; le champ est borné à aujourd’hui', async () => {
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Depuis le…' }))
    const champ = screen.getByLabelText('Date de début')
    expect(champ).toHaveAttribute('max', new Date().toISOString().slice(0, 10))
    fireEvent.change(champ, { target: { value: '2999-01-01' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('postérieure à aujourd’hui')
    expect(patches).toHaveLength(0)
  })

  it('revenir à « Tout l’historique » envoie la limite « all »', async () => {
    etat = titre({ kind: 'last', matches: 200 }, 'Les 200 derniers matchs')
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Tout l’historique' }))
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    await waitFor(() => expect(patches).toHaveLength(1))
    expect(patches[0].body).toEqual({ kind: 'all' })
  })

  it('un refus du serveur le dit dans un message, sans changer l’affichage', async () => {
    serveur({ refus: true })
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }))
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('La profondeur de l’historique n’a pas pu être enregistrée.'))
    expect(screen.getByTestId('history-limit')).toHaveTextContent('Tout l’historique')
  })

  it('un profil sur lequel la session ne peut pas écrire : le réglage s’affiche, sans « Enregistrer »', async () => {
    useAppShellStore.setState({ writablePlayerSlugs: ['Autre'] })
    serveur()
    renderWithProviders(<SyncNowCard />)
    await screen.findByTestId('history-limit')
    expect(screen.queryByRole('button', { name: 'Enregistrer' })).toBeNull()
    expect(screen.getByRole('radio', { name: 'Tout l’historique' })).toBeDisabled()
  })

  it('en anglais, les textes sont traduits', async () => {
    useAppShellStore.setState({ locale: 'en' })
    etat = titre({ kind: 'all' }, 'Full history')
    serveur()
    renderWithProviders(<SyncNowCard />)
    expect(await screen.findByTestId('history-limit')).toHaveTextContent('Full history')
    expect(screen.getByRole('radio', { name: 'The last … matches' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Save' })).toBeInTheDocument()
  })
})
