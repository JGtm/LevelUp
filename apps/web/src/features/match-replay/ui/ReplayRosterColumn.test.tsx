/**
 * Tests — la colonne des équipes en FICHES (`ReplayRosterColumn`, `ReplayPlayerCard` en ligne et en mini).
 *
 * Ce qu'ils protègent : une fiche par PLACE (jamais plus de fiches que de places), le joueur mort qui
 * écrit son retour à la place des barres, les places en attente (même règle que dans la rangée), le joueur
 * suivi qui se lit à son nom souligné et à sa bordure (sans dépli ni mention écrite), la lecture ancienne qui
 * pâlit, la part des équipes qui défile sans rogner l'ourlet des fiches, et le clic qui rend la page avec la
 * bonne clé — au contrat des fiches (`data-replay-player-card`, gardes d'appui).
 */
import { useMemo } from 'react'
import type { ComponentProps } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'

import type { MatchScoreboardRow } from '@/lib/api/types'
import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'
import { buildPlayers } from '@/lib/replay/rosterLogic'

import { ReplayRosterColumn } from './ReplayRosterColumn'
import { GABARIT_FICHE, OURLET_FICHE_PX } from '../model/cardGabarit'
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

const NOMS = ['Alpha', 'Bravo', 'Charlie', 'Delta', 'Echo', 'Foxtrot', 'Golf', 'Hotel']
const XUIDS = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H']
const FUSIL = '0xAAAA'
const PISTOLET = '0xBBBB'

/** Une vie du joueur `i` : slot 512 + i, vitalité lue au départ (bouclier 0,4, santé 0,7). */
function vie(i: number, debut: number, fin: number, slot = 512 + i) {
  return {
    slot, team: i < 4 ? 0 : 1, xuid: XUIDS[i], startFrame: debut, endFrame: fin,
    points: [{ t: debut, x: i, y: i, sh: 0.4, hp: 0.7 }],
  }
}

/** Un 4 contre 4 : Alpha porte un fusil et un pistolet, deux types de grenade, un grappin à une charge. */
function document4v4(extra: Parameters<typeof testReplayDoc>[0] = {}) {
  return testReplayDoc({
    frameCount: 300,
    frameIntervalMs: 100,
    originMs: 0,
    roster: NOMS.map((name, i) => ({ xuid: XUIDS[i], filmIndex: i, seat: i, name, team: i < 4 ? 0 : 1 })),
    tracks: NOMS.map((_, i) => vie(i, 0, 290)),
    weaponLabels: { [FUSIL]: { fr: 'Fusil', en: 'Rifle' }, [PISTOLET]: { fr: 'Pistolet', en: 'Pistol' } },
    loadouts: [{ t: 0, slot: 512, w: [FUSIL, PISTOLET] }],
    inventory: [{ t: 0, slot: 512, d: 0, am: [{ mag: 1, res: 2 }, { mag: 36, res: 108 }], g: [2, 0] }],
    grenadeLabels: [{ en: 'Frag', fr: 'Fragmentation' }, { en: 'Plasma', fr: 'Plasma' }],
    abilityLabels: { '20': { fr: 'Grappin', en: 'Grappleshot', img: '/static/weapons-assets/halo_infinite/hud/Grapple.png', tinted: true } },
    abilities: [{ t: 0, slot: 512, r: 20, src: 'i48' }],
    ...extra,
  })
}

const FEUILLE = NOMS.map((n, i) => scoreboardRow(XUIDS[i], n, i < 4 ? 'a' : 'b', { kills: i, deaths: 2, assists: 1 }))
const T = REPLAY_TEXT.fr

/** Les fiches de joueur rendues : celles qui portent le repère de fiche. */
function lignes(container: HTMLElement) {
  return [...container.querySelectorAll('[data-replay-player-card]')] as HTMLElement[]
}

/** La hauteur posée sur une fiche, par la variable de sa forme. */
const hauteur = (fiche: HTMLElement) => fiche.style.getPropertyValue('--rc-h')

describe('ReplayRosterColumn — 4 contre 4', () => {
  it('deux camps, huit fiches en ligne, un seul en-tête de colonne F / M / A', () => {
    const vue = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('section')).toHaveLength(2)
    expect(lignes(vue.container)).toHaveLength(8)
    for (const l of lignes(vue.container)) expect(l.getAttribute('data-replay-card')).toBe('ligne')
    expect(screen.getAllByText(T.roster.colKda)).toHaveLength(1)
    expect(screen.getByText(T.roster.colKda).getAttribute('title')).toBe(T.roster.colKdaTitle)
  })

  it('la fiche dit le nom, les deux barres et le triplet F / M / A de la feuille', () => {
    render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    const bravo = screen.getByRole('button', { name: 'Ouvrir la fiche de Bravo' })
    expect(within(bravo).getByText('Bravo')).toBeTruthy()
    expect(within(bravo).getByLabelText('Bouclier')).toBeTruthy()
    expect(within(bravo).getByLabelText('Santé')).toBeTruthy()
    // Le bouclier est AU-DESSUS de la santé, et chacun garde sa valeur lue (0,4 et 0,7).
    expect(within(bravo).getByLabelText('Bouclier').style.getPropertyValue('--v')).toBe('0.4')
    expect(within(bravo).getByLabelText('Santé').style.getPropertyValue('--v')).toBe('0.7')
    expect(bravo.textContent).toContain('1/2/1')
  })

  it('la fiche porte la hauteur du gabarit de la ligne, 47 px, et la colonne ne la comprime pas', () => {
    const vue = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(GABARIT_FICHE.ligne.heightPx).toBe(47)
    for (const l of lignes(vue.container)) expect(hauteur(l)).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
  })

  it('la colonne qui défile garde l’ourlet des fiches : marge intérieure reprise en marge extérieure', () => {
    const vue = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    const colonne = vue.container.querySelector('[data-replay-roster-column]') as HTMLElement
    expect(colonne.style.padding).toBe(`${OURLET_FICHE_PX}px`)
    expect(colonne.style.margin).toBe(`-${OURLET_FICHE_PX}px`)
  })
})

describe('ReplayRosterColumn — arme, grenades, équipement', () => {
  it('l’arme en main, le stock de la grenade désignée et la vignette de l’équipement tiennent leur colonne', () => {
    render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    const alpha = screen.getByRole('button', { name: 'Ouvrir la fiche de Alpha' })
    expect(within(alpha).getByText('Fusil')).toBeTruthy()
    // Un seul type porté : désigné par déduction, son stock s'écrit.
    expect(within(alpha).getByTitle(/Fragmentation ×2/)).toBeTruthy()
    expect(within(alpha).getByRole('img', { name: 'Grappin' })).toBeTruthy()
    // Un joueur sans lecture d'inventaire garde ses colonnes, vides.
    const bravo = screen.getByRole('button', { name: 'Ouvrir la fiche de Bravo' })
    expect(within(bravo).queryByRole('img', { name: 'Grappin' })).toBeNull()
  })
})

describe('ReplayRosterColumn — joueur mort', () => {
  /** Echo meurt à 100 et revient à 180 (nouvelle vie, autre slot). */
  const docMort = () =>
    document4v4({ tracks: [...NOMS.map((_, i) => (i === 4 ? vie(i, 0, 100) : vie(i, 0, 290))), vie(4, 180, 290, 600)] })

  it('« Réapparition dans … » prend la place des barres, et la fiche prend l’habit de la mort', () => {
    const vue = render(<Colonne doc={docMort()} scoreboard={FEUILLE} frame={140} locale="fr" onCard={vi.fn()} />)
    const echo = screen.getByRole('button', { name: 'Ouvrir la fiche de Echo' })
    expect(within(echo).getByText(/^Réapparition dans \d/)).toBeTruthy()
    expect(within(echo).queryByLabelText('Bouclier')).toBeNull()
    expect(within(echo).queryByLabelText('Santé')).toBeNull()
    expect(echo.className).toContain('rc--dead')
    // Les sept autres vivent : leurs barres sont là.
    expect(vue.container.querySelectorAll('[aria-label="Bouclier"]')).toHaveLength(7)
  })

  it('les effets de la fiche sont ceux de la tuile : éclat du coup fatal et son anneau, puis éclat de réapparition', () => {
    const mort = render(<Colonne doc={docMort()} scoreboard={FEUILLE} frame={105} locale="fr" onCard={vi.fn()} />)
    const echo = screen.getByRole('button', { name: 'Ouvrir la fiche de Echo' })
    expect((echo.querySelector('.rc-bg') as HTMLElement).className).toContain('replay-flash-death')
    expect(echo.querySelector('.rc-fx-death')).toBeTruthy()
    mort.unmount()
    render(<Colonne doc={docMort()} scoreboard={FEUILLE} frame={185} locale="fr" onCard={vi.fn()} />)
    const revenu = screen.getByRole('button', { name: 'Ouvrir la fiche de Echo' })
    expect((revenu.querySelector('.rc-bg') as HTMLElement).className).toContain('replay-flash-respawn')
    expect(revenu.querySelector('.rc-fx-resp')).toBeTruthy()
  })

  it('sans vie suivante, le joueur ne revient plus : le retour n’est jamais deviné', () => {
    render(<Colonne doc={document4v4({ tracks: NOMS.map((_, i) => (i === 4 ? vie(i, 0, 100) : vie(i, 0, 290))) })} scoreboard={FEUILLE} frame={140} locale="fr" onCard={vi.fn()} />)
    const echo = screen.getByRole('button', { name: 'Ouvrir la fiche de Echo' })
    expect(within(echo).getByText(`${T.goneLabel} · ${T.goneValue}`)).toBeTruthy()
    expect(within(echo).queryByText(/Réapparition dans/)).toBeNull()
  })

  it('la fiche vivante n’écrit pas de retour', () => {
    render(<Colonne doc={docMort()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(screen.queryByText(/Réapparition dans/)).toBeNull()
  })
})

/** La place 0 tenue par le Partant (jusqu'à 50), vide de 60 à 99, puis par l'Arrivant dès 100 — qui n'apparaît qu'à 120. */
function documentDesPlaces() {
  const vieP = (xuid: string, slot: number, debut: number, fin: number) => ({
    slot, team: 0, xuid, startFrame: debut, endFrame: fin, points: [{ t: debut, x: 0, y: 0 }],
  })
  return testReplayDoc({
    frameCount: 200,
    frameIntervalMs: 100,
    originMs: 0,
    roster: [
      { xuid: 'P', filmIndex: 0, seat: 0, seatSource: 'lu', name: 'Partant', team: 0, presence: [{ from: 0, to: 50, toMax: 59 }] },
      { xuid: 'A', filmIndex: 9, seat: 0, seatSource: 'apparie', name: 'Arrivant', team: 0, presence: [{ from: 100, to: 199 }] },
      { xuid: 'T', filmIndex: 1, seat: 1, seatSource: 'lu', name: 'Titulaire', team: 0, presence: [{ from: 0, to: 199 }] },
    ],
    tracks: [vieP('P', 512, 0, 50), vieP('A', 530, 120, 199), vieP('T', 513, 0, 199)],
  })
}

describe('ReplayRosterColumn — places en attente', () => {
  const rendre = (frame: number) => render(<Colonne doc={documentDesPlaces()} scoreboard={[]} frame={frame} locale="fr" onCard={vi.fn()} />)

  it('place libre : aucun nom, son état à la place des barres, jamais cliquable', () => {
    const vue = rendre(80)
    expect(screen.getByText(T.seatVacant)).toBeTruthy()
    expect(screen.getByTitle(T.seatVacantHint)).toBeTruthy()
    expect(screen.queryByText('Partant')).toBeNull()
    expect(screen.queryByText('Arrivant')).toBeNull()
    // Une fiche de joueur (Titulaire) et une fiche d'attente : deux fiches, une place chacune.
    expect(lignes(vue.container)).toHaveLength(1)
    expect(screen.getByTitle(T.seatVacantHint).hasAttribute('data-replay-player-card')).toBe(false)
    expect(screen.getByTitle(T.seatVacantHint).getAttribute('role')).toBeNull()
  })

  it('occupant pas encore apparu : son nom et « pas encore apparu »', () => {
    rendre(110)
    expect(screen.getByText('Arrivant')).toBeTruthy()
    expect(screen.getByText(T.seatNotSpawned)).toBeTruthy()
    expect(screen.getByTitle(T.seatNotSpawnedHint)).toBeTruthy()
  })

  it('apparu : sa fiche remplace la fiche d’attente ; le partant n’est jamais nommé', () => {
    const vue = rendre(150)
    expect(screen.getByText('Arrivant')).toBeTruthy()
    expect(screen.queryByText(T.seatNotSpawned)).toBeNull()
    expect(screen.queryByText('Partant')).toBeNull()
    expect(lignes(vue.container)).toHaveLength(2)
  })

  it('la fiche d’attente a la boîte d’une fiche de joueur : mêmes cotes, tiretée, rien ne bouge', () => {
    const vue = rendre(80)
    const attente = screen.getByTitle(T.seatVacantHint) as HTMLElement
    expect(attente.style.getPropertyValue('--rc-h')).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
    expect(attente.style.getPropertyValue('--rc-minw')).toBe(`${GABARIT_FICHE.ligne.minW}px`)
    expect(attente.className).toContain('rc--seat')
    // Ni cellules, ni compteurs, ni actions sur une place en attente.
    expect(attente.querySelector('.rc-kit, .rc-kda, .rc-act button, .rc-bars')).toBeNull()
    expect(lignes(vue.container)[0].style.getPropertyValue('--rc-h')).toBe(attente.style.getPropertyValue('--rc-h'))
  })

  it('la place libre cache son nom, le remplaçant pas encore apparu garde le sien : ni l’un ni l’autre n’a de corps à montrer', () => {
    rendre(80)
    const libre = screen.getByTitle(T.seatVacantHint) as HTMLElement
    expect(libre.className).toContain('rc--vacant')
    expect(libre.querySelector('b')?.getAttribute('aria-hidden')).toBe('true')
    cleanup()
    rendre(110)
    expect((screen.getByTitle(T.seatNotSpawnedHint) as HTMLElement).className).not.toContain('rc--vacant')
  })

  it('les deux états parlent anglais en anglais', () => {
    const vue = render(<Colonne doc={documentDesPlaces()} scoreboard={[]} frame={80} locale="en" />)
    expect(vue.getByText('Open slot')).toBeTruthy()
    vue.rerender(<Colonne doc={documentDesPlaces()} scoreboard={[]} frame={110} locale="en" />)
    expect(vue.getByText('Not spawned yet')).toBeTruthy()
  })
})

describe('ReplayRosterColumn — joueur suivi', () => {
  const rendre = (watched: string | null) =>
    render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} watched={watched} />)

  it('la fiche du joueur au point de vue a sa pastille de camp en anneau (classe), sans bordure de suivi, mention écrite ni dépli', () => {
    const vue = rendre('A')
    const alpha = screen.getByRole('button', { name: 'Ouvrir la fiche de Alpha' })
    expect(alpha.className).toContain('rc--pov')
    expect(alpha.className).not.toContain('rc--fol')
    expect(within(alpha).queryByText(T.roster.viewpointOf)).toBeNull()
    expect(alpha.title).toContain(T.roster.viewpointOf)
    expect(vue.container.querySelector('[data-replay-roster-detail]')).toBeNull()
    // Le paquetage complet reste dans la fiche détaillée : la fiche garde sa hauteur de ligne.
    expect(hauteur(alpha)).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
    expect(alpha.nextElementSibling?.hasAttribute('data-replay-player-card') ?? false).toBe(true)
  })

  it('un seul point de vue : les autres gardent leur disque plein et n’ont pas l’infobulle', () => {
    const vue = rendre('A')
    expect(vue.container.querySelectorAll('.rc--pov')).toHaveLength(1)
    expect(vue.container.querySelectorAll('.rc-dot')).toHaveLength(8)
    expect(screen.queryAllByText(T.roster.viewpointOf)).toHaveLength(0)
    expect(screen.getByRole('button', { name: 'Ouvrir la fiche de Bravo' }).title).not.toContain(T.roster.viewpointOf)
  })

  it('personne au point de vue : aucun anneau', () => {
    const vue = rendre(null)
    expect(vue.container.querySelector('.rc--pov')).toBeNull()
  })

  it('un joueur suivi mort garde sa taille : aucune fiche ne change de hauteur', () => {
    const doc = document4v4({ tracks: NOMS.map((_, i) => (i === 0 ? vie(i, 0, 100) : vie(i, 0, 290))) })
    const vue = render(<Colonne doc={doc} scoreboard={FEUILLE} frame={140} locale="fr" onCard={vi.fn()} watched="A" />)
    expect(vue.container.querySelector('[data-replay-roster-detail]')).toBeNull()
    for (const l of lignes(vue.container)) expect(hauteur(l)).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
  })
})

describe('ReplayRosterColumn — lecture ancienne', () => {
  it('une vitalité lue il y a longtemps pâlit ; une lecture fraîche garde sa pleine encre', () => {
    const frais = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={1} locale="fr" onCard={vi.fn()} />)
    const opaciteFrais = Number((frais.getAllByLabelText('Bouclier')[0] as HTMLElement).style.opacity)
    frais.unmount()
    const ancien = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={200} locale="fr" onCard={vi.fn()} />)
    const opaciteAncien = Number((ancien.getAllByLabelText('Bouclier')[0] as HTMLElement).style.opacity)
    expect(opaciteFrais).toBeGreaterThan(0.95)
    expect(opaciteAncien).toBeCloseTo(0.5, 5)
  })

  it('l’arme en main pâlit avec l’âge de sa lecture', () => {
    const ancien = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={250} locale="fr" onCard={vi.fn()} />)
    const cellule = within(screen.getByRole('button', { name: 'Ouvrir la fiche de Alpha' })).getByText('Fusil').closest('[title]') as HTMLElement
    expect(cellule.className).toContain('rc-k--w1')
    expect(Number(cellule.style.opacity)).toBeCloseTo(0.5, 5)
    ancien.unmount()
  })
})

describe('ReplayRosterColumn — bot', () => {
  const docBot = () =>
    testReplayDoc({
      frameCount: 200,
      frameIntervalMs: 100,
      originMs: 0,
      roster: [
        { xuid: 'A', filmIndex: 0, seat: 0, name: 'Alpha', team: 0 },
        { xuid: '', bot: true, filmIndex: 2, seat: 2, name: 'Marc', team: 1 },
      ],
      tracks: [
        { slot: 512, team: 0, xuid: 'A', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1 }] },
        { slot: 514, team: 1, xuid: '', bot: 'Marc', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 3, y: 3 }] },
      ] as never,
    })

  it('un bot a sa fiche, avec sa pastille, et le clic rend sa clé de roster', () => {
    const onCard = vi.fn()
    render(<Colonne doc={docBot()} scoreboard={[scoreboardRow('A', 'Alpha', 'a')]} frame={10} locale="fr" onCard={onCard} />)
    fireEvent.click(screen.getByRole('button', { name: 'Ouvrir la fiche de Marc' }))
    expect(onCard).toHaveBeenCalledWith('bot:Marc')
  })
})

describe('ReplayRosterColumn — clic', () => {
  it('un clic rend la page avec la clé du joueur ; Entrée et Espace aussi', () => {
    const onCard = vi.fn()
    render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={onCard} />)
    const bravo = screen.getByRole('button', { name: 'Ouvrir la fiche de Bravo' })
    fireEvent.click(bravo)
    fireEvent.keyDown(bravo, { key: 'Enter' })
    fireEvent.keyDown(bravo, { key: ' ' })
    fireEvent.keyDown(bravo, { key: 'a' })
    expect(onCard.mock.calls).toEqual([['B'], ['B'], ['B']])
  })

  it('même contrat d’appui que les fiches : repère, focus clavier, souris sans focus, Espace gardé', () => {
    render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} selectedXuid="C" />)
    const charlie = screen.getByRole('button', { name: 'Ouvrir la fiche de Charlie' })
    expect(charlie.hasAttribute('data-replay-player-card')).toBe(true)
    expect(charlie.tabIndex).toBe(0)
    expect(charlie.getAttribute('aria-pressed')).toBe('true')
    expect(screen.getByRole('button', { name: 'Ouvrir la fiche de Delta' }).getAttribute('aria-pressed')).toBe('false')
    expect(fireEvent.mouseDown(charlie)).toBe(false)
    const global = vi.fn()
    window.addEventListener('keydown', global)
    fireEvent.keyDown(charlie, { key: ' ' })
    window.removeEventListener('keydown', global)
    expect(global).not.toHaveBeenCalled()
  })

  it('sans `onCard`, les fiches sont inertes', () => {
    const vue = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" />)
    expect(screen.queryAllByRole('button')).toEqual([])
    expect(lignes(vue.container)).toHaveLength(0)
  })
})

describe('ReplayRosterColumn — 4 contre 4 inchangé', () => {
  it('le même gabarit de ligne et la même zone qui défile', () => {
    const vue = render(<Colonne doc={document4v4()} scoreboard={FEUILLE} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('.overflow-y-auto')).toHaveLength(1)
    expect(hauteur(lignes(vue.container)[0])).toBe(`${GABARIT_FICHE.ligne.heightPx}px`)
  })
})

describe('ReplayRosterColumn — chacun pour soi', () => {
  it('un camp sans désignateur n’a ni en-tête ni pastille', () => {
    const doc = testReplayDoc({
      frameCount: 100,
      frameIntervalMs: 100,
      originMs: 0,
      roster: [{ xuid: 'A', filmIndex: 0, seat: 0, name: 'Alpha', team: -1 }],
      tracks: [{ slot: 512, team: -1, xuid: 'A', startFrame: 0, endFrame: 90, points: [{ t: 0, x: 0, y: 0 }] }],
    })
    const vue = render(<Colonne doc={doc} scoreboard={[]} frame={10} locale="fr" onCard={vi.fn()} />)
    expect(vue.container.querySelectorAll('h3')).toHaveLength(0)
    expect(lignes(vue.container)).toHaveLength(1)
  })
})
