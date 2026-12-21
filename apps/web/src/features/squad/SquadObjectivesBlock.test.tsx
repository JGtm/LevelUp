/**
 * SquadObjectivesBlock.test.tsx — bloc « Objectifs d'escouade » : objectif en cours (progression par membre,
 * abandon), propositions avec « Lancer », lecture seule, enregistrement d'une composition.
 * Les hooks squad sont mockés : on teste le rendu et la logique du composant.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { useAppShellStore } from '@/stores/appShellStore'
import * as squadContextModule from './SquadContext'
import type { TeammateRow } from '@/lib/api/types'
import { SquadObjectivesBlock } from './SquadObjectivesBlock'

const H = vi.hoisted(() => {
  const matchedSquad = {
    squad: { id: 'sq1', name: 'Trio', created_by: 'alice', created_at: '2026-07-01T00:00:00Z' },
    members: [
      { squad_id: 'sq1', xuid: 'xA', user_id: 'alice', gamertag: 'Alice', joined_at: '2026-07-01T00:00:00Z' },
      { squad_id: 'sq1', xuid: 'xB', gamertag: 'Bob', joined_at: '2026-07-01T00:00:00Z' },
    ],
  }
  const challenge = {
    id: 'sc1',
    squad_id: 'sq1',
    template_id: 'halo_infinite.daily.headshots_session',
    title_slug: 'halo_infinite',
    mode: 'collective',
    eval_type: 'cumulative',
    window_type: 'session',
    target_per_member: 7,
    created_by: 'alice',
    created_at: '2026-07-02T00:00:00Z',
    label: 'Briseur de couronnes',
    expired: false,
    points: 150,
    participants: [] as { user_id: string }[],
    members: [
      { gamertag: 'Alice', value: 9, target: 7, reached: true },
      { gamertag: 'Bob', value: 4, target: 7, reached: false },
    ] as { gamertag: string; value: number; target: number; reached: boolean; enrolled?: boolean }[],
  }
  const proposal = {
    template_id: 'halo_infinite.weekly.assists',
    label: '25 assistances chacun',
    why: "4,1 assistances par joueur et par match, contre 5,6 en face.",
    points: 150,
    reach: { hits: 12, of: 20, unit: 'match' as const },
    eval_type: 'cumulative',
    window_type: 'last_n_matches',
    window_value: '10',
    target_per_member: 25,
  }
  return {
    matchedSquad,
    challenge,
    proposal,
    state: {
      challenges: [challenge] as unknown[],
      proposals: [] as unknown[],
      squads: [matchedSquad] as unknown[],
      canWrite: true,
      challengesQuery: {} as Record<string, unknown>,
      orientationQuery: {} as Record<string, unknown>,
    },
    create: vi.fn(),
    join: vi.fn(),
    abandon: vi.fn(),
    createSquad: vi.fn(),
    refetch: vi.fn(),
  }
})

vi.mock('@/features/prestige/hooks/useSquads', () => ({
  useMySquads: () => ({ data: { squads: H.state.squads, count: H.state.squads.length } }),
  useSquadChallenges: () => ({ data: { squad_challenges: H.state.challenges, proposals: H.state.proposals, count: H.state.challenges.length }, refetch: H.refetch, ...H.state.challengesQuery }),
  useCreateSquad: () => ({ mutate: H.createSquad, isPending: false }),
  useCreateSquadChallenge: () => ({ mutate: H.create, isPending: false }),
  useAbandonSquadChallenge: () => ({ mutate: H.abandon, isPending: false }),
  useJoinSquadChallenge: () => ({ mutate: H.join, isPending: false }),
  useSquadOrientation: () => ({ ...H.state.orientationQuery, refetch: H.refetch, data: { axis: 'survival', strongest: 'shooting', dimensions: [{ key: 'shooting', label: 'Tir', value: 70, members: [{ xuid: 'x1', gamertag: 'Alice', value: 70 }] }, { key: 'survival', label: 'Survie', value: 30, members: [{ xuid: 'x1', gamertag: 'Alice', value: 30 }] }] } }),
}))
vi.mock('@/lib/players/playerWriteAccess', () => ({ useCanWritePlayer: () => H.state.canWrite }))

const ROW = (gamertag: string, xuid: string): TeammateRow => ({
  gamertag,
  xuid,
  encounter_count: 5,
  last_seen_at: undefined,
  with_kpis: { match_count: 5, wins: 3, kd_ratio: 1.5, win_rate: 0.6, accuracy: 0.45, kills_per_game: 12, assists_per_game: 4 },
  without_kpis: undefined,
})

function mockContext(selectedRows: TeammateRow[]) {
  vi.spyOn(squadContextModule, 'useSquadContext').mockReturnValue({
    selectedRows,
    confirmedGamertags: selectedRows.map((r) => r.gamertag),
    pageData: null,
    playerSlug: 'alice',
    // XUID absolu du viewer (alice = xA) : le roster de matchedSquad hors xA = {xB} apparie la sélection {Bob}.
    currentPlayerXuid: 'xA',
  })
}

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr', currentTitleSlug: 'halo_infinite' })
  H.challenge.members = [
    { gamertag: 'Alice', value: 9, target: 7, reached: true },
    { gamertag: 'Bob', value: 4, target: 7, reached: false },
  ]
  H.state.challenges = [H.challenge]
  H.state.proposals = []
  H.state.squads = [H.matchedSquad]
  H.state.canWrite = true
  H.state.challengesQuery = {}
  H.state.orientationQuery = {}
  H.refetch.mockReset()
  H.create.mockReset()
  H.abandon.mockReset()
  H.join.mockReset()
  H.createSquad.mockReset()
  mockContext([ROW('Bob', 'xB')])
})

describe('SquadObjectivesBlock : objectif en cours', () => {
  it('affiche le libellé, le résumé, les points et la progression de chaque membre', () => {
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('Briseur de couronnes')).toBeInTheDocument()
    expect(screen.queryByText(/headshots_session/)).not.toBeInTheDocument()
    expect(screen.getByText('1 sur 2 à la cible')).toBeInTheDocument()
    expect(screen.getByText(/\+150 points chacun/)).toBeInTheDocument()
    expect(screen.getByText('Escouade « Trio »')).toBeInTheDocument()
    expect(screen.getByTestId('squad-orientation')).toHaveTextContent('À travailler')
    expect(screen.getByTestId('squad-orientation')).toHaveTextContent('Point fort')
    expect(within(screen.getByTestId('squad-objective-sc1')).getByText('Alice')).toBeInTheDocument()
    expect(screen.getByText('9 / 7')).toBeInTheDocument()
    expect(screen.getByText('4 / 7')).toBeInTheDocument()
    const bars = screen.getAllByRole('progressbar')
    expect(bars).toHaveLength(2)
    expect(bars[0]).toHaveAttribute('aria-valuenow', '100')
  })

  it('un membre non inscrit est atténué, « Non inscrit », sans barre et hors du compte « N sur M »', () => {
    H.challenge.members = [
      { gamertag: 'Alice', value: 9, target: 7, reached: true, enrolled: true },
      { gamertag: 'Cara', value: 2, target: 7, reached: false, enrolled: true },
      { gamertag: 'Bob', value: 4, target: 7, reached: false, enrolled: false },
    ]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('1 sur 2 à la cible')).toBeInTheDocument()
    expect(screen.getByTestId('squad-objective-not-enrolled')).toHaveTextContent('Bob')
    expect(screen.getByTestId('squad-objective-not-enrolled')).toHaveTextContent('Non inscrit')
    expect(screen.getAllByRole('progressbar')).toHaveLength(2)
    expect(screen.getByRole('button', { name: 'Rejoindre' })).toBeInTheDocument()
  })

  it('est visible sans rien déplier, sans bouton « Gérer » ni « Réévaluer »', () => {
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.queryByRole('button', { name: /Gérer|Réévaluer|Proposer/ })).not.toBeInTheDocument()
  })

  it('« Rejoindre » : un membre qui ne participe pas encore rejoint l objectif', () => {
    renderWithProviders(<SquadObjectivesBlock />)
    fireEvent.click(screen.getByRole('button', { name: 'Rejoindre' }))
    expect(H.join).toHaveBeenCalledWith({ challengeId: 'sc1', userId: 'alice' }, expect.anything())
  })

  it('« Rejoindre » absent pour un participant, un objectif expiré et un profil en lecture seule', () => {
    H.state.challenges = [{ ...H.challenge, participants: [{ user_id: 'alice' }] }]
    const first = renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.queryByRole('button', { name: 'Rejoindre' })).not.toBeInTheDocument()
    first.unmount()
    H.state.challenges = [{ ...H.challenge, expired: true }]
    const second = renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.queryByRole('button', { name: 'Rejoindre' })).not.toBeInTheDocument()
    second.unmount()
    H.state.challenges = [H.challenge]
    H.state.canWrite = false
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.queryByRole('button', { name: 'Rejoindre' })).not.toBeInTheDocument()
  })

  it('abandon : confirmation au second clic, puis mutation', () => {
    renderWithProviders(<SquadObjectivesBlock />)
    fireEvent.click(screen.getByRole('button', { name: 'Abandonner' }))
    expect(H.abandon).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Confirmer ?' }))
    expect(H.abandon).toHaveBeenCalledWith({ id: 'sc1', requestedBy: 'alice' }, expect.anything())
  })

  it('lecture seule : ni abandon ni lancement', () => {
    H.state.canWrite = false
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('Briseur de couronnes')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Abandonner' })).not.toBeInTheDocument()
  })

  it('un objectif expiré ne compte pas : le bloc passe à l état sans objectif', () => {
    H.state.challenges = [{ ...H.challenge, expired: true }]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText("Aucun objectif d'escouade en cours")).toBeInTheDocument()
  })
})

describe('SquadObjectivesBlock : objectif réussi', () => {
  const done = () => ({
    ...H.challenge,
    members: [
      { gamertag: 'Alice', value: 9, target: 7, reached: true },
      { gamertag: 'Bob', value: 8, target: 7, reached: true },
    ],
  })

  it('un objectif réussi sort des « en cours » : ligne « Réussi » avec les points, propositions rendues', () => {
    H.state.challenges = [done()]
    H.state.proposals = [H.proposal]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.queryByRole('button', { name: 'Abandonner' })).not.toBeInTheDocument()
    expect(screen.getByTestId('squad-objective-done-sc1')).toHaveTextContent('Briseur de couronnes')
    expect(screen.getByTestId('squad-objective-done-sc1')).toHaveTextContent('Réussi')
    expect(screen.getByTestId('squad-objective-done-sc1')).toHaveTextContent('+150 points chacun')
    expect(screen.getByText('25 assistances chacun')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Lancer' })).toBeInTheDocument()
  })
})

describe('SquadObjectivesBlock : lecture', () => {
  it('chargement, erreur avec « Réessayer », puis vide : trois états distincts', () => {
    H.state.challenges = []
    H.state.challengesQuery = { isLoading: true, data: undefined }
    const first = renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByTestId('squad-objectives-loading')).toBeInTheDocument()
    expect(screen.queryByText("Aucun objectif d'escouade en cours")).not.toBeInTheDocument()
    first.unmount()
    H.state.challengesQuery = { isError: true, data: undefined }
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByTestId('squad-objectives-error')).toBeInTheDocument()
    expect(screen.queryByText("Aucun objectif d'escouade en cours")).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Réessayer' }))
    expect(H.refetch).toHaveBeenCalled()
  })

  it('une orientation en erreur se dit et se relance', () => {
    H.state.orientationQuery = { isError: true }
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByTestId('squad-orientation-error')).toBeInTheDocument()
  })

  it('sans coéquipier sélectionné, le bloc reste affiché en pointillé', () => {
    mockContext([])
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByTestId('squad-objectives-no-teammate')).toHaveTextContent('Aucun coéquipier sélectionné')
  })
})

describe('SquadObjectivesBlock : sans objectif', () => {
  beforeEach(() => {
    H.state.challenges = []
  })

  it('montre le bloc pointillé et les propositions avec motif, portée et points', () => {
    H.state.proposals = [H.proposal]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText("Aucun objectif d'escouade en cours")).toBeInTheDocument()
    expect(screen.getByText('Aucun objectif en cours')).toBeInTheDocument()
    expect(screen.getByText('25 assistances chacun')).toBeInTheDocument()
    expect(screen.getByText(/4,1 assistances par joueur/)).toBeInTheDocument()
    expect(screen.getByText('Atteinte dans 12 matchs sur 20')).toBeInTheDocument()
    expect(screen.getByText('+150 points chacun')).toBeInTheDocument()
  })

  it('« Lancer » crée un objectif collectif à partir de la proposition', () => {
    H.state.proposals = [H.proposal]
    renderWithProviders(<SquadObjectivesBlock />)
    fireEvent.click(screen.getByRole('button', { name: 'Lancer' }))
    expect(H.create).toHaveBeenCalledWith(
      {
        template_id: 'halo_infinite.weekly.assists',
        title_slug: 'halo_infinite',
        mode: 'collective',
        eval_type: 'cumulative',
        window_type: 'last_n_matches',
        window_value: '10',
        target_per_member: 25,
        created_by: 'alice',
      },
      expect.anything(),
    )
  })

  it('lecture seule : propositions visibles, aucun « Lancer »', () => {
    H.state.proposals = [H.proposal]
    H.state.canWrite = false
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('25 assistances chacun')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Lancer' })).not.toBeInTheDocument()
  })

  it('sans proposition : bloc vide explicite, aucune action', () => {
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText(/Les propositions apparaissent dès que/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Lancer|Abandonner/ })).not.toBeInTheDocument()
  })

  it('la preuve de portée suit l\'unité : sessions pour un modèle cumulatif de session', () => {
    H.state.proposals = [{ ...H.proposal, reach: { hits: 3, of: 8, unit: 'session' as const } }]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('Atteinte dans 3 sessions sur 8')).toBeInTheDocument()
    useAppShellStore.setState({ locale: 'en' })
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getAllByText('Reached in 3 sessions out of 8').length).toBeGreaterThan(0)
  })

  it('en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    H.state.proposals = [H.proposal]
    renderWithProviders(<SquadObjectivesBlock />)
    expect(screen.getByText('No squad objective in progress')).toBeInTheDocument()
    expect(screen.getByText('Reached in 12 matches out of 20')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Launch' })).toBeInTheDocument()
  })
})

describe('SquadObjectivesBlock : composition non enregistrée', () => {
  it('propose d enregistrer la composition comme escouade', () => {
    H.state.squads = []
    renderWithProviders(<SquadObjectivesBlock />)
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer cette compo comme escouade' }))
    expect(H.createSquad).toHaveBeenCalledWith(
      { name: 'Bob', created_by: 'alice', members: [{ xuid: 'xB', gamertag: 'Bob' }] },
      expect.anything(),
    )
  })

  it('en lecture seule, rien ne s affiche', () => {
    H.state.squads = []
    H.state.canWrite = false
    const { container } = renderWithProviders(<SquadObjectivesBlock />)
    expect(container).toBeEmptyDOMElement()
  })
})
