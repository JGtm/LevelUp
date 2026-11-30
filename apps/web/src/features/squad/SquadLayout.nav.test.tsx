/**
 * SquadLayout.nav.test.tsx — LA BARRE D'ONGLETS DE L'ESCOUADE : quatre onglets, pas
 * cinq (lot 3 « sections », 2026-09-22). Passée de trois à quatre avec l'arrivée
 * d'Usages (renommé « Emprise » le 2026-09-27), elle a un PLAFOND : quatre onglets
 * maximum, un axe de lecture par onglet.
 * Ce test est le ratchet de ce plafond autant que du libellé des quatre.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { act, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import type { ReactNode } from 'react'
import { renderWithProviders } from '@/test/render-utils'
import { server } from '@/test/setup'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import { useAppShellStore } from '@/stores/appShellStore'
import { SquadLayout } from './SquadLayout'
import { getSquadText } from './i18n'
import { EMPRISE_2209 } from './emprise/emprise.fixtures'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'

/** La route active simulée (null = aucune) : `useMatchRoute` ne reconnaît qu'elle. */
let routeActive: string | null = null

vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  return {
    ...actual,
    useParams: () => ({ playerSlug: 'p' }),
    useSearch: () => ({}),
    useMatchRoute: () => ({ to }: { to: string }) => (to === routeActive ? {} : null),
    useNavigate: () => vi.fn(),
    // L'en-tête de page (onglets) lit le chemin courant : un chemin de l'escouade suffit ici.
    useRouterState: ({ select }: { select: (s: unknown) => unknown }) =>
      select({ location: { pathname: '/t/halo_infinite/players/p/squad/synergies' } }),
    Outlet: () => <div data-testid="contenu-onglet" />,
    Link: ({ children, to }: { children?: ReactNode; to?: string }) => <a href={to}>{children}</a>,
  }
})

/** Réponse teammates minimale mais NON vide : le contenu (donc la barre) est monté. */
const teammatesReponse = {
  options: [],
  teammates: [],
  total_matches: 3,
  session_labels: { solo: [], squad: [] },
  friends_count: 0,
  composition_sessions: [],
  latest_composition_session: '',
  match_history: [],
  // Un bloc Emprise avec de quoi montrer : sans lui, l'onglet se masque (D10, test dédié).
  squad_emprise: EMPRISE_2209,
}

const resolveReponse = {
  effective: {
    filter_mode: 'period',
    period: { start_date: null, end_date: null },
    sessions: { picked_sessions: [], gap_minutes: 120 },
    cascade: { experience_types: [], playlists: [], modes: [], maps: [] },
  },
  available_options: { experience_types: [], playlists: [], modes: [], maps: [] },
  period_presets: [
    { preset_id: '7d', count: 1 },
    { preset_id: '30d', count: 3 },
    { preset_id: '90d', count: 3 },
    { preset_id: 'all', count: 3 },
  ],
}

beforeEach(() => {
  routeActive = null
  localStorage.clear()
  useSquadFilterStore.getState().resetFilters()
  useAppShellStore.setState({ locale: 'fr' })
  server.use(
    http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
      HttpResponse.json(teammatesReponse),
    ),
    http.post('/api/v1/players/:playerSlug/filters/resolve', () =>
      HttpResponse.json(resolveReponse),
    ),
  )
})

async function monter() {
  renderWithProviders(<SquadLayout />)
  await screen.findByTestId('contenu-onglet')
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 150))
  })
}

describe('SquadLayout — barre d\'onglets', () => {
  it('rend l’en-tête de la section : UN h1 au libellé Escouade et son chapeau', async () => {
    await monter()
    const titres = screen.getAllByRole('heading', { level: 1 })
    expect(titres).toHaveLength(1)
    expect(titres[0]).toHaveTextContent(formatMessage(commonManifest, 'common.nav.section_squad', 'fr'))
    expect(screen.getByText(formatMessage(commonManifest, 'common.page_lead.squad', 'fr'))).toBeInTheDocument()
  })

  it('la barre d’onglets est sous les indicateurs et le cap d’escouade : hors de l’en-tête, avant le contenu de l’onglet, et COLLANTE (D-18)', async () => {
    await monter()
    const barre = screen.getByRole('navigation', {
      name: formatMessage(commonManifest, 'common.nav.section_tabs_aria', 'fr', {
        section: formatMessage(commonManifest, 'common.nav.section_squad', 'fr'),
      }),
    })
    const entete = screen.getByRole('heading', { level: 1 }).closest('header') as HTMLElement
    const contenu = screen.getByTestId('contenu-onglet')
    expect(entete.contains(barre)).toBe(false)
    expect(entete.compareDocumentPosition(barre) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(barre.compareDocumentPosition(contenu) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // D-18 : depuis le correctif D4 (2026-11-29) elle n'était plus collante ; elle l'est de nouveau, sous la
    // barre de filtres, de bord à bord. L'en-tête de page (titre, chapeau) n'est jamais collant.
    const rangee = barre.closest('.sticky') as HTMLElement
    expect(rangee).not.toBeNull()
    expect(rangee).toHaveClass('-mx-6')
    expect(entete.closest('.sticky')).toBeNull()
  })

  it('D-18 : elle colle juste sous la barre de filtres collante, à sa hauteur mesurée (sans ligne d’onglets d’en-tête)', async () => {
    const lecture = vi
      .spyOn(HTMLElement.prototype, 'offsetHeight', 'get')
      .mockImplementation(function (this: HTMLElement) {
        return this.hasAttribute('data-squad-filter-bar') ? 57 : 0
      })
    await monter()
    const barre = screen.getByRole('navigation', {
      name: formatMessage(commonManifest, 'common.nav.section_tabs_aria', 'fr', {
        section: formatMessage(commonManifest, 'common.nav.section_squad', 'fr'),
      }),
    })
    const filtres = document.querySelector('[data-squad-filter-bar]') as HTMLElement
    expect(filtres).toHaveClass('sticky', 'top-0')
    const rangee = barre.closest('.sticky') as HTMLElement
    expect(rangee.style.top).toBe('57px')
    // La barre de filtres est au-dessus (z-30) de la ligne d'onglets (z-20) : ses menus la recouvrent.
    expect(filtres).toHaveClass('z-30')
    expect(rangee).toHaveClass('z-20')
    lecture.mockRestore()
  })

  it('rend QUATRE onglets, dans l\'ordre, vers les quatre sous-routes', async () => {
    await monter()
    const t = getSquadText('fr')
    const onglets = screen.getAllByRole('navigation')[0]
    const liens = Array.from(onglets.querySelectorAll('a'))
    expect(liens.map((a) => a.textContent)).toEqual([
      t.nav.synergies,
      t.nav.contributions,
      t.nav.dynamique,
      t.nav.emprise,
    ])
    expect(liens.map((a) => a.getAttribute('href'))).toEqual([
      '/{-$lang}/t/$titleSlug/players/$playerSlug/squad/synergies',
      '/{-$lang}/t/$titleSlug/players/$playerSlug/squad/contributions',
      '/{-$lang}/t/$titleSlug/players/$playerSlug/squad/dynamique',
      '/{-$lang}/t/$titleSlug/players/$playerSlug/squad/emprise',
    ])
    // D1 (plan PLAN_EMPRISE_ET_CARTES_DEPLACEES_2026-09-26) : l'onglet s'appelle « Emprise »
    // (EN « Map control ») ; « Tactique » et « Contrôle » sont déjà pris ailleurs.
    expect(t.nav.emprise).toBe('Emprise')
    expect(getSquadText('en').nav.emprise).toBe('Map control')
  })

  it('D10 : sans rien à montrer (Halo 5 sans frags aux armes spéciales, périmètre vide), l’onglet Emprise se masque', async () => {
    server.use(
      http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
        HttpResponse.json({
          ...teammatesReponse,
          squad_emprise: { ...EMPRISE_2209, film_unavailable: 'film_unsupported', resources: [], objects: [], matches: [], production: [], habit: undefined },
        }),
      ),
    )
    await monter()
    const t = getSquadText('fr')
    const liens = Array.from(screen.getAllByRole('navigation')[0].querySelectorAll('a'))
    expect(liens.map((a) => a.textContent)).toEqual([t.nav.synergies, t.nav.contributions, t.nav.dynamique])
  })

  it('titre qui lit le film : sans aucune donnée (film non analysé), l’onglet Emprise reste visible', async () => {
    server.use(
      http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
        HttpResponse.json({
          ...teammatesReponse,
          squad_emprise: { ...EMPRISE_2209, resources: [], objects: [], matches: [], production: [], habit: undefined, matches_film_missing: 3 },
        }),
      ),
    )
    await monter()
    const t = getSquadText('fr')
    const liens = Array.from(screen.getAllByRole('navigation')[0].querySelectorAll('a'))
    expect(liens.map((a) => a.textContent)).toEqual([t.nav.synergies, t.nav.contributions, t.nav.dynamique, t.nav.emprise])
  })

  it('constat R13 (revue L6.1) : sur l’onglet Emprise, il reste visible même sans rien à montrer', async () => {
    routeActive = '/{-$lang}/t/$titleSlug/players/$playerSlug/squad/emprise'
    server.use(
      http.post('/api/v1/players/:playerSlug/pages/teammates', () =>
        HttpResponse.json({ ...teammatesReponse, squad_emprise: { ...EMPRISE_2209, resources: [], objects: [], matches: [], production: [], habit: undefined } }),
      ),
    )
    await monter()
    const t = getSquadText('fr')
    const liens = Array.from(screen.getAllByRole('navigation')[0].querySelectorAll('a'))
    expect(liens.map((a) => a.textContent)).toEqual([t.nav.synergies, t.nav.contributions, t.nav.dynamique, t.nav.emprise])
  })
})
