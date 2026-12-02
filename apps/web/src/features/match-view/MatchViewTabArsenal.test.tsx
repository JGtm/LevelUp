/**
 * Tests — MatchViewTabArsenal, l'onglet « Armes et terrain » reconstruit aux formes de l'Emprise.
 *
 * Les cartes de l'Emprise sont RÉELLES (modèles, textes, briques partagées) sur les deux témoins de
 * `matchEmprise.fixtures.ts` ; seules les feuilles qui lisent l'artefact de rejeu, les positions ou
 * ECharts sont mockées. Couvre : l'ordre des cartes (plan §3), l'intertitre et sa couverture, « Prises
 * par joueur » sorti de sa carte (intertitre, aide, fiches sans cadre), la rangée G | H, le repli des râteliers, la ligne non identifiée, l'ordre des lignes d'« Isolement »,
 * le retrait par carte, un match sans film, l'anglais et l'état vide de l'onglet.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

import type { MatchEmpriseBlock } from '@/lib/api/types'

import { MATCH_VIEW_TEXT } from './i18n'
import { FLOOD_GULCH, STARBOARD, STARBOARD_LIVES, STARBOARD_SCOREBOARD, XUID } from './matchEmprise.fixtures'
import { MatchViewTabArsenal } from './MatchViewTabArsenal'

const hoisted = vi.hoisted(() => ({ equipment: true }))

vi.mock('@/lib/replay/queries', () => ({ useMatchReplay: () => ({ data: hoisted.equipment ? {} : undefined }) }))
vi.mock('@/features/match-replay/model/equipmentUsageLogic', () => ({
  buildEquipmentUsage: () => ({}),
  hasEquipmentUsage: () => hoisted.equipment,
}))
vi.mock('@/features/match-replay/MatchEquipmentUsageSection', () => ({
  MatchEquipmentUsageSection: () => (hoisted.equipment ? <div data-testid="equipment-usage" /> : null),
}))
vi.mock('./MatchFragCard', () => ({ MatchFragCard: () => <div data-testid="frag-card" /> }))
vi.mock('./MatchKillDistanceSection', () => ({ MatchKillDistanceSection: () => <div data-testid="kill-distance" /> }))
vi.mock('./MatchPositionsHeatmap', () => ({
  MatchPositionsHeatmap: ({ positions }: { positions?: unknown[] }) => (positions?.length ? <div data-testid="positions-heatmap" /> : null),
}))
vi.mock('./blockPredicates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./blockPredicates')>()),
  useHasKillDistanceSection: () => false,
}))

beforeEach(() => {
  hoisted.equipment = true
})

interface Over {
  emprise?: MatchEmpriseBlock | null
  lives?: typeof STARBOARD_LIVES | null
  locale?: 'fr' | 'en'
  positions?: boolean
}

function afficher({ emprise = STARBOARD, lives = STARBOARD_LIVES, locale = 'fr', positions = true }: Over = {}) {
  return render(
    <MatchViewTabArsenal
      playerSlug="jgtm"
      matchId="ab526724"
      replayAvailable
      scoreboard={STARBOARD_SCOREBOARD}
      roster={[]}
      fragDistribution={null}
      weaponTools={null}
      killDistance={null}
      emprise={emprise}
      livesNearTeammate={lives}
      meXUID={XUID.jgtm}
      friendGamertags={[]}
      matchPositions={positions ? [{ timeMs: 0, x: 1, y: 2, z: 0, team: 0 }] : []}
      locale={locale}
      t={MATCH_VIEW_TEXT[locale]}
    />,
  )
}

/** Les cartes de « Équipement et terrain », dans l'ordre du document. */
const CARDS = ['match-emprise-control', 'emprise-sheets', 'equipment-usage', 'emprise-production', 'emprise-yield', 'match-emprise-lives', 'positions-heatmap']
const order = (container: HTMLElement) =>
  [...container.querySelectorAll<HTMLElement>('[data-testid]')].map((n) => n.dataset.testid).filter((id) => CARDS.includes(id!))

describe('MatchViewTabArsenal — « Équipement et terrain »', () => {
  it('22/09 : les sept cartes dans l’ordre du plan (D, E, F, G, H, I, J)', () => {
    const { container } = afficher()
    expect(order(container)).toEqual(CARDS)
  })

  it('du terrain mais aucun frag : « Frags et armes » reste, sa carte de répartition montée (elle dit son constat)', () => {
    afficher()
    expect(screen.getByText(MATCH_VIEW_TEXT.fr.sectionKillsWeapons)).toBeInTheDocument()
    expect(screen.getByTestId('frag-card')).toBeInTheDocument()
  })

  it('l’intertitre est nu : ni sous-titre de couverture film', () => {
    afficher()
    expect(screen.getByText(MATCH_VIEW_TEXT.fr.sectionEquipmentTerrain)).toBeInTheDocument()
    expect(document.body.textContent).not.toContain('film décodé')
    expect(document.body.textContent).not.toContain('présents à la fin')
  })

  it('« Prises par joueur » : un intertitre avec son aide, les fiches posées à même la section, sans cadre', () => {
    afficher()
    const section = screen.getByTestId('match-emprise-sheets-section')
    const titre = within(section).getByText('Prises par joueur')
    expect(titre.tagName).toBe('H3')
    expect(within(section).getAllByText('Prises par joueur')).toHaveLength(1)
    fireEvent.click(within(titre).getByRole('button'))
    expect(screen.getByRole('tooltip').textContent).toContain('par joueur de l’équipe sur le match')
    const fiches = within(section).getByTestId('emprise-sheets')
    expect(fiches.className).not.toContain('border')
  })

  it('« Frags par ressource » et « Rendement par ressource » côte à côte', () => {
    afficher()
    const row = screen.getByTestId('emprise-production').parentElement!
    expect(row.className).toContain('@grille-lg/page:grid-cols-2')
    expect(row.contains(screen.getByTestId('emprise-yield'))).toBe(true)
  })

  it('contrôle : les armes de râtelier repliées derrière leur bouton, dépliées au clic', () => {
    afficher()
    expect(screen.queryByTestId('piste-camps-row-rack|vk78')).toBeNull()
    const bouton = screen.getByTestId('match-emprise-racks-toggle')
    expect(bouton.textContent).not.toContain('types d’armes')
    expect(bouton.textContent).not.toContain('repliés')
    fireEvent.click(bouton)
    expect(screen.getByTestId('piste-camps-row-rack|vk78')).toBeInTheDocument()
    expect(bouton.getAttribute('aria-expanded')).toBe('true')
  })

  it('contrôle : les objets pris en retrait sous leur ressource, sans compte de socles vidés', () => {
    afficher()
    const control = within(screen.getByTestId('match-emprise-control'))
    expect((control.getByTestId('piste-camps-row-powerup|overshield').firstElementChild as HTMLElement).dataset.indent).toBe('true')
    const bonus = control.getByTestId('piste-camps-row-powerup').textContent
    expect(bonus).toContain('Prises de bonus')
    expect(bonus).not.toContain('socles vidés')
    expect(bonus).not.toContain('prises ·')
  })

  it('24/07 : aucune ligne sous les pistes pour les prises sur un emplacement non identifié', () => {
    afficher({ emprise: FLOOD_GULCH, lives: null })
    expect(document.body.textContent).not.toContain('non identifié')
  })

  it('journal publiable : « Aucun frag pendant l’effet d’un bonus » ; sinon aucune ligne de bonus, rien d’inconnu écrit', () => {
    for (const etat of ['publishable', 'not_publishable', 'unavailable'] as const) {
      const vue = afficher({ emprise: { ...FLOOD_GULCH, kill_journal: etat }, lives: null })
      const ligne = within(screen.getByTestId('emprise-production')).queryByTestId('piste-camps-pending-powerup')
      if (etat === 'publishable') expect(ligne?.textContent).toBe('Aucun frag pendant l’effet d’un bonus')
      else expect(ligne).toBeNull()
      expect(screen.queryByTestId('emprise-yield-pending-powerup')).toBeNull()
      expect(document.body.textContent).not.toMatch(/non mesur|non publi|indisponible/i)
      vue.unmount()
    }
  })
  it('« Isolement » : une ligne par joueur dans l’ordre des fiches de « Prises par joueur »', () => {
    afficher()
    const lives = screen.getByTestId('match-emprise-lives')
    const names = ['JGtm', 'Joueur9c', 'Joueur90002', 'Joueur90001']
    const positions = names.map((n) => lives.textContent!.indexOf(n))
    expect(positions.every((p) => p >= 0)).toBe(true)
    expect([...positions].sort((a, b) => a - b)).toEqual(positions)
  })

  it('chaque carte se retire seule : sans vies, pas d’« Isolement » ; sans usage d’équipements, pas de grille', () => {
    hoisted.equipment = false
    const { container } = afficher({ lives: null })
    expect(order(container)).toEqual(CARDS.filter((id) => id !== 'match-emprise-lives' && id !== 'equipment-usage'))
  })

  it('sans film (Halo 5 : feuille seule) : la barre épaisse des armes spéciales, rien d’autre de l’Emprise', () => {
    hoisted.equipment = false
    const halo5: MatchEmpriseBlock = {
      ...STARBOARD,
      film_unavailable: 'film_unsupported',
      objects: [],
      resources: [],
      matches: [{ match_id: 'h5', has_film: false, team_known: false, resources: [] }],
      production: [{ resource: 'power_weapon', kills: { us: 3, them: 5 } }],
    }
    const { container } = afficher({ emprise: halo5, lives: null, positions: false })
    expect(order(container)).toEqual(['emprise-production'])
    expect(screen.getByTestId('piste-camps-row-power_weapon')).toBeInTheDocument()
    expect(screen.queryByTestId('piste-camps-pending-powerup')).toBeNull()
  })

  it('EN : intertitre et titres des cartes en anglais', () => {
    afficher({ locale: 'en' })
    expect(screen.getByText(MATCH_VIEW_TEXT.en.sectionEquipmentTerrain)).toBeInTheDocument()
    expect(screen.getByText('Resource control, by match')).toBeInTheDocument()
    expect(screen.getByText('Isolation, by player')).toBeInTheDocument()
    expect(within(screen.getByTestId('match-emprise-sheets-section')).getByText('Pickups by player').tagName).toBe('H3')
  })

  it('rien à montrer : l’état vide nommé de l’onglet, aucun intertitre', () => {
    hoisted.equipment = false
    afficher({ emprise: null, lives: null, positions: false })
    expect(screen.queryByText(MATCH_VIEW_TEXT.fr.sectionEquipmentTerrain)).toBeNull()
    expect(screen.getByText(MATCH_VIEW_TEXT.fr.arsenalEmptyTitle)).toBeInTheDocument()
  })

  it('rien à montrer : le pointillé est DANS un bloc parent (Card), jamais nu', () => {
    hoisted.equipment = false
    afficher({ emprise: null, lives: null, positions: false })
    const bloc = screen.getByTestId('match-arsenal-empty')
    const notice = bloc.querySelector('.border-dashed')
    expect(notice).not.toBeNull()
    expect(notice).not.toBe(bloc)
    expect(bloc.className).toContain('border')
    expect(bloc.contains(notice)).toBe(true)
  })
})

describe('MatchViewTabArsenal — aucune carte seule à largeur partielle', () => {
  const ROW_RULE = '@grille-lg/page:[&>*:only-child]:col-span-2'

  it('« Frags par ressource » seul sur sa rangée (sans rendement) : la rangée lui laisse toute la largeur', () => {
    hoisted.equipment = false
    const halo5: MatchEmpriseBlock = {
      ...STARBOARD,
      film_unavailable: 'film_unsupported',
      objects: [],
      resources: [],
      matches: [{ match_id: 'h5', has_film: false, team_known: false, resources: [] }],
      production: [{ resource: 'power_weapon', kills: { us: 3, them: 5 } }],
    }
    afficher({ emprise: halo5, lives: null, positions: false })
    const row = screen.getByTestId('match-emprise-production-row')
    expect(row.children).toHaveLength(1)
    expect(row.firstElementChild).toBe(screen.getByTestId('emprise-production'))
    expect(row.className).toContain('@grille-lg/page:grid-cols-2')
    expect(row.className).toContain(ROW_RULE)
  })

  it('les deux cartes (frags | rendement) se partagent la rangée', () => {
    afficher()
    const row = screen.getByTestId('match-emprise-production-row')
    expect([...row.children]).toEqual([screen.getByTestId('emprise-production'), screen.getByTestId('emprise-yield')])
    expect(row.className).toContain('@grille-lg/page:grid-cols-2')
  })

  it('les autres blocs de l’onglet sont posés un par rangée, jamais dans une grille partielle', () => {
    afficher()
    for (const id of ['match-emprise-control', 'match-emprise-lives', 'positions-heatmap']) {
      const parent = screen.getByTestId(id).parentElement!
      expect(parent.className, id).not.toContain('grid-cols-2')
    }
  })
})
