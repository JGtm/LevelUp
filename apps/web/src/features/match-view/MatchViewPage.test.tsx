/**
 * MatchViewPage — état dédié 404 match_not_found (V72-15.4).
 *
 * Le backend ne fait plus AUCUN fetch live vers l'API du titre quand un match est
 * absent du substrat local (fallback LIVE retiré le 2026-07-25, cf. BACKLOG
 * "Retirer le fallback LIVE du Match view") : il renvoie un 404 typé
 * {code: "match_not_found"}. Ce test vérifie que la page affiche l'état "pas
 * encore synchronisé" (PageUnavailable dédié) plutôt que l'écran d'erreur
 * générique, et que les autres branches d'erreur (ADR 0029) restent inchangées.
 *
 * Couvre aussi la structure de l'onglet Général : le bloc Médias est SORTI de la
 * grille Médailles/Citations — dernier bloc, seul sur sa rangée, pleine largeur
 * (règle produit : aucun bloc jamais seul à largeur partielle). Depuis le 2026-09-22 il
 * porte le gabarit de titre commun (`DetailSection`) au lieu de son bandeau de carte
 * inline, et la grille Médailles/Citations vit sous la section « Récompenses ». Les
 * enfants lourds (charts ECharts, header) sont mockés — seule la structure des rangées
 * est testée.
 */
import { describe, it, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { MatchViewPage } from './MatchViewPage'
import { MATCH_VIEW_TEXT } from './i18n'

const hoisted = vi.hoisted(() => ({
  matchView: {
    data: undefined as unknown,
    isPending: false,
    isError: true,
    status: 'error',
    error: { code: 'match_not_found', message: 'match introuvable : m1' } as unknown,
    failureReason: null as unknown,
    errorUpdatedAt: 1,
    refetch: vi.fn(),
  },
}))

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'test-player', matchId: 'm1' }),
    useSearch: () => ({}),
    useNavigate: () => vi.fn(),
    useRouter: () => ({ history: { length: 1, back: vi.fn() } }),
  }
})

vi.mock('./queries', () => ({
  useMatchView: () => hoisted.matchView,
  // Les deux calques du film sont best-effort : ces tests portent sur la structure
  // de la page, pas sur eux — `data` undefined reproduit le cas d'un titre sans film.
  useMatchObjectiveEvents: () => ({ data: undefined }),
  useMatchPositions: () => ({ data: undefined }),
}))

vi.mock('@/features/friends/queries', () => ({
  useFriendGamertags: () => [],
}))

// availableTitles vide → useCapability (FeatureGate) fail-open : le bloc Médias est rendu.
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: (
    selector: (s: { locale: 'fr' | 'en'; availableTitles: unknown[]; currentTitleSlug: string }) => unknown,
  ) => selector({ locale: 'fr', availableTitles: [], currentTitleSlug: 'halo_infinite' }),
}))

// Enfants de l'onglet Général mockés : on ne teste ici que la structure des rangées.
vi.mock('./MatchHeader', () => ({
  MatchBreadcrumb: () => <div data-testid="breadcrumb" />,
  MatchNavigationBar: () => <div data-testid="navbar" />,
  MatchHeaderCard: () => <div data-testid="header-card" />,
  MatchNavInline: () => <div data-testid="nav-inline" />,
  MatchFoldedBar: () => <div data-testid="folded-bar" />,
}))
vi.mock('./useMatchNavigation', () => ({ useMatchNavigation: () => null }))
vi.mock('./MatchStatCards', () => ({
  MatchSummaryCardsSection: () => <div data-testid="summary-cards" />,
}))
vi.mock('./MatchSummaryCharts', () => ({
  MatchKdaExpectedChart: () => <div data-testid="chart-kda" />,
  MatchSpreeChart: () => <div data-testid="chart-spree" />,
  MatchSummaryRadarChart: () => <div data-testid="chart-radar" />,
}))
vi.mock('./MatchSummaryMedalsAndCitations', () => ({
  MatchMedalsSection: () => <div data-testid="medals" />,
  MatchCitationsSection: () => <div data-testid="citations" />,
  MatchNativeCommendationsSection: () => <div data-testid="native-commendations" />,
}))
// Le bloc Médias est monté sous la seule capability `media` (état vide inclus, 2026-10-14).
vi.mock('./MatchMediaTab', () => ({
  MatchMediaTab: () => (
    <section data-testid="media-tab">
      <h3>Médias</h3>
    </section>
  ),
}))

// La section « Temps forts » (repliée) est montée juste sous le bloc Médias ; son contenu a ses propres tests.
vi.mock('./MatchHighlightsSection', () => ({
  MatchHighlightsSection: () => <section data-testid="highlights-section" />,
}))

describe('MatchViewPage — match_not_found (pas encore synchronisé)', () => {
  it('affiche l\'état dédié « pas encore synchronisé », pas l\'erreur générique', () => {
    hoisted.matchView.error = { code: 'match_not_found', message: 'match introuvable : m1' }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText('Match pas encore synchronisé')).toBeInTheDocument()
    expect(
      screen.getByText(/n'est pas encore dans la base locale/),
    ).toBeInTheDocument()
    // Pas l'écran d'erreur générique (pageErrorTitle) ni le bouton Réessayer.
    expect(screen.queryByText('Match introuvable ou erreur de chargement.')).not.toBeInTheDocument()
    expect(screen.queryByText('Réessayer')).not.toBeInTheDocument()
  })

  it('propose des actions de navigation (Accueil / Précédent / Matchs)', () => {
    hoisted.matchView.error = { code: 'match_not_found', message: 'match introuvable : m1' }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByRole('button', { name: 'Accueil' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Précédent' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Matchs' })).toBeInTheDocument()
  })

  it("base occupée (503 db_busy) : « Données en cours de mise à jour », pas l'erreur générique", () => {
    hoisted.matchView.error = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByTestId('match-data-updating')).toHaveTextContent('Données en cours de mise à jour')
    expect(screen.getByTestId('match-data-updating')).toHaveTextContent('Nouvel essai automatique')
    expect(screen.queryByText('Match introuvable ou erreur de chargement.')).not.toBeInTheDocument()
    expect(screen.queryByText('Réessayer')).not.toBeInTheDocument()
  })

  it("autre erreur (500, 503 d'un autre code) : erreur générique inchangée, pas le message de mise à jour", () => {
    for (const error of [
      { status: 500, code: 'internal_error', message: 'boom' },
      { status: 503, code: 'match_history_unavailable', message: 'non câblé' },
    ]) {
      hoisted.matchView.error = error
      const { unmount } = renderWithProviders(<MatchViewPage />)
      expect(screen.getByText('Match introuvable ou erreur de chargement.')).toBeInTheDocument()
      expect(screen.getByText('Réessayer')).toBeInTheDocument()
      expect(screen.queryByTestId('match-data-updating')).not.toBeInTheDocument()
      unmount()
    }
  })

  it('conserve la branche existante match_not_participant (ADR 0029, non régressée)', () => {
    hoisted.matchView.error = { code: 'match_not_participant', message: 'non participant' }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText('Match indisponible')).toBeInTheDocument()
    expect(screen.queryByText('Match pas encore synchronisé')).not.toBeInTheDocument()
  })
})

describe('MatchViewPage — base occupée sur une page déjà chargée', () => {
  it('un rechargement raté (503 db_busy) garde la page et ses données, avec le bandeau de mise à jour', () => {
    hoisted.matchView.isError = true
    hoisted.matchView.status = 'error'
    hoisted.matchView.error = { status: 503, code: 'db_busy', message: 'database is currently busy', retryable: true }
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
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByTestId('match-data-updating')).toHaveTextContent('Données en cours de mise à jour')
    expect(screen.getByTestId('header-card')).toBeInTheDocument()
    expect(screen.getByTestId('medals')).toBeInTheDocument()
    expect(screen.queryByText('Match introuvable ou erreur de chargement.')).not.toBeInTheDocument()
    hoisted.matchView.status = 'error'
  })
})

describe('MatchViewPage — onglet Général : structure des rangées', () => {
  it('le bloc Médias est HORS de la grille Médailles/Citations, dernier et pleine largeur', () => {
    hoisted.matchView.isError = false
    hoisted.matchView.error = null
    hoisted.matchView.data = {
      header: { map_ui: 'Forest', mode_ui: 'Slayer', start_time_label: null },
      rank: null,
      summary_tab: { kpis: {}, expected_stats: null, medals: [], citations: [] },
      combat_tab: {},
      team_tab: {},
      // Le bloc Médias est monté même sans capture (état vide dans le bloc).
      media_tab: { media_items: [{ file_path: 'c1.png' }] },
      citations_tab: { native_commendations: [] },
      radar: null,
    }
    renderWithProviders(<MatchViewPage />)

    const medals = screen.getByTestId('medals')
    const grid = medals.parentElement as HTMLElement
    expect(grid.className).toContain('grid')
    expect(grid.className).not.toContain('lg:grid-cols-3')
    // Citations partagent la grille des Médailles.
    expect(grid.contains(screen.getByTestId('citations'))).toBe(true)
    // Le bloc Médias n'est PAS dans cette grille…
    const mediaTab = screen.getByTestId('media-tab')
    expect(grid.contains(mediaTab)).toBe(false)
    // …c'est le DERNIER bloc de contenu de la pile summary, sa propre section titrée, frère de la
    // section « Récompenses » qui porte la grille (pleine largeur) ; la section repliée « Temps forts » le suit.
    const rewardsSection = grid.closest('section') as HTMLElement
    const summaryStack = rewardsSection.parentElement as HTMLElement
    const mediaSection = mediaTab
    expect(mediaSection.parentElement).toBe(summaryStack)
    const highlights = screen.getByTestId('highlights-section')
    expect(mediaSection.nextElementSibling).toBe(highlights)
    expect(summaryStack.lastElementChild).toBe(highlights)
    expect(screen.getByText('Médias')).toBeInTheDocument()
    expect(screen.getByText('Récompenses')).toBeInTheDocument()
  })
})

describe('MatchViewPage — zone de messages unique', () => {
  const vue = (over: Record<string, unknown> = {}, header: Record<string, unknown> = {}) => {
    hoisted.matchView.isError = false
    hoisted.matchView.error = null
    hoisted.matchView.data = {
      header: { map_ui: 'Forest', mode_ui: 'Slayer', start_time_label: null, ...header },
      rank: null,
      summary_tab: { kpis: {}, expected_stats: null, medals: [], citations: [] },
      combat_tab: {},
      team_tab: {},
      media_tab: { media_items: [] },
      citations_tab: { native_commendations: [] },
      radar: null,
      ...over,
    }
  }
  const INDISPONIBLE = "Une partie de ce match n'a pas pu être lue."
  const ABSENTES = 'Données absentes pour ce match :'

  it('la zone se place sous l\'en-tête et avant la barre d\'onglets, et il n\'y en a qu\'une', () => {
    vue({ is_partial: true, partial_reasons: ['scoreboard_unavailable'] }, { analysis_pending: true })
    renderWithProviders(<MatchViewPage />)

    const zones = screen.getAllByTestId('match-notices')
    expect(zones).toHaveLength(1)
    const header = screen.getByTestId('header-card')
    // Depuis le 2026-11-29 la navigation entre matchs est sur la ligne du fil d'Ariane (emplacement `action`)
    // et les onglets sont des `tab` : l'ordre vérifié est le même, sur les nouveaux repères.
    const navbar = screen.getByTestId('breadcrumb')
    const onglets = screen.getByRole('tab', { name: MATCH_VIEW_TEXT.fr.tabGeneral })
    expect(header.compareDocumentPosition(zones[0]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(zones[0].compareDocumentPosition(onglets) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // Plus rien au-dessus de la barre de navigation.
    expect(navbar.compareDocumentPosition(zones[0]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('source en panne : message d\'erreur factuel, avec le nouvel essai automatique, sans « réessaie plus tard »', () => {
    vue({ is_partial: true, partial_reasons: ['scoreboard_unavailable'] })
    renderWithProviders(<MatchViewPage />)

    const message = screen.getByTestId('match-notice-unavailable')
    expect(message).toHaveAttribute('role', 'status')
    expect(message.className).toContain('border-destructive')
    expect(message).toHaveTextContent(INDISPONIBLE)
    expect(message).toHaveTextContent('Nouvel essai automatique')
    expect(screen.queryByText(/réessaie(z)? plus tard|réessayez plus tard/i)).not.toBeInTheDocument()
    expect(screen.queryByTestId('match-notice-partial')).not.toBeInTheDocument()
  })

  it('chargeur sans raison dédiée en panne (section_unavailable) : même message', () => {
    vue({ is_partial: true, partial_reasons: ['section_unavailable'] })
    renderWithProviders(<MatchViewPage />)
    expect(screen.getByText(INDISPONIBLE)).toBeInTheDocument()
  })

  it('panne ET source vide : l\'erreur prime, le message « données absentes » disparaît', () => {
    vue({ is_partial: true, partial_reasons: ['scoreboard_unavailable', 'events_empty'] })
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText(INDISPONIBLE)).toBeInTheDocument()
    expect(screen.queryByText(ABSENTES)).not.toBeInTheDocument()
  })

  it('source vide seule : « Données absentes pour ce match : » et la liste, pas d\'erreur', () => {
    vue({ is_partial: true, partial_reasons: ['scoreboard_empty'] })
    renderWithProviders(<MatchViewPage />)

    const message = screen.getByTestId('match-notice-partial')
    expect(message.className).toContain('border-warning')
    expect(message).toHaveTextContent(ABSENTES)
    expect(
      screen.getByText('Le tableau des scores et les stats individuelles sont indisponibles'),
    ).toBeInTheDocument()
    expect(screen.queryByTestId('match-notice-unavailable')).not.toBeInTheDocument()
  })

  it('analyse : « en cours » seulement quand un décodage porte sur ce match, sinon « en attente »', () => {
    vue({}, { analysis_pending: true, analysis_state: 'in_progress', analysis_pending_parts: ['kill_source', 'replay'] })
    const { unmount } = renderWithProviders(<MatchViewPage />)
    let message = screen.getByTestId('match-notice-analysis')
    expect(message.className).toContain('border-info')
    expect(message).toHaveTextContent('Analyse du film en cours')
    expect(message).toHaveTextContent('Frags assistés, arme de chaque frag · Rejeu 2D')
    expect(message).not.toHaveTextContent('Citations')
    expect(message).toHaveTextContent('Mise à jour automatique')
    unmount()

    vue({}, { analysis_pending: true, analysis_state: 'queued', analysis_pending_parts: ['citations'] })
    renderWithProviders(<MatchViewPage />)
    message = screen.getByTestId('match-notice-analysis')
    expect(message).toHaveTextContent('Analyse du film en attente')
    expect(message).not.toHaveTextContent('en cours')
    expect(message).toHaveTextContent('Citations')
  })

  it('analyse finie ou signal absent : aucune zone', () => {
    for (const flag of [false, undefined]) {
      vue({}, { analysis_pending: flag })
      const { unmount } = renderWithProviders(<MatchViewPage />)
      expect(screen.queryByTestId('match-notices')).not.toBeInTheDocument()
      unmount()
    }
  })

  it('confidentialité : garde sa sémantique (alerte), dans la même zone, après les autres messages', () => {
    vue(
      { privacy_warning: { level: 'partial', message: 'Profil partiellement privé.' } },
      { analysis_pending: true, analysis_state: 'queued', analysis_pending_parts: ['replay'] },
    )
    renderWithProviders(<MatchViewPage />)

    const zone = screen.getByTestId('match-notices')
    const alerte = screen.getByRole('alert')
    expect(zone.contains(alerte)).toBe(true)
    expect(alerte).toHaveTextContent('Profil partiellement privé.')
    const analyse = screen.getByTestId('match-notice-analysis')
    expect(analyse.compareDocumentPosition(alerte) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})
