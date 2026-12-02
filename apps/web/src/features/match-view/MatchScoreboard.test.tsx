/**
 * MatchScoreboard.test.tsx — tri CLIENT par clic sur les en-têtes (I16).
 *
 * Pattern DetectionsPanel minimal : clic sur le <th> (pas de bouton dédié),
 * flèche suffixe, ordre par défaut = ordre serveur (aucun tri actif tant
 * qu'aucun en-tête n'a été cliqué). L'ordre EXACT du 1er clic (asc/desc)
 * n'est pas figé côté TanStack (pas de `sortDescFirst` de table) : le test
 * vérifie que le clic change bien l'ordre et qu'un second clic l'inverse.
 */
import { describe, it, expect, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { createTestQueryClient } from '@/test/render-utils'
import type { MatchScoreboardRow } from '@/lib/api/types'
import { MATCH_VIEW_TEXT } from './i18n'
import { MatchScoreboard } from './MatchScoreboard'

vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({}),
  useNavigate: () => vi.fn(),
}))

// Correspondances d'issue du titre : sans elles le bandeau d'équipe ne montre que le nom.
vi.mock('@/lib/i18n/fieldMappings', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/i18n/fieldMappings')>()
  const outcomes: Record<string, { label: string; color_token: string }> = {
    win: { label: 'Victoire', color_token: 'outcome-win' },
    loss: { label: 'Défaite', color_token: 'outcome-loss' },
  }
  return { ...actual, useOutcomeMapping: (key: string) => outcomes[key] }
})

function renderScoreboard(ui: ReactNode) {
  const qc = createTestQueryClient()
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>)
}

function makeRow(overrides: Partial<MatchScoreboardRow>): MatchScoreboardRow {
  return {
    xuid: 'x',
    gamertag: 'Player',
    team_side: 't0',
    is_me: false,
    rank: 1,
    score: 100,
    kills: 0,
    deaths: 0,
    assists: 0,
    shots_fired: null,
    shots_hit: null,
    accuracy: null,
    damage_dealt: null,
    damage_taken: null,
    average_life: null,
    headshot_kills: null,
    max_killing_spree: null,
    perfect_kills: null,
    power_weapon_kills: null,
    melee_kills: null,
    outcome: 'win',
    ...overrides,
  }
}

/** Ordre des lignes du tbody (une seule équipe/table dans ce test), identifiées
 *  par le gamertag qu'elles contiennent. */
function rowOrder(names: string[]): string[] {
  const tbody = document.querySelector('tbody')
  return Array.from(tbody?.querySelectorAll('tr') ?? []).map((tr) => {
    const txt = tr.textContent ?? ''
    return names.find((n) => txt.includes(n)) ?? '?'
  })
}

describe('MatchScoreboard — tri CLIENT par en-têtes (I16)', () => {
  const names = ['Alpha', 'Bravo', 'Charlie']

  function rows(): MatchScoreboardRow[] {
    return [
      makeRow({ xuid: 'x1', gamertag: 'Alpha', kills: 5 }),
      makeRow({ xuid: 'x2', gamertag: 'Bravo', kills: 20 }),
      makeRow({ xuid: 'x3', gamertag: 'Charlie', kills: 10 }),
    ]
  }

  it('sans clic : ordre serveur conservé (aucun tri actif par défaut)', () => {
    renderScoreboard(<MatchScoreboard rows={rows()} t={MATCH_VIEW_TEXT.fr} />)
    expect(rowOrder(names)).toEqual(['Alpha', 'Bravo', 'Charlie'])
    const fragsHeader = screen.getByText('Frags').closest('th')
    expect(fragsHeader).toHaveAttribute('aria-sort', 'none')
  })

  it('clic sur « Frags » trie par frags, un 2e clic inverse l’ordre', () => {
    renderScoreboard(<MatchScoreboard rows={rows()} t={MATCH_VIEW_TEXT.fr} />)
    const fragsHeader = screen.getByText('Frags').closest('th') as HTMLElement
    fireEvent.click(fragsHeader)
    const afterFirstClick = rowOrder(names)
    expect(afterFirstClick).not.toEqual(['Alpha', 'Bravo', 'Charlie'])
    expect(fragsHeader).not.toHaveAttribute('aria-sort', 'none')
    fireEvent.click(fragsHeader)
    const afterSecondClick = rowOrder(names)
    expect(afterSecondClick).toEqual([...afterFirstClick].reverse())
  })

  it('colonne « Rang & MMR » (badge image) n’est jamais triable', () => {
    renderScoreboard(<MatchScoreboard rows={rows()} t={MATCH_VIEW_TEXT.fr} />)
    // sbDetailLusr est le libellé par défaut (match non classé dans ce test).
    const badgeHeader = screen.getByText(MATCH_VIEW_TEXT.fr.sbDetailLusr).closest('th')
    expect(badgeHeader).not.toHaveAttribute('aria-sort')
  })
})

/**
 * G.5 — L'EN-TÊTE D'ÉQUIPE SUIT LE RÉGLAGE D'ACCESSIBILITÉ, ET C'EST UNE RÉGRESSION CORRIGÉE.
 *
 * Le commit 3f116dfe6 (2026-07-23) avait mis la cascade d'IDENTITÉ (`teamColorResolver` :
 * `team_color` du backend, puis couleur officielle par `team_id`) DEVANT le jeton
 * allié/ennemi. Sur Halo Infinite le `team_id` est toujours présent : la cascade n'atteignait
 * jamais le jeton, et les couleurs d'équipe réglées dans Accessibilité n'avaient plus aucun
 * effet sur le tableau des scores. Ce test empêche la cascade d'y revenir : la teinte DOIT
 * citer `--ac-team-ally` / `--ac-team-enemy`, même quand la ligne porte un `team_color`.
 */
describe('MatchScoreboard — couleurs d’équipe réglées par l’utilisateur (G.5)', () => {
  it('pose la pastille d’équipe avec les jetons d’accessibilité, jamais la couleur officielle du jeu', () => {
    renderScoreboard(
      <MatchScoreboard
        rows={[
          makeRow({ xuid: 'a', gamertag: 'Moi', team_side: '0', is_me: true, team_color: '#ff00ff' }),
          makeRow({ xuid: 'b', gamertag: 'Eux', team_side: '1', team_color: '#00ff00' }),
        ]}
        t={MATCH_VIEW_TEXT.fr}
      />,
    )
    const [allie, adverse] = screen.getAllByTestId('team-swatch')
    expect(allie.getAttribute('style')).toContain('--ac-team-ally')
    expect(adverse.getAttribute('style')).toContain('--ac-team-enemy')
    // La couleur fournie par le backend ne doit plus teinter quoi que ce soit ici.
    expect(allie.getAttribute('style')).not.toContain('#ff00ff')
    expect(adverse.getAttribute('style')).not.toContain('#00ff00')
  })
})

/**
 * Un tableau par équipe, chacun dans sa propre carte grise : le nom et l'issue de l'équipe sont dans
 * le bandeau de la carte, plus dans une ligne de titre du tableau ni dans un cadre à trait double.
 */
describe('MatchScoreboard — une carte grise par équipe', () => {
  function deuxEquipes() {
    return [
      makeRow({ xuid: 'a', gamertag: 'Moi', team_side: '0', team_name: 'Aigle', is_me: true, outcome: 'win' }),
      makeRow({ xuid: 'b', gamertag: 'Allié', team_side: '0', team_name: 'Aigle', outcome: 'win' }),
      makeRow({ xuid: 'c', gamertag: 'Eux', team_side: '1', team_name: 'Cobra', outcome: 'loss' }),
    ]
  }

  it('chaque équipe a sa carte, avec son propre tableau', () => {
    renderScoreboard(<MatchScoreboard rows={deuxEquipes()} t={MATCH_VIEW_TEXT.fr} />)
    const cartes = screen.getAllByRole('region')
    expect(cartes).toHaveLength(2)
    for (const carte of cartes) {
      expect(within(carte).getAllByRole('table')).toHaveLength(1)
    }
    expect(within(cartes[0]).getByText('Moi')).toBeInTheDocument()
    expect(within(cartes[0]).queryByText('Eux')).toBeNull()
    expect(within(cartes[1]).getByText('Eux')).toBeInTheDocument()
  })

  it('le bandeau porte le nom et l’issue de l’équipe, à la couleur de l’issue', () => {
    renderScoreboard(<MatchScoreboard rows={deuxEquipes()} t={MATCH_VIEW_TEXT.fr} />)
    const [mienne, adverse] = screen.getAllByRole('region')
    const bandeauMien = within(mienne).getByRole('heading')
    expect(bandeauMien).toHaveTextContent('Aigle')
    expect(within(bandeauMien).getByTestId('team-outcome')).toHaveTextContent('Victoire')
    expect(bandeauMien.firstElementChild?.getAttribute('style')).toContain('--ac-outcome-win')
    const bandeauAdverse = within(adverse).getByRole('heading')
    expect(bandeauAdverse).toHaveTextContent('Cobra')
    expect(within(bandeauAdverse).getByTestId('team-outcome')).toHaveTextContent('Défaite')
    expect(bandeauAdverse.firstElementChild?.getAttribute('style')).toContain('--ac-outcome-loss')
  })

  it('plus de ligne de titre dans le tableau ni de cadre à trait double', () => {
    const { container } = renderScoreboard(<MatchScoreboard rows={deuxEquipes()} t={MATCH_VIEW_TEXT.fr} />)
    expect(container.querySelector('[colspan]')).toBeNull()
    expect(container.querySelector('.border-2')).toBeNull()
    for (const table of screen.getAllByRole('table')) {
      expect(table.querySelectorAll('thead tr')).toHaveLength(1)
    }
  })

  it('MVP et LVP restent posés sur la cellule du joueur désigné par le serveur', () => {
    renderScoreboard(
      <MatchScoreboard
        rows={[
          makeRow({ xuid: 'a', gamertag: 'Haut', team_side: '0', kills: 20, deaths: 1, score: 3000, is_mvp: true }),
          makeRow({ xuid: 'b', gamertag: 'Bas', team_side: '1', kills: 1, deaths: 20, score: 10, outcome: 'loss', is_lvp: true }),
        ]}
        t={MATCH_VIEW_TEXT.fr}
      />,
    )
    const [carteHaut, carteBas] = screen.getAllByRole('region')
    expect(within(carteHaut).getByText('Haut').closest('td')?.getAttribute('style')).toContain('--ac-outcome-win')
    expect(within(carteBas).getByText('Bas').closest('td')?.getAttribute('style')).toContain('--ac-outcome-loss')
  })

  it('le badge suit is_mvp / is_lvp servis, pas le nombre de colonnes gagnées', () => {
    // « Detail » gagne quatre colonnes (frags, passes, morts, dégâts) : un décompte
    // par colonne le désignerait MVP. Le serveur pondère et désigne « Lourd »
    // (meilleur score) ; « Mid » est LVP. Seul le serveur fait foi.
    renderScoreboard(
      <MatchScoreboard
        rows={[
          makeRow({ xuid: 'a', gamertag: 'Detail', team_side: '0', kills: 20, assists: 10, deaths: 1, damage_dealt: 5000, score: 100 }),
          makeRow({ xuid: 'b', gamertag: 'Lourd', team_side: '0', kills: 5, assists: 2, deaths: 5, damage_dealt: 1000, score: 900, is_mvp: true }),
          makeRow({ xuid: 'c', gamertag: 'Mid', team_side: '0', kills: 10, assists: 5, deaths: 8, damage_dealt: 2000, score: 500, is_lvp: true }),
        ]}
        t={MATCH_VIEW_TEXT.fr}
      />,
    )
    const cellule = (nom: string) => screen.getByText(nom).closest('td') as HTMLElement
    expect(cellule('Lourd')).toHaveTextContent('MVP')
    expect(cellule('Lourd')).not.toHaveTextContent('LVP')
    expect(cellule('Mid')).toHaveTextContent('LVP')
    expect(cellule('Detail')).not.toHaveTextContent(/MVP|LVP/)
    expect(cellule('Detail').getAttribute('style') ?? '').not.toContain('inset')
  })

  it('sans is_mvp / is_lvp servis, aucun badge et aucun recalcul dans le navigateur', () => {
    renderScoreboard(
      <MatchScoreboard
        rows={[
          makeRow({ xuid: 'a', gamertag: 'Haut', team_side: '0', kills: 20, assists: 10, deaths: 1, damage_dealt: 5000 }),
          makeRow({ xuid: 'b', gamertag: 'Bas', team_side: '1', kills: 1, assists: 0, deaths: 20, damage_dealt: 100, outcome: 'loss' }),
        ]}
        t={MATCH_VIEW_TEXT.fr}
      />,
    )
    expect(screen.queryByText('MVP')).toBeNull()
    expect(screen.queryByText('LVP')).toBeNull()
  })

  it('un bot n’affiche jamais de badge, même servi', () => {
    renderScoreboard(
      <MatchScoreboard
        rows={[
          makeRow({ xuid: 'a', gamertag: 'Humain', team_side: '0' }),
          makeRow({ xuid: 'bid(1)', gamertag: 'Robot', team_side: '0', is_bot: true, is_mvp: true }),
        ]}
        t={MATCH_VIEW_TEXT.fr}
      />,
    )
    expect(screen.queryByText('MVP')).toBeNull()
  })
})
