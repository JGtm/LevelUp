/**
 * Tests unitaires — MatchCard (Sprint 56).
 *
 * Vérifie : image map, hiérarchie titre/sous-titre, score, badges narratifs et
 * lien rejeu 2D à droite de la playlist.
 */
import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'

// TanStack Router : <Link> (MatchReplayLink) exige un RouterProvider, absent en test
// unitaire. Remplacé par un <a> qui INTERPOLE les params dans le template de route —
// ce que le test vérifie (la route ciblée et ses params), pas le rendu du routeur.
// Patron : features/explorer/ExplorerMatchesTable.test.tsx.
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

import { MatchCard } from './match-card'
import { assistTierTone } from '@/components/assists/assistTierTone'
import { tokenCssVar } from '@/lib/accessibility'
import type { RecentMatchItem } from '@/lib/api/types'

const WIN_MATCH: RecentMatchItem = {
  match_id: 'match-001',
  detail: '15K / 2D',
  started_at: '2026-04-10T20:00:00Z',
  outcome_tone: 'win',
  score_label: '50-42',
  narrative_badges: ['dominant', 'remontada'],
  map_ui: 'Aquarius',
  mode_ui: 'Assassin : Arène',
  playlist_ui: 'Arène classée',
  kills: 15,
  assists: 4,
  deaths: 2,
  performance_score_relative: 12,
  offensive_conversion: 0.95,
  defensive_resistance: 1.80,
  damage_dealt: 3200,
  damage_taken: 1800,
  map_image_url: null,
  is_favorite: false,
}

const LOSS_MATCH: RecentMatchItem = {
  match_id: 'match-002',
  detail: '5K / 10D',
  started_at: '2026-04-11T18:00:00Z',
  outcome_tone: 'loss',
  kills: 5,
  assists: 2,
  deaths: 10,
  is_favorite: false,
}

describe('MatchCard', () => {
  it('n\'affiche plus la pastille de résultat', () => {
    render(<MatchCard match={WIN_MATCH} />)
    expect(screen.queryByText('Victoire')).toBeNull()
  })

  it('affiche le titre centré mode sur carte et la playlist', () => {
    render(<MatchCard match={WIN_MATCH} locale="fr" />)
    expect(screen.getByText('Assassin sur Aquarius')).toBeTruthy()
    expect(screen.queryByText('Assassin : Arène sur Aquarius')).toBeNull()
    expect(screen.getByText('Arène classée')).toBeTruthy()
  })

  it('utilise le connecteur anglais quand la locale UI est en', () => {
    render(<MatchCard match={WIN_MATCH} locale="en" />)
    expect(screen.getByText('Assassin on Aquarius')).toBeTruthy()
  })

  it('strip le nom de carte EN collé au mode même si map_ui est FR (régression "Slayer on Forest sur Forêt")', () => {
    const crossLang: RecentMatchItem = { ...WIN_MATCH, mode_ui: 'Slayer on Forest', map_ui: 'Forêt' }
    render(<MatchCard match={crossLang} locale="fr" />)
    expect(screen.getByText('Slayer sur Forêt')).toBeTruthy()
    expect(screen.queryByText('Slayer on Forest sur Forêt')).toBeNull()
  })

  it('rend sans crasher quand les champs S56 sont absents (repli clé, plus de composite Go)', () => {
    render(<MatchCard match={LOSS_MATCH} />)
    // title (composite Go) supprimé le 2026-09-07 (lot M5 L2) : le dernier repli
    // (mode ET carte absents) rend désormais le même texte-clé que le placeholder
    // d'image (deux occurrences : le titre et le placeholder), jamais un composite
    // pré-assemblé côté backend.
    expect(screen.getAllByText('Map inconnue').length).toBeGreaterThan(0)
    expect(screen.getByTestId('match-card-score').textContent).toBe('')
  })

  it('affiche le score et les badges narratifs dans une section fixe', () => {
    render(<MatchCard match={WIN_MATCH} />)
    const panel = screen.getByTestId('match-card-stats-panel')
    expect(panel).toBeTruthy()
    expect(screen.getByTestId('match-card-score').textContent).toBe('50-42')
    expect(screen.getByText('DOMINATION')).toBeTruthy()
    expect(screen.getByText('REMONTADA')).toBeTruthy()
    expect(screen.getByTestId('match-card-badges-row')).toBeTruthy()
  })

  it('affiche un placeholder quand map_image_url est null', () => {
    render(<MatchCard match={WIN_MATCH} />)
    // Pas d'image → texte fallback dans le div
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('affiche l\'image map quand map_image_url est fournie', () => {
    const matchWithImg: RecentMatchItem = {
      ...WIN_MATCH,
      map_image_url: 'https://example.com/aquarius.webp',
    }
    render(<MatchCard match={matchWithImg} />)
    const img = screen.getByRole('img')
    expect(img).toBeTruthy()
    expect(img.getAttribute('src')).toBe('https://example.com/aquarius.webp')
  })

  it('appelle onClick quand fourni', () => {
    const handler = vi.fn()
    render(<MatchCard match={WIN_MATCH} onClick={handler} />)
    const card = screen.getByRole('button')
    card.click()
    expect(handler).toHaveBeenCalledOnce()
  })

  it('affiche la barre KDA avec les labels frags/assist./morts', () => {
    render(<MatchCard match={WIN_MATCH} />)
    const bar = screen.getByTestId('match-card-kda-bar')
    expect(bar).toBeTruthy()
    expect(screen.getByText('frags')).toBeTruthy()
    expect(screen.getByText('assist.')).toBeTruthy()
    expect(screen.getByText('morts')).toBeTruthy()
    expect(bar.textContent).toContain('15')
    expect(bar.textContent).toContain('4')
    expect(bar.textContent).toContain('2')
  })

  it('arrondit les bouts de la barre KDA sur les segments eux-mêmes, pas par rognage du conteneur', () => {
    render(<MatchCard match={WIN_MATCH} />)
    const bar = screen.getByTestId('match-card-kda-bar').querySelector('.h-2.w-full') as HTMLElement
    expect(bar.className).not.toContain('overflow-hidden')
    const segments = [...bar.children] as HTMLElement[]
    expect(segments).toHaveLength(3)
    expect(segments[0].className).toContain('rounded-l-full')
    expect(segments[2].className).toContain('rounded-r-full')
    expect(segments[1].className).not.toMatch(/rounded-[lr]-full/)
  })

  it('affiche la barre KDA même sans bloc perf/skill', () => {
    render(<MatchCard match={LOSS_MATCH} />)
    const bar = screen.getByTestId('match-card-kda-bar')
    expect(bar).toBeTruthy()
    expect(screen.getByText('frags')).toBeTruthy()
    expect(screen.getByText('assist.')).toBeTruthy()
    expect(screen.getByText('morts')).toBeTruthy()
    expect(bar.textContent).toContain('5')
    expect(bar.textContent).toContain('2')
    expect(bar.textContent).toContain('10')
  })

  it('n\'affiche pas la barre KDA si tous les champs sont null', () => {
    const matchNoKDA: RecentMatchItem = { ...LOSS_MATCH, kills: null, assists: null, deaths: null }
    render(<MatchCard match={matchNoKDA} />)
    expect(screen.queryByTestId('match-card-kda-bar')).toBeNull()
  })

  // Frags assistés par un coéquipier (film analysé) : barre à trois tons sous la barre
  // frags / assistances / décès, puis sa légende dessous (sans la part en %). Base = les
  // frags OFFICIELS de la tuile, bots compris ; un frag dont l'assistance n'est pas lue reste
  // dans la base sans aucune mention à part. Sans film porteur : l'emplacement reste réservé
  // (même hauteur), vide.
  describe('frags assistés', () => {
    // 15 frags officiels (dont 3 sur des bots dont l'assistance n'est pas lue), 7 assistés.
    const MEASURED: RecentMatchItem = {
      ...WIN_MATCH,
      assisted_frags: {
        frags_official: 15,
        received: { total: 7, low: 2, mid: 3, high: 1 },
      },
    }
    const ONE_ASSISTED: RecentMatchItem = {
      ...WIN_MATCH,
      assisted_frags: {
        frags_official: 15,
        received: { total: 1, low: 1, mid: 0, high: 0 },
      },
    }
    const widthOf = (testId: string) =>
      parseFloat((screen.getByTestId(testId).closest('[style*="width"]') as HTMLElement).style.width)

    it('rapporte les assistés aux frags officiels : « 7 frags assistés sur 15 », segments aux parts de 15', () => {
      render(<MatchCard match={MEASURED} locale="fr" />)
      const block = screen.getByTestId('match-card-assisted-frags')
      const legend = screen.getByTestId('match-card-assisted-frags-legend')
      expect(legend.textContent).toBe('7 frags assistés sur 15')
      expect(block.textContent).not.toContain('%')
      // Même base que le compte de frags affiché au-dessus.
      expect(screen.getByTestId('match-card-kda-bar').textContent).toContain('15')
      // La légende vient APRÈS la barre (bar-then-legend, comme la barre du dessus).
      const bar = screen.getByTestId('match-card-assist-segment-low').closest('.h-2') as HTMLElement
      expect(bar.compareDocumentPosition(legend) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
      // Légende dans le ton fort du sens (pas le jeton brut, trop terne en texte).
      expect(legend.style.color).toBe(assistTierTone(tokenCssVar('assist-received'), 'high'))
      expect(widthOf('match-card-assist-segment-low')).toBeCloseTo((2 / 15) * 100)
      expect(widthOf('match-card-assist-segment-mid')).toBeCloseTo((3 / 15) * 100)
      expect(widthOf('match-card-assist-segment-high')).toBeCloseTo((1 / 15) * 100)
    })

    it('n’écrit aucune mention « non mesuré », ni hachure : la légende seule', () => {
      const { container } = render(<MatchCard match={MEASURED} locale="fr" />)
      expect(screen.getByTestId('match-card-assisted-frags').textContent).toBe('7 frags assistés sur 15')
      expect(screen.getByTestId('match-card-assisted-frags').textContent).not.toMatch(/mesur/)
      expect(container.innerHTML).not.toContain('repeating-linear-gradient')
    })

    it('accorde le singulier', () => {
      render(<MatchCard match={ONE_ASSISTED} locale="fr" />)
      expect(screen.getByTestId('match-card-assisted-frags-legend').textContent).toBe('1 frag assisté sur 15')
    })

    it('dit « 7 of 15 kills assisted » sous la locale EN', () => {
      render(<MatchCard match={MEASURED} locale="en" />)
      expect(screen.getByTestId('match-card-assisted-frags').textContent).toBe('7 of 15 kills assisted')
    })

    it('réserve l’emplacement sans mesure (même hauteur, ni texte, ni segment, ni « — »)', () => {
      render(<MatchCard match={WIN_MATCH} locale="fr" />)
      expect(screen.queryByTestId('match-card-assisted-frags')).toBeNull()
      expect(screen.queryByTestId('match-card-assist-segment-low')).toBeNull()
      expect(screen.getByTestId('match-card-kda-bar').textContent).not.toContain('—')
      const slot = screen.getByTestId('match-card-assisted-frags-slot')
      expect(slot.textContent).toBe('')
      expect(screen.getByTestId('match-card-kda-bar').contains(slot)).toBe(true)
    })

    it('le bloc mesuré et l’emplacement vide ont le même gabarit', () => {
      const { unmount } = render(<MatchCard match={MEASURED} locale="fr" />)
      const measured = screen.getByTestId('match-card-assisted-frags').className
      unmount()
      render(<MatchCard match={WIN_MATCH} locale="fr" />)
      expect(screen.getByTestId('match-card-assisted-frags-slot').className).toBe(measured)
    })
  })

  // Bouton rejeu 2D à droite du placement : rendu UNIQUEMENT si l'artefact existe
  // (has_replay) ET que la tuile connaît le joueur (playerSlug — route par joueur).
  describe('lien rejeu 2D', () => {
    const REPLAY_LABEL = 'Ouvrir le rejeu 2D du match'

    it('has_replay_3d : le bouton de rejeu porte la pastille 3D', () => {
      const { container } = render(<MatchCard match={{ ...WIN_MATCH, has_replay: true, has_replay_3d: true }} playerSlug="chief" />)
      const link = screen.getByRole('button', { name: 'Ouvrir le rejeu de ce match, en 2D ou en 3D' })
      expect(link.getAttribute('aria-haspopup')).toBe('menu')
      expect(link.querySelector('[data-replay-3d-badge]')).not.toBeNull()
      expect(container.querySelectorAll('[data-replay-3d-badge]')).toHaveLength(1)
    })

    it('sans has_replay_3d : pas de pastille', () => {
      const { container } = render(<MatchCard match={{ ...WIN_MATCH, has_replay: true }} playerSlug="chief" />)
      expect(container.querySelector('[data-replay-3d-badge]')).toBeNull()
    })

    it('affiche le bouton de rejeu quand has_replay', () => {
      render(<MatchCard match={{ ...WIN_MATCH, has_replay: true }} playerSlug="chief" />)
      const link = screen.getByLabelText(REPLAY_LABEL)
      expect(link.getAttribute('href')).toContain('/matches/match-001/replay')
      expect(link.getAttribute('href')).toContain('/players/chief/')
    })

    // Le bouton vit dans la rangée « badge solo/escouade + placement », APRÈS le
    // placement — pas dans la ligne de playlist où il passait inaperçu.
    it('se pose à droite du placement, pas sur la ligne de playlist', () => {
      const withRank: RecentMatchItem = { ...WIN_MATCH, has_replay: true, rank_in_team: 2 }
      render(<MatchCard match={withRank} playerSlug="chief" />)
      const row = screen.getByLabelText(REPLAY_LABEL).parentElement
      expect(row?.textContent).toContain('2')
      expect(row?.textContent).not.toContain('Arène classée')
    })

    it('n\'affiche rien sans artefact de rejeu (pas de lien mort)', () => {
      render(<MatchCard match={WIN_MATCH} playerSlug="chief" />)
      expect(screen.queryByLabelText(REPLAY_LABEL)).toBeNull()
    })

    it('n\'affiche rien sans playerSlug (la route de rejeu est par joueur)', () => {
      render(<MatchCard match={{ ...WIN_MATCH, has_replay: true }} />)
      expect(screen.queryByLabelText(REPLAY_LABEL)).toBeNull()
    })

    it('affiche le bouton même sans playlist', () => {
      const noPlaylist: RecentMatchItem = { ...WIN_MATCH, playlist_ui: null, has_replay: true }
      render(<MatchCard match={noPlaylist} playerSlug="chief" />)
      expect(screen.getByLabelText(REPLAY_LABEL)).toBeTruthy()
    })
  })

  // V72-34 : la perf peut être structurellement absente (chaîne de performance en
  // calibration). La tuile doit le DIRE (« En placement (8/10) ») et surtout ne
  // JAMAIS afficher un 0 — un 0 se lirait comme la pire performance possible.
  describe('perf en placement (chaîne de performance en calibration)', () => {
    const IN_PLACEMENT: RecentMatchItem = {
      ...LOSS_MATCH,
      performance_score_relative: null,
      perf_placement_done: 8,
      perf_placement_total: 10,
    }

    it('affiche « En placement (8/10) » à la place du score', () => {
      render(<MatchCard match={IN_PLACEMENT} locale="fr" />)
      expect(screen.getByText('En placement (8/10)')).toBeTruthy()
    })

    it('n\'affiche JAMAIS un 0 fabriqué pour une perf absente', () => {
      render(<MatchCard match={IN_PLACEMENT} locale="fr" />)
      expect(screen.queryByText('0')).toBeNull()
    })

    it('EN : « In placement (8/10) »', () => {
      render(<MatchCard match={IN_PLACEMENT} locale="en" />)
      expect(screen.getByText('In placement (8/10)')).toBeTruthy()
    })

    it('perf absente SANS signal de placement → aucune mention (ni 0, ni badge)', () => {
      render(<MatchCard match={LOSS_MATCH} locale="fr" />)
      expect(screen.queryByText(/En placement/)).toBeNull()
      expect(screen.queryByText('0')).toBeNull()
    })

    it('perf présente → score affiché, pas de mention de placement', () => {
      render(<MatchCard match={WIN_MATCH} locale="fr" />)
      expect(screen.getByText('12')).toBeTruthy()
      expect(screen.queryByText(/En placement/)).toBeNull()
    })
  })
})
