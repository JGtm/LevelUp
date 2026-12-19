/**
 * Tests — la colonne des équipes en FICHES (`ReplayRosterColumn`) en GRANDE ÉQUIPE : le seuil (5 places par camp en fiches
 * en ligne, 6 en minis par paires), le 12 contre 12 (paires de minis avec leur F / M / A, pas de défilement) et la place sans
 * rendu qui garde sa cellule. Extraits de `ReplayRosterColumn.test.tsx` (seuil de taille) sans changer un test.
 */
import { useMemo } from 'react'
import type { ComponentProps } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'

import type { MatchScoreboardRow } from '@/lib/api/types'
import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'
import { buildPlayers } from '@/lib/replay/rosterLogic'

import { ReplayRosterColumn } from './ReplayRosterColumn'
import { COTES_COLONNE_FICHES, GABARIT_FICHE } from '../model/cardGabarit'
import { trackedPlayerOf } from '../model/playerPanelLogic'
import { REPLAY_TEXT } from '../i18n/i18n'
import { scoreboardRow } from '../test/scoreboardRow'
import { testReplayDoc } from '../test/testDoc'

type Props = Omit<ComponentProps<typeof ReplayRosterColumn>, 'players' | 'tracked' | 'allegiance'> & {
  scoreboard: MatchScoreboardRow[]
  /** Le joueur regardé par la page (clé de feuille ou de roster) ; `null` = personne. */
  watched?: string | null
}

/** La colonne montée depuis une feuille, comme la page : jointure film <-> base, puis joueur suivi retrouvé au roster. */
function Colonne({ scoreboard, watched = null, ...rest }: Props) {
  const players = useMemo(() => buildPlayers(rest.doc, scoreboard), [rest.doc, scoreboard])
  const tracked = useMemo(() => trackedPlayerOf(watched, players), [watched, players])
  return <ReplayRosterColumn {...rest} players={players} tracked={tracked} allegiance={NO_ALLEGIANCE} />
}

const T = REPLAY_TEXT.fr

/** Les fiches de joueur rendues : celles qui portent le repère de fiche. */
function lignes(container: HTMLElement) {
  return [...container.querySelectorAll('[data-replay-player-card]')] as HTMLElement[]
}

/** La hauteur posée sur une fiche, par la variable de sa forme. */
const hauteur = (fiche: HTMLElement) => fiche.style.getPropertyValue('--rc-h')

/** Un match à deux camps de `parCamp` places chacun, vitalité pleine à la lecture ; le joueur 0 n'entre qu'à `debutJoueur0`. */
function documentParCamp(parCamp: number, debutJoueur0 = 0) {
  const n = parCamp * 2
  return testReplayDoc({
    frameCount: 300,
    frameIntervalMs: 100,
    originMs: 0,
    roster: Array.from({ length: n }, (_, i) => ({ xuid: `X${i}`, filmIndex: i, seat: i % parCamp, name: `Joueur${i}`, team: i < parCamp ? 0 : 1 })),
    tracks: Array.from({ length: n }, (_, i) => ({
      slot: 512 + i, team: i < parCamp ? 0 : 1, xuid: `X${i}`, startFrame: i === 0 ? debutJoueur0 : 0, endFrame: 290, points: [{ t: 0, x: i, y: i, sh: 1, hp: 1 }],
    })),
  })
}

describe('ReplayRosterColumn — seuil de la Grande équipe', () => {
  it('5 places par camp : des fiches en ligne, la part des équipes défile, en-tête de colonne présent', () => {
    const vue = render(<Colonne doc={documentParCamp(5)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('.overflow-y-auto')).toHaveLength(1)
    expect(screen.getAllByText(T.roster.colKda)).toHaveLength(1)
    for (const l of lignes(vue.container)) expect(hauteur(l)).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
    expect(lignes(vue.container)).toHaveLength(10)
  })

  it('6 places par camp : des minis par paires, sans en-tête de colonne ni défilement', () => {
    const vue = render(<Colonne doc={documentParCamp(6)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('.overflow-y-auto')).toHaveLength(0)
    expect(screen.queryByText(T.roster.colKda)).toBeNull()
    for (const l of lignes(vue.container)) {
      expect(l.getAttribute('data-replay-card')).toBe('mini')
      expect(hauteur(l)).toBe(`${GABARIT_FICHE.mini.heightPx}px`)
    }
    expect(lignes(vue.container)).toHaveLength(12)
  })
})

describe('ReplayRosterColumn — Grande équipe, 12 contre 12', () => {
  it('six paires de minis côte à côte par camp, l’en-tête de camp au-dessus, 6 px entre minis', () => {
    const vue = render(<Colonne doc={documentParCamp(12)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    const camps = vue.container.querySelectorAll('section')
    expect(camps).toHaveLength(2)
    for (const camp of camps) {
      expect(camp.querySelectorAll('h3')).toHaveLength(1)
      const grille = camp.querySelector('.grid') as HTMLElement
      expect(grille.style.gridTemplateColumns).toBe('repeat(2, minmax(0, 1fr))')
      expect(grille.style.columnGap).toBe(`${COTES_COLONNE_FICHES.ecartPairesPx}px`)
      expect(grille.style.rowGap).toBe(`${COTES_COLONNE_FICHES.ecartPairesPx}px`)
      expect(grille.children).toHaveLength(12)
    }
    expect(lignes(vue.container)).toHaveLength(24)
  })

  it('aucune zone défilante ni en-tête de colonnes ; chaque mini porte son triplet F / M / A, sans cellule d’équipement', () => {
    const feuille = Array.from({ length: 24 }, (_, i) =>
      scoreboardRow(`X${i}`, `Joueur${i}`, i < 12 ? 'a' : 'b', { kills: i, deaths: 3, assists: 2 }),
    )
    const vue = render(<Colonne doc={documentParCamp(12)} scoreboard={feuille} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('.overflow-y-auto')).toHaveLength(0)
    expect(screen.queryByText(T.roster.colKda)).toBeNull()
    for (const mini of lignes(vue.container)) {
      expect(mini.classList.contains('rc--kda')).toBe(true)
      expect(mini.querySelector('.rc-kit')).toBeNull()
    }
    const septieme = screen.getByRole('button', { name: 'Ouvrir la fiche de Joueur7' })
    expect(septieme.querySelector('.rc-kda')?.textContent).toBe('7/3/2')
  })

  it('un clic sur une fiche rend la page avec la bonne clé', () => {
    const onCard = vi.fn()
    render(<Colonne doc={documentParCamp(12)} scoreboard={[]} frame={10} locale="fr" onCard={onCard} />)
    fireEvent.click(screen.getByRole('button', { name: 'Ouvrir la fiche de Joueur13' }))
    expect(onCard).toHaveBeenCalledWith('X13')
  })

  it('le joueur au point de vue a le viseur mais pas de dépli', () => {
    const vue = render(<Colonne doc={documentParCamp(12)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} watched="X3" />)
    expect(vue.container.querySelectorAll('[data-replay-roster-detail]')).toHaveLength(0)
    expect(screen.getByRole('button', { name: 'Ouvrir la fiche de Joueur3' }).className).toContain('rc--pov')
  })
})

describe('ReplayRosterColumn — Grande équipe, une place sans rendu garde sa cellule', () => {
  /** La position de chaque fiche dans la grille de son camp : son rang parmi les cellules. */
  function rangs(container: HTMLElement) {
    const grille = container.querySelector('section .grid') as HTMLElement
    return {
      cellules: grille.children.length,
      rang: (nom: string) => [...grille.children].indexOf(screen.getByRole('button', { name: `Ouvrir la fiche de ${nom}` })),
      vides: grille.querySelectorAll('[data-replay-seat-empty]').length,
    }
  }

  it('avant l’entrée du joueur 0, sa cellule est vide et les autres gardent leur rang ; à son entrée, rien ne bouge', () => {
    const doc = documentParCamp(12, 100)
    const avant = render(<Colonne doc={doc} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    const t0 = rangs(avant.container)
    expect(t0.cellules).toBe(12)
    expect(t0.vides).toBe(1)
    const rangsAvant = [1, 2, 7, 11].map((i) => t0.rang(`Joueur${i}`))
    expect(rangsAvant).toEqual([1, 2, 7, 11])
    avant.unmount()

    const apres = render(<Colonne doc={doc} scoreboard={[]} frame={150} locale="fr" onCard={vi.fn()} />)
    const t1 = rangs(apres.container)
    expect(t1.cellules).toBe(12)
    expect(t1.vides).toBe(0)
    expect(t1.rang('Joueur0')).toBe(0)
    expect([1, 2, 7, 11].map((i) => t1.rang(`Joueur${i}`))).toEqual(rangsAvant)
  })

  it('la cellule vide a la hauteur d’une mini, n’est ni lue ni cliquable', () => {
    const vue = render(<Colonne doc={documentParCamp(12, 100)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    const vide = vue.container.querySelector('[data-replay-seat-empty]') as HTMLElement
    expect(vide.style.height).toBe(`${GABARIT_FICHE.mini.heightPx}px`)
    expect(vide.getAttribute('aria-hidden')).toBe('true')
    expect(vide.hasAttribute('data-replay-player-card')).toBe(false)
  })

  it('hors Grande équipe, une place sans rendu ne produit toujours aucune fiche', () => {
    const vue = render(<Colonne doc={documentParCamp(4, 100)} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('[data-replay-seat-empty]')).toHaveLength(0)
    expect(lignes(vue.container)).toHaveLength(7)
  })
})
