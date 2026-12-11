/**
 * SquadSynergyHistoryTable.test.tsx — non-régression colonnes + lien
 * « Ouvrir sur Halo Waypoint » (I19, remplace l'ancien texte « ↗ wp »).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, screen } from '@testing-library/react'

import { renderWithProviders } from '@/test/render-utils'
import type { SquadMatchHistoryRow } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { SquadSynergyHistoryTable } from './SquadSynergyHistoryTable'

const navigateMock = vi.fn()
vi.mock('@/lib/match-nav/useNavigateToMatch', () => ({
  useNavigateToMatch: () => navigateMock,
}))

// TanStack Router : <Link> exige un RouterProvider, absent en test unitaire. Le stub
// INTERPOLE les params dans le template de route — ce que le test vérifie (route
// ciblée + params). Patron : features/synthesis/SynthesisHighlightsSection.test.tsx.
vi.mock('@tanstack/react-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@tanstack/react-router')>()
  type LinkStubProps = {
    children?: React.ReactNode
    to: string
    params?: Record<string, string>
  } & React.AnchorHTMLAttributes<HTMLAnchorElement>
  return {
    ...actual,
    Link: ({ children, to, params, ...rest }: LinkStubProps) => {
      let href = to
      for (const [key, value] of Object.entries(params ?? {})) {
        href = href.replace(`$${key}`, value)
      }
      return (
        <a href={href} {...rest}>
          {children}
        </a>
      )
    },
  }
})

function makeRow(overrides: Partial<SquadMatchHistoryRow> = {}): SquadMatchHistoryRow {
  return {
    match_id: 'match-1',
    start_time: '2026-05-26T12:00:00Z',
    map_ui: 'Live Fire',
    outcome: 2,
    kills: 10,
    deaths: 5,
    assists: 3,
    team_mmr_avg: 1500,
    ...overrides,
  }
}

function setTitleCaps(caps: string[]) {
  useAppShellStore.setState({
    currentTitleSlug: 'test_title',
    availableTitles: [
      {
        slug: 'test_title',
        name: 'Test',
        status: 'active',
        capabilities: caps,
        is_default: true,
        effective_hp_to_kill: 225,
        provides_damage_taken: true,
        provides_team_mmr: true,
        provides_max_killing_spree: true,
        offensive_conversion_p80: 0.9,
        defensive_resistance_p80: 1.65,
      },
    ],
  })
}

/** État par défaut déterministe (n'assume rien de la valeur hydratée depuis
 *  localStorage) : titre par défaut fail-open + préférence Waypoint ON. */
function resetTitleAndWaypointPref() {
  useAppShellStore.setState({ currentTitleSlug: 'halo_infinite', availableTitles: [] })
  useSettingsDraftStore.setState((s) => ({
    localUiPrefs: { ...s.localUiPrefs, showWaypointColumn: true },
  }))
}

beforeEach(resetTitleAndWaypointPref)
afterEach(() => {
  resetTitleAndWaypointPref()
  navigateMock.mockClear()
})

const WAYPOINT_LABEL = 'Ouvrir sur Halo Waypoint'

describe('SquadSynergyHistoryTable — non-régression', () => {
  it('rend les colonnes de base (date, carte, résultat)', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="Joueur90001" />,
    )
    expect(screen.getByText('Live Fire')).toBeInTheDocument()
    expect(screen.getByText('Victoire')).toBeInTheDocument()
  })

  it('bloc vide : message noBlockData, pas de crash', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[]} playerSlug="me" />)
    expect(screen.getByTestId('squad-synergy-history-table')).toBeInTheDocument()
  })
})

/** Ordre des lignes du tbody, identifiées par la carte qu'elles contiennent. */
function bodyMapOrder(names: string[]): string[] {
  const tbody = screen.getByTestId('squad-synergy-history-table').querySelector('tbody')
  return Array.from(tbody?.querySelectorAll('tr') ?? []).map((tr) => {
    const txt = tr.textContent ?? ''
    return names.find((n) => txt.includes(n)) ?? '?'
  })
}

describe('SquadSynergyHistoryTable — tri CLIENT par en-têtes (I16)', () => {
  const names = ['Alpha', 'Bravo', 'Charlie']

  function rowsForSort(): SquadMatchHistoryRow[] {
    return [
      makeRow({ match_id: 'm1', map_ui: 'Charlie' }),
      makeRow({ match_id: 'm2', map_ui: 'Alpha' }),
      makeRow({ match_id: 'm3', map_ui: 'Bravo' }),
    ]
  }

  it('sans clic : ordre serveur conservé (aucun tri actif par défaut)', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={rowsForSort()} playerSlug="me" />)
    // Le composant inverse les lignes reçues (backend DESC → affichage ASC) ; sans
    // clic sur un en-tête, cet ordre reste inchangé (Bravo, Alpha, Charlie).
    expect(bodyMapOrder(names)).toEqual(['Bravo', 'Alpha', 'Charlie'])
    const dateHeader = screen.getByRole('columnheader', { name: 'Date' })
    expect(dateHeader).toHaveAttribute('aria-sort', 'none')
  })

  it('clic sur « Carte » trie alphabétiquement ASC, un 2e clic bascule en DESC', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={rowsForSort()} playerSlug="me" />)
    const btn = screen.getByRole('button', { name: 'Trier par Carte' })
    fireEvent.click(btn)
    expect(bodyMapOrder(names)).toEqual(['Alpha', 'Bravo', 'Charlie'])
    expect(btn.closest('th')).toHaveAttribute('aria-sort', 'ascending')
    fireEvent.click(btn)
    expect(bodyMapOrder(names)).toEqual(['Charlie', 'Bravo', 'Alpha'])
    expect(btn.closest('th')).toHaveAttribute('aria-sort', 'descending')
  })

  it('colonnes Ouvrir / Waypoint : jamais triables (pas de bouton d’en-tête)', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="Joueur90001" />)
    const theadRow = screen.getByTestId('squad-synergy-history-table').querySelector('thead tr')
    const firstHeaderCells = Array.from(theadRow?.querySelectorAll('th') ?? []).slice(0, 2)
    for (const th of firstHeaderCells) {
      expect(th.querySelector('button')).not.toBeInTheDocument()
      expect(th).not.toHaveAttribute('aria-sort')
    }
  })
})

describe('SquadSynergyHistoryTable — lien « Ouvrir sur Halo Waypoint » (I19)', () => {
  it('visible par défaut (capability fail-open + préférence locale ON)', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="Joueur90001" />,
    )
    const link = screen.getByRole('link', { name: WAYPOINT_LABEL })
    expect(link).toHaveAttribute(
      'href',
      'https://www.halowaypoint.com/halo-infinite/players/Joueur90001/matches/match-1',
    )
  })

  it('masqué quand le titre courant ne déclare pas waypoint_match_url', () => {
    setTitleCaps(['team_mmr'])
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="me" />)
    expect(screen.queryByRole('link', { name: WAYPOINT_LABEL })).not.toBeInTheDocument()
  })

  it('masqué quand la préférence locale showWaypointColumn est désactivée', () => {
    useSettingsDraftStore.setState((s) => ({
      localUiPrefs: { ...s.localUiPrefs, showWaypointColumn: false },
    }))
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="me" />)
    expect(screen.queryByRole('link', { name: WAYPOINT_LABEL })).not.toBeInTheDocument()
  })

  it('cliquer le lien Waypoint ne déclenche PAS la navigation interne de la ligne (stopPropagation)', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="Joueur90001" />,
    )
    fireEvent.click(screen.getByRole('link', { name: WAYPOINT_LABEL }))
    expect(navigateMock).not.toHaveBeenCalled()
  })
})

describe('SquadSynergyHistoryTable — colonne « Rejeu »', () => {
  const REPLAY_LABEL = 'Ouvrir le rejeu 2D du match'

  it('rend un lien interne vers la page de rejeu quand has_replay est vrai', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="Joueur90001" />,
    )
    const link = screen.getByRole('link', { name: REPLAY_LABEL })
    expect(link.getAttribute('href')).toContain('/matches/match-1/replay')
  })

  it("l'icône de rejeu est centrée : la cellule et l'en-tête de la colonne portent text-center", () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="Joueur90001" />,
    )
    const cell = screen.getByRole('link', { name: REPLAY_LABEL }).closest('td') as HTMLElement
    const index = Array.from((cell.parentElement as HTMLElement).children).indexOf(cell)
    expect(cell.className).toContain('text-center')
    expect(screen.getAllByRole('columnheader')[index].className).toContain('text-center')
  })

  it('ne rend RIEN quand has_replay est faux ou absent', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable
        rows={[makeRow({ has_replay: false }), makeRow({ match_id: 'match-2' })]}
        playerSlug="me"
      />,
    )
    expect(screen.queryByRole('link', { name: REPLAY_LABEL })).not.toBeInTheDocument()
  })

  // PORTE DE TITRE (2026-09-05, registre L5) : la colonne entiere disparait pour un titre
  // sans decodeur de film — meme forme conditionnelle que sa voisine Waypoint.
  // LA COLONNE, PAS SEULEMENT LE LIEN (revue C-R1, constat C2). Asserter l'absence du lien
  // ne prouve rien : `MatchReplayLink` le masque deja tout seul, donc les deux portes se
  // couvraient mutuellement et aucune n'etait testee. On compte les colonnes : sans la
  // capability, le tableau en a UNE de moins — plus d'en-tete fantome ni de cellules vides.
  it("masquée quand le titre courant ne déclare pas la capability replay", () => {
    // Les deux rendus ne different QUE par `replay` : sinon `team_mmr` et
    // `waypoint_match_url` feraient varier le compte pour une autre raison.
    setTitleCaps(['team_mmr', 'waypoint_match_url', 'replay'])
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="me" />,
    )
    const avecColonne = screen.getAllByRole('columnheader').length
    const cellulesAvec = document.querySelectorAll('tbody tr:first-child td').length
    cleanup()

    setTitleCaps(['team_mmr', 'waypoint_match_url'])
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="me" />,
    )
    expect(screen.queryByRole('link', { name: REPLAY_LABEL })).not.toBeInTheDocument()
    expect(screen.getAllByRole('columnheader')).toHaveLength(avecColonne - 1)
    expect(document.querySelectorAll('tbody tr:first-child td')).toHaveLength(cellulesAvec - 1)
  })

  it('rendue quand le titre déclare `replay` ET que la ligne porte un artefact', () => {
    setTitleCaps(['replay'])
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="me" />,
    )
    expect(screen.getByRole('link', { name: REPLAY_LABEL })).toBeInTheDocument()
  })
})

describe('SquadSynergyHistoryTable — colonnes d\'escouade (D-7)', () => {
  it('rend dominance, cumuls et FDA d\'escouade, sans colonne de soirée', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable
        rows={[
          makeRow({
            session_label: '22/09/2026 20:00–23:10 (13)',
            dominance_flag: 1,
            squad_kills: 31,
            squad_deaths: 19,
            squad_assists: 9,
            squad_performance: 63,
            squad_perf_tier: 3,
          }),
        ]}
        playerSlug="me"
      />,
    )
    expect(screen.queryByRole('columnheader', { name: 'Soirée' })).not.toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Dominance' })).toBeInTheDocument()
    expect(screen.queryByText('22/09/2026 20:00–23:10 (13)')).not.toBeInTheDocument()
    expect(screen.getByTestId('narrative-badge')).toBeInTheDocument()
    expect(screen.getByText('31')).toBeInTheDocument()
    expect(screen.getByText('19')).toBeInTheDocument()
    expect(screen.getByText('9')).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: /Performance d'équipe/ })).toBeInTheDocument()
    expect(screen.getByText('63')).toBeInTheDocument()
  })

  it('équipe alliée non lue : tirets, jamais un zéro', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="me" />)
    const cells = Array.from(document.querySelectorAll('tbody tr:first-child td'))
    expect(cells.some((c) => c.textContent === '0')).toBe(false)
  })
})

describe('SquadSynergyHistoryTable — colonne Carte (image fondue à droite)', () => {
  const THUMB = '/api/v1/assets/maps/halo_infinite/live_fire/thumb'

  it('la ligne porte map_thumb_url : image décorative fondue à droite, cellule large et positionnée', () => {
    renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ map_thumb_url: THUMB })]} playerSlug="me" />,
    )
    const img = document.querySelector(`tbody img[src="${THUMB}"]`) as HTMLImageElement
    expect(img).not.toBeNull()
    expect(img).toHaveAttribute('alt', '')
    expect(img).toHaveAttribute('aria-hidden', 'true')
    expect(img.className).toContain('map-cell-fade')
    const td = img.closest('td') as HTMLElement
    expect(td).toHaveClass('relative', 'min-w-48')
    expect(td.className).not.toMatch(/rounded/)
    // Traitement `full` : pas de voile, le nom garde la couleur du thème.
    expect(td.querySelector('span[aria-hidden]')).toBeNull()
    expect(td.textContent).toBe('Live Fire')
    expect(screen.getByText('Live Fire')).not.toHaveClass('text-on-scrim')
  })

  it('sans map_thumb_url : le nom seul, sans largeur minimale imposée', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow()]} playerSlug="me" />)
    const td = screen.getByText('Live Fire').closest('td') as HTMLElement
    expect(td.querySelector('img')).toBeNull()
    expect(td).not.toHaveClass('min-w-48')
  })

  it('image en erreur : le nom seul', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow({ map_thumb_url: THUMB })]} playerSlug="me" />)
    fireEvent.error(document.querySelector(`tbody img[src="${THUMB}"]`) as HTMLImageElement)
    const td = screen.getByText('Live Fire').closest('td') as HTMLElement
    expect(td.querySelector('img')).toBeNull()
  })

  it('carte absente : tiret, sans image', () => {
    renderWithProviders(<SquadSynergyHistoryTable rows={[makeRow({ map_ui: '' })]} playerSlug="me" />)
    expect(document.querySelector('tbody img[alt=""][loading="lazy"]')).toBeNull()
  })
})

describe('SquadSynergyHistoryTable — repère « rejeu 3D »', () => {
  it('has_replay_3d : la pastille 3D est dans la cellule de l’icône de rejeu', () => {
    const { container } = renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true, has_replay_3d: true })]} playerSlug="me" />,
    )
    const lien = screen.getByRole('button', { name: 'Ouvrir le rejeu de ce match, en 2D ou en 3D' })
    expect(lien.querySelector('[data-replay-3d-badge]')).not.toBeNull()
    expect(container.querySelectorAll('[data-replay-3d-badge]')).toHaveLength(1)
  })

  it('sans has_replay_3d : aucune pastille', () => {
    const { container } = renderWithProviders(
      <SquadSynergyHistoryTable rows={[makeRow({ has_replay: true })]} playerSlug="me" />,
    )
    expect(container.querySelector('[data-replay-3d-badge]')).toBeNull()
  })
})
