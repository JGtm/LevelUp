import { describe, expect, it } from 'vitest'

import { inputOf, overlapsOf, SCENES, type Scene, type SceneShot } from '../test/writingsScenarios'
import { bracketHalf, layoutWritings, leaderTo, WRITING_COTES } from './writingsLayout'
import { createPlacementMemory, fragOrder, ORDER_FRAG, type PlacementMemory } from './writingsPlacement'

const scene = (id: string): Scene => SCENES.find((s) => s.id === id) as Scene
const shot = (over: Partial<SceneShot> = {}): SceneShot => ({ width: 900, height: 560, zoom: 2, rot: 0, k: 1, all: false, ...over })
const fresh = (): PlacementMemory => createPlacementMemory()

describe('layoutWritings — aucun écrit ne recouvre un autre écrit, un pion ni une équerre, rien ne sort du cadre', () => {
  const sizes: ReadonlyArray<[number, number]> = [
    [900, 560],
    [368, 420],
  ]
  it('les scènes types (mêlée, bord de carte, grande bataille, réapparition avec deux flèches de bord...), à quatre zooms, quatre orientations et deux tailles de toile', () => {
    let images = 0
    for (const s of SCENES) {
      for (const [width, height] of sizes) {
        for (const zoom of [0.5, 1, 2, 4]) {
          for (const rot of [0, 1, 2, 3]) {
            for (const all of s.together ? [false, true] : [false]) {
              const built = inputOf(s, shot({ width, height, zoom, rot, all }))
              const layout = layoutWritings(built.input, fresh())
              const { collisions, outside } = overlapsOf(built, layout)
              expect({ scene: s.id, width, zoom, rot, all, collisions, outside }).toEqual({
                scene: s.id, width, zoom, rot, all, collisions: 0, outside: 0,
              })
              images++
            }
          }
        }
      }
    }
    expect(images).toBeGreaterThan(250)
  })

  it('une mémoire gardée d’une image à l’autre n’introduit aucun recouvrement pendant un zoom', () => {
    for (const s of SCENES) {
      const memory = fresh()
      for (const zoom of [1, 1.2, 1.4, 1.7, 2, 2.4, 3]) {
        const built = inputOf(s, shot({ zoom, all: !!s.together }))
        const { collisions, outside } = overlapsOf(built, layoutWritings(built.input, memory))
        expect({ scene: s.id, zoom, collisions, outside }).toEqual({ scene: s.id, zoom, collisions: 0, outside: 0 })
      }
    }
  })
})

describe('layoutWritings — la probabilité de réapparition et les flèches de bord', () => {
  const big = shot({ width: 900, height: 560, zoom: 2.4 })

  it('la puce, l’étiquette d’apparition et les étiquettes de zone se posent sur une toile à l’aise', () => {
    const built = inputOf(scene('reapparition'), big)
    const layout = layoutWritings(built.input, fresh())
    expect(built.input.labels.length).toBe(8)
    expect(layout.labels.filter((l) => l !== null).length).toBeGreaterThanOrEqual(6)
    expect(layout.labels[0]).not.toBeNull() // la puce du compte à rebours
    expect(layout.labels[4]).not.toBeNull() // l’étiquette d’apparition
  })

  it('une puce se pose au-dessus de son anneau, une étiquette d’apparition au-dessous de ses équerres, quand la place est libre', () => {
    const label = (key: string, anchor: 'above' | 'below' | 'center') => ({ key, x: 200, y: 200, w: 80, h: 18, gap: 16, anchor, endR: 12 })
    const input = (anchor: 'above' | 'below' | 'center') => ({
      width: 400, height: 400, k: 1, fixed: [{ x: 184, y: 184, w: 32, h: 32 }], pawns: [], actors: [], bubbles: [], names: [], labels: [label('l', anchor)],
    })
    const above = layoutWritings(input('above'), fresh()).labels[0]
    const below = layoutWritings(input('below'), fresh()).labels[0]
    const center = layoutWritings({ ...input('center'), fixed: [] }, fresh()).labels[0]
    expect((above?.rect.y ?? 0) + (above?.rect.h ?? 0)).toBeLessThanOrEqual(200 - 16 + 1e-9)
    expect(below?.rect.y ?? 0).toBeGreaterThanOrEqual(200 + 16 - 1e-9)
    expect(center?.rect.x).toBeCloseTo(160, 6)
    expect(center?.rect.y).toBeCloseTo(191, 6)
  })

  it('une étiquette de zone se centre sur sa zone quand la place est libre, et garde un trait de rappel quand elle s’en écarte', () => {
    const built = inputOf(scene('reapparition'), big)
    const layout = layoutWritings(built.input, fresh())
    layout.labels.forEach((l, i) => {
      if (!l || i === 0 || i === 4) return
      const anchor = built.input.labels[i]
      const cx = l.rect.x + l.rect.w / 2
      const cy = l.rect.y + l.rect.h / 2
      const centered = Math.hypot(cx - anchor.x, cy - anchor.y) < 1
      expect(centered || l.leader !== null || Math.hypot(cx - anchor.x, cy - anchor.y) < anchor.h * 2).toBe(true)
    })
  })

  it('la priorité est inchangée : ni le frag ni les bulles ne bougent quand les libellés arrivent', () => {
    const scene0 = scene('reapparition')
    const withLabels = inputOf(scene0, big)
    const without = inputOf({ ...scene0, deaths: [], edges: [], legend: false }, big)
    const a = layoutWritings(withLabels.input, fresh())
    const b = layoutWritings({ ...without.input, fixed: [...withLabels.input.fixed], pawns: withLabels.input.pawns }, fresh())
    // Les zones fixes (anneau, équerres, flèches) sont des obstacles pour tous ; ce sont les libellés qui s'effacent, jamais l'inverse.
    expect(a.plates.map((p) => p?.rect)).toEqual(b.plates.map((p) => p?.rect))
    expect(a.bubbles.map((p) => p?.rect)).toEqual(b.bubbles.map((p) => p?.rect))
  })

  it('un libellé sans place s’efface au lieu d’en recouvrir un autre', () => {
    const built = inputOf(scene('reapparition'), shot({ width: 368, height: 420, zoom: 1 }))
    const layout = layoutWritings(built.input, fresh())
    expect(layout.labels.some((l) => l === null)).toBe(true)
    expect(overlapsOf(built, layout).collisions).toBe(0)
  })

  it('une flèche de bord et son étiquette ne sont jamais recouvertes, et le libellé central se pose avant les noms', () => {
    const built = inputOf(scene('reapparition'), big)
    const layout = layoutWritings(built.input, fresh())
    expect(overlapsOf(built, layout)).toEqual({ collisions: 0, outside: 0 })
  })
})

describe('layoutWritings — l’ordre des places', () => {
  it('une plaque de frag se pose SOUS son pion quand la place est libre', () => {
    const built = inputOf(scene('distance'), shot({ zoom: 1.7 }))
    const layout = layoutWritings(built.input, fresh())
    layout.plates.forEach((plate, i) => {
      expect(plate).not.toBeNull()
      expect(plate?.rect.y).toBeGreaterThan(built.input.actors[i].y)
    })
  })

  it('la plaque du tueur s’éloigne de la victime, celle de la victime du tueur', () => {
    const built = inputOf(scene('distance'), shot({ zoom: 1.7 }))
    const [killer, victim] = built.input.actors
    const layout = layoutWritings(built.input, fresh())
    const killerCx = (layout.plates[0]?.rect.x ?? 0) + (layout.plates[0]?.rect.w ?? 0) / 2
    const victimCx = (layout.plates[1]?.rect.x ?? 0) + (layout.plates[1]?.rect.w ?? 0) / 2
    // Le tueur est à droite de la victime : sa plaque ne penche pas vers elle, et inversement.
    expect(killer.x).toBeGreaterThan(victim.x)
    expect(killerCx - killer.x).toBeGreaterThanOrEqual(victimCx - victim.x)
  })

  it('une bulle se pose AU-DESSUS de son pion quand la place est libre', () => {
    const built = inputOf(scene('seule'), shot())
    const layout = layoutWritings(built.input, fresh())
    const b = layout.bubbles[0]
    expect(b).not.toBeNull()
    expect((b?.rect.y ?? 0) + (b?.rect.h ?? 0)).toBeLessThan(built.input.bubbles[0].y)
    expect(b?.tail.side).toBe('b')
  })

  it('un nom se pose SOUS son pion quand la place est libre', () => {
    const built = inputOf(scene('distance'), shot({ zoom: 1.7, noFocus: true }))
    const layout = layoutWritings(built.input, fresh())
    expect(layout.names.every((n) => n !== null)).toBe(true)
    layout.names.forEach((n, i) => {
      if (n) expect(n.rect.y).toBeGreaterThan(built.input.names[i].y)
    })
  })

  it('la liste d’essai d’une plaque met d’abord les places qui s’éloignent de l’autre acteur', () => {
    const order = fragOrder({ x: 0, y: 1 })
    expect(order[0]).toBe('B')
    expect(order.slice(-1)[0]).toBe('A')
    expect([...order].sort()).toEqual([...ORDER_FRAG].sort())
  })
})

describe('layoutWritings — la mémoire des places', () => {
  it('un écrit dont la place reste libre ne bouge pas d’une image à l’autre', () => {
    const built = inputOf(scene('deux'), shot())
    const memory = fresh()
    const a = layoutWritings(built.input, memory)
    const b = layoutWritings(built.input, memory)
    expect(b.bubbles.map((x) => x?.rect)).toEqual(a.bubbles.map((x) => x?.rect))
    expect(b.names.map((x) => x?.rect)).toEqual(a.names.map((x) => x?.rect))
  })
})

describe('layoutWritings — faute de place', () => {
  it('en grande bataille des noms s’abrègent ou disparaissent, jamais un recouvrement', () => {
    const built = inputOf(scene('bataille'), shot({ zoom: 2, width: 368, height: 420 }))
    const layout = layoutWritings(built.input, fresh())
    const hidden = layout.names.filter((n) => n === null).length
    const shortened = layout.names.filter((n) => n && n.variant > 0).length
    expect(hidden + shortened).toBeGreaterThan(0)
    expect(overlapsOf(built, layout).collisions).toBe(0)
  })

  it('un nom trop large pour le cadre s’abrège : la variante courte prend la place', () => {
    const input = {
      width: 150, height: 200, k: 1, fixed: [], labels: [], pawns: [{ x: 75, y: 100, edge: 5.1 }], actors: [], bubbles: [],
      names: [{ key: 'n', slot: 1, x: 75, y: 100, gap: 8, widths: [220, 40] }],
    }
    const [n] = layoutWritings(input, fresh()).names
    expect(n?.variant).toBe(1)
    expect(n?.rect.x).toBeGreaterThanOrEqual(0)
  })

  it('un nom dont aucune variante ne tient disparaît', () => {
    const input = {
      width: 150, height: 200, k: 1, fixed: [], labels: [], pawns: [{ x: 75, y: 100, edge: 5.1 }], actors: [], bubbles: [],
      names: [{ key: 'n', slot: 1, x: 75, y: 100, gap: 8, widths: [220, 190] }],
    }
    expect(layoutWritings(input, fresh()).names).toEqual([null])
  })

  it('une bulle sans place disparaît, et la plus ancienne la première', () => {
    const built = inputOf(scene('bataille'), shot({ zoom: 2, width: 368, height: 420 }))
    // Trois bulles larges sur un petit cadre : toutes ne tiennent pas.
    const big = built.input.bubbles.map((b) => ({ ...b, w: 330, h: 90 }))
    const layout = layoutWritings({ ...built.input, bubbles: big }, fresh())
    const kept = layout.bubbles.map((b) => b !== null)
    expect(kept.some((x) => !x)).toBe(true)
    // La plus récente (âge le plus petit) est posée la première : si une seule bulle subsiste, c'est elle.
    const youngest = big.reduce((best, b, i) => (b.ageMs < big[best].ageMs ? i : best), 0)
    expect(kept[youngest]).toBe(true)
  })
})

describe('équerres et traits de rappel', () => {
  it('les équerres se posent au-delà du dernier anneau d’étage, et se resserrent en mêlée sans le toucher', () => {
    const k = 1
    const edge = 7.5
    expect(bracketHalf(edge, k, null)).toBe(WRITING_COTES.bracket.min)
    expect(bracketHalf(14.5, k, null)).toBeCloseTo(14.5 + WRITING_COTES.bracket.over, 6)
    expect(bracketHalf(edge, k, 8)).toBeGreaterThanOrEqual(edge + WRITING_COTES.bracket.minOver)
    expect(bracketHalf(edge, k, 8)).toBeLessThan(bracketHalf(edge, k, null))
  })

  it('en mêlée, la boîte de chaque équerre ne dépasse pas la demi-distance entre les deux acteurs', () => {
    const built = inputOf(scene('melee'), shot({ zoom: 3 }))
    const layout = layoutWritings(built.input, fresh())
    const [a, b] = built.input.actors
    const d = Math.hypot(a.x - b.x, a.y - b.y)
    layout.brackets.forEach((br, i) => {
      const floor = built.input.actors[i].edge + WRITING_COTES.bracket.minOver
      expect(br.half).toBeLessThanOrEqual(Math.max(floor, d / 2 - 1.5) + 1e-9)
    })
  })

  it('le trait de rappel s’arrête avant le pion, et n’existe pas quand l’écrit est déjà contre lui', () => {
    const l = leaderTo({ x: 0, y: 0 }, { x: 30, y: 40 }, 10)
    expect(l?.d).toBe(50)
    expect(Math.hypot((l?.x2 ?? 0) - 30, (l?.y2 ?? 0) - 40)).toBeCloseTo(10, 6)
    expect(leaderTo({ x: 0, y: 0 }, { x: 3, y: 4 }, 10)).toBeNull()
  })
})
