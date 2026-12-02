/**
 * Tests StepHistoryDepth — l'écran de profondeur de l'historique : un choix par titre, validé avant tout
 * envoi ; « Continuer » crée les profils avec la limite dans la même requête.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { server } from '@/test/setup'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { queryKeys } from '@/lib/query/keys'
import { StepHistoryDepth } from './StepHistoryDepth'

const TITLES = [
  { slug: 'halo_infinite', name: 'Halo Infinite', status: 'active', is_default: true },
  { slug: 'halo_5', name: 'Halo 5', status: 'active', is_default: false },
] as never[]

type Body = Record<string, unknown>

/** Enregistre les corps des créations de profil ; `respond` rend la réponse du serveur. */
function serveCreate(respond: (body: Body) => Response = () => HttpResponse.json({ player: { player_slug: 'gt' }, db_created: true, warnings: [] })) {
  const bodies: Body[] = []
  server.use(
    http.post('/api/v1/setup/players', async ({ request }) => {
      const body = (await request.json()) as Body
      bodies.push(body)
      return respond(body)
    }),
  )
  return bodies
}

function renderStep() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const invalidate = vi.spyOn(client, 'invalidateQueries')
  render(
    <QueryClientProvider client={client}>
      <StepHistoryDepth />
    </QueryClientProvider>,
  )
  return { invalidate }
}

const ALL = /Tout l.historique/
const LAST = /Les … derniers matchs/

/** Le bloc d'un titre (son champ de profondeur). */
function fieldOf(slug: string) {
  return screen.getByTestId(`${slug}-limit-field`)
}

describe('StepHistoryDepth', () => {
  beforeEach(() => {
    useSetupFlowStore.getState().reset()
    useSetupFlowStore.setState({
      historyDepthOpen: true,
      profileDraft: { gamertag: 'GT', checked: {}, maxMatches: {} },
      selectedTitleSlugs: ['halo_infinite'],
      maxMatchesByTitle: { halo_infinite: 300 },
    })
    useAppShellStore.setState({ locale: 'fr', availableTitles: TITLES, linkedHaloIdentity: null })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    useSetupFlowStore.getState().reset()
    useAppShellStore.setState({ availableTitles: [], linkedHaloIdentity: null })
  })

  it('montre un choix de profondeur par titre choisi, « tout l’historique » par défaut', () => {
    useSetupFlowStore.setState({
      selectedTitleSlugs: ['halo_infinite', 'halo_5'],
      maxMatchesByTitle: { halo_infinite: 300, halo_5: 100 },
    })
    renderStep()
    expect(screen.getByRole('heading', { name: 'Profondeur de l’historique' })).toBeInTheDocument()
    expect(screen.getByText('Halo Infinite')).toBeInTheDocument()
    expect(screen.getByText('Halo 5')).toBeInTheDocument()
    for (const slug of ['halo_infinite', 'halo_5']) {
      expect(fieldOf(slug).querySelector<HTMLInputElement>('input[value="all"]')).toBeChecked()
    }
  })

  it('refuse une saisie invalide sans rien envoyer et dit ce qui manque', async () => {
    const bodies = serveCreate()
    renderStep()

    fireEvent.click(screen.getByLabelText(LAST))
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    expect(await screen.findByText('Le nombre de matchs doit être un entier de 1 à 50 000.')).toBeInTheDocument()
    expect(bodies).toEqual([])
    expect(useSetupFlowStore.getState().personalisationPending).toBe(false)
  })

  it('met la limite choisie dans la requête de création du profil', async () => {
    const bodies = serveCreate()
    renderStep()

    fireEvent.click(screen.getByLabelText(LAST))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '50' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    await waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).toMatchObject({
      gamertag: 'GT',
      title_slug: 'halo_infinite',
      initial_max_matches: 300,
      history_limit: { kind: 'last', matches: 50 },
    })
  })

  it('envoie toujours la limite, « tout l’historique » compris (le serveur la valide et la range)', async () => {
    const bodies = serveCreate()
    renderStep()

    fireEvent.click(screen.getByLabelText(ALL))
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    await waitFor(() => expect(bodies).toHaveLength(1))
    expect(bodies[0]).toMatchObject({ history_limit: { kind: 'all' } })
  })

  it('crée un profil par titre, chacun avec sa propre limite, l’un après l’autre', async () => {
    useSetupFlowStore.setState({
      selectedTitleSlugs: ['halo_infinite', 'halo_5'],
      maxMatchesByTitle: { halo_infinite: 300, halo_5: 100 },
    })
    const bodies = serveCreate()
    renderStep()

    fireEvent.click(fieldOf('halo_5').querySelector<HTMLInputElement>('input[value="since"]')!)
    fireEvent.change(screen.getByLabelText('Date de début'), { target: { value: '2024-01-15' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    await waitFor(() => expect(bodies).toHaveLength(2))
    expect(bodies[0]).toMatchObject({ title_slug: 'halo_infinite', history_limit: { kind: 'all' } })
    expect(bodies[1]).toMatchObject({ title_slug: 'halo_5', history_limit: { kind: 'since', since: '2024-01-15' } })
  })

  it('une fois tout créé, pose « Personnalisation » puis relit le bootstrap une seule fois', async () => {
    serveCreate()
    const { invalidate } = renderStep()

    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    await waitFor(() => expect(useSetupFlowStore.getState().personalisationPending).toBe(true))
    expect(useSetupFlowStore.getState().historyDepthOpen).toBe(false)
    const bootstrapCalls = invalidate.mock.calls.filter(
      ([filters]) => JSON.stringify(filters?.queryKey) === JSON.stringify(queryKeys.bootstrap),
    )
    expect(bootstrapCalls).toHaveLength(1)
  })

  it('dit l’échec de la création sans quitter l’écran, et laisse réessayer', async () => {
    let failing = true
    const bodies = serveCreate(() =>
      failing
        ? HttpResponse.json({ code: 'create_failed', message: 'Le profil n’a pas pu être créé.', retryable: true }, { status: 500 })
        : HttpResponse.json({ player: { player_slug: 'gt' }, db_created: true, warnings: [] }),
    )
    renderStep()

    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    expect(await screen.findByText('Le profil n’a pas pu être créé.')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Profondeur de l’historique' })).toBeInTheDocument()
    expect(useSetupFlowStore.getState().personalisationPending).toBe(false)
    expect(useSetupFlowStore.getState().historyDepthOpen).toBe(true)

    failing = false
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))
    await waitFor(() => expect(useSetupFlowStore.getState().personalisationPending).toBe(true))
    expect(bodies).toHaveLength(2)
  })

  it('nouvel essai après un échec partiel, limite repassée à « tout l’historique » : la limite est renvoyée', async () => {
    useSetupFlowStore.setState({
      selectedTitleSlugs: ['halo_infinite', 'halo_5'],
      maxMatchesByTitle: { halo_infinite: 300, halo_5: 100 },
    })
    let failHalo5 = true
    const bodies = serveCreate((body) =>
      failHalo5 && body.title_slug === 'halo_5'
        ? HttpResponse.json({ code: 'create_failed', message: 'Le profil n’a pas pu être créé.', retryable: true }, { status: 500 })
        : HttpResponse.json({ player: { player_slug: 'gt' }, db_created: true, warnings: [] }),
    )
    renderStep()

    // Premier essai : Halo Infinite limité aux 50 derniers matchs, créé ; Halo 5 échoue.
    fireEvent.click(fieldOf('halo_infinite').querySelector<HTMLInputElement>('input[value="last"]')!)
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '50' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))
    expect(await screen.findByText('Le profil n’a pas pu être créé.')).toBeInTheDocument()
    expect(bodies[0]).toMatchObject({ title_slug: 'halo_infinite', history_limit: { kind: 'last', matches: 50 } })

    // Nouvel essai : la limite de Halo Infinite redevient « tout l'historique ».
    failHalo5 = false
    fireEvent.click(fieldOf('halo_infinite').querySelector<HTMLInputElement>('input[value="all"]')!)
    fireEvent.click(screen.getByRole('button', { name: 'Continuer' }))

    await waitFor(() => expect(useSetupFlowStore.getState().personalisationPending).toBe(true))
    const retried = bodies.filter((b) => b.title_slug === 'halo_infinite').at(-1)
    expect(retried).toMatchObject({ history_limit: { kind: 'all' } })
  })

  it('« Retour » rouvre l’écran du profil sans rien envoyer et garde les saisies', () => {
    const bodies = serveCreate()
    renderStep()

    fireEvent.click(screen.getByLabelText(LAST))
    fireEvent.change(screen.getByLabelText('Nombre de matchs'), { target: { value: '20' } })
    fireEvent.click(screen.getByRole('button', { name: 'Retour' }))

    const state = useSetupFlowStore.getState()
    expect(state.historyDepthOpen).toBe(false)
    expect(state.historyDrafts.halo_infinite).toMatchObject({ kind: 'last', matches: '20' })
    expect(state.profileDraft.gamertag).toBe('GT')
    expect(bodies).toEqual([])
  })
})
