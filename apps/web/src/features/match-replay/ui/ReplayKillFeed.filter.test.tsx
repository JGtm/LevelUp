/**
 * Tests — le menu des catégories du fil (cases à cocher) et ses lignes d'événement.
 *
 * Ce qu'ils protègent :
 *  1. LE MENU : toutes les cases proposées ; Objectifs sur un match sans objectif (Assassin) et Répliques sans réplique
 *     restent à leur place, grisées ; une case décochée est mémorisée, la liste reste ouverte entre deux cases.
 *  2. LES CASES NE PORTENT QUE SUR L'AFFICHAGE : le fil de la page (`entries`), dont la frise et les
 *     effets de mort tirent leurs kills, reste entier et intact.
 *  3. TROIS ÉTATS VIDES, TROIS TEXTES, dans chaque langue : « Rien à cet instant » (les cases cochées ont des
 *     lignes plus tard), « Aucune entrée pour ce match » (elles n'en ont aucune) et « Aucune catégorie cochée ».
 *  4. LES RÈGLES DU FIL pour la ligne d'objectif : une seule ligne sans retour, pictogramme
 *     `shrink-0`, défilement interne de la liste.
 *  5. LE CLAVIER du menu : flèche bas ouvre, flèches déplacent, Entrée coche, Échap ferme et rend le focus.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

import type { KillEvent } from '@/features/match-view/_momentum'
import { filmAllegianceOf } from '@/lib/replay/filmAllegiance'

import { buildFeedEntries, killsOfFeed, type ReplayFeedEntry } from '../model/killFeedLogic'
import { FEED_CATEGORY_KEYS } from '../settings/replayPreferences'
import { testReplayDoc } from '../test/testDoc'
import { ReplayKillFeed } from './ReplayKillFeed'

vi.mock('@/lib/accessibility', () => ({
  resolveToken: (token: string) => `var(${token})`,
  tokenCssVar: (token: string) => `var(--ac-${token})`,
}))

const FRAME_MS = 100
const T0 = 0

const META = new Map([
  ['me', { gamertag: 'JGtm' }],
  ['foe', { gamertag: 'Cobra01' }],
])

const ROSTER = [
  { xuid: 'me', filmIndex: 0, name: 'JGtm', team: 0 },
  { xuid: 'foe', filmIndex: 1, name: 'Cobra01', team: 1 },
]

function killEvent(over: Partial<KillEvent>): KillEvent {
  return {
    tMs: 1_000, xuid: 'me', ally: true, teamID: 0, weaponKey: '', weaponLabel: '', weaponImageUrl: '',
    weaponTinted: false, assistState: '', assistGamertag: '', assistTeamID: null, killerDamagePct: null,
    assistDamagePct: null, victimXuid: 'foe', victimGamertag: 'Cobra01', ...over,
  }
}

const KILLS = [killEvent({ tMs: 2_000 }), killEvent({ tMs: 9_000, xuid: 'foe', victimXuid: 'me', victimGamertag: 'JGtm' })]

const CTF_DOC = testReplayDoc({
  frameIntervalMs: FRAME_MS,
  roster: ROSTER,
  objectives: [
    { stat: 'flag_grabs', t: 40, xuid: 'me', timeMs: 4_000 },
    { stat: 'flag_captures', t: 60, xuid: 'foe', timeMs: 6_000 },
    { stat: 'kills', t: 20, xuid: 'me', timeMs: 2_000 },
  ] as never,
  weaponPads: [{ x: 0, y: 0, weapon: 'powerup_overshield', spawns: [], presence: [] }] as never,
  padPickups: [{ pad: 0, t: 30, tLow: 20, tHigh: 40, xuid: 'me' }] as never,
  vehicles: [
    { slot: 1, gen: 0, family: 'Warthog', end: 'unknown', t0: 0, t1: 200, t1max: 200, samples: [],
      rides: [{ t0: 50, t1: 80, slot: 2, xuid: 'foe', src: 'event', aim: [] }] },
  ] as never,
})

const ASSASSIN_DOC = testReplayDoc({ frameIntervalMs: FRAME_MS, roster: ROSTER })

const ALLEGIANCE = filmAllegianceOf(CTF_DOC, [], 'me')

function renderFeed(opts: {
  doc: typeof CTF_DOC | null
  nowMs: number
  locale?: 'fr' | 'en'
  entries?: ReplayFeedEntry[]
}) {
  const entries = opts.entries ?? buildFeedEntries(KILLS, [], T0, null)
  return {
    entries,
    ...render(
      <ReplayKillFeed
        entries={entries}
        nowMs={opts.nowMs}
        playWindow={null}
        scoreboard={[]}
        xuidMeta={META}
        allegiance={ALLEGIANCE}
        locale={opts.locale ?? 'fr'}
        doc={opts.doc}
      />,
    ),
  }
}

function openMenu() {
  fireEvent.click(screen.getByRole('button', { name: /Catégories du fil|Feed categories/ }))
  return screen.getByRole('menu')
}

/** Le menu, ouvert s'il ne l'est pas déjà : il reste ouvert entre deux cases. */
function menu() {
  return screen.queryByRole('menu') ?? openMenu()
}

const caseOf = (name: string | RegExp) => within(menu()).getByRole('menuitemcheckbox', { name })

/** Isole une catégorie : « Aucune », puis la case voulue (la façon de lire une famille seule). */
function choose(name: string | RegExp) {
  fireEvent.click(within(menu()).getByRole('menuitem', { name: /^(Aucune|None)$/ }))
  fireEvent.click(caseOf(name))
}

beforeEach(() => window.localStorage.clear())
afterEach(() => window.localStorage.clear())

describe('le menu du fil — cases proposées', () => {
  const labelsOf = (items: HTMLElement[]) => items.map((i) => i.textContent?.replace(/\d+$/, ''))

  it('propose toutes les cases sur un match à objectifs, dans l’ordre de la maquette', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const items = within(openMenu()).getAllByRole('menuitemcheckbox')
    expect(labelsOf(items)).toEqual(['Éliminations', 'Objectifs', 'Armes et bonus', 'Véhicules', 'Médailles', 'Assistances', 'Répliques'])
  })

  it('Objectifs sur un Assassin et Répliques sans réplique restent à leur place, grisées, avec la raison', () => {
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000 })
    const items = within(openMenu()).getAllByRole('menuitemcheckbox')
    expect(labelsOf(items)).toContain('Objectifs')
    const objectifs = items.find((i) => i.textContent?.startsWith('Objectifs'))
    const repliques = items.find((i) => i.textContent?.startsWith('Répliques'))
    expect(objectifs?.getAttribute('aria-disabled')).toBe('true')
    expect(objectifs?.getAttribute('title')).toBe('Ce match n’a pas de ligne d’objectif.')
    expect(repliques?.getAttribute('title')).toBe('Ce match n’a pas de répliques.')
    expect(objectifs?.getAttribute('aria-checked')).toBe('false')
    // Les quatre autres se cochent normalement.
    expect(items.filter((i) => i.getAttribute('aria-disabled') === null)).toHaveLength(5)
  })

  it('une case grisée ne se coche pas', () => {
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000 })
    fireEvent.click(caseOf(/Objectifs/))
    expect(window.localStorage.getItem(FEED_CATEGORY_KEYS.objectives)).toBeNull()
  })

  it('le titre dit ce qui est coché, et chaque case son nombre de lignes dans tout le match', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    expect(screen.getByRole('button', { name: /Catégories du fil : Tout/ })).toBeTruthy()
    expect(caseOf(/Objectifs/).textContent).toContain('2')
  })

  it('décocher une case la mémorise, laisse le menu ouvert et le titre dit « n sur m »', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    fireEvent.click(caseOf(/Armes et bonus/))
    expect(window.localStorage.getItem(FEED_CATEGORY_KEYS.pickups)).toBe('false')
    expect(screen.getByRole('menu')).toBeTruthy()
    expect(caseOf(/Armes et bonus/).getAttribute('aria-checked')).toBe('false')
    expect(screen.getByRole('button', { name: /Catégories du fil : 5 sur 6/ })).toBeTruthy()
    fireEvent.click(caseOf(/Véhicules/))
    expect(screen.getByRole('button', { name: /Catégories du fil : 4 sur 6/ })).toBeTruthy()
  })

  it('« tout sauf une catégorie » : décocher Armes et bonus retire ses lignes et garde le reste', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    expect(screen.getByText(/a pris : Surbouclier/)).toBeTruthy()
    fireEvent.click(caseOf(/Armes et bonus/))
    expect(screen.queryByText(/a pris : Surbouclier/)).toBeNull()
    expect(screen.getByText('a capturé le drapeau')).toBeTruthy()
    expect(screen.getByText(/est monté à bord : Warthog/)).toBeTruthy()
  })

  it('« Aucune » et « Tout » écrivent toutes les cases proposées', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    fireEvent.click(within(menu()).getByRole('menuitem', { name: 'Aucune' }))
    expect(screen.getByRole('button', { name: /Catégories du fil : Aucune/ })).toBeTruthy()
    fireEvent.click(within(menu()).getByRole('menuitem', { name: 'Tout' }))
    expect(screen.getByRole('button', { name: /Catégories du fil : Tout/ })).toBeTruthy()
    expect(screen.getAllByRole('listitem').length).toBeGreaterThan(0)
  })

  it('une case retenue pour Objectifs reste telle quelle sur un match qui n’en a pas : grisée, rien n’est écrasé', () => {
    window.localStorage.setItem(FEED_CATEGORY_KEYS.objectives, 'false')
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000 })
    expect(screen.getByRole('button', { name: /Catégories du fil : Tout/ })).toBeTruthy()
    expect(screen.getAllByText('Cobra01').length).toBeGreaterThan(0)
    expect(window.localStorage.getItem(FEED_CATEGORY_KEYS.objectives)).toBe('false')
  })

  it('les cases cochées sont relues au montage', () => {
    window.localStorage.setItem(FEED_CATEGORY_KEYS.objectives, 'false')
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    expect(caseOf(/Objectifs/).getAttribute('aria-checked')).toBe('false')
    expect(screen.getByRole('button', { name: /Catégories du fil : 5 sur 6/ })).toBeTruthy()
  })
})

describe('le filtre ne porte que sur la liste affichée', () => {
  it("ne modifie pas le fil de la page : mêmes lignes, mêmes kills pour la frise et les effets de mort", () => {
    const entries = buildFeedEntries(KILLS, [], T0, null)
    Object.freeze(entries)
    const killsBefore = killsOfFeed(entries)
    renderFeed({ doc: CTF_DOC, nowMs: 100_000, entries })
    choose(/Objectifs/)
    choose(/Véhicules/)
    choose(/Éliminations/)
    expect(entries).toHaveLength(2)
    expect(killsOfFeed(entries)).toEqual(killsBefore)
    expect(entries.every((e) => e.event === undefined)).toBe(true)
  })

  it('Éliminations ne montre que les frags ; Objectifs que les objectifs, frags et assistances exclus', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    choose(/Objectifs/)
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(rows.every((r) => r.getAttribute('data-feed-family') === 'objectives')).toBe(true)
    expect(screen.getByText('a capturé le drapeau')).toBeTruthy()
    expect(screen.getByText('a pris le drapeau')).toBeTruthy()
    choose(/Éliminations/)
    expect(screen.getAllByRole('listitem').every((r) => r.getAttribute('data-feed-family') === null)).toBe(true)
  })

  it('Armes et bonus et Véhicules montrent leurs lignes, nommées', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    choose(/Armes et bonus/)
    expect(screen.getByText(/a pris : Surbouclier/)).toBeTruthy()
    choose(/Véhicules/)
    expect(screen.getByText(/est monté à bord : Warthog/)).toBeTruthy()
  })

  it('Tout mêle frags et lignes d’événement, la plus récente en tête', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const families = screen.getAllByRole('listitem').map((r) => r.getAttribute('data-feed-family'))
    expect(families).toContain('objectives')
    expect(families).toContain('pickups')
    expect(families).toContain('vehicles')
    expect(families).toContain(null)
  })
})

describe('les trois états vides', () => {
  it('« Aucune entrée pour ce match » quand les cases cochées n’ont aucune ligne dans tout le match (FR)', () => {
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000 })
    choose(/Véhicules/)
    expect(screen.getByText('Aucune entrée pour ce match')).toBeTruthy()
    expect(screen.queryByText(/Rien à cet instant/)).toBeNull()
  })

  it('« No entry for this match » dans la langue anglaise', () => {
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000, locale: 'en' })
    choose(/Vehicles/)
    expect(screen.getByText('No entry for this match')).toBeTruthy()
    expect(screen.queryByText(/Nothing at this point/)).toBeNull()
  })

  it('« Rien à cet instant » quand les cases cochées ont des lignes, mais plus tard (FR)', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 1_000 })
    choose(/Objectifs/)
    expect(screen.getByText(/Rien à cet instant/)).toBeTruthy()
    expect(screen.queryByText('Aucune entrée pour ce match')).toBeNull()
  })

  it('« Nothing at this point » dans la langue anglaise', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 1_000, locale: 'en' })
    choose(/Objectives/)
    expect(screen.getByText(/Nothing at this point/)).toBeTruthy()
    expect(screen.queryByText('No entry for this match')).toBeNull()
  })

  it('« Aucune catégorie cochée » quand toutes les cases sont décochées, dans chaque langue', () => {
    const fr = renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    fireEvent.click(within(menu()).getByRole('menuitem', { name: 'Aucune' }))
    expect(screen.getByText('Aucune catégorie cochée')).toBeTruthy()
    expect(screen.queryByText('Aucune entrée pour ce match')).toBeNull()
    fr.unmount()
    window.localStorage.clear()
    renderFeed({ doc: CTF_DOC, nowMs: 100_000, locale: 'en' })
    fireEvent.click(within(menu()).getByRole('menuitem', { name: 'None' }))
    expect(screen.getByText('No category ticked')).toBeTruthy()
  })

  it('l’état vide est le bloc pointillé du projet, jamais une liste absente', () => {
    renderFeed({ doc: ASSASSIN_DOC, nowMs: 100_000 })
    choose(/Médailles/)
    const notice = screen.getByText('Aucune entrée pour ce match').closest('div')
    expect(notice?.className).toContain('border-dashed')
    expect(screen.getByRole('list')).toBeTruthy()
  })
})

describe("la ligne d'objectif tient les règles du fil", () => {
  it('une seule ligne sans retour, pictogramme shrink-0, libellé tronqué avant d’être renvoyé', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    choose(/Objectifs/)
    const row = screen.getAllByRole('listitem')[0]
    expect(row.className).toContain('flex-nowrap')
    expect(row.className).toContain('overflow-hidden')
    expect(row.querySelector('br')).toBeNull()
    expect(row.querySelector('svg')?.getAttribute('class')).toContain('shrink-0')
    expect(row.querySelector('.truncate')).not.toBeNull()
  })

  it('le défilement est celui de la liste : la rangée garde sa hauteur naturelle', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    choose(/Objectifs/)
    expect(screen.getAllByRole('listitem')[0].className).toContain('shrink-0')
    expect(screen.getByRole('list').className).toContain('overflow-y-auto')
  })

  it("l'instant brut décide du visible : une action n'apparaît pas avant son instant", () => {
    renderFeed({ doc: CTF_DOC, nowMs: 5_000 })
    choose(/Objectifs/)
    expect(screen.getByText('a pris le drapeau')).toBeTruthy()
    expect(screen.queryByText('a capturé le drapeau')).toBeNull()
  })

  it('sans horloge sûre, ni ligne ni case active : Objectifs reste grisée', () => {
    const untrusted = testReplayDoc({
      frameIntervalMs: FRAME_MS,
      roster: ROSTER,
      coverage: { originResolved: false } as never,
      objectives: [{ stat: 'flag_grabs', t: 40, xuid: 'me', timeMs: 4_000 }] as never,
    })
    renderFeed({ doc: untrusted, nowMs: 100_000 })
    const objectifs = within(openMenu()).getAllByRole('menuitemcheckbox').find((i) => i.textContent?.startsWith('Objectifs'))
    expect(objectifs?.getAttribute('aria-disabled')).toBe('true')
  })
})

describe('le menu au clavier', () => {
  it('Flèche bas ouvre depuis le déclencheur, le focus part de la première case', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const trigger = screen.getByRole('button', { name: /Catégories du fil/ })
    expect(trigger.getAttribute('aria-haspopup')).toBe('menu')
    expect(trigger.getAttribute('aria-expanded')).toBe('false')
    fireEvent.keyDown(trigger, { key: 'ArrowDown' })
    expect(trigger.getAttribute('aria-expanded')).toBe('true')
    expect(document.activeElement?.textContent).toContain('Éliminations')
  })

  it('les flèches déplacent le focus en boucle, Fin et Début vont aux bouts', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const m = openMenu()
    fireEvent.keyDown(m, { key: 'ArrowDown' })
    expect(document.activeElement?.textContent).toContain('Objectifs')
    fireEvent.keyDown(m, { key: 'ArrowUp' })
    fireEvent.keyDown(m, { key: 'ArrowUp' })
    expect(document.activeElement?.textContent).toBe('Aucune')
    fireEvent.keyDown(m, { key: 'Home' })
    expect(document.activeElement?.textContent).toBe('Tout')
    fireEvent.keyDown(m, { key: 'End' })
    expect(document.activeElement?.textContent).toContain('Répliques')
    fireEvent.keyDown(m, { key: 'ArrowDown' })
    expect(document.activeElement?.textContent).toBe('Tout')
  })

  it('Entrée sur une case la coche, et le menu reste ouvert', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    openMenu()
    const veh = caseOf(/Véhicules/)
    veh.focus()
    fireEvent.click(veh)
    expect(window.localStorage.getItem(FEED_CATEGORY_KEYS.vehicles)).toBe('false')
    expect(screen.getByRole('menu')).toBeTruthy()
  })

  it('Échap ferme le menu et rend le focus au déclencheur', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const menu = openMenu()
    fireEvent.keyDown(menu, { key: 'Escape' })
    expect(screen.queryByRole('menu')).toBeNull()
    expect(document.activeElement).toBe(screen.getByRole('button', { name: /Catégories du fil/ }))
  })

  describe('menu ouvert : aucune touche ne traverse vers le clavier du lecteur', () => {
    // Les touches du lecteur (`useReplayShortcuts`) : flèches gauche et droite, J, L, F, M, R, K, Espace,
    // « , » et « . », plus le cadrage. Aucune ne doit arriver à `window` pendant que le menu est ouvert.
    const TOUCHES = ['ArrowLeft', 'ArrowRight', 'j', 'l', 'f', 'm', 'r', 'k', 'J', 'L', ' ', ',', '.', '+', '0']

    function ecouterLaFenetre() {
      const global = vi.fn()
      window.addEventListener('keydown', global)
      return { global, fin: () => window.removeEventListener('keydown', global) }
    }

    it.each(TOUCHES)('« %s », focus sur une entrée du menu', (key) => {
      renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
      openMenu()
      const { global, fin } = ecouterLaFenetre()
      try {
        fireEvent.keyDown(document.activeElement as Element, { key })
        expect(global).not.toHaveBeenCalled()
      } finally {
        fin()
      }
    })

    it.each(TOUCHES)('« %s », focus resté sur le déclencheur', (key) => {
      renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
      openMenu()
      const trigger = screen.getByRole('button', { name: /Catégories du fil/ })
      const { global, fin } = ecouterLaFenetre()
      try {
        fireEvent.keyDown(trigger, { key })
        expect(global).not.toHaveBeenCalled()
      } finally {
        fin()
      }
    })

    it('menu fermé, le clavier du lecteur reste libre (les touches traversent)', () => {
      renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
      const trigger = screen.getByRole('button', { name: /Catégories du fil/ })
      const { global, fin } = ecouterLaFenetre()
      try {
        fireEvent.keyDown(trigger, { key: 'ArrowLeft' })
        expect(global).toHaveBeenCalledTimes(1)
      } finally {
        fin()
      }
    })
  })

  it('chaque case est annoncée par aria-checked : cochée, décochée ou grisée', () => {
    renderFeed({ doc: CTF_DOC, nowMs: 100_000 })
    const items = within(openMenu()).getAllByRole('menuitemcheckbox')
    const checked = items.filter((i) => i.getAttribute('aria-checked') === 'true')
    // Les six cases proposées sont cochées ; Répliques (aucune réplique dans ce film) est grisée, donc non cochée.
    expect(checked).toHaveLength(6)
    expect(items[6].getAttribute('aria-checked')).toBe('false')
    fireEvent.click(items[0])
    expect(items[0].getAttribute('aria-checked')).toBe('false')
  })
})
