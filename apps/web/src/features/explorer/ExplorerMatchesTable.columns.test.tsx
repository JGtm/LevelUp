/**
 * Tests ExplorerMatchesTable — colonnes : « Ouvrir sur Halo Waypoint », « Rejeu » (2D puis repère 3D), badge
 * « En placement » (Perf, ΔPerf, Note, Rang) et pastille « Prolongation » de la colonne Dominance.
 * Le tableau local (pagination, tri, surlignage, alignement) est dans ExplorerMatchesTable.test.tsx.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, screen, within } from '@testing-library/react'

// TanStack Router : <Link> exige un RouterProvider, absent en test unitaire. On le
// remplace par un <a> qui INTERPOLE les params dans le template de route — ce que le
// test veut vérifier (la route ciblée et ses params), pas le rendu du routeur.
// Patron : features/synthesis/SynthesisHighlightsSection.test.tsx.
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

import { renderWithProviders } from '@/test/render-utils'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { ExplorerMatchesTable } from './ExplorerMatchesTable'
import { makeRow, resetTitleAndWaypointPref, setTitleCaps } from './ExplorerMatchesTable.fixtures'

beforeEach(resetTitleAndWaypointPref)
afterEach(resetTitleAndWaypointPref)

describe('ExplorerMatchesTable — colonne « Ouvrir sur Halo Waypoint » (I19)', () => {
  const WAYPOINT_LABEL = 'Ouvrir sur Halo Waypoint'

  it('visible par défaut (capability fail-open + préférence locale ON)', () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1)]} playerSlug="Joueur90001" />,
    )
    const link = screen.getByRole('link', { name: WAYPOINT_LABEL })
    expect(link).toHaveAttribute(
      'href',
      'https://www.halowaypoint.com/halo-infinite/players/Joueur90001/matches/match-1',
    )
  })

  it('masquée quand le titre courant ne déclare pas la capability waypoint_match_url', () => {
    setTitleCaps(['team_mmr'])
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1)]} playerSlug="me" />)
    expect(screen.queryByRole('link', { name: WAYPOINT_LABEL })).not.toBeInTheDocument()
  })

  it('masquée quand la préférence locale showWaypointColumn est désactivée', () => {
    useSettingsDraftStore.setState((s) => ({
      localUiPrefs: { ...s.localUiPrefs, showWaypointColumn: false },
    }))
    renderWithProviders(<ExplorerMatchesTable rows={[makeRow(1)]} playerSlug="me" />)
    expect(screen.queryByRole('link', { name: WAYPOINT_LABEL })).not.toBeInTheDocument()
  })

  it('la prop columnVisibility du consommateur garde priorité (masquage explicite)', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1)]}
        playerSlug="me"
        columnVisibility={{ waypoint: false }}
      />,
    )
    expect(screen.queryByRole('link', { name: WAYPOINT_LABEL })).not.toBeInTheDocument()
  })
})

describe('ExplorerMatchesTable — colonne « Rejeu »', () => {
  const REPLAY_LABEL = 'Ouvrir le rejeu 2D du match'

  it('rend un lien interne vers la page de rejeu quand has_replay est vrai', () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="Joueur90001" />,
    )
    const link = screen.getByRole('link', { name: REPLAY_LABEL })
    // Lien INTERNE (route de l'app), pas une URL externe.
    expect(link.getAttribute('href')).toContain('/matches/match-1/replay')
  })

  it('ne rend RIEN quand has_replay est faux ou absent', () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: false }), makeRow(2)]} playerSlug="me" />,
    )
    expect(screen.queryByRole('link', { name: REPLAY_LABEL })).not.toBeInTheDocument()
  })

  // PORTE DE TITRE (2026-09-05, registre L5) : un titre sans décodeur de film n'aura
  // jamais d'artefact — la colonne entière disparaît, pas seulement ses icônes. Sa
  // voisine Waypoint était gatée depuis le 2026-07-24 ; celle-ci ne l'était pas.
  // LA COLONNE, PAS SEULEMENT LE LIEN (revue C-R1, constat C2). Asserter l'absence du lien
  // ne prouve rien : `MatchReplayLink` le masque deja tout seul, donc les deux portes se
  // couvraient mutuellement et aucune n'etait testee. On compte les colonnes : sans la
  // capability, le tableau en a UNE de moins — plus d'en-tete fantome ni de cellules vides.
  it("masquée quand le titre courant ne déclare pas la capability replay", () => {
    // Les deux rendus ne different QUE par `replay` : sinon `team_mmr` et
    // `waypoint_match_url` feraient varier le compte pour une autre raison.
    setTitleCaps(['team_mmr', 'waypoint_match_url', 'replay'])
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="me" />,
    )
    const avecColonne = screen.getAllByRole('columnheader').length
    const cellulesAvec = screen.getAllByRole('row')[1].querySelectorAll('td').length
    cleanup()

    setTitleCaps(['team_mmr', 'waypoint_match_url'])
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="me" />,
    )
    expect(screen.queryByRole('link', { name: REPLAY_LABEL })).not.toBeInTheDocument()
    expect(screen.getAllByRole('columnheader')).toHaveLength(avecColonne - 1)
    expect(screen.getAllByRole('row')[1].querySelectorAll('td')).toHaveLength(cellulesAvec - 1)
  })

  it('rendue quand le titre déclare `replay` ET que la ligne porte un artefact', () => {
    setTitleCaps(['replay'])
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="me" />,
    )
    expect(screen.getByRole('link', { name: REPLAY_LABEL })).toBeInTheDocument()
  })

  it('un seul lien par ligne portant un artefact', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1, { has_replay: true }), makeRow(2), makeRow(3, { has_replay: true })]}
        playerSlug="me"
      />,
    )
    expect(screen.getAllByRole('link', { name: REPLAY_LABEL })).toHaveLength(2)
  })

  // L'icône est plus étroite que l'en-tête « Rejeu » : cellule ET en-tête de la colonne
  // sont CENTRÉS, sinon l'icône reste collée à gauche d'une colonne plus large qu'elle.
  it("l'icône de rejeu est centrée : la cellule et l'en-tête de la colonne portent text-center", () => {
    renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="me" />,
    )
    const cell = screen.getByRole('link', { name: REPLAY_LABEL }).closest('td') as HTMLElement
    const index = Array.from((cell.parentElement as HTMLElement).children).indexOf(cell)
    expect(cell.className).toContain('text-center')
    expect(screen.getAllByRole('columnheader')[index].className).toContain('text-center')
  })

  // En mode triable, une colonne d'ICÔNE (en-tête vide, aucune valeur d'accès) ne doit
  // porter AUCUN contrôle de tri : le bouton serait focalisable sans nom accessible, et
  // le clic n'ordonnerait rien. Le test porte sur l'invariant plutôt que sur la colonne
  // rejeu seule — il couvre du même coup sa voisine Waypoint.
  it('aucun en-tête vide ne porte de contrôle de tri en mode triable', () => {
    renderWithProviders(
      <ExplorerMatchesTable
        rows={[makeRow(1, { has_replay: true }), makeRow(2, { has_replay: true })]}
        playerSlug="me"
        sortable
      />,
    )
    const emptyHeaders = screen
      .getAllByRole('columnheader')
      .filter((th) => (th.textContent ?? '').trim() === '')
    expect(emptyHeaders.length).toBeGreaterThan(0)
    for (const th of emptyHeaders) {
      expect(within(th).queryByRole('button')).toBeNull()
      expect(th.getAttribute('aria-sort')).toBeNull()
    }
  })
})

// V72-32, corrigé V72-34 : badge « En placement » sur Perf/ΔPerf/Note quand la
// note manque parce que la phase CORRESPONDANTE est en placement. Deux signaux
// ÉTANCHES : Perf/ΔPerf lisent perf_placement_* (chaîne de performance), la Note
// lit placement_* (classement LUSR/CSR). Sans le signal correspondant → "-"
// inchangé, pas de faux état fabriqué.
//
// Depuis le fix badge (JGtm) : Perf/ΔPerf restent du TEXTE "En placement"
// (calibration de chaîne perf) ; la Note (colonne rating_type) ET la cellule
// de Rang (colonne skill_tier_label, même tableau) rendent désormais le badge
// IMAGE unranked_N (alt localisé "En placement"/"In placement") — les deux
// lisent le même placement_done/placement_total, d'où 2 images identiques.
describe('ExplorerMatchesTable — badge « En placement » (Perf/ΔPerf/Note, V72-34)', () => {
  it('placement des DEUX phases → texte sur Perf + ΔPerf (2), badge image sur Note + Rang (2)', () => {
    const row = makeRow(1, {
      perf_score: null,
      perf_tier: undefined,
      delta_perf: null,
      rating_type: null,
      placement_done: 3,
      placement_total: 10,
      perf_placement_done: 3,
      perf_placement_total: 10,
    })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    const textBadges = screen.getAllByText('En placement')
    expect(textBadges).toHaveLength(2) // Perf + ΔPerf
    for (const badge of textBadges) {
      expect(badge).toHaveAttribute('title', expect.stringContaining('7'))
    }
    const imgBadges = screen.getAllByAltText('En placement')
    expect(imgBadges).toHaveLength(2) // Note + Rang, même signal placement_*
    for (const badge of imgBadges) {
      expect(badge).toHaveAttribute('title', expect.stringContaining('7'))
      expect(badge).toHaveAttribute('src', expect.stringContaining('unranked_3.png'))
    }
  })

  // LE cas de la correction (JGtm, 3 matchs BTB du 24/07) : Note LUSR établie mais
  // chaîne de performance encore en calibration (8/10) → badge sur Perf/ΔPerf
  // UNIQUEMENT, la colonne Note affiche son rating normalement.
  it('JGtm : LUSR établi + chaîne perf sous le seuil → badge sur Perf/ΔPerf seulement, Note intacte', () => {
    const row = makeRow(1, {
      perf_score: null,
      perf_tier: undefined,
      delta_perf: null,
      rating_type: 'LUSR',
      skill_tier_label: 'Gold II',
      placement_done: null,
      placement_total: null,
      perf_placement_done: 8,
      perf_placement_total: 10,
    })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    const badges = screen.getAllByText('En placement')
    expect(badges).toHaveLength(2) // Perf + ΔPerf, PAS la Note
    for (const badge of badges) {
      expect(badge).toHaveAttribute('title', expect.stringContaining('2')) // 10 - 8
    }
    expect(screen.getByText('LUSR')).toBeInTheDocument()
  })

  // Symétrique : placement de classement seul (aucune perf en calibration) ne doit
  // PAS colorer Perf/ΔPerf — c'était le faux positif du signal partagé V72-32.
  it('placement de classement SEUL → badge image sur Note + Rang, Perf/ΔPerf intacts ("-")', () => {
    const row = makeRow(1, {
      perf_score: null,
      perf_tier: undefined,
      delta_perf: null,
      rating_type: null,
      placement_done: 3,
      placement_total: 10,
      perf_placement_done: null,
      perf_placement_total: null,
    })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    expect(screen.queryByText('En placement')).not.toBeInTheDocument() // Perf/ΔPerf pas concernés
    expect(screen.getAllByAltText('En placement')).toHaveLength(2) // Note + Rang
  })

  it('cas structurel (perf_score nul SANS aucun signal) → "-" inchangé, pas de badge', () => {
    const row = makeRow(1, {
      perf_score: null,
      perf_tier: undefined,
      delta_perf: null,
      rating_type: null,
      placement_done: null,
      placement_total: null,
      perf_placement_done: null,
      perf_placement_total: null,
    })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    expect(screen.queryByText('En placement')).not.toBeInTheDocument()
  })

  it('note présente (hors placement) → valeur affichée normalement, pas de badge', () => {
    const row = makeRow(1, {
      perf_score: 73,
      perf_tier: 2,
      delta_perf: 23,
      rating_type: 'LUSR',
      placement_done: null,
      placement_total: null,
    })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    expect(screen.queryByText('En placement')).not.toBeInTheDocument()
    expect(screen.getByText('73,0')).toBeInTheDocument()
    expect(screen.getByText('LUSR')).toBeInTheDocument()
  })
})

describe('ExplorerMatchesTable — pastille « Prolongation » (colonne Dominance)', () => {
  it('is_overtime : pastille rendue avec le tooltip du dépassement', () => {
    const row = makeRow(1, { is_overtime: true, overtime_seconds: 43 })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    const pill = screen.getByTestId('explorer-overtime-pill')
    expect(pill).toHaveTextContent('Prolongation')
    expect(pill).toHaveAttribute('title', 'Prolongation : +0:43')
  })

  it('sans is_overtime et sans dominance : cellule "-" inchangée', () => {
    const row = makeRow(1, { dominance_flag: 0 })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    expect(screen.queryByTestId('explorer-overtime-pill')).not.toBeInTheDocument()
  })

  it('dominance ET prolongation coexistent sur la même ligne', () => {
    const row = makeRow(1, { dominance_flag: 3, is_overtime: true, overtime_seconds: 60 })
    renderWithProviders(<ExplorerMatchesTable rows={[row]} playerSlug="me" />)
    expect(screen.getByTestId('explorer-overtime-pill')).toBeInTheDocument()
    expect(screen.getByText('Remontada')).toBeInTheDocument()
  })
})

// Repère « rejeu 3D » dans la MÊME colonne « Rejeu » : une pastille « 3D » à côté de l'icône, pas de colonne neuve.
describe('ExplorerMatchesTable — repère « rejeu 3D » dans la colonne « Rejeu »', () => {
  const NOM_3D = 'Ouvrir le rejeu de ce match, en 2D ou en 3D'

  it('has_replay et has_replay_3d : l’icône porte la pastille 3D, dans la même cellule', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true, has_replay_3d: true })]} playerSlug="me" />,
    )
    const bouton = screen.getByRole('button', { name: NOM_3D })
    expect(bouton.querySelector('[data-replay-3d-badge]')).not.toBeNull()
    expect(container.querySelectorAll('[data-replay-3d-badge]')).toHaveLength(1)
    // Le menu n'est pas ouvert : aucun lien direct vers la 3D dans la cellule.
    expect(container.querySelectorAll('a[href*="/replay"]')).toHaveLength(0)
  })

  it('has_replay sans has_replay_3d : l’icône 2D seule', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay: true })]} playerSlug="me" />,
    )
    expect(screen.getByRole('link', { name: 'Ouvrir le rejeu 2D du match' })).toBeInTheDocument()
    expect(container.querySelector('[data-replay-3d-badge]')).toBeNull()
  })

  it('has_replay_3d sans has_replay : rien (la 3D s’ajoute à un rejeu 2D)', () => {
    const { container } = renderWithProviders(
      <ExplorerMatchesTable rows={[makeRow(1, { has_replay_3d: true })]} playerSlug="me" />,
    )
    expect(container.querySelector('[data-replay-3d-badge]')).toBeNull()
    expect(screen.queryByRole('button', { name: NOM_3D })).not.toBeInTheDocument()
  })
})
