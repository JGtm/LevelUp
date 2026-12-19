/**
 * MatchViewPage — la barre repliée et les onglets collés (refonte du 2026-11-29).
 *
 * Les onglets sont collés en haut de la zone de défilement (`top: 0`) et, une fois la carte d'en-tête sortie de
 * l'écran, sous la barre repliée (`top` = sa hauteur). La navigation entre matchs est montée UNE fois (un seul
 * écouteur de clavier) et seulement quand le match existe. Les enfants lourds sont mockés : seule la structure
 * du haut de page est testée.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { MatchViewPage } from './MatchViewPage'
import { FOLDED_BAR_HEIGHT_PX } from './useHeaderFolded'

const hoisted = vi.hoisted(() => ({
  matchView: {
    data: undefined as unknown,
    isPending: false,
    isError: false,
    error: null as unknown,
    refetch: vi.fn(),
  },
  folded: false,
  navigationCalls: 0,
  navigate: vi.fn(),
  barProps: [] as Array<{ visible: boolean }>,
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'test-player', matchId: 'm1' }),
    useSearch: () => ({}),
    useNavigate: () => hoisted.navigate,
    useRouter: () => ({ history: { length: 1, back: vi.fn() } }),
  }
})

vi.mock('./queries', () => ({
  useMatchView: () => hoisted.matchView,
  useMatchObjectiveEvents: () => ({ data: undefined }),
  useMatchPositions: () => ({ data: undefined }),
}))
vi.mock('@/features/friends/queries', () => ({ useFriendGamertags: () => [] }))
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: (selector: (s: { locale: 'fr' | 'en'; availableTitles: unknown[]; currentTitleSlug: string }) => unknown) =>
    selector({ locale: 'fr', availableTitles: [], currentTitleSlug: 'halo_infinite' }),
}))

vi.mock('./useHeaderFolded', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./useHeaderFolded')>()
  return { ...actual, useHeaderFolded: () => hoisted.folded }
})
vi.mock('./useMatchNavigation', () => ({
  useMatchNavigation: () => {
    hoisted.navigationCalls += 1
    return null
  },
}))
vi.mock('./MatchHeader', () => ({
  MatchBreadcrumb: () => <div data-testid="breadcrumb" />,
  MatchNavigationBar: () => <div data-testid="navbar" />,
  MatchNavInline: () => <div data-testid="nav-inline" />,
  MatchHeaderCard: () => <h1 data-testid="header-card">Carte</h1>,
  MatchFoldedBar: (props: { visible: boolean }) => {
    hoisted.barProps.push({ visible: props.visible })
    return <div data-testid="folded-bar" data-visible={props.visible ? 'true' : 'false'} />
  },
}))
vi.mock('./MatchStatCards', () => ({ MatchSummaryCardsSection: () => <div data-testid="summary-cards" /> }))
vi.mock('./MatchSummaryCharts', () => ({
  MatchKdaExpectedChart: () => <div />,
  MatchSpreeChart: () => <div />,
  MatchSummaryRadarChart: () => <div />,
}))
vi.mock('./MatchSummaryMedalsAndCitations', () => ({
  MatchMedalsSection: () => <div />,
  MatchCitationsSection: () => <div />,
  MatchNativeCommendationsSection: () => <div />,
}))
vi.mock('./MatchMediaTab', () => ({ MatchMediaTab: () => <div /> }))

function loadedMatch() {
  hoisted.matchView.isError = false
  hoisted.matchView.error = null
  hoisted.matchView.data = {
    header: { map_ui: 'Forest', mode_ui: 'Slayer', start_time_label: null },
    rank: null,
    summary_tab: { kpis: {}, expected_stats: null, medals: [], citations: [] },
    combat_tab: {},
    team_tab: {},
    media_tab: { media_items: [] },
    citations_tab: { native_commendations: [] },
    radar: null,
  }
}

function tabRow(): HTMLElement {
  return screen.getByRole('tablist').parentElement as HTMLElement
}

beforeEach(() => {
  hoisted.folded = false
  hoisted.navigationCalls = 0
  hoisted.barProps.length = 0
  hoisted.navigate.mockReset().mockResolvedValue(undefined)
  loadedMatch()
})

describe('MatchViewPage — onglets collés sous la barre repliée', () => {
  it('carte à l’écran : onglets collés en haut (top 0), barre repliée cachée', () => {
    renderWithProviders(<MatchViewPage />)
    expect(tabRow().className).toContain('sticky')
    expect(tabRow().style.top).toBe('0px')
    expect(screen.getByTestId('folded-bar')).toHaveAttribute('data-visible', 'false')
  })

  it('carte sortie de l’écran : barre repliée visible, onglets collés sous elle', () => {
    hoisted.folded = true
    renderWithProviders(<MatchViewPage />)
    expect(screen.getByTestId('folded-bar')).toHaveAttribute('data-visible', 'true')
    expect(tabRow().style.top).toBe(`${FOLDED_BAR_HEIGHT_PX}px`)
  })

  it('la barre repliée est le premier enfant de la page, avant le fil d’Ariane (ancrage collant)', () => {
    const { container } = renderWithProviders(<MatchViewPage />)
    const root = screen.getByTestId('folded-bar').parentElement as HTMLElement
    expect(root.firstElementChild).toBe(screen.getByTestId('folded-bar'))
    expect(container.querySelectorAll('h1')).toHaveLength(1)
  })

  it('un clic sur un onglet change l’onglet de l’URL', () => {
    renderWithProviders(<MatchViewPage />)
    fireEvent.click(screen.getByRole('tab', { name: 'Chronologie' }))
    expect(hoisted.navigate).toHaveBeenCalledTimes(1)
  })
})

describe('MatchViewPage — la navigation entre matchs est montée une fois, et seulement si le match existe', () => {
  it('match lu : le hook de navigation est monté UNE fois par rendu de la page', () => {
    renderWithProviders(<MatchViewPage />)
    expect(hoisted.navigationCalls).toBeGreaterThan(0)
    // Un seul composant monte le hook : ses rendus ne se multiplient pas avec le nombre d'endroits d'affichage.
    expect(hoisted.navigationCalls).toBe(hoisted.barProps.length)
  })

  it('match absent ou refusé : pas de navigation, donc aucun raccourci de clavier', () => {
    hoisted.matchView.data = undefined
    hoisted.matchView.isError = true
    hoisted.matchView.error = { code: 'match_not_participant', message: 'x' }
    renderWithProviders(<MatchViewPage />)
    expect(hoisted.navigationCalls).toBe(0)
  })
})
