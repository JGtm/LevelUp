/**
 * Tests — LA COLONNE DU CADRE STANDARD montée dans la vraie page : la carte, puis une colonne de la
 * largeur de `COTES_COLONNE_STANDARD` (équipes en lignes, puis le fil), la fiche d'un joueur qui prend la
 * place du fil, et les deux autres cadres inchangés.
 *
 * Même montage que `ReplayPage.frames.test.tsx` : la vraie page, la vraie toile (contexte 2D enregistreur) et
 * le plus petit document du parc de fixtures de Go ; seuls le routeur et le réseau sont simulés. La
 * hauteur du fil et le défilement des équipes se résolvent dans le navigateur : ici on lit les cotes que
 * le rendu porte, jamais une mise en page.
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { REPLAY_TEXT } from './i18n/i18n'
import { COTES_LIGNE_FIL } from './model/cotesFeedLine'
import { COTES_COLONNE_STANDARD, FIL_STANDARD_HAUTEUR_MIN_PX } from './model/cotesStandard'
import { goToFrame, mountReplayPage, smallDoc, stubReplayPage, unstubReplayPage } from './test/replayPageHarness'
import { scoreboardRow } from './test/scoreboardRow'

vi.mock('@tanstack/react-router', async (importOriginal) =>
  (await import('./test/replayPageRouter')).routerMock(await importOriginal<typeof import('@tanstack/react-router')>()),
)

const T = REPLAY_TEXT.fr

beforeEach(() => {
  stubReplayPage()
})

afterEach(() => {
  unstubReplayPage()
})

/** Le joueur de la page est le premier du roster : sa ligne est la ligne suivie. */
async function mountReady() {
  const doc = smallDoc()
  const me = (doc.roster ?? [])[0]
  const context = {
    header: { map_ui: 'Detachment', mode_ui: 'Assassin en équipe', playlist_label: 'Partie rapide', start_time_label: '10 nov. 2026, 21:40' },
    scoreboard: [scoreboardRow(me.xuid, 'jgtm', null, { is_me: true })],
    highlight_events: [],
    media: null,
    source_unavailable: false,
  }
  return mountReplayPage(doc, context)
}

function columnOf(container: HTMLElement) {
  return container.querySelector<HTMLElement>('[data-replay-column="standard"]')
}

describe('ReplayPage : la colonne du Standard', () => {
  it('la grille est la carte puis une colonne de la largeur des cotes', async () => {
    const { container } = await mountReady()
    const grid = container.querySelector<HTMLElement>('[data-replay-grid="standard"]')
    expect(grid).not.toBeNull()
    expect(grid?.style.getPropertyValue('--replay-colonne-standard')).toBe(`${COTES_COLONNE_STANDARD.largeurPx}px`)
    // La variable de la classe est celle que la grille pose : la colonne a bien la largeur de la cote.
    expect(grid?.className).toContain('var(--replay-colonne-standard)')
    expect(grid?.className).not.toContain('30rem')
    const [carte, aside] = Array.from(grid?.children ?? [])
    expect(carte.querySelector('canvas')).not.toBeNull()
    expect(aside.tagName).toBe('ASIDE')
    expect(aside.contains(columnOf(container))).toBe(true)
  })

  it('la colonne porte la marge, l’écart et un filet neutre à gauche', async () => {
    const { container } = await mountReady()
    const colonne = columnOf(container)
    expect(colonne?.style.padding).toBe(`${COTES_COLONNE_STANDARD.margeVerticalePx}px ${COTES_COLONNE_STANDARD.margeLateralePx}px`)
    expect(colonne?.style.gap).toBe(`${COTES_COLONNE_STANDARD.ecartBlocsPx}px`)
    expect(colonne?.className).toContain('@grille-xl/page:border-l')
    expect(colonne?.className).toContain('border-border')
    // Sous le seuil `xl` du conteneur de page, la colonne passe sous la carte : son filet est alors à son haut.
    expect(colonne?.className).toContain('border-t')
    expect(colonne?.className).toContain('@grille-xl/page:border-t-0')
  })

  it('la carte et la colonne sont UN seul bloc arrondi de 12 px, bordé, sans écart ; la toile n’a pas de cadre propre', async () => {
    const { container } = await mountReady()
    const grid = container.querySelector<HTMLElement>('[data-replay-grid="standard"]')
    for (const cls of ['rounded-xl', 'border', 'border-border', 'bg-card', 'overflow-hidden']) expect(grid?.classList.contains(cls)).toBe(true)
    expect(grid?.classList.contains('gap-3')).toBe(false)
    // Le bloc de la toile ne porte ni bordure, ni rayon, ni fond : il est dans le bloc commun.
    const bloc = container.querySelector<HTMLElement>('[data-replay-plan-block]')
    expect(grid?.contains(bloc)).toBe(true)
    for (const cls of ['rounded-lg', 'border', 'bg-card', 'overflow-hidden']) expect(bloc?.classList.contains(cls)).toBe(false)
    // Un seul bloc arrondi dans la grille : ni la carte ni la colonne n'en ont un second.
    expect(grid?.querySelectorAll('.rounded-xl, .rounded-lg.border').length).toBe(1)
  })

  it('de haut en bas : les équipes, puis le fil', async () => {
    const { container } = await mountReady()
    const [equipes, fil] = Array.from(columnOf(container)?.children ?? [])
    // L'enveloppe des équipes (`contents` : sa boîte est celle de son contenu) porte le bloc des équipes.
    expect(equipes).toHaveAttribute('data-testid', 'replay-above-slot')
    expect(equipes.className).toContain('contents')
    expect(equipes.firstElementChild).toHaveAttribute('data-replay-roster-column')
    expect(fil.contains(screen.getByTestId('replay-feed-slot'))).toBe(true)
    // Plus aucune colonne de fiches en plafond de 30 rem dans le Standard.
    expect(columnOf(container)?.querySelector('[data-replay-player-card]')).not.toBeNull()
    expect(container.querySelector('[data-replay-body="standard"] .xl\\:max-h-\\[30rem\\]')).toBeNull()
  })

  it('le fil garde au moins cinq lignes : sa cellule a un plancher de cinq lignes du fil, titre compris', async () => {
    const { container } = await mountReady()
    const cellule = screen.getByTestId('replay-feed-slot').parentElement as HTMLElement
    expect(parseFloat(cellule.style.minHeight)).toBe(FIL_STANDARD_HAUTEUR_MIN_PX)
    expect(FIL_STANDARD_HAUTEUR_MIN_PX).toBeGreaterThanOrEqual(COTES_COLONNE_STANDARD.filLignesMin * COTES_LIGNE_FIL.hauteurPx)
    // Les équipes sont la part qui cède : rétrécissables, jamais un bloc qui garde sa taille.
    expect(columnOf(container)?.querySelector('[data-replay-roster-column]')?.className).not.toContain('shrink-0')
  })

  it('le joueur au point de vue se lit à sa pastille de camp en anneau, sans mention écrite ni dépli', async () => {
    const { container } = await mountReady()
    expect(screen.queryAllByText(T.roster.viewpointOf)).toHaveLength(0)
    expect(columnOf(container)?.querySelectorAll('.rc--pov')).toHaveLength(1)
    expect(columnOf(container)?.querySelectorAll('.rc--fol')).toHaveLength(0)
    expect(columnOf(container)?.querySelectorAll('[data-replay-roster-detail]')).toHaveLength(0)
  })

  it('un clic sur une ligne remplace TOUTE la colonne par la fiche : équipes et fil restent montés, masqués ; « Équipes » la referme', async () => {
    const { container } = await mountReady()
    const ligne = columnOf(container)?.querySelector<HTMLElement>('[data-replay-player-card]') as HTMLElement
    expect(ligne.getAttribute('aria-pressed')).toBe('false')
    const feedSlot = screen.getByTestId('replay-feed-slot')
    const equipes = screen.getByTestId('replay-above-slot')
    const roster = container.querySelector('[data-replay-roster-column]')
    expect(equipes.hasAttribute('aria-hidden')).toBe(false)
    fireEvent.click(ligne)
    expect(ligne.getAttribute('aria-pressed')).toBe('true')
    // Les équipes ne restent plus au-dessus : masquées, comme le fil, mais toujours montées.
    expect(equipes.getAttribute('aria-hidden')).toBe('true')
    expect(equipes.className).toContain('invisible')
    expect(feedSlot.getAttribute('aria-hidden')).toBe('true')
    // La fiche est dans la colonne, et c'est elle qui la remplit : retour « Équipes » (et non « Retour au fil »).
    const fiche = columnOf(container)?.querySelector<HTMLElement>('[data-replay-fiche-column]') as HTMLElement
    expect(fiche).not.toBeNull()
    expect(fiche.parentElement?.className).toContain('absolute inset-0')
    expect(feedSlot.parentElement?.contains(fiche)).toBe(true)
    expect(columnOf(container)?.className).toContain('relative')
    const retour = within(fiche).getByRole('button', { name: T.playerPanel.backToTeams })
    fireEvent.click(retour)
    expect(container.querySelector('[data-replay-fiche-column]')).toBeNull()
    expect(screen.getByTestId('replay-feed-slot')).toBe(feedSlot)
    expect(screen.getByTestId('replay-above-slot')).toBe(equipes)
    expect(container.querySelector('[data-replay-roster-column]')).toBe(roster)
    expect(feedSlot.hasAttribute('aria-hidden')).toBe(false)
    expect(equipes.hasAttribute('aria-hidden')).toBe(false)
    expect(ligne.getAttribute('aria-pressed')).toBe('false')
  })

  it('Échap rend la colonne, une couche à la fois, sans quitter le cadre', async () => {
    const { container } = await mountReady()
    fireEvent.click(columnOf(container)?.querySelector<HTMLElement>('[data-replay-player-card]') as HTMLElement)
    expect(screen.getByRole('button', { name: T.playerPanel.backToTeams })).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('button', { name: T.playerPanel.backToTeams })).toBeNull()
    // La fiche fermée, la colonne est celle du Standard : le cadre n'a pas été quitté par la même frappe.
    expect(columnOf(container)).not.toBeNull()
  })

  it('« Fil complet » rend la colonne, et le fil retrouve la même cellule', async () => {
    const { container } = await mountReady()
    const feedSlot = screen.getByTestId('replay-feed-slot')
    fireEvent.click(columnOf(container)?.querySelector<HTMLElement>('[data-replay-player-card]') as HTMLElement)
    fireEvent.click(screen.getByRole('button', { name: T.playerPanel.fullFeed }))
    expect(container.querySelector('[data-replay-fiche-column]')).toBeNull()
    expect(screen.getByTestId('replay-feed-slot')).toBe(feedSlot)
  })

  it('la toile ne se remonte pas à l’ouverture de la fiche', async () => {
    const { container } = await mountReady()
    const canvas = container.querySelector('canvas')
    fireEvent.click(columnOf(container)?.querySelector<HTMLElement>('[data-replay-player-card]') as HTMLElement)
    expect(container.querySelector('canvas')).toBe(canvas)
    expect(container.querySelectorAll('canvas')).toHaveLength(1)
  })
})

describe('ReplayPage : le Cinéma garde sa colonne', () => {
  it('colonne souple de 30 rem, sans la largeur de colonne du Standard ; sans rangée posée, les équipes y sont en lignes', async () => {
    const { container } = await mountReady()
    {
      goToFrame('cinema')
      const grid = container.querySelector<HTMLElement>('[data-replay-grid="cinema"]')
      expect(grid?.className).toContain('minmax(0,30rem)')
      // Chaque plan garde son propre cadre et l'écart avec sa colonne.
      expect(grid?.classList.contains('gap-3')).toBe(true)
      expect(grid?.classList.contains('rounded-xl')).toBe(false)
      expect(container.querySelector('[data-replay-plan-block]')?.classList.contains('rounded-lg')).toBe(true)
      expect(grid?.style.getPropertyValue('--replay-colonne-standard')).toBe('')
      expect(columnOf(container)).toBeNull()
      expect(container.querySelector('[data-replay-roster-column]')).not.toBeNull()
      expect(container.querySelector('aside [class*="@grille-xl/page:max-h-[30rem]"]')).not.toBeNull()
    }
  })

  it('Cinéma : la fiche s’ouvre en fenêtre, la colonne garde ses équipes et son fil, sans sélecteur ni pied', async () => {
    const { container } = await mountReady()
    goToFrame('cinema')
    const feed = screen.getByTestId('replay-feed-slot')
    const roster = container.querySelector('[data-replay-roster-column]')
    fireEvent.click(container.querySelector<HTMLElement>('[data-replay-roster-column] [data-replay-player-card]') as HTMLElement)
    expect(screen.getByRole('button', { name: T.playerPanel.close })).toBeInTheDocument()
    expect(container.querySelector('[data-replay-fiche-column]')).toBeNull()
    expect(container.querySelector('[data-replay-player-picker]')).toBeNull()
    expect(container.querySelector('[data-replay-fiche-extract]')).toBeNull()
    expect(screen.queryByTestId('replay-above-slot')).toBeNull()
    expect(screen.getByTestId('replay-feed-slot')).toBe(feed)
    expect(feed).not.toHaveAttribute('aria-hidden')
    expect(container.querySelector('[data-replay-roster-column]')).toBe(roster)
  })

  it('la cellule du fil survit au passage du Standard au Cinéma et retour', async () => {
    await mountReady()
    const feed = screen.getByTestId('replay-feed-slot')
    for (const frame of ['cinema', 'standard', 'cinema', 'standard'] as const) {
      goToFrame(frame)
      expect(screen.getByTestId('replay-feed-slot')).toBe(feed)
    }
  })
})
