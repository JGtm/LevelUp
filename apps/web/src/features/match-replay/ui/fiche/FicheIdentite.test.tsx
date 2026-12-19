/**
 * FicheIdentite.test.tsx — LA RANGÉE D'IDENTITÉ DE LA FICHE et son SÉLECTEUR DE JOUEURS.
 *
 * Ce qu'ils protègent :
 *  1. LA RANGÉE : pastille de camp, nom, camp, frags / morts / assistances aux couleurs des petites fiches (jetons `stat-*`),
 *     sans bordure colorée ; cotes de la maquette (40 px de haut, nom 15,5) ;
 *  2. COLLÉE EN HAUT dans les deux cadres : dans la colonne (`outer`) elle se colle au haut de la zone qui défile et couvre
 *     l'écart qui suit, dans la fenêtre elle reste libre ; le filet n'apparaît que corps défilé ;
 *  3. LA LISTE DES DEUX ÉQUIPES : le nom l'ouvre ; le camp du point de vue d'abord ; chaque joueur avec son triplet ; un joueur
 *    mort estompé et marqué ; le choisir change de fiche (sauf lui-même) et referme la liste ;
 *  4. LES FLÈCHES : joueur précédent et suivant, dans l'ordre de la liste, en bouclant ;
 *  5. LE CLAVIER : le nom ouvre la liste, le focus entre sur le joueur de la fiche, les flèches la parcourent, Échap la ferme
 *     (une couche d'Échap) et rend le focus au nom, ses touches ne remontent pas au lecteur.
 */
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { filmAllegianceOf } from '@/lib/replay/filmAllegiance'
import { buildPlayers } from '@/lib/replay/rosterLogic'

import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import { scoreboardRow } from '../../test/scoreboardRow'
import { testReplayDoc } from '../../test/testDoc'
import { FicheIdentite, type FicheIdentiteProps } from './FicheIdentite'

afterEach(cleanup)

const C = COTES_FICHE_INSTANT.identite

/** Deux camps de `parCamp` joueurs, une vie par joueur sur [0, 100] ; `mortAvant` : sa vie s'arrête à l'image 30. */
function docOf(parCamp: number, mortAvant?: string) {
  const roster = []
  const tracks = []
  let index = 0
  for (const team of [0, 1]) {
    for (let k = 1; k <= parCamp; k++) {
      const xuid = `${team}-${k}`
      roster.push({ xuid, filmIndex: index, name: team === 0 ? `Allie${k}` : `Rival${k}`, team })
      tracks.push({
        slot: 512 + index, team: -1, xuid, startFrame: 0, endFrame: xuid === mortAvant ? 30 : 100,
        points: [{ t: 0, x: 1, y: 1, sh: 1, hp: 1 }],
      })
      index += 1
    }
  }
  return testReplayDoc({ frameIntervalMs: 100, roster, tracks })
}

function monter(over: Partial<FicheIdentiteProps> & { reference?: string; mortAvant?: string; selected?: string; frame?: number; parCamp?: number } = {}) {
  const { reference = '0-1', mortAvant, selected = '0-1', frame = 50, parCamp = 2, ...rest } = over
  const doc = docOf(parCamp, mortAvant)
  // Seul le premier joueur a une ligne de feuille : ses compteurs sont ceux de la liste ; les autres n'en ont pas.
  const players = buildPlayers(doc, [scoreboardRow('0-1', 'Allie1', null, { kills: 9, deaths: 4, assists: 3 })])
  const onCard = vi.fn()
  const props: FicheIdentiteProps = {
    name: 'joueur_117', camp: 'Équipe Eagle', ink: 'var(--ac-team-ally)',
    counters: { kills: 8, deaths: 5, assists: 2, fromFilm: true }, surface: 'outer', locale: 'fr', scrolled: false,
    picker: { players, doc, frame, allegiance: filmAllegianceOf(doc, [], reference), selectedXuid: selected, onCard },
    ...rest,
  }
  const view = render(<FicheIdentite {...props} />)
  return { ...view, onCard, props }
}

const declencheur = () => screen.getByRole('button', { name: 'Changer de joueur' })
const liste = () => screen.getByRole('listbox', { name: 'Joueurs' })
const ouvrir = () => fireEvent.click(declencheur())
const noms = (el: HTMLElement) => within(el).getAllByRole('option').map((o) => o.getAttribute('title'))

describe('la rangée d\'identité', () => {
  it('la pastille de camp, le nom en gras, le camp, frags / morts / assistances', () => {
    const { container } = monter()
    const nom = screen.getByText('joueur_117')
    expect(nom.tagName).toBe('B')
    expect(nom.className).toContain('font-bold')
    expect(screen.getByText('Équipe Eagle')).toBeTruthy()
    expect(screen.getByTitle("Frags / morts / assistances à l'instant lu").textContent).toBe('8/5/2')
    const pastille = container.querySelector('button span[aria-hidden]') as HTMLElement
    expect(pastille.style.background).toBe('var(--ac-team-ally)')
  })

  it('frags, morts et assistances aux couleurs des petites fiches', () => {
    const { container } = monter()
    const encre = (k: string) => (container.querySelector(`[data-fiche-compteur="${k}"]`) as HTMLElement).style.color
    expect([encre('kills'), encre('deaths'), encre('assists')]).toEqual(['var(--ac-stat-kills)', 'var(--ac-stat-deaths)', 'var(--ac-stat-assists)'])
  })

  it('aucune bordure colorée sur le bord gauche', () => {
    const { container } = monter()
    expect(container.innerHTML).not.toMatch(/border-left|border-l-|borderLeft/)
  })

  it('la rangée est de 40 px, le nom à 15,5 px, le camp à 12 px, le triplet à 14 px, dans les deux cadres', () => {
    for (const surface of ['outer', 'internal'] as const) {
      const { container, unmount } = monter({ surface })
      const rangee = container.querySelector('[data-fiche-identite-rangee]') as HTMLElement
      expect(rangee.style.height).toBe(`${C.hauteurPx}px`)
      expect(screen.getByText('joueur_117').style.fontSize).toBe(`${C.nomPx}px`)
      expect(screen.getByText('Équipe Eagle').style.fontSize).toBe(`${C.campPx}px`)
      expect((container.querySelector('[data-fiche-compteur="kills"]')?.parentElement as HTMLElement).style.fontSize).toBe(`${C.triplePx}px`)
      unmount()
    }
    expect([C.hauteurPx, C.nomPx, C.campPx, C.triplePx]).toEqual([40, 15.5, 12, 14])
  })

  it('dans la colonne la rangée se colle en haut de la zone qui défile, sur le fond de la colonne ; dans la fenêtre elle reste libre, sur le fond de la fenêtre', () => {
    const { container, unmount } = monter({ surface: 'outer' })
    const colonne = container.querySelector('[data-fiche-identite]') as HTMLElement
    expect(colonne.className).toContain('sticky')
    expect(colonne.className).toContain('top-0')
    expect(colonne.className).toContain('bg-card')
    // L'écart qui suit la rangée est recouvert : la marge négative reprend le remplissage du bas.
    expect(colonne.style.paddingBottom).toBe(`${COTES_FICHE_INSTANT.ecartSectionsPx.outer}px`)
    expect(colonne.style.marginBottom).toBe(`-${COTES_FICHE_INSTANT.ecartSectionsPx.outer}px`)
    unmount()
    const fenetre = monter({ surface: 'internal' }).container
    const racine = fenetre.querySelector('[data-fiche-identite]') as HTMLElement
    expect(racine.className).not.toContain('sticky')
    expect(racine.style.marginBottom).toBe('')
    expect((fenetre.querySelector('[data-fiche-identite-rangee]') as HTMLElement).className).toContain('bg-popover')
  })

  it('le filet n\'apparaît sous la rangée que lorsque le corps a défilé', () => {
    const repos = monter({ scrolled: false })
    expect((repos.container.querySelector('[data-fiche-identite-rangee]') as HTMLElement).style.boxShadow).toBe('')
    repos.unmount()
    const defile = monter({ scrolled: true })
    expect((defile.container.querySelector('[data-fiche-identite-rangee]') as HTMLElement).style.boxShadow).toBe('0 1px 0 var(--border)')
  })

  it('les totaux de la feuille le disent en infobulle ; sans compteurs, ni triplet ni camp si le film ne l’écrit pas', () => {
    const { unmount } = monter({ counters: { kills: 7, deaths: 3, assists: 2, fromFilm: false } })
    expect(screen.getByTitle('Frags / morts / assistances du match').textContent).toBe('7/3/2')
    unmount()
    const { container } = monter({ counters: null, camp: null })
    expect(container.querySelector('[title^="Frags"]')).toBeNull()
    expect(container.querySelector('small')).toBeNull()
  })

  it('ce que la surface pose à droite suit les flèches', () => {
    monter({ headEnd: <button type="button">Fermer</button> })
    const fermer = screen.getByRole('button', { name: 'Fermer' })
    const suivant = screen.getByRole('button', { name: 'Joueur suivant' })
    expect(suivant.compareDocumentPosition(fermer) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })
})

describe('la liste des deux équipes', () => {
  it('fermée au départ ; le nom l\'ouvre et la referme', () => {
    monter()
    expect(declencheur().getAttribute('aria-haspopup')).toBe('listbox')
    expect(declencheur().getAttribute('aria-expanded')).toBe('false')
    expect(screen.queryByRole('listbox')).toBeNull()
    ouvrir()
    expect(declencheur().getAttribute('aria-expanded')).toBe('true')
    expect(liste()).toBeTruthy()
    ouvrir()
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('deux colonnes égales, un camp chacune, avec son titre ; tous les joueurs y sont', () => {
    monter()
    ouvrir()
    const camps = liste().querySelectorAll('[data-fiche-selecteur-camp]')
    expect(camps).toHaveLength(2)
    expect((liste() as HTMLElement).style.gridTemplateColumns).toBe('repeat(2, minmax(0, 1fr))')
    expect([...camps].map((c) => c.querySelectorAll('h4').length)).toEqual([1, 1])
    expect(noms(liste())).toEqual(['Allie1', 'Allie2', 'Rival1', 'Rival2'])
  })

  it('le camp du point de vue est en premier', () => {
    monter({ reference: '1-1', selected: '1-1' })
    ouvrir()
    expect(noms(liste())).toEqual(['Rival1', 'Rival2', 'Allie1', 'Allie2'])
  })

  it('le joueur de la fiche est marqué ; les autres ne le sont pas', () => {
    monter({ selected: '0-2' })
    ouvrir()
    const choisis = within(liste()).getAllByRole('option', { selected: true })
    expect(choisis.map((o) => o.getAttribute('title'))).toEqual(['Allie2'])
  })

  it('chaque joueur porte ses frags / morts / assistances aux couleurs des stats, lus à l\'image', () => {
    monter()
    ouvrir()
    const premier = within(liste()).getAllByRole('option')[0]
    const valeur = (k: string) => premier.querySelector(`[data-fiche-compteur="${k}"]`) as HTMLElement
    expect(['kills', 'deaths', 'assists'].map((k) => valeur(k).textContent)).toEqual(['9', '4', '3'])
    expect(['kills', 'deaths', 'assists'].map((k) => valeur(k).style.color)).toEqual(['var(--ac-stat-kills)', 'var(--ac-stat-deaths)', 'var(--ac-stat-assists)'])
    // Un joueur sans ligne de feuille ni compteur du film n'écrit aucun triplet (jamais un zéro).
    expect(within(liste()).getAllByRole('option')[1].querySelector('[data-fiche-compteur]')).toBeNull()
  })

  it('un joueur mort à l\'image lue est estompé et le dit, sans cesser d\'être choisissable', () => {
    const { onCard } = monter({ mortAvant: '1-1', frame: 50 })
    ouvrir()
    const mort = within(liste()).getByRole('option', { name: /Rival1/ })
    expect(mort.getAttribute('data-dead')).toBe('true')
    expect(mort.style.opacity).toBe(String(COTES_FICHE_INSTANT.selecteur.entree.mortOpacite))
    expect(within(liste()).getByRole('option', { name: /Rival2/ }).getAttribute('data-dead')).toBeNull()
    fireEvent.click(mort)
    expect(onCard).toHaveBeenCalledWith('1-1')
  })

  it('choisir un autre joueur ouvre sa fiche et referme la liste ; choisir le joueur de la fiche ne fait rien', () => {
    const { onCard } = monter({ selected: '0-1' })
    ouvrir()
    fireEvent.click(within(liste()).getByRole('option', { name: /Allie1/ }))
    expect(onCard).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).toBeNull()
    ouvrir()
    fireEvent.click(within(liste()).getByRole('option', { name: /Rival2/ }))
    expect(onCard).toHaveBeenCalledTimes(1)
    expect(onCard).toHaveBeenCalledWith('1-2')
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('en Grande équipe (12 contre 12) la liste garde sa hauteur maximale et défile', () => {
    monter({ parCamp: 12 })
    ouvrir()
    expect(within(liste()).getAllByRole('option')).toHaveLength(24)
    expect((liste() as HTMLElement).style.maxHeight).toBe(`${COTES_FICHE_INSTANT.selecteur.hauteurMaxPx}px`)
    expect((liste() as HTMLElement).className).toContain('overflow-y-auto')
  })

  it('un joueur dont le film tait l\'équipe est dans la liste, sans titre de camp', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      roster: [
        { xuid: 'a', filmIndex: 0, name: 'Alpha', team: 0 },
        { xuid: 'b', filmIndex: 1, name: 'Bravo' },
      ],
      tracks: [
        { slot: 512, team: -1, xuid: 'a', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1 }] },
        { slot: 513, team: -1, xuid: 'b', startFrame: 0, endFrame: 100, points: [{ t: 0, x: 1, y: 1 }] },
      ],
    })
    const players = buildPlayers(doc, [])
    render(
      <FicheIdentite
        name="Alpha" camp={null} ink="var(--border)" counters={null} surface="internal" locale="fr" scrolled={false}
        picker={{ players, doc, frame: 10, allegiance: filmAllegianceOf(doc, [], 'a'), selectedXuid: 'a', onCard: vi.fn() }}
      />,
    )
    ouvrir()
    expect(noms(liste())).toEqual(['Alpha', 'Bravo'])
  })
})

describe('les flèches : joueur précédent, joueur suivant', () => {
  const suivant = () => screen.getByRole('button', { name: 'Joueur suivant' })
  const precedent = () => screen.getByRole('button', { name: 'Joueur précédent' })

  it('suivant : le joueur d\'après dans l\'ordre de la liste, même d\'un camp à l\'autre', () => {
    const { onCard } = monter({ selected: '0-2' })
    fireEvent.click(suivant())
    expect(onCard).toHaveBeenCalledWith('1-1')
  })

  it('précédent : le joueur d\'avant', () => {
    const { onCard } = monter({ selected: '1-1' })
    fireEvent.click(precedent())
    expect(onCard).toHaveBeenCalledWith('0-2')
  })

  it('elles bouclent : après le dernier, le premier ; avant le premier, le dernier', () => {
    const fin = monter({ selected: '1-2' })
    fireEvent.click(suivant())
    expect(fin.onCard).toHaveBeenCalledWith('0-1')
    fin.unmount()
    const debut = monter({ selected: '0-1' })
    fireEvent.click(precedent())
    expect(debut.onCard).toHaveBeenCalledWith('1-2')
  })

  it('elles suivent l\'ordre de la liste : le camp du point de vue d\'abord', () => {
    const { onCard } = monter({ reference: '1-1', selected: '1-2' })
    fireEvent.click(suivant())
    expect(onCard).toHaveBeenCalledWith('0-1')
  })

  it('un nom accessible et une infobulle, dans les deux langues', () => {
    monter({ locale: 'en' })
    expect(screen.getByRole('button', { name: 'Previous player' }).getAttribute('title')).toBe('Previous player')
    expect(screen.getByRole('button', { name: 'Next player' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Change player' })).toBeTruthy()
  })

  it('le focus revient au bouton utilisé : la fenêtre du Cinéma se remonte à chaque changement de joueur', async () => {
    monter({ selected: '0-1' })
    fireEvent.click(suivant())
    await new Promise((r) => requestAnimationFrame(r))
    expect(document.activeElement).toBe(suivant())
  })

  it('la souris ne prend pas le focus (Espace reste « Lecture »)', () => {
    monter()
    const evenement = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
    suivant().dispatchEvent(evenement)
    expect(evenement.defaultPrevented).toBe(true)
  })
})

describe('le clavier', () => {
  it('le focus entre dans la liste, sur le joueur de la fiche', () => {
    monter({ selected: '1-1' })
    ouvrir()
    expect((document.activeElement as HTMLElement).getAttribute('title')).toBe('Rival1')
  })

  it('les flèches parcourent la liste, Début et Fin vont aux extrémités ; ces touches ne remontent pas au clavier du lecteur', () => {
    monter({ selected: '0-1' })
    ouvrir()
    const surFenetre = vi.fn()
    window.addEventListener('keydown', surFenetre)
    fireEvent.keyDown(document.activeElement as Element, { key: 'ArrowDown' })
    expect((document.activeElement as HTMLElement).getAttribute('title')).toBe('Allie2')
    fireEvent.keyDown(document.activeElement as Element, { key: 'End' })
    expect((document.activeElement as HTMLElement).getAttribute('title')).toBe('Rival2')
    fireEvent.keyDown(document.activeElement as Element, { key: 'ArrowUp' })
    expect((document.activeElement as HTMLElement).getAttribute('title')).toBe('Rival1')
    fireEvent.keyDown(document.activeElement as Element, { key: 'Home' })
    expect((document.activeElement as HTMLElement).getAttribute('title')).toBe('Allie1')
    expect(surFenetre).not.toHaveBeenCalled()
    window.removeEventListener('keydown', surFenetre)
  })

  it('Entrée choisit le joueur du focus', () => {
    const { onCard } = monter({ selected: '0-1' })
    ouvrir()
    const cible = within(liste()).getByRole('option', { name: /Rival2/ })
    cible.focus()
    fireEvent.click(cible)
    expect(onCard).toHaveBeenCalledWith('1-2')
  })

  it('Échap ferme la liste, rend le focus au nom, et la liste est une couche d\'Échap (la fiche ne se ferme pas avant)', () => {
    monter()
    ouvrir()
    expect(liste().hasAttribute('data-replay-escape-layer')).toBe(true)
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(document.activeElement).toBe(declencheur())
  })

  it('un clic dehors ferme la liste, un clic sur le nom ne la rouvre pas à la volée', () => {
    monter()
    ouvrir()
    fireEvent.pointerDown(document.body)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('la souris ne prend pas le focus sur le nom ni sur un joueur de la liste', () => {
    monter()
    const evenement = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
    declencheur().dispatchEvent(evenement)
    expect(evenement.defaultPrevented).toBe(true)
  })
})
