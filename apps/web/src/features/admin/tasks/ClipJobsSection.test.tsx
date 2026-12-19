/**
 * La section « Clips » de l'onglet Tâches : présente seulement avec la capacité `can_render_clips`, avec ses compteurs,
 * la place occupée, le réglage du seuil, la file (progression, position, motif de pause) et les derniers terminés ;
 * « Annuler » désigne le clip, et le seuil part en octets.
 */
import type { ReactNode } from 'react'
import { act, cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, to, params, title, className }: { children?: ReactNode; to: string; params?: Record<string, string>; title?: string; className?: string }) => {
    const path = to.replace('/{-$lang}', '').replace(/\$(\w+)/g, (_, name: string) => params?.[name] ?? '')
    return (
      <a href={path} title={title} className={className}>
        {children}
      </a>
    )
  },
}))

import { job, queue, TEST_TITLE } from '@/features/_shared/clips/clips.testutil'
import type { ClipQueueState } from '@/features/_shared/clips/types'
import { API_BASE_URL } from '@/lib/api/client'
import { useAppShellStore } from '@/stores/appShellStore'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'

import { AdminTasksPage } from './AdminTasksPage'

const POSTS: { route: string; body: unknown }[] = []

function fileState(jobs: ReturnType<typeof job>[], over: Partial<ClipQueueState> = {}): ClipQueueState {
  return {
    ...queue(jobs),
    clip_count: 3,
    used_bytes: 4 * 10 ** 9,
    warn_bytes: 10 * 10 ** 9,
    free_bytes: 120 * 10 ** 9,
    ...over,
  }
}

function serve(state: ClipQueueState) {
  server.use(
    http.get(`${API_BASE_URL}/desktop/clips`, () => HttpResponse.json(state)),
    http.post(`${API_BASE_URL}/desktop/clips/:route`, async ({ params, request }) => {
      POSTS.push({ route: String(params.route), body: await request.json() })
      return HttpResponse.json(state)
    }),
  )
}

const JOBS = [
  job({ id: 'r1', match_id: 'aaaaaaaa-1111', moment_id: 'x1', state: 'running', position: 0, progress: 0.4 }),
  job({ id: 'q1', match_id: 'bbbbbbbb-2222', moment_id: 'x2', state: 'queued', position: 2 }),
  job({ id: 'p1', match_id: 'cccccccc-3333', moment_id: 'x3', state: 'paused', position: 3, message: 'La partie est en cours.' }),
  job({ id: 'd1', match_id: 'dddddddd-4444', moment_id: 'x4', state: 'ready', position: 0, finished_at: '2026-12-02T10:30:00Z', size_bytes: 25_000_000 }),
  job({ id: 'f1', match_id: 'eeeeeeee-5555', moment_id: 'x5', state: 'failed', position: 0, message: 'Le rendu a échoué.', finished_at: '2026-12-02T10:20:00Z' }),
  job({ id: 'c1', match_id: 'ffffffff-6666', moment_id: 'x6', state: 'cancelled', position: 0, finished_at: '2026-12-02T10:10:00Z' }),
]

function setCapabilities(clips: boolean, locale: 'fr' | 'en' = 'fr') {
  act(() => {
    useAppShellStore.setState({
      locale,
      currentTitleSlug: TEST_TITLE,
      capabilities: testCapabilities({ ...desktopCapabilities(), can_use_game_install: false, can_render_clips: clips }),
    })
  })
}

beforeEach(() => {
  POSTS.length = 0
  setCapabilities(true)
})

afterEach(() => {
  cleanup()
  act(() => useAppShellStore.setState({ locale: 'fr', capabilities: null }))
})

describe('section « Clips » de l’onglet Tâches', () => {
  it('sans la capacité, l’onglet dit qu’aucune tâche de fond n’est suivie ici', () => {
    setCapabilities(false)
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    expect(screen.getByText('Aucune tâche de fond suivie ici')).toBeInTheDocument()
    expect(screen.queryByText('Clips')).not.toBeInTheDocument()
  })

  it('montre les compteurs, la place occupée face au seuil et l’espace libre', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByTestId('admin-work-clips')).toBeInTheDocument()
    expect(screen.getByText('En file').parentElement).toHaveTextContent('En file 2')
    expect(screen.getAllByText('En cours')[0].parentElement).toHaveTextContent('En cours 1')
    expect(screen.getByText('Prêts').parentElement).toHaveTextContent('Prêts 1')
    expect(screen.getByText('Échecs').parentElement).toHaveTextContent('Échecs 1')
    expect(screen.getByText('Dans la bibliothèque').parentElement).toHaveTextContent('Dans la bibliothèque 3')
    expect(screen.getByText('Place occupée par les clips').parentElement).toHaveTextContent('4 Go / 10 Go')
    expect(screen.getByText('Espace libre').parentElement).toHaveTextContent('120 Go')
  })

  it('dit l’avertissement du serveur quand la place dépasse le seuil', async () => {
    serve(fileState(JOBS, { over_warn: true, warn_message: 'Les clips occupent plus de 10 Go.' }))
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByText('(Les clips occupent plus de 10 Go.)')).toBeInTheDocument()
  })

  it('liste la file : progression du rendu, position, motif de la pause', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    const file = (await screen.findByText('En cours et en attente')).closest('div')!.parentElement!.nextElementSibling as HTMLElement
    const rows = within(file).getAllByRole('row').slice(1)
    expect(rows).toHaveLength(3)
    expect(within(rows[0]).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '40')
    expect(within(rows[1]).getByText('Position 2')).toBeInTheDocument()
    expect(within(rows[2]).getByText('En pause')).toBeInTheDocument()
    expect(within(rows[2]).getByText('La partie est en cours.')).toBeInTheDocument()
  })

  it('liste les terminés : prêt avec sa taille, échec avec sa cause, annulé', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    const done = (await screen.findByText('Derniers terminés')).closest('div')!.parentElement!.nextElementSibling as HTMLElement
    const rows = within(done).getAllByRole('row').slice(1)
    expect(rows).toHaveLength(3)
    expect(within(rows[0]).getByText('Prêt')).toBeInTheDocument()
    expect(within(rows[0]).getByText('25 Mo')).toBeInTheDocument()
    expect(within(rows[1]).getByText('Le rendu a échoué.')).toBeInTheDocument()
    expect(within(rows[2]).getByText('Annulé')).toBeInTheDocument()
    expect(within(done).queryByRole('button')).not.toBeInTheDocument()
  })

  it('chaque match ouvre son rejeu en 3D par le joueur qui a demandé le clip', async () => {
    serve(fileState([JOBS[0]]))
    renderWithProviders(<AdminTasksPage />)
    const link = await screen.findByTitle('Ouvrir le rejeu en 3D')
    expect(link).toHaveAttribute('href', `/t/${TEST_TITLE}/players/joueur/matches/aaaaaaaa-1111/replay`)
  })

  it('nomme le match par sa carte, son mode et sa date, comme la section Rejeu 3D, jamais par son identifiant', async () => {
    serve(
      fileState([
        job({ id: 'n1', match_id: 'aaaaaaaa-1111', state: 'queued', map_name: 'Detachment', mode_name: 'Assassin en équipe', played_at: '2026-12-02T09:00:00Z' }),
      ]),
    )
    renderWithProviders(<AdminTasksPage />)
    const link = await screen.findByTitle('Ouvrir le rejeu en 3D')
    expect(link).toHaveTextContent('Detachment · Assassin en équipe')
    expect(link).toHaveAttribute('href', `/t/${TEST_TITLE}/players/joueur/matches/aaaaaaaa-1111/replay`)
    expect(screen.queryByText(/aaaaaaaa/)).not.toBeInTheDocument()
  })

  it('un clip dont le match n’est pas nommé montre une étiquette neutre, jamais l’identifiant', async () => {
    serve(fileState([job({ id: 'n2', match_id: 'bbbbbbbb-2222', state: 'queued', map_name: '', mode_name: '' })]))
    renderWithProviders(<AdminTasksPage />)
    const link = await screen.findByTitle('Ouvrir le rejeu en 3D')
    expect(link).toHaveTextContent('Match')
    expect(link).not.toHaveTextContent('bbbbbbbb')
  })

  it('écrit le moment sur l’horloge du match, pas sur l’axe du film', async () => {
    serve(fileState([job({ id: 'm1', state: 'queued', start_replay_ms: 381_000, end_replay_ms: 389_000, start_match_ms: 359_000 })]))
    renderWithProviders(<AdminTasksPage />)
    await screen.findByTestId('admin-work-clips')
    expect(screen.getByText('5:59 · 8 s')).toBeInTheDocument()
    expect(screen.queryByText(/6:21/)).not.toBeInTheDocument()
  })

  it('un moment dont le chrono du match n’est pas lu ne montre que sa durée', async () => {
    serve(fileState([job({ id: 'm2', state: 'queued', start_replay_ms: 381_000, end_replay_ms: 389_000 })]))
    renderWithProviders(<AdminTasksPage />)
    await screen.findByTestId('admin-work-clips')
    expect(screen.getByText('- · 8 s')).toBeInTheDocument()
    expect(screen.queryByText(/6:21/)).not.toBeInTheDocument()
  })

  it('deux listes vides en pointillé quand la file est vide', async () => {
    serve(fileState([]))
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByText('Aucun clip en file')).toBeInTheDocument()
    expect(screen.getByText('Aucun clip terminé')).toBeInTheDocument()
  })

  it('« Annuler » désigne le clip, pour le rendu en cours, l’attente et la pause ; jamais pour un terminé', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    await screen.findByTestId('admin-work-clips')
    const buttons = screen.getAllByRole('button', { name: 'Annuler' })
    expect(buttons).toHaveLength(3)
    fireEvent.click(buttons[1])
    await waitFor(() => expect(POSTS).toHaveLength(1))
    expect(POSTS[0]).toEqual({ route: 'cancel', body: { job_id: 'q1' } })
  })

  it('règle le seuil en octets depuis le champ en gigaoctets', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    const field = await screen.findByLabelText("Seuil d'avertissement (Go)")
    expect(field).toHaveValue(10)
    const apply = screen.getByRole('button', { name: 'Régler le seuil' })
    expect(apply).toBeDisabled()
    fireEvent.change(field, { target: { value: '2.5' } })
    expect(apply).toBeEnabled()
    fireEvent.click(apply)
    await waitFor(() => expect(POSTS).toHaveLength(1))
    expect(POSTS[0]).toEqual({ route: 'settings', body: { warn_bytes: 2_500_000_000 } })
  })

  it('« Régler le seuil » n’est actif que si la saisie diffère de ce qui est affiché (seuil arrondi à l’affichage)', async () => {
    // 10 Gio = 10,737 Go : le champ affiche « 10.7 », que la comparaison à la valeur exacte prenait pour un changement.
    serve(fileState(JOBS, { warn_bytes: 10 * 1024 ** 3 }))
    renderWithProviders(<AdminTasksPage />)
    const field = await screen.findByLabelText("Seuil d'avertissement (Go)")
    expect(field).toHaveValue(10.7)
    const apply = screen.getByRole('button', { name: 'Régler le seuil' })
    expect(apply).toBeDisabled()
    fireEvent.change(field, { target: { value: '12' } })
    expect(apply).toBeEnabled()
    fireEvent.change(field, { target: { value: '10.7' } })
    expect(apply).toBeDisabled()
  })

  it('un seuil nul ou illisible ne se règle pas', async () => {
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    const field = await screen.findByLabelText("Seuil d'avertissement (Go)")
    fireEvent.change(field, { target: { value: '0' } })
    expect(screen.getByRole('button', { name: 'Régler le seuil' })).toBeDisabled()
  })

  it('dit que la file est illisible quand la lecture échoue', async () => {
    server.use(http.get(`${API_BASE_URL}/desktop/clips`, () => HttpResponse.json({ message: 'x' }, { status: 500 })))
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByText('La file des clips est illisible pour le moment.', undefined, { timeout: 5000 })).toBeInTheDocument()
  })

  it('parle anglais quand la langue est l’anglais', async () => {
    setCapabilities(true, 'en')
    serve(fileState(JOBS))
    renderWithProviders(<AdminTasksPage />)
    expect(await screen.findByText('Running and waiting')).toBeInTheDocument()
    expect(screen.getByText('Last finished')).toBeInTheDocument()
    expect(screen.getByText('Position 2')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Set the threshold' })).toBeInTheDocument()
  })
})
