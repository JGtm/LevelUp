/**
 * Onglet « Parcours » : états, blocs, filtre du journal, ligne ciblée par `evenement`, défis du jeu,
 * séries interrompues, états vides.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent, within } from '@testing-library/react'
import type { AscensionJourney } from './types'

const mockShellState = {
  currentPlayer: { player_slug: 'demo-player', gamertag: 'DemoPlayer' } as { player_slug: string; gamertag: string } | null,
  currentTitleSlug: 'halo_infinite',
  locale: 'fr' as 'fr' | 'en',
}
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

const search: { value: Record<string, string> } = { value: {} }
vi.mock('@tanstack/react-router', () => ({ useSearch: () => search.value }))

const query: { data: AscensionJourney | undefined; isLoading: boolean; isError: boolean } = {
  data: undefined,
  isLoading: false,
  isError: false,
}
const limits: number[] = []
const kindsAsked: string[] = []
vi.mock('./parcours/queries', () => ({
  useAscensionJourney: (_slug: string, limit: number, kinds = '') => {
    limits.push(limit)
    kindsAsked.push(kinds)
    return query
  },
}))

vi.mock('@/components/charts/LineMarksChart', () => ({
  LineMarksChart: ({ points, marks }: { points: unknown[]; marks: unknown[] }) => (
    <div data-testid="rating-chart">{`${points.length}/${marks.length}`}</div>
  ),
}))
vi.mock('@/components/charts/WeeklyBarsChart', () => ({
  WeeklyBarsChart: ({ bars, line }: { bars: { key: string }[]; line?: { key: string } }) => (
    <div data-testid="weekly-chart">{`${bars.map((b) => b.key).join(',')}|${line?.key ?? ''}`}</div>
  ),
}))
vi.mock('./ActivityCalendarChart', () => ({
  ActivityCalendarChart: ({ days }: { days: unknown[] }) => <div data-testid="calendar">{days.length}</div>,
}))

import { AscensionParcoursTab } from './AscensionParcoursTab'

const full = (over: Partial<AscensionJourney> = {}): AscensionJourney => ({
  rating_year: [
    { date: '2026-11-01', value: 1000 },
    { date: '2026-12-01', value: 1100 },
  ],
  events: [
    { kind: 'objectif', id: 'o1', date: '2026-12-02T00:00:00Z', label: 'Objectif réussi : lourdes' },
    { kind: 'record', id: 'r1', date: '2026-12-03T00:00:00Z', label: 'Record de frags', detail: '31 frags' },
    { kind: 'defi', id: 'd1', date: '2026-12-04T00:00:00Z', label: 'Défi terminé' },
    { kind: 'niveau', id: '4', date: '2026-12-05T00:00:00Z', label: 'Niveau Vétéran', detail: '300 points' },
  ],
  rating_marks: [{ kind: 'record', id: 'r1', date: '2026-11-20T00:00:00Z', label: 'Record de frags' }],
  prestige: {
    bonus: 1.2,
    level: 4,
    level_name: 'Vétéran',
    points: 300,
    next_threshold: 600,
    levels: [
      { label: 'Recrue', threshold: 0 },
      { label: 'Vétéran', threshold: 250 },
      { label: 'Légende', threshold: 1000 },
    ],
    friends: [{ gamertag: 'Ami', points: 800 }],
    weekly: [{ week: '2026-11-30', objectives: 40, arcs: 0, streak_bonus: 10 }],
  },
  records: [{ metric: 'kills', label: 'Frags', recent_best: 25, career_best: 31 }],
  calendar: [{ day: '2026-12-01', matches: 3 }] as unknown as AscensionJourney['calendar'],
  streaks: [
    { from: '2026-11-01', to: '2026-11-09', status: 'broken', broken_at: '2026-11-10' },
    { from: '2026-11-20', to: '2026-12-12', status: 'active' },
  ],
  next_milestones: [{ label: '1000 victoires', value: 900, threshold: 1000 }],
  game_challenges: [
    { week: '2026-11-23', completed: 3, xp: 1200 },
    { week: '2026-11-30', completed: 2, xp: 800 },
  ],
  ...over,
})

beforeEach(() => {
  cleanup()
  query.data = full()
  query.isLoading = false
  query.isError = false
  search.value = {}
  mockShellState.currentPlayer = { player_slug: 'demo-player', gamertag: 'DemoPlayer' }
  mockShellState.locale = 'fr'
  limits.length = 0
  kindsAsked.length = 0
  Element.prototype.scrollIntoView = vi.fn()
})

describe('AscensionParcoursTab', () => {
  it('états : aucun joueur, chargement, erreur', () => {
    mockShellState.currentPlayer = null
    const { unmount } = render(<AscensionParcoursTab />)
    expect(screen.getByText('Aucun joueur sélectionné.')).toBeInTheDocument()
    unmount()
    mockShellState.currentPlayer = { player_slug: 'demo-player', gamertag: 'DemoPlayer' }
    query.data = undefined
    query.isLoading = true
    const second = render(<AscensionParcoursTab />)
    expect(screen.getByText('Chargement…')).toBeInTheDocument()
    second.unmount()
    query.isLoading = false
    query.isError = true
    render(<AscensionParcoursTab />)
    expect(screen.getByText("Le parcours n'a pas pu être chargé")).toBeInTheDocument()
  })

  it('affiche les blocs dans l ordre de la maquette', () => {
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('rating-chart')).toHaveTextContent('2/1')
    for (const title of ['Prestige', 'Prestige des amis', 'Défis du jeu', 'Journal du parcours', 'Records', 'Activité et séries', 'Prochains jalons']) {
      expect(screen.getAllByText(title).length).toBeGreaterThan(0)
    }
    expect(screen.getByTestId('calendar')).toHaveTextContent('1')
  })

  it('défis du jeu : totaux en tête, barres terminées et courbe XP', () => {
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('game-total-completed')).toHaveTextContent('5')
    expect(screen.getByTestId('game-total-xp')).toHaveTextContent(/2\s?000/)
    expect(within(screen.getByTestId('parcours-game')).getByTestId('weekly-chart')).toHaveTextContent('completed|xp')
  })

  it('défis du jeu vides : bloc d état vide sans graphique', () => {
    query.data = full({ game_challenges: [] })
    render(<AscensionParcoursTab />)
    expect(screen.getByText('Aucun défi du jeu terminé')).toBeInTheDocument()
  })

  it('séries : « Interrompue le » pour une série rompue, « Série en cours » sinon', () => {
    render(<AscensionParcoursTab />)
    const list = screen.getByTestId('parcours-streaks')
    expect(within(list).getByText(/Interrompue le 10 nov/)).toBeInTheDocument()
    expect(within(list).getByText('Série en cours')).toBeInTheDocument()
  })

  it('journal : filtre par genre', () => {
    render(<AscensionParcoursTab />)
    const journal = screen.getByTestId('parcours-journal')
    expect(within(journal).getAllByRole('listitem')).toHaveLength(4)
    fireEvent.click(within(journal).getByRole('button', { name: 'Records' }))
    const rows = within(journal).getAllByRole('listitem')
    expect(rows).toHaveLength(1)
    expect(rows[0]).toHaveTextContent('Record de frags')
    expect(rows[0]).toHaveTextContent('31 frags')
  })

  it('journal : le filtre est demandé au serveur, la fenêtre revient à sa taille de départ', () => {
    render(<AscensionParcoursTab />)
    const journal = screen.getByTestId('parcours-journal')
    fireEvent.click(within(journal).getByRole('button', { name: 'Records' }))
    expect(kindsAsked.at(-1)).toBe('record')
    fireEvent.click(within(journal).getByRole('button', { name: 'Tout' }))
    expect(kindsAsked.at(-1)).toBe('')
  })

  it('« Afficher plus » ajoute des lignes sans vider l onglet', () => {
    query.data = full({ events: Array.from({ length: 50 }, (_, i) => ({ kind: 'objectif', id: `o${i}`, date: '2026-12-02T00:00:00Z', label: `Objectif ${i}` })) })
    render(<AscensionParcoursTab />)
    expect(limits.at(-1)).toBe(50)
    fireEvent.click(screen.getByRole('button', { name: 'Afficher plus' }))
    expect(limits.at(-1)).toBe(100)
    expect(screen.getByTestId('parcours-journal')).toBeInTheDocument()
    expect(screen.queryByText('Chargement…')).not.toBeInTheDocument()
  })

  it('une notification qui arrive sur un journal déjà filtré ouvre sa ligne', () => {
    const { rerender } = render(<AscensionParcoursTab />)
    fireEvent.click(within(screen.getByTestId('parcours-journal')).getByRole('button', { name: 'Records' }))
    expect(within(screen.getByTestId('parcours-journal')).getAllByRole('listitem')).toHaveLength(1)
    search.value = { evenement: 'objectif:o1' }
    rerender(<AscensionParcoursTab />)
    expect(kindsAsked.at(-1)).toBe('')
    expect(screen.getByTestId('event-objectif-o1')).toHaveAttribute('data-targeted', 'true')
  })

  it('la réussite d une étape d arc visée par objectif:<id> retrouve sa ligne rangée sous arc', () => {
    query.data = full({ events: [{ kind: 'arc', id: 'ch-step', date: '2026-12-02T00:00:00Z', label: 'Étape d arc réussie : x' }] })
    search.value = { evenement: 'objectif:ch-step' }
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('event-arc-ch-step')).toHaveAttribute('data-targeted', 'true')
  })

  it('les repères de la courbe viennent de la liste dédiée, pas du journal', () => {
    query.data = full({ events: [], rating_marks: [] })
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('rating-chart')).toHaveTextContent('2/0')
  })

  it('ligne ciblée : mise en évidence et amenée à l écran, plus de lignes demandées', () => {
    search.value = { evenement: 'objectif:o1' }
    render(<AscensionParcoursTab />)
    const row = screen.getByTestId('event-objectif-o1')
    expect(row).toHaveAttribute('data-targeted', 'true')
    expect(screen.getByTestId('event-record-r1')).not.toHaveAttribute('data-targeted')
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled()
    expect(limits.every((l) => l === 200)).toBe(true)
  })

  it('journal : le genre niveau a son filtre et son libellé', () => {
    render(<AscensionParcoursTab />)
    const journal = screen.getByTestId('parcours-journal')
    fireEvent.click(within(journal).getByRole('button', { name: 'Niveaux de prestige' }))
    const rows = within(journal).getAllByRole('listitem')
    expect(rows).toHaveLength(1)
    expect(rows[0]).toHaveTextContent('Niveau Vétéran')
    expect(rows[0]).toHaveTextContent('Niveaux de prestige')
  })

  it('evenement=niveau:<indice> : la ligne du niveau est mise en évidence, le bloc Prestige n est pas visé', () => {
    search.value = { evenement: 'niveau:4' }
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('event-niveau-4')).toHaveAttribute('data-targeted', 'true')
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledTimes(1)
  })

  it('evenement=niveau:<indice> sans ligne : repli sur le bloc Prestige', () => {
    search.value = { evenement: 'niveau:9' }
    render(<AscensionParcoursTab />)
    expect(document.querySelector('[data-targeted="true"]')).toBeNull()
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledTimes(1)
  })

  it('prestige des amis : traits aux seuils de niveaux (seuil 0 ignoré), légende en bas', () => {
    render(<AscensionParcoursTab />)
    const friends = screen.getByTestId('parcours-friends')
    expect(within(friends).getByTestId('threshold-self-250')).toBeInTheDocument()
    expect(within(friends).getByTestId('threshold-self-1000')).toBeInTheDocument()
    expect(within(friends).queryByTestId('threshold-self-0')).not.toBeInTheDocument()
    expect(within(friends).getByText('Seuils de niveaux')).toBeInTheDocument()
  })

  it('séries : sans broken_at servi, aucune date n est déduite', () => {
    query.data = full({ streaks: [{ from: '2026-11-01', to: '2026-11-09', status: 'broken' }] })
    render(<AscensionParcoursTab />)
    const list = screen.getByTestId('parcours-streaks')
    expect(within(list).getByText('Interrompue')).toBeInTheDocument()
    expect(within(list).queryByText(/Interrompue le/)).not.toBeInTheDocument()
  })

  it('genre seul : le journal est filtré sur ce genre', () => {
    search.value = { evenement: 'record' }
    render(<AscensionParcoursTab />)
    expect(within(screen.getByTestId('parcours-journal')).getAllByRole('listitem')).toHaveLength(1)
  })

  it('evenement=defi : le bloc des défis du jeu est ciblé', () => {
    search.value = { evenement: 'defi' }
    render(<AscensionParcoursTab />)
    expect(screen.getByTestId('parcours-game')).toHaveAttribute('data-targeted', 'true')
  })

  it('états vides : journal, records, jalons, prestige désactivé', () => {
    query.data = full({ events: [], records: [], next_milestones: [], rating_year: [], prestige: undefined, streaks: [] })
    render(<AscensionParcoursTab />)
    expect(screen.getByText('Aucun événement')).toBeInTheDocument()
    expect(screen.getByText('Aucun record')).toBeInTheDocument()
    expect(screen.getByText('Aucun jalon à venir')).toBeInTheDocument()
    expect(screen.getByText('Aucune note sur 12 mois')).toBeInTheDocument()
    expect(screen.getByText('Prestige désactivé')).toBeInTheDocument()
    expect(screen.getByText('Aucune série sur la période.')).toBeInTheDocument()
  })

  it('en anglais : titres traduits', () => {
    mockShellState.locale = 'en'
    render(<AscensionParcoursTab />)
    expect(screen.getByText('Journey log')).toBeInTheDocument()
    expect(screen.getByText(/Interrupted on/)).toBeInTheDocument()
  })
})
