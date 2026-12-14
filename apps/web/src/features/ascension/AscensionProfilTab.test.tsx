/**
 * Onglet « Profil » : états (chargement, erreur, profil en construction, prêt), mention d'élargissement,
 * changement de période porté par l'adresse, blocs facultatifs.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, cleanup, fireEvent, within } from '@testing-library/react'
import type { AscensionProfile } from './types'

const mockShellState = {
  currentPlayer: { player_slug: 'demo-player', gamertag: 'DemoPlayer' } as { player_slug: string; gamertag: string } | null,
  currentTitleSlug: 'halo_infinite',
  locale: 'fr' as 'fr' | 'en',
}
vi.mock('@/stores/appShellStore', () => ({
  useAppShellStore: <T,>(selector: (s: typeof mockShellState) => T) => selector(mockShellState),
}))

const navigate = vi.fn()
const searchState: { fenetre?: string; perimetre?: string } = {}
vi.mock('@tanstack/react-router', () => ({
  useSearch: () => searchState,
  useNavigate: () => navigate,
}))

const query: { data: AscensionProfile | undefined; isLoading: boolean; isError: boolean } = {
  data: undefined,
  isLoading: false,
  isError: false,
}
const useAscensionProfile = vi.fn<(slug: string, window: string, scope: string) => typeof query>(() => query)
vi.mock('./profil/queries', () => ({
  useAscensionProfile: (slug: string, window: string, scope: string) => useAscensionProfile(slug, window, scope),
}))

vi.mock('@/components/charts/BarGroupedChart', () => ({
  BarGroupedChart: () => <div data-testid="session-chart" />,
}))

import { AscensionProfilTab } from './AscensionProfilTab'

const ready = (over: Partial<AscensionProfile> = {}): AscensionProfile => ({
  contexts: [{ kind: 'map', key: 'a', label: 'Carte A', matches: 12, win_rate_gap: 0.12 }],
  dimension_history: [],
  scope: 'all',
  scope_matches: { all: 40, ranked: 10, social: 30 },
  weapon_ranges: [],
  dimensions: [
    {
      key: 'combat',
      label: 'Combat',
      position: 60,
      previous_position: 50,
      measures: [
        { key: 'fda', label: 'FDA moyenne', value: 6, reference: 5, position: 62, higher_is_better: true, matches: 40, source: 'api', unit: 'count' },
      ],
    },
  ],
  enough_data: true,
  next_tier: {
    scale: 'lusr',
    current: { label: 'Or', value: 1 },
    next: { label: 'Platine', value: 2 },
    gap: 1,
    components: [{ key: 'a', label: 'Précision', gain: 2 }],
  },
  session_curve: [{ rank: 1, fda: 3 }],
  strengths: [{ kind: 'level', label: 'FDA moyenne', measure_key: 'fda', value: 6, reference: 5 }],
  to_improve: [],
  levers: [],
  type: { key: 'slayer', label: 'Tireur' },
  window: { film_matches: 10, from: '2026-01-01', matches: 40, to: '2026-03-01', widened: false },
  ...over,
})

describe('AscensionProfilTab', () => {
  beforeEach(() => {
    cleanup()
    navigate.mockClear()
    useAscensionProfile.mockClear()
    mockShellState.currentPlayer = { player_slug: 'demo-player', gamertag: 'DemoPlayer' }
    mockShellState.locale = 'fr'
    delete searchState.fenetre
    delete searchState.perimetre
    query.data = undefined
    query.isLoading = false
    query.isError = false
  })

  it('demande un joueur quand aucun n est choisi', () => {
    mockShellState.currentPlayer = null
    render(<AscensionProfilTab />)
    expect(screen.getByText(/joueur/i)).toBeInTheDocument()
  })

  it('affiche le chargement avec le sélecteur de période', () => {
    query.isLoading = true
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-state')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /90/ })).toBeInTheDocument()
  })

  it('affiche l erreur', () => {
    query.isError = true
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-state')).toHaveTextContent(/n'a pas pu être chargé/)
  })

  it('lit la période dans l adresse et à défaut prend 90 jours', () => {
    query.isLoading = true
    render(<AscensionProfilTab />)
    expect(useAscensionProfile).toHaveBeenLastCalledWith('demo-player', '90d', 'all')
    cleanup()
    searchState.fenetre = '12m'
    render(<AscensionProfilTab />)
    expect(useAscensionProfile).toHaveBeenLastCalledWith('demo-player', '12m', 'all')
  })

  it('profil en construction : bloc d état, aucune dimension', () => {
    query.data = ready({ enough_data: false })
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-brief')).toBeInTheDocument()
    expect(screen.queryByTestId('profil-type')).not.toBeInTheDocument()
    expect(screen.queryByTestId('session-chart')).not.toBeInTheDocument()
  })

  it('profil prêt : type, faits, courbe de session', () => {
    query.data = ready()
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-type')).toHaveTextContent('Tireur')
    expect(screen.getByTestId('profil-strengths')).toHaveTextContent('FDA moyenne')
    expect(screen.getByTestId('session-chart')).toBeInTheDocument()
    expect(screen.queryByTestId('profil-widened')).not.toBeInTheDocument()
  })

  it('profil sans mesure sous les seuils : les leviers de la note remplissent le bloc à travailler', () => {
    query.data = ready({
      levers: [
        {
          key: 'kills_vs_expected',
          label: 'Frags attendus',
          gain: 3.2,
          matches: 12,
          sub_levers: [
            { key: 'first_blood_balance', label: 'Premier sang', dimension: 'duels', value: 1.5, reference: 2.5, position: 12 },
          ],
        },
        { key: 'deaths_vs_expected', label: 'Morts attendues', gain: 2.1, matches: 1, sub_levers: [] },
        { key: 'win_factor', label: 'Victoires', gain: 1.4, sub_levers: [] },
      ],
    })
    render(<AscensionProfilTab />)
    const block = screen.getByTestId('profil-to-work')
    expect(block).toHaveTextContent('Levier vers Platine')
    expect(block).toHaveTextContent('Frags attendus')
    expect(block).toHaveTextContent('+3,2 pts par match')
    expect(block).toHaveTextContent('environ 12 matchs')
    expect(block).toHaveTextContent('environ 1 match')
    expect(block).not.toHaveTextContent('Victoires')
    const subs = screen.getByTestId('profil-sub-levers-kills_vs_expected')
    expect(subs).toHaveTextContent('Premier sang')
    expect(subs).toHaveTextContent('autres joueurs')
    // Colonne étroite : le nom garde une largeur minimale (pas de coupure mot par mot) et la valeur, avec sa
    // mention, passe sous le nom au lieu d'être rognée.
    const name = within(block).getByText('Frags attendus')
    expect(name.className).toContain('min-w-[10rem]')
    expect(name.parentElement?.className).toContain('flex-wrap')
    expect(screen.queryByTestId('profil-sub-levers-deaths_vs_expected')).not.toBeInTheDocument()
    expect(block).not.toHaveTextContent(/Aucun point à travailler/)
  })

  it('une mesure classée sous un levier affiché n est pas répétée dans la liste du bas', () => {
    query.data = ready({
      to_improve: [
        { kind: 'level', label: 'Premier sang', measure_key: 'first_blood_balance', value: 1.5, reference: 2.5 },
        { kind: 'level', label: 'Assistances', measure_key: 'assists', value: 1, reference: 2 },
      ],
      levers: [
        {
          key: 'kills_vs_expected',
          label: 'Frags attendus',
          gain: 3.2,
          sub_levers: [
            { key: 'first_blood_balance', label: 'Premier sang', dimension: 'duels', value: 1.5, reference: 2.5, position: 12, to_improve_kind: 'level' },
          ],
        },
      ],
    })
    render(<AscensionProfilTab />)
    const block = screen.getByTestId('profil-to-work')
    expect(screen.getByTestId('profil-sub-levers-kills_vs_expected')).toHaveTextContent('Premier sang')
    expect(block.textContent?.match(/Premier sang/g)).toHaveLength(1)
    expect(block).toHaveTextContent('Assistances')
  })

  it('sans levier ni mesure à travailler : l état vide reste', () => {
    query.data = ready()
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-to-work')).toHaveTextContent('Aucun point à travailler')
  })

  it('signale une période élargie et omet la courbe absente', () => {
    query.data = ready({
      session_curve: null,
      window: { film_matches: 0, from: '2026-01-01', matches: 40, to: '2026-03-01', widened: true },
    })
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-widened')).toBeInTheDocument()
    expect(screen.queryByTestId('session-chart')).not.toBeInTheDocument()
  })

  it('changer de période met à jour l adresse sans empiler l historique', () => {
    query.data = ready()
    render(<AscensionProfilTab />)
    fireEvent.click(screen.getByRole('button', { name: '30 jours' }))
    expect(navigate).toHaveBeenCalledTimes(1)
    const arg = navigate.mock.calls[0][0] as { search: (p: object) => object; replace: boolean }
    expect(arg.replace).toBe(true)
    expect(arg.search({ autre: 1 })).toEqual({ autre: 1, fenetre: '30d' })
  })

  it('lit le périmètre dans l adresse et à défaut prend tous les matchs', () => {
    query.isLoading = true
    render(<AscensionProfilTab />)
    expect(useAscensionProfile).toHaveBeenLastCalledWith('demo-player', '90d', 'all')
    cleanup()
    searchState.perimetre = 'ranked'
    render(<AscensionProfilTab />)
    expect(useAscensionProfile).toHaveBeenLastCalledWith('demo-player', '90d', 'ranked')
  })

  it('le sélecteur de périmètre montre les comptes, grise un périmètre vide et met l adresse à jour', () => {
    query.data = ready({ scope_matches: { all: 40, ranked: 0, social: 12 } })
    render(<AscensionProfilTab />)
    const group = screen.getByRole('group', { name: 'Périmètre des matchs' })
    expect(group).toHaveTextContent('Tout (40)')
    expect(screen.getByRole('button', { name: 'Classé (0)' })).toBeDisabled()
    const social = screen.getByRole('button', { name: 'Hors classé (12)' })
    expect(social).toBeEnabled()
    expect(social).toHaveAttribute('title', expect.stringContaining('en construction'))
    fireEvent.click(social)
    const arg = navigate.mock.calls[0][0] as { search: (p: object) => object; replace: boolean }
    expect(arg.replace).toBe(true)
    expect(arg.search({ fenetre: '30d' })).toEqual({ fenetre: '30d', perimetre: 'social' })
  })

  it('pose le sélecteur de périmètre, sans comptes, sur le chargement', () => {
    query.isLoading = true
    render(<AscensionProfilTab />)
    expect(screen.getByRole('button', { name: 'Classé' })).toBeEnabled()
  })

  it('sans palier classé, le bloc du palier classé reste, en état vide', () => {
    query.data = ready()
    render(<AscensionProfilTab />)
    const bloc = screen.getByTestId('profil-tier-ranked')
    expect(bloc).toHaveTextContent('Ce qui sépare du palier suivant, parties classées')
    expect(bloc).toHaveTextContent('Aucun palier classé à afficher')
  })

  it('avec un palier classé, le bloc le montre', () => {
    query.data = ready({
      next_tier_ranked: { playlist_label: 'Arène', current: { label: 'Or V', value: 1 }, next: { label: 'Or VI', value: 2 }, gap: 12 },
    })
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-tier-ranked')).toHaveTextContent('12 pts de CSR')
  })

  it('composantes toutes nulles : état vide dans le bloc du palier, jamais trois zéros', () => {
    query.data = ready({
      next_tier: {
        scale: 'lusr',
        current: { label: 'Or V', value: 1 },
        next: { label: 'Or VI', value: 2 },
        gap: 18,
        components: [
          { key: 'a', label: 'Facteur de victoire', gain: 0.01 },
          { key: 'b', label: 'Frags par rapport à l attendu', gain: 0.02 },
        ],
      },
    })
    render(<AscensionProfilTab />)
    const bloc = screen.getByTestId('profil-tier')
    expect(bloc).toHaveTextContent('18 pts')
    expect(bloc).not.toHaveTextContent('+0,0')
    expect(screen.getByTestId('profil-tier-components-empty')).toBeInTheDocument()
  })

  it('profil prêt : le bloc d évolution est affiché, y compris sans tranche', () => {
    query.data = ready({ dimension_history: [{ dimension: { key: 'combat', label: 'Combat' }, points: [] }] })
    render(<AscensionProfilTab />)
    expect(screen.getByTestId('profil-history')).toHaveTextContent('Pas assez de matchs sur la période')
  })
})
