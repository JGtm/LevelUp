/**
 * StepInitialSync — la profondeur d'historique choisie avant la première synchronisation : « Tout
 * l'historique » par défaut (rien à ranger), sinon la limite est rangée dans la fiche du profil, puis la
 * synchronisation démarre ; une saisie invalide ou un refus du serveur n'en lance aucune.
 */
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'

import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'

import { StepInitialSync } from './StepInitialSync'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return { ...actual, Link: ({ children }: { children: ReactNode }) => <a>{children}</a> }
})

let appels: string[] = []

function serveur(opts: { refusLimite?: boolean } = {}) {
  appels = []
  server.use(
    http.patch('*/profiles/test-player/titles/:slug/history-limit', async ({ request, params }) => {
      const body = await request.json()
      appels.push(`limite ${String(params.slug)} ${JSON.stringify(body)}`)
      if (opts.refusLimite) {
        return HttpResponse.json({ code: 'title_profile_not_found', message: 'x', retryable: false }, { status: 404 })
      }
      return HttpResponse.json({ gamertag: 'test-player', title_slug: params.slug, limit: body })
    }),
    http.post('*/sync/initial', () => {
      appels.push('sync')
      return HttpResponse.json({ job_id: 'j-1', job_type: 'initial_sync', status: 'running' }, { status: 202 })
    }),
    http.get('*/jobs/:jobId', () =>
      HttpResponse.json({ job_id: 'j-1', job_type: 'initial_sync', status: 'running', warnings: [] }),
    ),
  )
}

describe('StepInitialSync — profondeur de l’historique', () => {
  beforeEach(() => {
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({ activeSyncJobId: null, locale: 'fr', currentTitleSlug: 'halo_infinite' })
  })
  afterEach(() => {
    useAppShellStore.setState({ currentTitleSlug: 'halo_infinite' })
  })

  it('« Tout l’historique » est choisi par défaut et ne range rien', async () => {
    serveur()
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    expect(screen.getByRole('radio', { name: 'Tout l’historique' })).toBeChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    await waitFor(() => expect(appels).toEqual(['sync']))
  })

  it('une limite choisie est rangée AVANT le lancement de la synchronisation', async () => {
    serveur()
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '120' } })
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    await waitFor(() => expect(appels).toHaveLength(2))
    expect(appels).toEqual(['limite halo_infinite {"kind":"last","matches":120}', 'sync'])
  })

  it('une saisie invalide ne lance rien et le dit', async () => {
    serveur()
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    fireEvent.click(screen.getByRole('radio', { name: 'Depuis le…' }))
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Choisir une date de début.')
    expect(appels).toEqual([])
  })

  it('un refus du serveur sur la limite ne lance pas la synchronisation', async () => {
    serveur({ refusLimite: true })
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '120' } })
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    expect(await screen.findByText('La profondeur de l’historique n’a pas pu être enregistrée.')).toBeInTheDocument()
    expect(appels).toHaveLength(1)
    expect(appels[0]).toContain('limite')
  })

  it('revenir à « Tout » après un lancement refusé range « tout » : la fiche ne garde pas l’ancienne limite', async () => {
    serveur()
    let essais = 0
    server.use(
      http.post('*/sync/initial', () => {
        essais += 1
        appels.push('sync')
        if (essais === 1) return HttpResponse.json({ code: 'db_busy', message: 'x', retryable: true }, { status: 409 })
        return HttpResponse.json({ job_id: 'j-1', job_type: 'initial_sync', status: 'running' }, { status: 202 })
      }),
    )
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    fireEvent.click(screen.getByRole('radio', { name: 'Les … derniers matchs' }))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '120' } })
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    await waitFor(() => expect(appels).toEqual(['limite halo_infinite {"kind":"last","matches":120}', 'sync']))

    fireEvent.click(await screen.findByRole('radio', { name: 'Tout l’historique' }))
    await userEvent.click(screen.getByRole('button', { name: 'Lancer la synchronisation' }))
    await waitFor(() => expect(appels).toHaveLength(4))
    expect(appels.slice(2)).toEqual(['limite halo_infinite {"kind":"all"}', 'sync'])
  })

  it('un titre par jeu suivi : chacun son choix, rangé avant la synchronisation de CE titre', async () => {
    serveur()
    useSetupFlowStore.getState().setSelectedTitles(['halo_infinite', 'halo_5'], {})
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    expect(screen.getAllByRole('radio', { name: 'Tout l’historique' })).toHaveLength(2)
  })

  it('en anglais, le choix est traduit', () => {
    useAppShellStore.setState({ locale: 'en' })
    serveur()
    renderWithProviders(<StepInitialSync playerSlug="test-player" />)
    expect(screen.getByRole('radio', { name: 'Full history' })).toBeChecked()
    expect(screen.getByRole('radio', { name: 'The last … matches' })).toBeInTheDocument()
  })
})
