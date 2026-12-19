/**
 * Onglet « Progresser » : états, quatre blocs, suggestions avec portée et mutations du coach, objectifs
 * (rythme, échéance), arc, états vides, lecture seule.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent, within } from '@testing-library/react'
import type { AscensionProgress } from './types'

const mockShellState = {
  currentPlayer: { player_slug: 'demo-player', gamertag: 'DemoPlayer' } as { player_slug: string; gamertag: string } | null,
  currentTitleSlug: 'halo_infinite',
  locale: 'fr' as 'fr' | 'en',
}
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

const writable = { value: true }
vi.mock('@/lib/players/playerWriteAccess', () => ({ useCanWritePlayer: () => writable.value }))

const query: { data: AscensionProgress | undefined; isLoading: boolean; isError: boolean } = {
  data: undefined,
  isLoading: false,
  isError: false,
}
vi.mock('./progresser/queries', () => ({ useAscensionProgress: () => query }))
vi.mock('./profil/queries', () => ({ useAscensionProfile: () => ({ data: { dimensions: [] } }) }))

const accept = vi.fn()
const dismiss = vi.fn()
vi.mock('@/features/coach/queries', () => ({
  useAcceptCoachProposal: () => ({ mutate: accept, isPending: false, variables: undefined }),
  useDismissCoachProposal: () => ({ mutate: dismiss, isPending: false, variables: undefined }),
}))

const abandon = vi.fn()
vi.mock('@/features/prestige/hooks', () => ({
  useAbandonChallenge: () => ({ mutate: abandon, isPending: false }),
}))
vi.mock('@/features/prestige/components/CreateChallengeForm', () => ({
  CreateChallengeForm: ({ onCancel }: { onCancel: () => void }) => (
    <div data-testid="create-form">
      <button type="button" onClick={onCancel}>
        fermer
      </button>
    </div>
  ),
}))

const closeCampaign = vi.fn()
vi.mock('./profile/queries', () => ({
  useCampaignMutations: () => ({
    close: { mutate: closeCampaign, isPending: false },
    pause: { mutate: vi.fn(), isPending: false },
    resume: { mutate: vi.fn(), isPending: false },
  }),
  useChangeFocus: () => ({ mutate: vi.fn(), isPending: false }),
}))
// Actions d'écriture du cap, de l'arc et du mode pilote : couvertes par AscensionProgresserTab.actions.test.tsx.
vi.mock('@/features/prestige/hooks/useArcs', () => ({
  useArcPresets: () => ({ data: { presets: [], count: 0 }, isLoading: false, isError: false }),
  useAdoptArcPreset: () => ({ mutate: vi.fn(), isPending: false }),
  useCreateArc: () => ({ mutate: vi.fn(), isPending: false }),
  useDeleteArc: () => ({ mutate: vi.fn(), isPending: false }),
}))
vi.mock('@/features/prestige/hooks/useChallenges', () => ({
  usePilotMode: () => ({ enable: { mutate: vi.fn(), isPending: false }, disable: { mutate: vi.fn(), isPending: false } }),
}))

vi.mock('@/components/charts/LineMarksChart', () => ({
  LineMarksChart: ({ points }: { points: unknown[] }) => <div data-testid="focus-chart">{points.length}</div>,
}))
const search: { value: Record<string, string> } = { value: {} }
vi.mock('@tanstack/react-router', () => ({ useSearch: () => search.value }))
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }))

import { AscensionProgresserTab } from './AscensionProgresserTab'

const full = (over: Partial<AscensionProgress> = {}): AscensionProgress => ({
  focus: {
    id: 'camp-1',
    status: 'active',
    axis: { key: 'heavy', label: 'Armes lourdes' },
    started_at: '2026-12-02T00:00:00Z',
    series: [0.6, 0.9, 1.1],
    start: 0.6,
    current: 1.1,
    target: { label: '1,4 arme lourde par match', value: 1.1, target: 1.4, direction: 'at_least' as const },
  },
  objectives: [
    {
      id: 'o1',
      label: '1,4 arme lourde par match',
      source: 'coach',
      tier: 'heroic',
      points: 150,
      value: 1.1,
      target: 1.4,
      direction: 'at_least',
      pace: { state: 'behind', label: 'En retard' },
      expires_at: new Date(Date.now() + 5 * 86_400_000 + 3_600_000).toISOString(),
    },
    {
      id: 'o2',
      label: 'Étape d arc',
      source: 'arc',
      tier: 'legendary',
      points: 250,
      value: 6,
      target: 10,
      direction: 'at_least',
      pace: { state: 'open', label: 'Sans échéance' },
    },
  ],
  proposals: [
    {
      id: 'p1',
      label: 'Gagner 3 matchs de Capture du drapeau',
      why: 'Le taux de victoire y est 9 points sous le taux global.',
      measure: { key: 'win_rate', label: 'Taux de victoire' },
      reach: { hits: 3, of: 8 },
      tier: 'normal',
      points: 60,
    },
  ],
  arc: {
    id: 'arc-1',
    label: 'Survivant',
    steps: [
      { label: 'Moins de 12 morts', position: 1, status: 'done', progress: 1 },
      { label: 'Durée de vie de 35 s', position: 1, status: 'done', progress: 1 },
      { label: 'FDA de 2,0 sur 10 matchs', position: 3, status: 'current', progress: 0.6 },
      { label: 'Aucune mort en infériorité', position: 1, status: 'upcoming', progress: 0 },
    ],
  },
  ...over,
})

describe('AscensionProgresserTab', () => {
  beforeEach(() => {
    cleanup()
    accept.mockClear()
    dismiss.mockClear()
    abandon.mockClear()
    closeCampaign.mockClear()
    mockShellState.currentPlayer = { player_slug: 'demo-player', gamertag: 'DemoPlayer' }
    mockShellState.locale = 'fr'
    writable.value = true
    query.data = undefined
    query.isLoading = false
    query.isError = false
  })

  it('demande un joueur quand aucun n est choisi', () => {
    mockShellState.currentPlayer = null
    render(<AscensionProgresserTab />)
    expect(screen.getByText(/joueur/i)).toBeInTheDocument()
  })

  it('affiche le chargement puis l erreur', () => {
    query.isLoading = true
    const { rerender } = render(<AscensionProgresserTab />)
    expect(screen.getByText(/Chargement/)).toBeInTheDocument()
    query.isLoading = false
    query.isError = true
    rerender(<AscensionProgresserTab />)
    expect(screen.getByText(/progression n'a pas pu/)).toBeInTheDocument()
  })

  it('pose les quatre blocs dans l ordre', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    const ids = ['progresser-focus', 'progresser-objectives', 'progresser-suggestions', 'progresser-arc']
    const nodes = ids.map((id) => screen.getByTestId(id))
    for (let i = 1; i < nodes.length; i++) {
      expect(nodes[i - 1].compareDocumentPosition(nodes[i]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    }
  })

  it('cap du moment : axe, départ, actuel, cible et courbe', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    expect(screen.getByTestId('focus-axis')).toHaveTextContent('Armes lourdes')
    expect(screen.getByTestId('focus-start')).toHaveTextContent('0,6')
    expect(screen.getByTestId('focus-current')).toHaveTextContent('1,1')
    expect(screen.getByTestId('focus-target')).toHaveTextContent('1,4 arme lourde par match')
    expect(screen.getByTestId('focus-target')).toHaveTextContent('1,1 sur 1,4')
    expect(screen.getByTestId('focus-chart')).toHaveTextContent('3')
  })

  it('cap sans objectif du coach sur la dimension : bloc de cible en pointillé, sans action', () => {
    query.data = full({ focus: { ...full().focus!, target: undefined } })
    render(<AscensionProgresserTab />)
    expect(screen.getByTestId('focus-target-empty')).toHaveTextContent('Aucun objectif du coach accepté')
    expect(screen.queryByTestId('focus-target')).not.toBeInTheDocument()
  })

  it('cap sans série servie : le bloc de courbe reste, en pointillé', () => {
    query.data = full({ focus: { ...full().focus!, series: [] } })
    render(<AscensionProgresserTab />)
    expect(screen.getByText('Courbe non disponible')).toBeInTheDocument()
    expect(screen.queryByTestId('focus-chart')).not.toBeInTheDocument()
  })

  it('l objectif visé par selectedObjectiveId est mis en évidence et amené à l écran', () => {
    query.data = full()
    search.value = { selectedObjectiveId: 'o1' }
    Element.prototype.scrollIntoView = vi.fn()
    render(<AscensionProgresserTab />)
    expect(screen.getByTestId('objective-o1')).toHaveAttribute('data-targeted', 'true')
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled()
    search.value = {}
  })

  it('cap absent : état vide, sans bouton Clore', () => {
    query.data = full({ focus: undefined })
    render(<AscensionProgresserTab />)
    expect(screen.getByText('Aucun cap en cours')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clore' })).not.toBeInTheDocument()
  })

  it('clore le cap demande confirmation puis clôt la campagne active', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Clore' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Clore' }))
    expect(closeCampaign).toHaveBeenCalledWith('camp-1', expect.anything())
  })

  it('objectifs : palier, points, valeur sur cible, rythme du serveur et échéance', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    const row = screen.getByTestId('objective-o1')
    expect(row).toHaveTextContent('Coach · Héroïque, +150 points')
    expect(row).toHaveTextContent('1,1 sur 1,4')
    expect(screen.getByTestId('objective-pace-o1')).toHaveTextContent('En retard')
    expect(row).toHaveTextContent('expire dans 5 jours')
    expect(screen.getByTestId('objective-o2')).toHaveTextContent('Sans échéance')
  })

  it('abandon : seulement hors arc, après confirmation', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    expect(within(screen.getByTestId('objective-o2')).queryByRole('button')).not.toBeInTheDocument()
    fireEvent.click(within(screen.getByTestId('objective-o1')).getByRole('button', { name: 'Abandonner' }))
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Abandonner' }))
    expect(abandon).toHaveBeenCalledWith('o1', expect.anything())
  })

  it('nouvel objectif ouvre le formulaire de création', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    fireEvent.click(screen.getByRole('button', { name: 'Nouvel objectif' }))
    expect(screen.getByTestId('create-form')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'fermer' }))
    expect(screen.queryByTestId('create-form')).not.toBeInTheDocument()
  })

  it('suggestion : pourquoi, mesure, portée « atteinte H fois sur N », accepter et ignorer', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    const s = screen.getByTestId('suggestion-p1')
    expect(s).toHaveTextContent('Le taux de victoire y est 9 points sous le taux global.')
    expect(screen.getByTestId('suggestion-reach-p1')).toHaveTextContent('Taux de victoire · atteinte 3 fois sur 8')
    // Le palier et les points forment une ligne à part, pas la suite de la phrase du titre.
    const meta = screen.getByTestId('suggestion-meta-p1')
    expect(meta).toHaveTextContent(/points$/)
    expect(meta.tagName).toBe('P')
    expect(meta.previousElementSibling).toHaveTextContent(/\S/)
    expect(meta.previousElementSibling).not.toContainElement(meta)
    fireEvent.click(within(s).getByRole('button', { name: 'Accepter' }))
    expect(accept).toHaveBeenCalledWith('p1', expect.anything())
    fireEvent.click(within(s).getByRole('button', { name: 'Ignorer' }))
    expect(dismiss).toHaveBeenCalledWith('p1', expect.anything())
  })

  it('suggestion sans portée servie : la ligne de portée n est pas inventée', () => {
    const base = full()
    query.data = full({ proposals: [{ ...base.proposals![0], reach: undefined, measure: undefined }] })
    render(<AscensionProgresserTab />)
    expect(screen.queryByTestId('suggestion-reach-p1')).not.toBeInTheDocument()
  })

  it('en anglais : libellés et portée dans la langue', () => {
    mockShellState.locale = 'en'
    query.data = full()
    render(<AscensionProgresserTab />)
    expect(screen.getByText('Current focus')).toBeInTheDocument()
    expect(screen.getByTestId('suggestion-reach-p1')).toHaveTextContent('reached 3 times out of 8')
    expect(screen.getByTestId('objective-o1')).toHaveTextContent('expires in 5 days')
  })

  it('arc : étape en cours et progression, états de chaque étape', () => {
    query.data = full()
    render(<AscensionProgresserTab />)
    expect(screen.getByTestId('progresser-arc')).toHaveTextContent('Survivant · Étape 3 sur 4')
    expect(screen.getByTestId('arc-step-2')).toHaveAttribute('data-status', 'current')
    expect(screen.getByTestId('arc-step-2')).toHaveTextContent('60 %')
    expect(screen.getByTestId('arc-step-3')).toHaveTextContent('À venir')
  })

  it('états vides : aucun objectif, aucune suggestion, aucun arc', () => {
    query.data = full({ objectives: null, proposals: null, arc: undefined, focus: undefined })
    render(<AscensionProgresserTab />)
    expect(screen.getByText('Aucun objectif en cours')).toBeInTheDocument()
    expect(screen.getByText('Aucune suggestion')).toBeInTheDocument()
    expect(screen.getByText(/dès qu'un levier de la note a une cible atteignable/)).toBeInTheDocument()
    expect(screen.getByText('Aucun arc en cours')).toBeInTheDocument()
  })

  it('profil d un ami : tout se lit, aucune action', () => {
    writable.value = false
    query.data = full()
    render(<AscensionProgresserTab />)
    expect(screen.queryByRole('button', { name: 'Accepter' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Ignorer' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Nouvel objectif' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clore' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Abandonner' })).not.toBeInTheDocument()
  })
})
