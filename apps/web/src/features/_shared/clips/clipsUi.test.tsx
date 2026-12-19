/**
 * La barre d'action, les cases, les symboles d'état et les phrases des vues sans génération : montés pour de vrai,
 * la file simulée. Ce que ces tests cadenassent : les trois vues (instance sans la capacité, invité, administrateur),
 * l'envoi des moments cochés (et la sélection qui se vide), la ligne d'état de la file, et la règle de ce qui se coche.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, screen, waitFor } from '@testing-library/react'

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    Link: ({ children, to, ...rest }: { children?: React.ReactNode; to: string } & React.AnchorHTMLAttributes<HTMLAnchorElement>) => (
      <a href={to} {...rest}>
        {children}
      </a>
    ),
  }
})

const get = vi.fn()
const post = vi.fn()
vi.mock('@/lib/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api/client')>()
  return { ...actual, api: { ...actual.api, get: (...a: unknown[]) => get(...a), post: (...a: unknown[]) => post(...a) } }
})

const toast = vi.hoisted(() => ({ success: vi.fn(), warning: vi.fn(), error: vi.fn() }))
vi.mock('sonner', () => ({ toast }))

import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'

import { ClipActionBar } from './ClipActionBar'
import { ClipAvailabilityNotice } from './ClipAvailabilityNotice'
import { ClipPickAllBox, ClipPickBox } from './ClipPickBoxes'
import { useClipSelectionStore, type PickedMoment } from './clipSelectionStore'
import { ClipStateCell } from './ClipStateCell'
import { job, queue, TEST_TITLE } from './clips.testutil'
import { CLIPS_TEXT } from './i18n'

const baseCaps = useAppShellStore.getState().capabilities

function setInstance(opts: { clips: boolean; admin: boolean }) {
  useAppShellStore.setState({
    capabilities: { ...(baseCaps ?? {}), can_render_clips: opts.clips } as never,
    isAdmin: opts.admin,
    currentTitleSlug: TEST_TITLE,
    locale: 'fr',
  })
}

const M1: PickedMoment = { key: 'm1:x1', matchId: 'm1', momentId: 'x1', durationS: 12 }
const M2: PickedMoment = { key: 'm1:x2', matchId: 'm1', momentId: 'x2', durationS: 8 }

beforeEach(() => {
  get.mockReset()
  post.mockReset()
  toast.success.mockReset()
  toast.warning.mockReset()
  toast.error.mockReset()
  useClipSelectionStore.getState().clear()
  get.mockResolvedValue(queue([]))
})

afterEach(() => {
  cleanup()
  act(() => useAppShellStore.setState({ capabilities: baseCaps, isAdmin: false }))
})

describe('ClipStateCell', () => {
  const t = CLIPS_TEXT.fr
  const cases = [
    ['none', undefined, 'Pas de clip'],
    ['queued', job({ state: 'queued', position: 2 }), "Clip en file d'attente : position 2."],
    ['running', job({ state: 'running', progress: 0.5 }), 'Génération du clip : 50 %'],
    ['paused', job({ state: 'paused', message: 'En attente de la fin de la partie.' }), 'En attente de la fin de la partie.'],
    ['failed', job({ state: 'failed' }), 'La génération du clip a échoué.'],
    ['cancelled', job({ state: 'cancelled' }), 'Annulé'],
    ['ready', job({ state: 'ready' }), 'Le clip est prêt.'],
  ] as const

  it.each(cases)('montre l’état « %s » avec son infobulle et son nom accessible', (state, j, label) => {
    renderWithProviders(<ClipStateCell job={j} t={t} />)
    const cell = screen.getByRole('img', { name: label })
    expect(cell).toHaveAttribute('title', label)
    expect(cell).toHaveAttribute('data-clip-state', state)
  })

  it('dessine un tiret sans clip, un anneau pour un rendu en cours, une pellicule pour un clip prêt', () => {
    const { container, rerender } = renderWithProviders(<ClipStateCell job={undefined} t={t} />)
    expect(container.textContent).toBe('-')
    rerender(<ClipStateCell job={job({ state: 'running', progress: 0.25 })} t={t} />)
    expect(container.querySelectorAll('circle')).toHaveLength(2)
    rerender(<ClipStateCell job={job({ state: 'ready' })} t={t} />)
    expect(container.querySelectorAll('rect').length).toBeGreaterThan(0)
  })
})

describe('ClipAvailabilityNotice', () => {
  it('dit que la génération demande le bureau quand l’instance n’offre pas les clips', () => {
    setInstance({ clips: false, admin: true })
    renderWithProviders(<ClipAvailabilityNotice />)
    expect(screen.getByTestId('clip-notice-desktop-only')).toHaveTextContent("demande l'application de bureau")
  })

  it('dit la lecture seule à un invité du bureau, sauf si la section ne la demande pas', () => {
    setInstance({ clips: true, admin: false })
    const { unmount } = renderWithProviders(<ClipAvailabilityNotice />)
    expect(screen.getByTestId('clip-notice-read-only')).toBeInTheDocument()
    unmount()
    renderWithProviders(<ClipAvailabilityNotice includeReadOnly={false} />)
    expect(screen.queryByTestId('clip-notice-read-only')).toBeNull()
  })

  it('ne dit rien à un administrateur du bureau', () => {
    setInstance({ clips: true, admin: true })
    const { container } = renderWithProviders(<ClipAvailabilityNotice />)
    expect(container).toBeEmptyDOMElement()
  })
})

describe('ClipActionBar', () => {
  it('n’existe pas sans la capacité de rendu, et ne lit pas la file', () => {
    setInstance({ clips: false, admin: true })
    const { container } = renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    expect(container).toBeEmptyDOMElement()
    expect(get).not.toHaveBeenCalled()
  })

  it('dit quoi faire quand rien n’est coché, avec le lien vers la file des administrateurs', async () => {
    setInstance({ clips: true, admin: true })
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    expect(await screen.findByText('Cocher des moments pour générer des clips.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Voir la file' })).toHaveAttribute('href', '/admin/tasks')
    expect(screen.queryByRole('button', { name: 'Générer les clips' })).toBeNull()
  })

  it('compte les moments cochés et leur durée, se vide par « Tout décocher »', async () => {
    setInstance({ clips: true, admin: true })
    useClipSelectionStore.getState().setMany([M1, M2], true)
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    expect(await screen.findByText(/moments cochés/)).toHaveTextContent('2 moments cochés · environ 20 s de vidéo')
    fireEvent.click(screen.getByRole('button', { name: 'Tout décocher' }))
    expect(useClipSelectionStore.getState().picked).toEqual({})
  })

  it('envoie les moments cochés, vide la sélection et dit le résultat', async () => {
    setInstance({ clips: true, admin: true })
    useClipSelectionStore.getState().setMany([M1, M2], true)
    post.mockResolvedValue({
      items: [
        { match_id: 'm1', moment_id: 'x1', created: true, job: job() },
        { match_id: 'm1', moment_id: 'x2', created: false },
      ],
    })
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Générer les clips' }))
    await waitFor(() => expect(post).toHaveBeenCalledTimes(1))
    expect(post).toHaveBeenCalledWith('/players/joueur/clips', {
      items: [
        { match_id: 'm1', moment_id: 'x1' },
        { match_id: 'm1', moment_id: 'x2' },
      ],
    })
    await waitFor(() => expect(toast.success).toHaveBeenCalledWith('1 clip mis en file, 1 déjà demandé.'))
    expect(useClipSelectionStore.getState().picked).toEqual({})
  })

  it('dit les moments refusés, et garde la sélection quand la demande échoue', async () => {
    setInstance({ clips: true, admin: true })
    useClipSelectionStore.getState().setMany([M1], true)
    post.mockResolvedValueOnce({ items: [{ match_id: 'm1', moment_id: 'x1', created: false, error: 'moment_not_found' }] })
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Générer les clips' }))
    await waitFor(() => expect(toast.warning).toHaveBeenCalledWith(expect.stringContaining('1 moment refusé')))

    useClipSelectionStore.getState().setMany([M2], true)
    post.mockRejectedValueOnce({ code: 'clips_error', message: 'file indisponible', retryable: true, status: 503 })
    fireEvent.click(await screen.findByRole('button', { name: 'Générer les clips' }))
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith("La demande de clips n'a pas abouti. file indisponible"))
    expect(useClipSelectionStore.getState().picked[M2.key]).toBeDefined()
  })

  it('ne compte pas un moment dont le clip est déjà en file, et restreint à un match sur sa section', async () => {
    setInstance({ clips: true, admin: true })
    get.mockResolvedValue(queue([job({ state: 'queued', match_id: 'm1', moment_id: 'x1' })]))
    const autre: PickedMoment = { key: 'm9:y', matchId: 'm9', momentId: 'y', durationS: 30 }
    useClipSelectionStore.getState().setMany([M1, M2, autre], true)
    renderWithProviders(<ClipActionBar playerSlug="joueur" scopeMatchId="m1" />)
    expect(await screen.findByText(/moment coché/)).toHaveTextContent('1 moment coché · environ 8 s de vidéo')
  })

  it('dit l’état de la file : rendu en cours et son pourcentage, clips en attente, motif de pause', async () => {
    setInstance({ clips: true, admin: true })
    get.mockResolvedValue(
      queue(
        [job({ state: 'running', progress: 0.38 }), job({ id: 'b', moment_id: 'x2', state: 'paused' })],
        { reason: 'game', message: 'Partie en cours.' },
      ),
    )
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    const line = await screen.findByTestId('clip-queue-line')
    expect(line).toHaveTextContent('Rendu en cours : 38 % · 1 en attente · Partie en cours.')
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '38')
  })

  it('montre à un invité l’état de la file et « Lecture seule », sans case ni génération', async () => {
    setInstance({ clips: true, admin: false })
    useClipSelectionStore.getState().setMany([M1], true)
    get.mockResolvedValue(queue([job({ state: 'running', progress: 0.1 })]))
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    expect(await screen.findByTestId('clip-queue-line')).toBeInTheDocument()
    expect(screen.getByText('Lecture seule')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Générer les clips' })).toBeNull()
    expect(screen.queryByRole('link', { name: 'Voir la file' })).toBeNull()
  })

  it('dit le disque trop plein dans Médias, même file au repos, aux administrateurs comme aux invités', async () => {
    for (const admin of [true, false]) {
      cleanup()
      setInstance({ clips: true, admin })
      get.mockResolvedValue({ ...queue([]), over_warn: true, warn_message: 'Les clips occupent 12 Go, au-delà des 10 Go prévus.' })
      renderWithProviders(<ClipActionBar playerSlug="joueur" />)
      expect(await screen.findByTestId('clip-disk-warning')).toHaveTextContent('Les clips occupent 12 Go, au-delà des 10 Go prévus.')
    }
  })

  it('ne dit rien du disque sous le seuil', async () => {
    setInstance({ clips: true, admin: true })
    get.mockResolvedValue({ ...queue([job({ state: 'running', progress: 0.1 })]), over_warn: false, warn_message: 'ignoré' })
    renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    await screen.findByTestId('clip-queue-line')
    expect(screen.queryByTestId('clip-disk-warning')).toBeNull()
  })

  it('ne montre rien à un invité quand la file est au repos', async () => {
    setInstance({ clips: true, admin: false })
    const { container } = renderWithProviders(<ClipActionBar playerSlug="joueur" />)
    await waitFor(() => expect(get).toHaveBeenCalled())
    expect(container).toBeEmptyDOMElement()
  })
})

/** Une page de cases, montée comme le font les tableaux. */
function Boxes({ moments }: { moments: PickedMoment[] }) {
  return (
    <div>
      <ClipPickAllBox moments={moments} />
      {moments.map((m) => (
        <ClipPickBox key={m.key} moment={m} name={m.momentId} />
      ))}
    </div>
  )
}

describe('les cases à cocher', () => {
  it('cochent un moment, et « tout cocher » prend la page ; elle est partielle quand certains le sont', async () => {
    setInstance({ clips: true, admin: true })
    renderWithProviders(<Boxes moments={[M1, M2]} />)
    const all = await screen.findByRole('checkbox', { name: 'Cocher les moments de la page' })
    fireEvent.click(screen.getByRole('checkbox', { name: 'Retenir pour un clip : x1' }))
    expect(useClipSelectionStore.getState().picked[M1.key]).toBeDefined()
    expect((all as HTMLInputElement).indeterminate).toBe(true)
    fireEvent.click(all)
    expect(Object.keys(useClipSelectionStore.getState().picked).sort()).toEqual([M1.key, M2.key])
    expect((all as HTMLInputElement).checked).toBe(true)
    fireEvent.click(all)
    expect(useClipSelectionStore.getState().picked).toEqual({})
  })

  it('n’offrent pas de case à un moment dont le clip est en file, mais en offrent une après un échec', async () => {
    setInstance({ clips: true, admin: true })
    get.mockResolvedValue(
      queue([job({ state: 'queued', moment_id: 'x1' }), job({ id: 'b', state: 'failed', moment_id: 'x2' })]),
    )
    renderWithProviders(<Boxes moments={[M1, M2]} />)
    await waitFor(() => expect(screen.queryByRole('checkbox', { name: 'Retenir pour un clip : x1' })).toBeNull())
    expect(screen.getByRole('checkbox', { name: 'Retenir pour un clip : x2' })).toBeInTheDocument()
  })
})
