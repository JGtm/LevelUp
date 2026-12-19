/**
 * Tests — le fil : armes ramassées au sol et destructions de véhicule (lot 1 bis du plan
 * « maquettes »).
 *
 * Ce qu'ils protègent :
 *  1. LES ARMES AU SOL entrent dans « Armes et bonus » quand elles ne sont pas de base : la ligne
 *     dit « a ramassé : » (et non « a pris : » d'un socle), l'arme de base ramassée n'apparaît pas,
 *     le compte du menu suit.
 *  2. LES DESTRUCTIONS DE VÉHICULE, fabriquées : avec auteur et un tué, avec auteur
 *     seul, avec un destructeur bot, avec plusieurs tués (leur nombre), sans auteur
 *     (« Ghost détruit »), FR et EN ; elles sont de la famille Véhicules (filtre et compte) et
 *     tiennent les règles du fil (une seule ligne sans retour, pictogramme `shrink-0`).
 *  3. LE FIL DE LA PAGE reste intact : le filtre ne porte que sur la liste affichée.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'

import { filmAllegianceOf } from '@/lib/replay/filmAllegiance'

import { eventFeedEntry, type PickupNature } from '../model/feedEventLines'
import { FEED_GLYPH_PATH, PICKUP_NATURE_GLYPH } from '../model/feedGlyphs'
import { weaponIconsOf, type WeaponIconsByKey } from '../model/killSourceIcons'
import { buildFeedEntries, type ReplayFeedEntry } from '../model/killFeedLogic'
import { resetFeedCategories } from '../test/feedCategoriesFixtures'
import { testReplayDoc } from '../test/testDoc'
import { ReplayKillFeed } from './ReplayKillFeed'

vi.mock('@/lib/accessibility', () => ({
  resolveToken: (token: string) => `var(${token})`,
  tokenCssVar: (token: string) => `var(--ac-${token})`,
}))

const FRAME_MS = 100
const START = '0x0000AAAA'
const HAMMER = '0x0000CCCC'

const META = new Map([
  ['me', { gamertag: 'JGtm' }],
  ['foe', { gamertag: 'Cobra01' }],
])

const ROSTER = [
  { xuid: 'me', filmIndex: 0, name: 'JGtm', team: 0 },
  { xuid: 'foe', filmIndex: 1, name: 'Cobra01', team: 1 },
]

function life(slot: number, xuid: string) {
  return {
    slot, xuid, team: -1, startFrame: 0, endFrame: 900,
    points: [{ t: 0, x: 0, y: 0 }, { t: 900, x: 1, y: 1 }],
  }
}

function ground(over: Record<string, unknown>) {
  return { t0: 100, t1: 300, t1max: 300, x: 0, y: 0, origin: 'dropped', dropper: 2, end: 'pickup', picker: 1, ...over }
}

const GROUND_DOC = testReplayDoc({
  frameIntervalMs: FRAME_MS,
  roster: ROSTER,
  tracks: [life(1, 'me'), life(2, 'foe')] as never,
  loadouts: [{ slot: 1, src: 'birth', k: [0], w: [START] }] as never,
  weaponLabels: {
    [START]: { en: 'Assault Rifle', fr: 'Fusil d’assaut' },
    [HAMMER]: { en: 'Hammer', fr: 'Marteau' },
  } as never,
  groundWeapons: [
    ground({ w: '0000cccc', t1: 300 }),
    ground({ w: '0000aaaa', t1: 500, t1max: 500, picker: 2 }),
  ] as never,
})

const PLAIN_DOC = testReplayDoc({ frameIntervalMs: FRAME_MS, roster: ROSTER })
const ALLEGIANCE = filmAllegianceOf(GROUND_DOC, [], 'me')

function destroyed(
  over: Partial<{
    xuid: string | null
    botName: string | null
    killedXuids: string[]
    name: string
    weapon: { imageUrl: string; tinted: boolean; label: string }
  }>,
  ms: number,
) {
  return eventFeedEntry(`vd-${ms}`, ms, {
    family: 'vehicles', destroyed: true, xuid: 'me', botName: null, killedXuids: [], name: 'Ghost', ...over,
  })
}

function renderFeed(opts: {
  doc: typeof GROUND_DOC
  entries?: ReplayFeedEntry[]
  locale?: 'fr' | 'en'
  nowMs?: number
  weaponIcons?: WeaponIconsByKey
}) {
  const entries = opts.entries ?? buildFeedEntries([], [], 0, null)
  return render(
    <ReplayKillFeed
      entries={entries}
      nowMs={opts.nowMs ?? 100_000}
      playWindow={null}
      scoreboard={[]}
      xuidMeta={META}
      allegiance={ALLEGIANCE}
      locale={opts.locale ?? 'fr'}
      doc={opts.doc}
      weaponIcons={opts.weaponIcons}
    />,
  )
}

/** Isole une catégorie du fil : le menu s'ouvre s'il ne l'est pas, « Aucune » décoche tout, puis la case voulue. */
function choose(name: string | RegExp) {
  const menu = screen.queryByRole('menu') ?? (fireEvent.click(screen.getByRole('button', { name: /Catégories du fil|Feed categories/ })), screen.getByRole('menu'))
  fireEvent.click(within(menu).getByRole('menuitem', { name: /^(Aucune|None)$/ }))
  fireEvent.click(within(menu).getByRole('menuitemcheckbox', { name }))
}

function menuCount(name: RegExp) {
  fireEvent.click(screen.getByRole('button', { name: /Catégories du fil|Feed categories/ }))
  const item = within(screen.getByRole('menu')).getByRole('menuitemcheckbox', { name })
  const count = Number(item.textContent?.match(/\d+$/)?.[0])
  fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' })
  return count
}

beforeEach(resetFeedCategories)
afterEach(resetFeedCategories)

describe('armes ramassées au sol dans « Armes et bonus »', () => {
  it('une arme spéciale ramassée au sol : « a ramassé : » au nom du ramasseur, FR', () => {
    renderFeed({ doc: GROUND_DOC })
    choose(/Armes et bonus/)
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(1)
    expect(rows[0].getAttribute('data-feed-family')).toBe('pickups')
    expect(rows[0].textContent).toContain('JGtm')
    expect(rows[0].textContent).toContain('a ramassé : Marteau')
  })

  it('l’arme de base ramassée n’apparaît pas, et le compte du menu ne la compte pas', () => {
    renderFeed({ doc: GROUND_DOC })
    expect(menuCount(/Armes et bonus/)).toBe(1)
    choose(/Armes et bonus/)
    expect(screen.queryByText(/Fusil d’assaut/)).toBeNull()
  })

  it('EN : « picked up off the ground »', () => {
    renderFeed({ doc: GROUND_DOC, locale: 'en' })
    choose(/Weapons and bonuses|Weapons/)
    expect(screen.getByText(/picked up off the ground: Hammer/)).toBeTruthy()
  })

  it('une ligne du sol tient les règles du fil : une seule ligne, pictogramme shrink-0', () => {
    renderFeed({ doc: GROUND_DOC })
    choose(/Armes et bonus/)
    const row = screen.getAllByRole('listitem')[0]
    expect(row.className).toContain('flex-nowrap')
    expect(row.querySelector('br')).toBeNull()
    expect(row.querySelector('svg')?.getAttribute('class')).toContain('shrink-0')
  })

  it("l'instant brut décide du visible : pas de ligne avant le ramassage", () => {
    renderFeed({ doc: GROUND_DOC, nowMs: 20_000 })
    choose(/Armes et bonus/)
    expect(screen.queryByText(/a ramassé/)).toBeNull()
  })
})

describe('le pictogramme d’une prise dit sa nature', () => {
  const prise = (nature: PickupNature, ms: number) =>
    eventFeedEntry(`p-${nature}`, ms, { family: 'pickups', xuid: 'me', name: nature, nature })

  it('arme de râtelier, arme spéciale, équipement et équipement qui change la partie : quatre tracés distincts, ceux de la table', () => {
    renderFeed({
      doc: PLAIN_DOC,
      entries: [prise('classic', 10_000), prise('power', 20_000), prise('powerup', 30_000), prise('powerupGameChanger', 40_000)],
    })
    choose(/Armes et bonus/)
    const tracePar = new Map(
      screen.getAllByRole('listitem').map((r) => [r.textContent?.match(/powerupGameChanger|classic|power(?:up)?/)?.[0], r.querySelector('path')?.getAttribute('d')]),
    )
    expect(tracePar.get('classic')).toBe(FEED_GLYPH_PATH[PICKUP_NATURE_GLYPH.classic])
    expect(tracePar.get('power')).toBe(FEED_GLYPH_PATH[PICKUP_NATURE_GLYPH.power])
    expect(tracePar.get('powerup')).toBe(FEED_GLYPH_PATH[PICKUP_NATURE_GLYPH.powerup])
    expect(tracePar.get('powerupGameChanger')).toBe(FEED_GLYPH_PATH[PICKUP_NATURE_GLYPH.powerupGameChanger])
    expect(new Set(tracePar.values()).size).toBe(4)
  })

  it('une arme ramassée au sol se dessine comme une prise sur socle de même nature', () => {
    const sol = eventFeedEntry('g-power', 10_000, { family: 'pickups', xuid: 'me', name: 'sol', nature: 'power', ground: true })
    renderFeed({ doc: PLAIN_DOC, entries: [sol, prise('power', 20_000)] })
    choose(/Armes et bonus/)
    const traces = screen.getAllByRole('listitem').map((r) => r.querySelector('path')?.getAttribute('d'))
    expect(traces).toEqual([FEED_GLYPH_PATH.pickupPower, FEED_GLYPH_PATH.pickupPower])
  })
})

describe('destructions de véhicule (événements fabriqués)', () => {
  const entries = [
    destroyed({ killedXuids: ['foe'] }, 10_000),
    destroyed({ xuid: 'foe', name: 'Warthog' }, 20_000),
    destroyed({ xuid: null, name: 'Ghost' }, 30_000),
  ]

  it('Véhicules les montre, avec auteur et tué, avec auteur seul, sans auteur (FR)', () => {
    renderFeed({ doc: PLAIN_DOC, entries })
    choose(/Véhicules/)
    const texts = screen.getAllByRole('listitem').map((r) => r.textContent)
    expect(texts).toHaveLength(3)
    expect(texts.some((x) => x?.includes('JGtm') && x.includes('a détruit : Ghost (Cobra01 tué avec le véhicule)'))).toBe(true)
    expect(texts.some((x) => x?.includes('Cobra01') && x.includes('a détruit : Warthog'))).toBe(true)
    const neutral = screen.getAllByRole('listitem').find((r) => r.textContent?.includes('Ghost détruit'))
    expect(neutral).toBeTruthy()
    expect(neutral?.textContent).not.toContain('JGtm')
    expect(neutral?.textContent).not.toContain('Cobra01')
  })

  it('EN : « destroyed: » et « Ghost destroyed »', () => {
    renderFeed({ doc: PLAIN_DOC, entries, locale: 'en' })
    choose(/Vehicles/)
    expect(screen.getByText(/destroyed: Ghost \(Cobra01 killed with the vehicle\)/)).toBeTruthy()
    expect(screen.getByText('Ghost destroyed')).toBeTruthy()
  })

  it('comptent dans Véhicules et rien d’autre ; le menu propose Véhicules même sans autre ligne', () => {
    renderFeed({ doc: PLAIN_DOC, entries })
    expect(menuCount(/Véhicules/)).toBe(3)
    expect(menuCount(/Armes et bonus/)).toBe(0)
    expect(menuCount(/Éliminations/)).toBe(0)
  })

  it('Armes et bonus ne montre aucune destruction', () => {
    renderFeed({ doc: PLAIN_DOC, entries })
    choose(/Armes et bonus/)
    expect(screen.queryByText(/détruit/)).toBeNull()
    expect(screen.getByText('Aucune entrée pour ce match')).toBeTruthy()
  })

  it('une ligne de destruction tient les règles du fil : une seule ligne, pictogramme shrink-0, libellé tronqué', () => {
    renderFeed({ doc: PLAIN_DOC, entries })
    choose(/Véhicules/)
    for (const row of screen.getAllByRole('listitem')) {
      expect(row.className).toContain('flex-nowrap')
      expect(row.className).toContain('overflow-hidden')
      expect(row.className).toContain('shrink-0')
      expect(row.querySelector('br')).toBeNull()
      expect(row.querySelector('svg')?.getAttribute('class')).toContain('shrink-0')
      expect(row.querySelector('.truncate')).not.toBeNull()
    }
  })

  it("l'instant brut décide du visible, et le fil de la page n'est ni modifié ni filtré", () => {
    Object.freeze(entries)
    renderFeed({ doc: PLAIN_DOC, entries, nowMs: 15_000 })
    choose(/Véhicules/)
    expect(screen.getAllByRole('listitem')).toHaveLength(1)
    choose(/Éliminations/)
    expect(entries).toHaveLength(3)
  })

  it('un destructeur bot se nomme par le roster, sans encre de joueur ; plusieurs tués : leur nombre', () => {
    renderFeed({
      doc: PLAIN_DOC,
      entries: [destroyed({ xuid: null, botName: 'Cobra07 [bot]', killedXuids: ['me', 'foe', 'x9'] }, 10_000)],
    })
    choose(/Véhicules/)
    const text = screen.getByRole('listitem').textContent
    expect(text).toContain('Cobra07')
    expect(text).not.toContain('[bot]')
    expect(text).toContain('a détruit : Ghost (3 tués avec le véhicule)')
  })

  it('EN : le nombre de tués', () => {
    renderFeed({
      doc: PLAIN_DOC,
      entries: [destroyed({ xuid: null, killedXuids: ['me', 'foe'] }, 10_000)],
      locale: 'en',
    })
    choose(/Vehicles/)
    expect(screen.getByText('Ghost destroyed (2 killed with the vehicle)')).toBeTruthy()
  })

  it('le pictogramme de l’arme qui a détruit le véhicule est dessiné, nommé par l’arme', () => {
    const weapon = { imageUrl: '/static/weapons/spartan-laser.png', tinted: true, label: 'Spartan Laser' }
    renderFeed({ doc: PLAIN_DOC, entries: [destroyed({ weapon }, 10_000)] })
    choose(/Véhicules/)
    const row = screen.getByRole('listitem')
    expect(within(row).getByRole('img', { name: 'Spartan Laser' })).toBeTruthy()
    expect(row.textContent).toContain('a détruit : Ghost')
  })

  it('une arme sans nom propre porte le texte alternatif des lignes d’élimination', () => {
    const weapon = { imageUrl: '/static/weapons/x.png', tinted: true, label: '' }
    renderFeed({ doc: PLAIN_DOC, entries: [destroyed({ weapon }, 10_000)] })
    choose(/Véhicules/)
    expect(within(screen.getByRole('listitem')).getByRole('img', { name: 'Arme non identifiée' })).toBeTruthy()
  })

  it('sans arme résolue, la ligne ne dessine aucun pictogramme d’arme', () => {
    renderFeed({ doc: PLAIN_DOC, entries: [destroyed({}, 10_000)] })
    choose(/Véhicules/)
    const row = screen.getByRole('listitem')
    expect(row.querySelector('img, [style*="mask"]')).toBeNull()
  })

  describe('de bout en bout : du causeKey du document au pictogramme, par le référentiel du titre', () => {
    // Le référentiel du titre : une entrée par arme, que l'arme ait éliminé quelqu'un ou non.
    const REFERENTIEL = weaponIconsOf([
      { key: 'hinf_spartan_laser', label: 'Spartan Laser', image_url: '/static/weapons/spartan-laser.png', tinted: true },
    ])
    const docWithCause = (causeKey?: string) =>
      testReplayDoc({
        frameIntervalMs: FRAME_MS,
        roster: ROSTER,
        vehicles: [
          {
            slot: 7, gen: 0, family: 'Ghost', end: 'destroyed', tEnd: 300, t0: 0, t1: 300, t1max: 300,
            samples: [], rides: [],
            destruction: { by: { i: 0, xuid: 'me' }, cause: 123, ...(causeKey ? { causeKey } : {}) },
          },
        ] as never,
      })

    it('la ligne dessine l’arme de la cause, même quand aucune élimination du fil ne l’a utilisée', () => {
      // Fil des éliminations VIDE : le dessin vient du seul référentiel.
      renderFeed({ doc: docWithCause('hinf_spartan_laser'), weaponIcons: REFERENTIEL })
      choose(/Véhicules/)
      expect(within(screen.getByRole('listitem')).getByRole('img', { name: 'Spartan Laser' })).toBeTruthy()
    })

    it.each([
      ['sans clé (cause non résolue)', undefined],
      ['dont la clé n’est pas au référentiel', 'hinf_autre_arme'],
    ])('une cause %s : aucun pictogramme, la ligne s’affiche', (_nom, causeKey) => {
      renderFeed({ doc: docWithCause(causeKey), weaponIcons: REFERENTIEL })
      choose(/Véhicules/)
      const row = screen.getByRole('listitem')
      expect(row.textContent).toContain('a détruit : Ghost')
      expect(row.querySelector('img, [style*="mask"]')).toBeNull()
    })

    it('référentiel absent (chargement, erreur) : la ligne s’affiche sans pictogramme', () => {
      renderFeed({ doc: docWithCause('hinf_spartan_laser') })
      choose(/Véhicules/)
      const row = screen.getByRole('listitem')
      expect(row.textContent).toContain('a détruit : Ghost')
      expect(row.querySelector('img, [style*="mask"]')).toBeNull()
    })
  })

  it('un nom de joueur tué inconnu de la feuille ne laisse jamais un xuid brut', () => {
    renderFeed({ doc: PLAIN_DOC, entries: [destroyed({ killedXuids: ['2533274812345678'] }, 10_000)] })
    choose(/Véhicules/)
    expect(screen.getByRole('listitem').textContent).not.toContain('2533274812345678')
  })
})
