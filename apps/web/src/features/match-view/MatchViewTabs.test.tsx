/**
 * Page match — 4 onglets « Général / Chronologie / Armes et terrain / Joueurs ».
 *
 * Le troisième onglet a été ajouté le 2026-09-19 sous le nom « Contrôle » : il
 * prend à Chronologie les blocs qui disent QUI A TENU QUOI. Il s'appelle « Armes et terrain »
 * (`arsenal`) depuis le 2026-09-22 et a repris de Général la répartition des frags et la distance
 * des frags ; depuis le 2026-10-07 il porte les cartes de l'Emprise du match (contrôle des
 * ressources, prises par joueur, frags et rendement par ressource, isolement par joueur).
 *
 * Couvre : la rétro-compat des deep-links (`?tab=details` → Chronologie et
 * `?tab=control` → Armes et terrain, résolus au décodage par le schéma de recherche de la
 * route, sans redirection), la répartition des sections entre les onglets, les titres de
 * section de Général et d'Armes et terrain, et le fait que les deux calques de film ne
 * sont tirés que lorsque l'onglet qui les affiche est actif — les événements d'objectif sur
 * Chronologie, les positions sur Armes et terrain.
 *
 * Les feuilles lourdes (charts ECharts, tables) sont mockées : seule la structure
 * des onglets est testée ici.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { screen } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { MatchViewPage } from './MatchViewPage'
import { resolveMatchViewTab } from './tabs'
import { Route as MatchLayoutRoute } from '@/routes/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId'

const hoisted = vi.hoisted(() => {
  /** Répartition de frags non vide : `hasMatchFragData` (le VRAI prédicat) y répond oui. */
  const fragDistribution = { total_kills: 4, classes: [{ class: 'shoulder', kills: 4 }] }
  return {
  fragDistribution,
  search: {} as { tab?: string },
  objectiveEventsCalls: [] as unknown[][],
  positionsCalls: [] as unknown[][],
  // Prédicats de rendu des blocs qui dépendent d'une capability ou de l'artefact de rejeu :
  // pilotés par test, puisque c'est EUX qui décident si un titre de section se pose.
  blocks: { killDistance: true, equipment: true, emprise: true },
  /** Artefact de rejeu : truthy = « un film existe » (son contenu est sans objet ici). */
  replayDoc: {} as unknown,
  matchView: {
    data: {
      header: { map_ui: 'Forest', mode_ui: 'Slayer', start_time_label: null, replay_available: false },
      rank: null,
      summary_tab: { kpis: {}, expected_stats: null, medals: [], citations: [] },
      combat_tab: { frag_distribution: fragDistribution } as Record<string, unknown>,
      team_tab: {},
      media_tab: { media_items: [{ file_path: 'c1.png' }] },
      citations_tab: { native_commendations: [] },
      radar: null,
    } as unknown,
    isPending: false,
    isError: false,
    error: null as unknown,
    refetch: vi.fn(),
  },
  }
})

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'test-player', matchId: 'm1' }),
    useSearch: () => hoisted.search,
    useNavigate: () => vi.fn(),
    useRouter: () => ({ history: { length: 1, back: vi.fn() } }),
  }
})

vi.mock('./queries', () => ({
  useMatchView: () => hoisted.matchView,
  useMatchObjectiveEvents: (...args: unknown[]) => {
    hoisted.objectiveEventsCalls.push(args)
    return { data: undefined }
  },
  useMatchPositions: (...args: unknown[]) => {
    hoisted.positionsCalls.push(args)
    return { data: undefined }
  },
}))

vi.mock('@/features/friends/queries', () => ({
  useFriendGamertags: () => [],
}))

// availableTitles vide → useCapability (FeatureGate) fail-open.
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: (
    selector: (s: { locale: 'fr' | 'en'; availableTitles: unknown[]; currentTitleSlug: string }) => unknown,
  ) => selector({ locale: 'fr', availableTitles: [], currentTitleSlug: 'halo_infinite' }),
}))

// Feuilles mockées — en-tête et onglet Général.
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
// Le bloc Médias porte son titre (SectionCard) : le mock rend la carte à titre.
vi.mock('./MatchMediaTab', () => ({
  MatchMediaTab: () => (
    <section data-testid="media-tab">
      <h3>Médias</h3>
    </section>
  ),
}))

// Feuilles mockées — onglet Chronologie.
vi.mock('./MatchImpactBadgesBar', () => ({
  MatchImpactBadgesBar: () => <div data-testid="impact-badges" />,
}))
vi.mock('./MatchKDCumulChart', () => ({ MatchKDCumulChart: () => <div data-testid="kd-cumul" /> }))
vi.mock('./MatchScoreCurveChart', () => ({
  MatchScoreCurveChart: () => <div data-testid="score-curve" />,
}))
vi.mock('./MatchScoreDeltaChart', () => ({ MatchScoreDeltaChart: () => <div data-testid="score-delta" /> }))
vi.mock('./MatchNumbersAdvantageChart', () => ({
  MatchNumbersAdvantageChart: () => <div data-testid="numbers-advantage" />,
}))
vi.mock('./MatchTugOfWarChart', () => ({ MatchTugOfWarChart: () => <div data-testid="tug-of-war" /> }))
vi.mock('./MatchCadenceChart', () => ({ MatchCadenceChart: () => <div data-testid="cadence" /> }))
vi.mock('@/features/engagement/EngagementMatchSection', () => ({
  EngagementMatchSection: () => <div data-testid="engagement" />,
}))

// Feuilles mockées — onglet « Armes et terrain » : frags et distance, puis l'Emprise du match, l'usage
// d'équipements et les positions.
// Chaque bloc expose SON prédicat de rendu : le parent le lit pour poser (ou non) son titre
// de section. Les mocks conservent donc le prédicat — le VRAI quand il est pur
// (`hasMatchFragData`, `hasPositions`), un pilotable sinon (capability, artefact de rejeu).
vi.mock('./MatchFragCard', () => ({ MatchFragCard: () => <div data-testid="frag-card" /> }))
vi.mock('./MatchKillDistanceSection', () => ({
  MatchKillDistanceSection: () => <div data-testid="kill-distance" />,
}))
vi.mock('./MatchPositionsHeatmap', () => ({
  MatchPositionsHeatmap: () => <div data-testid="positions-heatmap" />,
}))
// Les prédicats PURS restent les vrais (c'est la donnée de la fixture qui décide) ; seule la
// capability du titre est pilotée.
vi.mock('./blockPredicates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./blockPredicates')>()),
  useHasKillDistanceSection: () => hoisted.blocks.killDistance,
}))
vi.mock('@/features/match-replay/MatchEquipmentUsageSection', () => ({
  MatchEquipmentUsageSection: () => <div data-testid="equipment-usage" />,
}))
// Les cartes de l'Emprise : leur présence est pilotée (les modèles ont leurs propres tests).
vi.mock('./useMatchEmprise', () => ({
  useMatchEmprise: () => {
    const on = hoisted.blocks.emprise
    return {
      present: { control: on, sheets: on, production: on, yield: on, lives: on },
      control: on && <div data-testid="emprise-control" />,
      sheets: on && <div data-testid="emprise-sheets" />,
      production: on && <div data-testid="emprise-production" />,
      yieldCard: on && <div data-testid="emprise-yield" />,
      lives: on && <div data-testid="emprise-lives" />,
    }
  },
}))
// La mesure de rejeu se rebâtit chez le parent depuis l'artefact en cache : ici
// le document est un jeton de présence et les constructeurs rendent un objet opaque — seul
// compte le prédicat mocké ci-dessus.
vi.mock('@/lib/replay/queries', () => ({ useMatchReplay: () => ({ data: hoisted.replayDoc }) }))
vi.mock('@/features/match-replay/model/equipmentUsageLogic', () => ({
  buildEquipmentUsage: () => ({}),
  hasEquipmentUsage: () => hoisted.blocks.equipment,
}))

// Feuilles mockées — onglet Joueurs.
vi.mock('./MatchNemesisCards', () => ({ MatchNemesisCards: () => <div data-testid="nemesis" /> }))
vi.mock('./MatchAntagonistChart', () => ({
  MatchAntagonistChart: () => <div data-testid="antagonist" />,
}))
vi.mock('./MatchFragDiffChart', () => ({ MatchFragDiffChart: () => <div data-testid="frag-diff" /> }))
vi.mock('./MatchScoreboard', () => ({ MatchScoreboard: () => <div data-testid="scoreboard" /> }))
vi.mock('./MatchEncountersTable', () => ({
  MatchEncountersTable: () => <div data-testid="encounters" />,
}))

const SECTION_FLOW = 'Déroulé du match'
const SECTION_DUELS = 'Duels & confrontations'
const SECTION_SCOREBOARD = 'Tableau des scores'
const SECTION_ENCOUNTERS = 'Historique des rencontres'
// Titres de section posés le 2026-09-22 (gabarit `DetailSection`).
const SECTION_COMBAT = 'Combat'
const SECTION_REWARDS = 'Récompenses'
const SECTION_MEDIA = 'Médias'
const SECTION_KILLS_WEAPONS = 'Frags et armes'
const SECTION_EQUIPMENT_TERRAIN = 'Équipement et terrain'
/** Les blocs de « Équipement et terrain », dans l'ordre de l'écran (plan, §3 : D, E, F, G, H, I, J). */
const TERRAIN_ORDER = [
  'emprise-control',
  'emprise-sheets',
  'equipment-usage',
  'emprise-production',
  'emprise-yield',
  'emprise-lives',
  'positions-heatmap',
]

beforeEach(() => {
  hoisted.search = {}
  hoisted.objectiveEventsCalls = []
  hoisted.positionsCalls = []
  hoisted.blocks = { killDistance: true, equipment: true, emprise: true }
  hoisted.replayDoc = {}
  ;(hoisted.matchView.data as { combat_tab: Record<string, unknown> }).combat_tab = {
    frag_distribution: hoisted.fragDistribution,
  }
  ;(hoisted.matchView.data as { media_tab: { media_items: unknown[] } }).media_tab = {
    media_items: [{ file_path: 'c1.png' }],
  }
})

describe('resolveMatchViewTab — ids canoniques et alias', () => {
  it('accepte les quatre ids canoniques', () => {
    expect(resolveMatchViewTab('summary')).toBe('summary')
    expect(resolveMatchViewTab('chronology')).toBe('chronology')
    expect(resolveMatchViewTab('arsenal')).toBe('arsenal')
    expect(resolveMatchViewTab('players')).toBe('players')
  })

  it('résout l\'ancien deep-link `details` vers Chronologie', () => {
    expect(resolveMatchViewTab('details')).toBe('chronology')
  })

  it('résout l\'ancien deep-link `control` vers Armes et terrain', () => {
    expect(resolveMatchViewTab('control')).toBe('arsenal')
  })

  it('retombe sur `summary` pour une valeur inconnue ou absente', () => {
    expect(resolveMatchViewTab('nope')).toBe('summary')
    expect(resolveMatchViewTab(undefined)).toBe('summary')
    expect(resolveMatchViewTab(null)).toBe('summary')
    expect(resolveMatchViewTab(42)).toBe('summary')
  })
})

describe('schéma de recherche de la route match', () => {
  const parse = (search: Record<string, unknown>) =>
    (MatchLayoutRoute.options.validateSearch as { parse: (v: unknown) => { tab?: string } }).parse(
      search,
    )

  it('`tab=details` est accepté et résolu vers `chronology` (pas de redirection)', () => {
    expect(parse({ tab: 'details' }).tab).toBe('chronology')
  })

  it('`tab=control` est accepté et résolu vers `arsenal` (pas de redirection)', () => {
    expect(parse({ tab: 'control' }).tab).toBe('arsenal')
  })

  it('laisse passer les quatre ids canoniques', () => {
    expect(parse({ tab: 'summary' }).tab).toBe('summary')
    expect(parse({ tab: 'chronology' }).tab).toBe('chronology')
    expect(parse({ tab: 'arsenal' }).tab).toBe('arsenal')
    expect(parse({ tab: 'players' }).tab).toBe('players')
  })

  it('`tab` absent reste absent (aucun `?tab=` ajouté aux liens)', () => {
    expect(parse({}).tab).toBeUndefined()
  })

  it('une valeur inconnue retombe sur `summary`', () => {
    expect(parse({ tab: 'zzz' }).tab).toBe('summary')
  })
})

describe('MatchViewPage — barre des 4 onglets', () => {
  // Depuis le 2026-11-29 la ligne d'onglets est le composant partagé StickyTabBar : ses boutons portent le
  // rôle `tab` (et non plus `button`), l'onglet courant porte `aria-selected`.
  it('affiche Général, Chronologie, Armes et terrain et Joueurs (FR)', () => {
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByRole('tab', { name: 'Général' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Chronologie' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Armes et terrain' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Joueurs' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Général' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'Joueurs' })).toHaveAttribute('aria-selected', 'false')
    expect(screen.queryByRole('tab', { name: 'Détails' })).not.toBeInTheDocument()
    expect(screen.queryByRole('tab', { name: 'Contrôle' })).not.toBeInTheDocument()
  })
})

describe('MatchViewPage — contenu par onglet', () => {
  it('onglet Général (défaut) : aucune section de Chronologie ni de Joueurs', () => {
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByTestId('summary-cards')).toBeInTheDocument()
    for (const title of [SECTION_FLOW, SECTION_DUELS, SECTION_SCOREBOARD, SECTION_ENCOUNTERS]) {
      expect(screen.queryByText(title)).not.toBeInTheDocument()
    }
  })

  it('onglet Général : ses trois titres de section, et la bande de KPI sans titre', () => {
    renderWithProviders(<MatchViewPage />)

    for (const title of [SECTION_COMBAT, SECTION_REWARDS, SECTION_MEDIA]) {
      expect(screen.getByText(title)).toBeInTheDocument()
    }
    // La bande de KPI ouvre l'onglet SANS titre au-dessus : elle est le premier enfant de
    // la pile, avant la section « Combat » (comme l'accueil).
    const cards = screen.getByTestId('summary-cards')
    const stack = cards.parentElement as HTMLElement
    expect(stack.firstElementChild).toBe(cards)
    expect(screen.getByText(SECTION_COMBAT).closest('section')?.parentElement).toBe(stack)
    // Les deux blocs partis vers « Armes et terrain » le 2026-09-22 ne sont plus ici.
    for (const id of ['frag-card', 'kill-distance']) {
      expect(screen.queryByTestId(id)).not.toBeInTheDocument()
    }
  })

  it('onglet Chronologie : déroulé du match seul, avec ses blocs', () => {
    hoisted.search = { tab: 'chronology' }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText(SECTION_FLOW)).toBeInTheDocument()
    for (const id of ['impact-badges', 'kd-cumul', 'score-curve', 'score-delta', 'numbers-advantage', 'tug-of-war', 'cadence', 'engagement']) {
      expect(screen.getByTestId(id)).toBeInTheDocument()
    }
    // Les blocs d'« Armes et terrain » ne sont pas sur cet onglet.
    for (const id of ['positions-heatmap', 'equipment-usage', 'emprise-control']) {
      expect(screen.queryByTestId(id)).not.toBeInTheDocument()
    }
    expect(screen.queryByTestId('summary-cards')).not.toBeInTheDocument()
    for (const title of [SECTION_DUELS, SECTION_SCOREBOARD, SECTION_ENCOUNTERS]) {
      expect(screen.queryByText(title)).not.toBeInTheDocument()
    }
  })

  it('onglet Armes et terrain : frags, distance, équipement, armes et terrain, et rien d’autre', () => {
    hoisted.search = { tab: 'arsenal' }
    renderWithProviders(<MatchViewPage />)

    for (const id of ['frag-card', 'kill-distance', ...TERRAIN_ORDER]) {
      expect(screen.getByTestId(id)).toBeInTheDocument()
    }
    expect(screen.queryByText(SECTION_FLOW)).not.toBeInTheDocument()
    expect(screen.queryByTestId('summary-cards')).not.toBeInTheDocument()
    expect(screen.queryByTestId('kd-cumul')).not.toBeInTheDocument()
  })

  it('onglet Armes et terrain : deux titres de section, chacun sur ses blocs', () => {
    hoisted.search = { tab: 'arsenal' }
    renderWithProviders(<MatchViewPage />)

    const kills = screen.getByText(SECTION_KILLS_WEAPONS).closest('section') as HTMLElement
    for (const id of ['frag-card', 'kill-distance']) {
      expect(kills.contains(screen.getByTestId(id))).toBe(true)
    }
    const terrain = screen.getByText(SECTION_EQUIPMENT_TERRAIN).closest('section') as HTMLElement
    for (const id of TERRAIN_ORDER) {
      expect(terrain.contains(screen.getByTestId(id))).toBe(true)
    }
    // Aucun titre de l'onglet Général n'a suivi les deux blocs déplacés.
    for (const title of [SECTION_COMBAT, SECTION_REWARDS, SECTION_MEDIA]) {
      expect(screen.queryByText(title)).not.toBeInTheDocument()
    }
  })
})

describe('un titre de section ne se pose jamais au-dessus de rien', () => {
  it('Armes et terrain, titre sans positions de frag et match sans frag : état vide nommé', () => {
    hoisted.search = { tab: 'arsenal' }
    hoisted.blocks = { killDistance: false, equipment: false, emprise: false }
    hoisted.replayDoc = undefined
    ;(hoisted.matchView.data as { combat_tab: Record<string, unknown> }).combat_tab = {}
    renderWithProviders(<MatchViewPage />)

    for (const title of [SECTION_KILLS_WEAPONS, SECTION_EQUIPMENT_TERRAIN]) {
      expect(screen.queryByText(title)).not.toBeInTheDocument()
    }
    expect(screen.getByText("Aucune donnée d'armes ni de film pour ce match")).toBeInTheDocument()
  })

  it('Armes et terrain, des frags mais aucun film : « Frags et armes » seul', () => {
    hoisted.search = { tab: 'arsenal' }
    hoisted.blocks = { killDistance: false, equipment: false, emprise: false }
    hoisted.replayDoc = undefined
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText(SECTION_KILLS_WEAPONS)).toBeInTheDocument()
    expect(screen.getByTestId('frag-card')).toBeInTheDocument()
    expect(screen.queryByText(SECTION_EQUIPMENT_TERRAIN)).not.toBeInTheDocument()
    expect(screen.queryByTestId('equipment-usage')).not.toBeInTheDocument()
    expect(
      screen.queryByText("Aucune donnée d'armes ni de film pour ce match"),
    ).not.toBeInTheDocument()
  })

  it('Général sans média : le titre « Médias » et le bloc restent (le bloc écrit son état vide)', () => {
    ;(hoisted.matchView.data as { media_tab: { media_items: unknown[] } }).media_tab = {
      media_items: [],
    }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText(SECTION_MEDIA)).toBeInTheDocument()
    expect(screen.getByTestId('media-tab')).toBeInTheDocument()
    expect(screen.getByText(SECTION_COMBAT)).toBeInTheDocument()
    expect(screen.getByText(SECTION_REWARDS)).toBeInTheDocument()
  })

  it('onglet Joueurs : duels, tableau des scores et rencontres', () => {
    hoisted.search = { tab: 'players' }
    renderWithProviders(<MatchViewPage />)

    expect(screen.getByText(SECTION_DUELS)).toBeInTheDocument()
    expect(screen.getByText(SECTION_SCOREBOARD)).toBeInTheDocument()
    expect(screen.getByText(SECTION_ENCOUNTERS)).toBeInTheDocument()
    for (const id of ['nemesis', 'antagonist', 'frag-diff', 'scoreboard', 'encounters']) {
      expect(screen.getByTestId(id)).toBeInTheDocument()
    }
    expect(screen.queryByText(SECTION_FLOW)).not.toBeInTheDocument()
    expect(screen.queryByTestId('summary-cards')).not.toBeInTheDocument()
  })
})

describe('MatchViewPage — chaque calque de film est tiré par le SEUL onglet qui le consomme', () => {
  it('onglet Général : les deux queries sont désactivées', () => {
    renderWithProviders(<MatchViewPage />)

    expect(hoisted.objectiveEventsCalls[0]).toEqual(['test-player', 'm1', false])
    expect(hoisted.positionsCalls[0]).toEqual(['test-player', 'm1', false])
  })

  it('onglet Joueurs : les deux queries restent désactivées', () => {
    hoisted.search = { tab: 'players' }
    renderWithProviders(<MatchViewPage />)

    expect(hoisted.objectiveEventsCalls[0]).toEqual(['test-player', 'm1', false])
    expect(hoisted.positionsCalls[0]).toEqual(['test-player', 'm1', false])
  })

  it('onglet Chronologie : les événements d’objectif seuls', () => {
    hoisted.search = { tab: 'chronology' }
    renderWithProviders(<MatchViewPage />)

    expect(hoisted.objectiveEventsCalls[0]).toEqual(['test-player', 'm1', true])
    expect(hoisted.positionsCalls[0]).toEqual(['test-player', 'm1', false])
  })

  it('onglet Armes et terrain : les positions seules', () => {
    hoisted.search = { tab: 'arsenal' }
    renderWithProviders(<MatchViewPage />)

    expect(hoisted.objectiveEventsCalls[0]).toEqual(['test-player', 'm1', false])
    expect(hoisted.positionsCalls[0]).toEqual(['test-player', 'm1', true])
  })
})
