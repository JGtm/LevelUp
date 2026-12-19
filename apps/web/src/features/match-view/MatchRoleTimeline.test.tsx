/**
 * MatchRoleTimeline.test.tsx — la carte « MVP / LVP au fil du match » de l'onglet Joueurs : absente sans
 * bloc, grille des rôles (ordre du tableau des scores, noms accessibles, totaux, repères de phase), mention
 * « estimé » dans l'infobulle, et deux états sans rôle en bloc en pointillé de même taille.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

import type { MatchRoleTimeline, MatchScoreboardRow } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { MatchRoleTimelineCard } from './MatchRoleTimeline'
import { ROLE_TIMELINE_MIN_HEIGHT_PX } from './matchRoleTimeline.logic'

const SLICE_MS = 30_000

const SCOREBOARD: MatchScoreboardRow[] = [
  { xuid: 'a', gamertag: 'Alpha', is_me: true, team_side: '0' },
  { xuid: 'b', gamertag: 'Bravo', is_me: false, team_side: '0', is_bot: true },
  { xuid: 'c', gamertag: 'Charlie', is_me: false, team_side: '1' },
]

function measured(over: Partial<MatchRoleTimeline> = {}): MatchRoleTimeline {
  const roles: [string | undefined, string | undefined][] = [
    ['a', 'c'],
    ['a', 'c'],
    ['b', 'c'],
    ['b', 'a'],
    ['c', 'a'],
    ['a', 'b'],
  ]
  return {
    status: 'measured',
    slice_ms: SLICE_MS,
    estimated: false,
    slices: roles.map(([mvp, lvp], i) => ({
      start_ms: i * SLICE_MS,
      end_ms: (i + 1) * SLICE_MS,
      mvp_xuid: mvp,
      lvp_xuid: lvp,
    })),
    players: [
      { xuid: 'a', mvp_ms: 90_000, lvp_ms: 60_000, ranked_ms: 180_000, joined_ms: 0 },
      { xuid: 'b', mvp_ms: 60_000, lvp_ms: 30_000, ranked_ms: 180_000, joined_ms: 0 },
      { xuid: 'c', mvp_ms: 30_000, lvp_ms: 90_000, ranked_ms: 180_000, joined_ms: 0 },
    ],
    ...over,
  }
}

beforeEach(() => useAppShellStore.setState({ locale: 'fr' }))
afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

describe('MatchRoleTimelineCard — présence', () => {
  it('est absente quand le serveur ne sert pas le bloc (titre sans la mesure)', () => {
    const { container } = render(<MatchRoleTimelineCard block={undefined} scoreboard={SCOREBOARD} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('porte le titre neutre de la carte', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    expect(screen.getByRole('heading', { name: /^MVP \/ LVP au fil du match/ })).toBeInTheDocument()
  })
})

describe('MatchRoleTimelineCard — grille', () => {
  it('rend les joueurs dans l’ordre du tableau des scores, bots compris', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    const names = screen.getAllByTestId('role-grid-name').map((n) => n.textContent)
    expect(names).toEqual(['Alpha', 'Bravo', 'Charlie'])
  })

  it('nomme chaque case : joueur, début à fin, rôle', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    expect(screen.getByRole('img', { name: 'Alpha, 0:00 à 0:30 : MVP' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Alpha, 1:30 à 2:00 : LVP' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Bravo, 0:00 à 0:30 : Aucun des deux' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Charlie, 0:00 à 0:30 : LVP' })).toBeInTheDocument()
  })

  it('suit la langue : les noms de case sont écrits en anglais', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    expect(screen.getByRole('img', { name: 'Alpha, 0:00 to 0:30: MVP' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Bravo, 0:00 to 0:30: Neither' })).toBeInTheDocument()
  })

  it('affiche les temps de chaque joueur, MVP · LVP · aucun, et titre la colonne', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    const totals = screen.getAllByTestId('role-grid-totals').map((t) => t.textContent)
    expect(totals).toEqual(['1:30 · 1:00 · 0:30', '1:00 · 0:30 · 1:30', '0:30 · 1:30 · 1:00'])
    expect(screen.getByTestId('role-grid-totals-header').textContent).toBe('MVP · LVP · aucun')
  })

  it('donne aux totaux un nom accessible qui dit le rôle de chaque durée', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    expect(screen.getAllByTestId('role-grid-totals')[0]!.getAttribute('aria-label')).toBe(
      'Alpha : MVP 1:30, LVP 1:00, Aucun des deux 0:30',
    )
  })

  it('pose les repères Début, Milieu, Fin', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    expect(screen.getAllByTestId('role-grid-phase').map((p) => p.textContent)).toEqual(['Début', 'Milieu', 'Fin'])
  })

  it('met la légende des rôles sous la grille, et rien d’autre', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    const card = screen.getByRole('region', { name: 'MVP / LVP au fil du match' })
    const legend = within(card).getByTestId('chart-legend')
    expect(within(legend).getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      'MVP',
      'Aucun des deux',
      'LVP',
    ])
    expect(card.lastElementChild).toContainElement(legend)
    expect(within(card).queryByText(/estimés/)).toBeNull()
  })

  it('laisse vides les cases d’avant l’arrivée d’un joueur', () => {
    render(
      <MatchRoleTimelineCard
        block={measured({
          players: [
            { xuid: 'a', mvp_ms: 90_000, lvp_ms: 60_000, ranked_ms: 180_000, joined_ms: 0 },
            { xuid: 'b', mvp_ms: 60_000, lvp_ms: 30_000, ranked_ms: 120_000, joined_ms: 60_000 },
            { xuid: 'c', mvp_ms: 30_000, lvp_ms: 90_000, ranked_ms: 180_000, joined_ms: 0 },
          ],
        })}
        scoreboard={SCOREBOARD}
      />,
    )
    expect(screen.queryByRole('img', { name: /^Bravo, 0:00 à 0:30/ })).toBeNull()
    expect(screen.queryByRole('img', { name: /^Bravo, 0:30 à 1:00/ })).toBeNull()
    expect(screen.getByRole('img', { name: /^Bravo, 1:00 à 1:30/ })).toBeInTheDocument()
  })
})

describe('MatchRoleTimelineCard — aide et mention « estimé »', () => {
  function aide() {
    fireEvent.mouseEnter(screen.getByRole('button', { name: "Plus d'informations" }))
    return screen.getByRole('tooltip')
  }

  it('l’infobulle explique la tranche de 30 secondes', () => {
    render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    const tip = aide()
    expect(tip.textContent).toContain('À la fin de chaque tranche de 30 secondes')
    expect(tip.textContent).not.toContain('estimés')
  })

  it('ajoute la mention « estimé » à l’infobulle quand le serveur la demande', () => {
    render(<MatchRoleTimelineCard block={measured({ estimated: true })} scoreboard={SCOREBOARD} />)
    const tip = aide()
    expect(tip.textContent).toContain('À la fin de chaque tranche de 30 secondes')
    expect(tip.textContent).toContain('Dégâts et précision sont estimés avant la fin du match.')
  })
})

describe('MatchRoleTimelineCard — états sans rôle', () => {
  it('sans film : bloc en pointillé, avec le texte prévu et sans légende', () => {
    render(<MatchRoleTimelineCard block={{ status: 'no_film' }} scoreboard={SCOREBOARD} />)
    expect(screen.getByRole('heading', { name: /^MVP \/ LVP au fil du match/ })).toBeInTheDocument()
    const empty = screen.getByTestId('match-role-timeline-empty')
    expect(empty.textContent).toContain("Pas de rôles à montrer : ce match n'a pas de film.")
    expect(empty.querySelector('.border-dashed')).not.toBeNull()
    expect(screen.queryByTestId('chart-legend')).toBeNull()
  })

  it('film non mesurable : bloc en pointillé, avec le texte prévu', () => {
    render(<MatchRoleTimelineCard block={{ status: 'unmeasured' }} scoreboard={SCOREBOARD} />)
    expect(screen.getByTestId('match-role-timeline-empty').textContent).toContain(
      'Pas de rôles à montrer : le film de ce match ne permet pas la mesure.',
    )
  })

  it('les deux états vides ont la même hauteur plancher que la grille', () => {
    const { unmount } = render(<MatchRoleTimelineCard block={measured()} scoreboard={SCOREBOARD} />)
    const grid = screen.getByTestId('role-timeline-grid')
    expect(grid.style.minHeight).toBe(`${ROLE_TIMELINE_MIN_HEIGHT_PX}px`)
    unmount()
    for (const status of ['no_film', 'unmeasured'] as const) {
      const view = render(<MatchRoleTimelineCard block={{ status }} scoreboard={SCOREBOARD} />)
      expect(screen.getByTestId('match-role-timeline-empty').style.minHeight).toBe(
        `${ROLE_TIMELINE_MIN_HEIGHT_PX}px`,
      )
      view.unmount()
    }
  })

  it('un état sans rôle ne propose aucune action', () => {
    render(<MatchRoleTimelineCard block={{ status: 'no_film' }} scoreboard={SCOREBOARD} />)
    const empty = screen.getByTestId('match-role-timeline-empty')
    expect(within(empty).queryByRole('button')).toBeNull()
  })
})
