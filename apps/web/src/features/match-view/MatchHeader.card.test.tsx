/**
 * MatchHeaderCard et MatchFoldedBar — la refonte du 2026-11-29 (image de la carte en fond, barre repliée).
 *
 * Deux gardes : (1) TOUTES les informations de l'ancien en-tête sont présentes dans la carte et (2) la barre
 * repliée est `inert` cachée, visible repliée, sans second `h1`, et ses doublons de la carte sont `aria-hidden`.
 * Les cas fins (exclusion, rejeu, Waypoint, rang, manches) restent dans `MatchHeader.test.tsx`.
 */
import { describe, it, expect, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { fieldMappingsQueryKey } from '@/lib/i18n/fieldMappings'
import type { MatchViewHeader, MatchViewRank } from '@/lib/api/types'
import { MatchFoldedBar, MatchHeaderCard } from './MatchHeader'
import type { MatchNavigation } from './useMatchNavigation'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, ...props }: { children: ReactNode; [key: string]: unknown }) => (
    <a href="#" aria-label={props['aria-label'] as string | undefined} title={props.title as string | undefined}>
      {children}
    </a>
  ),
  useNavigate: () => vi.fn(),
  useRouter: () => ({ history: { length: 1, back: vi.fn() }, navigate: vi.fn() }),
  useRouterState: () => undefined,
}))

const favoriteMutate = vi.fn()
vi.mock('./queries', () => ({
  useToggleMatchFavorite: () => ({ mutate: favoriteMutate, isPending: false }),
}))

vi.mock('@/features/match-history/queries', () => ({
  useSetMatchExclusion: () => ({ mutate: vi.fn(), isPending: false }),
}))

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }))

const fullHeader: MatchViewHeader = {
  match_id: 'm1',
  start_time_label: 'Dim. 4 mai 2026 · 19h35',
  outcome: 'win',
  outcome_code: 2,
  outcome_color: '',
  outcome_color_token: 'outcome-win',
  score_label: '2 - 1',
  score_kind: 'rounds',
  score_points_label: '412 - 388',
  dominance_flag: true,
  dominance_badge: { label_key: 'narrative.dominance.domination', color_token: 'narrative.dominance.win.strong', flag: 1 },
  is_overtime: true,
  overtime_seconds: 43,
  had_bot_teammate: false,
  map_ui: 'Streets',
  mode_ui: 'Oddball',
  playlist_label: 'Arène classée',
  gameplay_duration_seconds: 694,
  performance_display: '87',
  performance_color_token: 'perf-tier-2',
  is_excluded: false,
  is_ranked: true,
  is_favorite: false,
  replay_available: true,
  lead_share: 0.62,
  lead_changes: 3,
  map_hero_url: '/api/v1/assets/maps/halo_infinite/map/hero?v=ver',
  map_image_url: '/static/maps/halo_infinite/Streets.png',
}

const fullRank: MatchViewRank = {
  rating_type: 'CSR',
  tier_label: 'Diamond 1',
  numeric_value: 1452,
  delta_value: 34,
  icon_url: '/static/ranks/halo_infinite/120px-HINF-CSR_Diamond1.png',
}

function renderWithClient(node: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  qc.setQueryData(fieldMappingsQueryKey('halo_infinite', 'fr'), {
    title_slug: 'halo_infinite',
    schema_version: 1,
    locale: 'fr',
    fields: {},
    outcomes: { win: { label: 'Victoire', color_token: 'outcome.positive' } },
  })
  return render(<QueryClientProvider client={qc}>{node}</QueryClientProvider>)
}

function card(header: MatchViewHeader = fullHeader, rank: MatchViewRank = fullRank) {
  return (
    <MatchHeaderCard
      header={header}
      rank={rank}
      matchId="m1"
      playerSlug="MonGT"
      matchTitle="Oddball sur Streets"
      locale="fr"
    />
  )
}

describe('MatchHeaderCard — toutes les informations de l’en-tête sont présentes', () => {
  it('titre, bouclier du match classé, date, durée et playlist', () => {
    const { container } = renderWithClient(card())
    const title = screen.getByRole('heading', { level: 1 })
    expect(title).toHaveTextContent('Oddball sur Streets')
    expect(title.querySelector('svg')).not.toBeNull()
    expect(screen.getByText('Dim. 4 mai 2026 · 19h35')).toBeInTheDocument()
    expect(screen.getByLabelText('Durée : 11m 34s')).toBeInTheDocument()
    expect(screen.getByText('Arène classée')).toBeInTheDocument()
    expect(container.querySelectorAll('h1')).toHaveLength(1)
  })

  it('résultat, score en manches avec ses points et son aide, domination et prolongation', () => {
    renderWithClient(card())
    expect(screen.getByText('Résultat')).toBeInTheDocument()
    expect(screen.getByText('Victoire')).toBeInTheDocument()
    expect(screen.getByText('Score en manches')).toBeInTheDocument()
    expect(screen.getByText('2 - 1')).toBeInTheDocument()
    expect(screen.getByText('412 - 388 points')).toBeInTheDocument()
    // Deux aides : celle du score en manches, celle de la mainmise.
    expect(screen.getAllByRole('button', { name: /aide|info/i })).toHaveLength(2)
    expect(screen.getByTestId('match-header-dominance-badge')).toBeInTheDocument()
    expect(screen.getByText('Prolongation')).toBeInTheDocument()
  })

  it('un score en points s’intitule « Score » et n’a ni points aside ni aide', () => {
    renderWithClient(card({ ...fullHeader, score_kind: 'points', score_points_label: undefined }))
    expect(screen.getByText('Score')).toBeInTheDocument()
    expect(screen.queryByText('Score en manches')).toBeNull()
    expect(screen.queryByText(/points$/)).toBeNull()
    // Seule reste l'aide de la mainmise.
    expect(screen.getAllByRole('button', { name: /aide|info/i })).toHaveLength(1)
  })

  it('performance, mainmise avec ses retournements, rang avec sa valeur, son écart et sa barre', () => {
    renderWithClient(card())
    expect(screen.getByText('Performance')).toBeInTheDocument()
    expect(screen.getByText('87')).toBeInTheDocument()
    expect(screen.getByTestId('match-lead-share-value').textContent).toBe('62 %')
    expect(screen.getByText('3 retournements')).toBeInTheDocument()
    expect(screen.getByText('Rang')).toBeInTheDocument()
    expect(screen.getByAltText('Diamant 1')).toBeInTheDocument()
    expect(screen.getByText('CSR 1452')).toBeInTheDocument()
    expect(screen.getByText('▲ +34')).toBeInTheDocument()
    expect(screen.getByTestId('rank-progress-base')).toBeInTheDocument()
    expect(screen.getByTestId('rank-progress-delta')).toBeInTheDocument()
    // Les deux bornes du palier sous la barre.
    expect(screen.getAllByText('Diamant 1').length).toBeGreaterThan(1)
  })

  it('les boutons : favori, rejeu, copie de l’identifiant, Halo Waypoint, exclusion', () => {
    renderWithClient(card())
    fireEvent.click(screen.getByRole('button', { name: 'Ajouter aux favoris' }))
    expect(favoriteMutate).toHaveBeenCalledWith(true)
    expect(screen.getByRole('link', { name: /rejeu 2D/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Copier ID' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Voir sur Halo Waypoint' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Exclure' })).toBeDisabled() // match classé : exclusion refusée
  })

  it('l’image de fond est décorative : alt vide, masquée aux lecteurs d’écran', () => {
    renderWithClient(card())
    const image = screen.getByTestId('match-header-backdrop-image')
    expect(image).toHaveAttribute('alt', '')
    expect(image).toHaveAttribute('aria-hidden', 'true')
    expect(image).toHaveAttribute('src', fullHeader.map_hero_url)
  })
})

describe('MatchFoldedBar — la barre repliée', () => {
  const nav: MatchNavigation = {
    counter: 'Match 2/4',
    shortCounter: '2/4',
    contextLabel: null,
    showExit: false,
    canPrevious: true,
    canNext: true,
    step: vi.fn(),
    exitContext: vi.fn(),
  }

  function bar(visible: boolean, header: MatchViewHeader = fullHeader) {
    return (
      <MatchFoldedBar
        header={header}
        rank={fullRank}
        matchId="m1"
        playerSlug="MonGT"
        matchTitle="Oddball sur Streets"
        locale="fr"
        nav={nav}
        visible={visible}
      />
    )
  }

  it('cachée : inert, invisible, sans transition en mouvement réduit', () => {
    renderWithClient(bar(false))
    const region = screen.getByTestId('match-folded-bar')
    expect(region).toHaveAttribute('inert')
    expect(region).toHaveAttribute('data-visible', 'false')
    expect(region.className).toContain('invisible')
    expect(region.className).toContain('motion-reduce:transition-none')
  })

  it('repliée : visible, ni inert ni invisible, nommée « Résumé du match »', () => {
    renderWithClient(bar(true))
    const region = screen.getByRole('region', { name: 'Résumé du match' })
    expect(region).not.toHaveAttribute('inert')
    expect(region).toHaveAttribute('data-visible', 'true')
    expect(region.className).not.toContain('invisible')
  })

  it('aucun second h1 ; titre, date et chiffres doublons de la carte sont aria-hidden', () => {
    const { container } = renderWithClient(bar(true))
    expect(container.querySelectorAll('h1')).toHaveLength(0)
    for (const text of ['Oddball sur Streets', 'Victoire 2 - 1', '87']) {
      const node = screen.getByText(text, { exact: false })
      expect(node.closest('[aria-hidden="true"]'), text).not.toBeNull()
    }
  })

  it('porte les informations de D-4 : résultat, points aside, badges, performance, mainmise, rang', () => {
    renderWithClient(bar(true))
    const region = screen.getByTestId('match-folded-bar')
    const text = region.textContent ?? ''
    for (const expected of ['Victoire 2 - 1', '412 - 388 points', 'Prolongation', 'Performance', '62 %', '3 retournements', 'CSR 1452', '▲ +34', '2/4']) {
      expect(text, expected).toContain(expected)
    }
    expect(within(region).getByTestId('match-header-dominance-badge')).toBeInTheDocument()
  })

  it('résultat, performance et mainmise restent affichés à toute largeur : aucune classe ne les masque', () => {
    renderWithClient(bar(true))
    const region = screen.getByTestId('match-folded-bar')
    for (const texte of ['Victoire 2 - 1', 'Performance', '62 %']) {
      const noeud0 = screen.getByText(texte, { exact: false })
      for (let noeud: HTMLElement | null = noeud0; noeud && noeud !== region; noeud = noeud.parentElement) {
        expect(noeud.className, texte + ' > ' + noeud.tagName).not.toMatch(/(^|s)hidden(s|$)/)
      }
    }
  })

  it('rien ne se recouvre : le groupe central rogne et prend le reste, les boutons ne rétrécissent pas', () => {
    renderWithClient(bar(true))
    const centre = screen.getByTestId('match-folded-bar-summary')
    expect(centre).toHaveClass('flex-1', 'min-w-0', 'overflow-hidden')
    expect(screen.getByTestId('match-folded-bar-actions')).toHaveClass('shrink-0')
  })

  it('sur une page étroite, les éléments de confort se masquent par seuil de conteneur : rang, puis son détail, séparateurs et jauge, puis titre', () => {
    renderWithClient(bar(true))
    const region = screen.getByTestId('match-folded-bar')
    // Le rang réduit (icône et valeur) dès 52 rem ; son palier, son écart et les retournements à partir de 62 rem.
    const rang = screen.getByTestId('match-folded-bar-rank')
    expect(rang).toHaveClass('hidden', '@min-[52rem]/page:flex')
    expect(rang.querySelectorAll('span.hidden').length).toBeGreaterThan(0)
    for (const detail of rang.querySelectorAll('span.hidden')) expect(detail).toHaveClass('@min-[62rem]/page:inline')
    // Séparateurs et jauge du rang, à partir de 68 rem.
    const separateurs = region.querySelectorAll('span.w-px')
    expect(separateurs.length).toBeGreaterThan(0)
    for (const separateur of separateurs) expect(separateur).toHaveClass('hidden', '@min-[68rem]/page:block')
    expect(screen.getByTestId('match-folded-bar-rank-gauge')).toHaveClass('hidden', '@min-[68rem]/page:flex')
    // Le titre, à partir de 75 rem : en dessous il ne garderait que quelques pixels.
    expect(screen.getByTestId('match-folded-bar-title')).toHaveClass('hidden', '@min-[75rem]/page:flex')
  })

  it('navigation et boutons gardent leur nom ; la navigation passe par le hook partagé', () => {
    renderWithClient(bar(true))
    fireEvent.click(screen.getByRole('button', { name: 'Match suivant' }))
    expect(nav.step).toHaveBeenCalledWith('next')
    expect(screen.getByRole('button', { name: 'Copier ID' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Ajouter aux favoris' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Voir sur Halo Waypoint' })).toBeInTheDocument()
  })

  it('le dialogue d’exclusion ouvert depuis la barre survit à son repli : hors de la barre, ni inert ni masqué', () => {
    const header = { ...fullHeader, is_ranked: false }
    const { rerender } = renderWithClient(bar(true, header))
    fireEvent.click(screen.getByRole('button', { name: 'Exclure' }))
    expect(screen.getByRole('alertdialog')).toBeInTheDocument()

    // La page remonte : la barre se cache (inert, invisible), le dialogue reste ouvert et utilisable.
    rerender(
      <QueryClientProvider client={new QueryClient()}>{bar(false, header)}</QueryClientProvider>,
    )
    const region = screen.getByTestId('match-folded-bar')
    expect(region).toHaveAttribute('inert')
    const dialog = screen.getByRole('alertdialog')
    expect(region.contains(dialog)).toBe(false)
    expect(dialog.closest('[inert]')).toBeNull()
    expect(dialog.closest('.invisible')).toBeNull()
    const cancel = within(dialog).getByRole('button', { name: 'Annuler' })
    fireEvent.click(cancel)
    expect(screen.queryByRole('alertdialog')).toBeNull()
  })

  it('sans navigation (voisins inconnus) : la barre se rend sans boutons de pas', () => {
    renderWithClient(
      <MatchFoldedBar
        header={fullHeader}
        rank={fullRank}
        matchId="m1"
        playerSlug="MonGT"
        matchTitle="Oddball sur Streets"
        locale="fr"
        nav={null}
        visible
      />,
    )
    expect(screen.queryByRole('button', { name: 'Match suivant' })).toBeNull()
    expect(screen.getByText('Oddball sur Streets')).toBeInTheDocument()
  })
})
