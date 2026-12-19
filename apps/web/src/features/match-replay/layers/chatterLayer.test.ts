import { describe, expect, it } from 'vitest'

import type { LiveChatter } from '../model/chatterBubbles'
import type { ChatterLine } from '../model/chatterLines'
import type { CanvasView } from '../model/replayView'
import { recordingContext, type CanvasOp } from '../test/recordingContext'
import { chatterSources, drawBubbles, drawSoloIcons, RETREAT_ALPHA, type ChatterSourceInput } from './chatterLayer'
import { capHeightOf, fontOf, inkOf, wrapInk } from './textInk'
import { solveWritings, writingsOf, type BoardLayout, type BubbleSource } from './writingBoard'
import type { PlateInk } from './writingPaint'

const VIEW: CanvasView = { bounds: { minX: 0, maxX: 100, minY: 0, maxY: 100 }, width: 400, height: 400, pad: 0 }
const INK: PlateInk = { fill: '#fff', text: '#000', casing: '#111' }

function line(xuid: string, text: string, voice: string | null): ChatterLine {
  return { key: xuid, frame: 0, xuid, sound: 's', family: 'enemy', text, voice }
}

const live = (xuid: string, text: string, voice: string | null, alpha = 1): LiveChatter => ({
  line: line(xuid, text, voice),
  ageMs: 500,
  alpha,
})

function input(over: Partial<ChatterSourceInput> & { live: readonly LiveChatter[] }): ChatterSourceInput {
  return {
    posOf: (xuid) => (xuid === 'absent' ? null : { x: 50, y: 50 }),
    slotOf: () => null,
    colorOf: () => '#abcdef',
    frame: 5,
    showIcon: true,
    fallbackColor: '#888',
    ...over,
  }
}

/** Résout la planche avec ces bulles (aucun pion déposé) et rend le contexte enregistreur et la mise en page. */
function laidOut(sources: readonly BubbleSource[], k = 1) {
  const { ops, ctx } = recordingContext({ charWidth: 6 })
  const board = writingsOf(ctx)
  board.begin()
  const layout = solveWritings(ctx, board, { width: VIEW.width, height: VIEW.height, k }, { bubbles: sources, focus: null })
  return { ops, ctx, layout }
}

const de = (ops: CanvasOp[], op: string) => ops.filter((o) => o.op === op)
const texts = (ops: CanvasOp[]) => de(ops, 'fillText').map((o) => o.args[0])

describe('wrapInk', () => {
  const { ctx } = recordingContext({ charWidth: 6 })
  const font = fontOf(500, 12)
  const wrap = (text: string, maxW: number, balance = false) => wrapInk(ctx, font, text, maxW, balance).map((l) => l.t)

  it('coupe aux espaces sous la largeur donnée', () => {
    expect(wrap('Ennemi aperçu à proximité', 85)).toEqual(['Ennemi aperçu', 'à proximité'])
  })
  it('ne garde que trois lignes et finit la dernière par une ellipse', () => {
    const out = wrap('a bb cc dd ee ff gg hh ii jj kk ll', 30)
    expect(out).toHaveLength(3)
    expect(out[2].endsWith('…')).toBe(true)
  })
  it('un mot plus long que la largeur reste entier sur sa ligne', () => {
    expect(wrap('Extraordinairement long', 30)).toEqual(['Extraordinairement', 'long'])
  })
  it('équilibre les lignes sans en ajouter', () => {
    const lines = wrap('un deux trois quatre cinq six', 150, true)
    expect(lines.length).toBe(wrap('un deux trois quatre cinq six', 150).length)
    const widths = lines.map((l) => l.length)
    expect(Math.max(...widths) - Math.min(...widths)).toBeLessThanOrEqual(8)
  })
  it('mesure chaque texte une fois : la seconde coupe ne mesure plus rien', () => {
    const rec = recordingContext({ charWidth: 6 })
    wrapInk(rec.ctx, fontOf(500, 13), 'Un texte jamais vu auparavant pour la bulle', 100, true)
    const first = rec.ops.filter((o) => o.op === 'measureText').length
    wrapInk(rec.ctx, fontOf(500, 13), 'Un texte jamais vu auparavant pour la bulle', 100, true)
    expect(first).toBeGreaterThan(0)
    expect(rec.ops.filter((o) => o.op === 'measureText').length).toBe(first)
  })
})

describe('textInk — la mesure ne dépend pas de l’état laissé par un autre calque', () => {
  it('mesure à gauche, ligne de base alphabétique, dans un save/restore', () => {
    const { ops, ctx } = recordingContext({ charWidth: 6 })
    inkOf(ctx, fontOf(500, 17), 'Un texte à mesurer')
    capHeightOf(ctx, fontOf(500, 17))
    const names = ops.map((o) => o.op)
    const measures = names.flatMap((n, i) => (n === 'measureText' ? [i] : []))
    expect(measures.length).toBeGreaterThanOrEqual(2)
    for (const i of measures) {
      const before = names.slice(0, i)
      expect(before.lastIndexOf('save')).toBeGreaterThan(before.lastIndexOf('restore'))
      expect(ops.slice(before.lastIndexOf('save'), i).map((o) => `${o.op}:${String(o.args[0])}`)).toEqual(
        expect.arrayContaining(['set textAlign:left', 'set textBaseline:alphabetic']),
      )
    }
    expect(names.filter((n) => n === 'save').length).toBe(names.filter((n) => n === 'restore').length)
  })

  it('le vidage du cache des coupes d’essai n’emporte pas les mesures des textes écrits', () => {
    const rec = recordingContext({ charWidth: 6 })
    const font = fontOf(500, 13)
    inkOf(rec.ctx, font, 'Nom du joueur')
    // Beaucoup de textes distincts coupés avec équilibrage : leurs coupes d'essai dépassent la taille du cache des coupes.
    for (let i = 0; i < 400; i++) wrapInk(rec.ctx, font, `mot${i} alpha beta gamma delta epsilon zeta eta theta iota kappa lambda`, 120, true)
    const before = rec.ops.filter((o) => o.op === 'measureText').length
    inkOf(rec.ctx, font, 'Nom du joueur')
    expect(rec.ops.filter((o) => o.op === 'measureText').length).toBe(before)
  })
})

describe('chatterSources', () => {
  it('une source par joueur qui parle, projetée sur la toile, avec sa couleur et sa voix', () => {
    const out = chatterSources(VIEW, input({ live: [live('a', 'Ennemi', 'v'), live('b', 'Boucliers', null)], slotOf: (x) => (x === 'a' ? 7 : null) }))
    expect(out.map((s) => [s.key, s.slot, s.voice, s.text])).toEqual([
      ['a', 7, true, 'Ennemi'],
      ['b', null, false, 'Boucliers'],
    ])
    expect(out[0].x).toBeCloseTo(200)
    expect(out[0].color).toBe('#abcdef')
  })

  it('saute un joueur dont le film ne donne pas la position à cette image', () => {
    const out = chatterSources(VIEW, input({ live: [live('absent', 'Fantôme', null), live('a', 'Ennemi', null)] }))
    expect(out.map((s) => s.text)).toEqual(['Ennemi'])
  })

  it('repli de couleur quand l’équipe n’est pas lue ; case d’icône selon l’interrupteur', () => {
    const [s] = chatterSources(VIEW, input({ live: [live('a', 'x', null)], colorOf: () => null, showIcon: false }))
    expect(s.color).toBe('#888')
    expect(s.withIcon).toBe(false)
  })

  it('porte le fondu de chaque réplique', () => {
    const [s] = chatterSources(VIEW, input({ live: [live('a', 'Ennemi', null, 0.4)] }))
    expect(s.alpha).toBe(0.4)
  })
})

describe('drawBubbles', () => {
  const source = (over: Partial<BubbleSource> = {}): BubbleSource => ({
    key: 'a', slot: null, x: 200, y: 200, color: '#abcdef', alpha: 1, ageMs: 500, text: 'Ennemi', voice: false, withIcon: true, ...over,
  })

  it('écrit le texte de la bulle de chaque joueur qui parle, une fois', () => {
    const { ctx, ops, layout } = laidOut([source(), source({ key: 'b', x: 100, y: 100, text: 'Boucliers' })])
    drawBubbles(ctx, layout, INK, 1)
    expect(texts(ops).sort()).toEqual(['Boucliers', 'Ennemi'])
  })

  it('pose la bulle AU-DESSUS du pion, avec une queue vers lui', () => {
    const { layout } = laidOut([source()])
    const [b] = layout.bubbles
    expect(b.rect.y + b.rect.h).toBeLessThan(200)
    expect(b.tail.side).toBe('b')
    expect(b.tail.len).toBeGreaterThanOrEqual(5)
    expect(b.tail.len).toBeLessThanOrEqual(12)
  })

  it('un haut-parleur pour une réplique avec voix, un point pour une réplique sans voix, rien quand l’icône est éteinte', () => {
    const arcs = (s: BubbleSource) => {
      const { ctx, ops, layout } = laidOut([s])
      drawBubbles(ctx, layout, INK, 1)
      return { arc: de(ops, 'arc').length, closes: de(ops, 'closePath').length }
    }
    const voix = arcs(source({ voice: true }))
    const sansVoix = arcs(source({ voice: false }))
    const sansIcone = arcs(source({ voice: true, withIcon: false }))
    expect(voix.arc).toBeGreaterThan(sansVoix.arc) // les deux ondes
    expect(sansVoix.arc).toBeGreaterThan(sansIcone.arc) // le point
    expect(voix.closes).toBeGreaterThan(sansIcone.closes) // le corps du haut-parleur
  })

  it('applique le fondu de chaque réplique', () => {
    const { ctx, ops, layout } = laidOut([source({ alpha: 0.4 })])
    drawBubbles(ctx, layout, INK, 1)
    expect(ops.filter((o) => o.op === 'set globalAlpha').map((o) => o.args[0])).toContain(0.4)
  })

  it('passe en retrait quand un frag est mis en valeur', () => {
    const { ctx, ops, layout } = laidOut([source()])
    const retreated: BoardLayout = { ...layout, focusActive: true }
    drawBubbles(ctx, retreated, INK, 1)
    const alphas = ops.filter((o) => o.op === 'set globalAlpha').map((o) => o.args[0] as number)
    expect(alphas[0]).toBeCloseTo(RETREAT_ALPHA)
  })

  it('une bulle sans place disparaît : elle n’est pas dessinée', () => {
    const many = Array.from({ length: 40 }, (_, i) => source({ key: `k${i}`, x: 200, y: 200, ageMs: i * 10, text: 'Un message assez long pour tenir sur plusieurs lignes' }))
    const { ctx, ops, layout } = laidOut(many)
    drawBubbles(ctx, layout, INK, 1)
    expect(layout.bubbles.length).toBeLessThan(many.length)
    expect(texts(ops).length).toBeGreaterThan(0)
  })
})

describe('drawSoloIcons', () => {
  it('ne dessine l’icône que pour une réplique qui a une voix, et n’écrit rien', () => {
    const base: BubbleSource = { key: 'a', slot: null, x: 50, y: 50, color: '#abc', alpha: 1, ageMs: 0, text: 'Ennemi', voice: false, withIcon: true }
    const sans = recordingContext({ charWidth: 6 })
    drawSoloIcons(sans.ctx, [base], INK, 1)
    expect(de(sans.ops, 'closePath')).toHaveLength(0)
    const avec = recordingContext({ charWidth: 6 })
    drawSoloIcons(avec.ctx, [{ ...base, voice: true }], INK, 1)
    expect(de(avec.ops, 'closePath').length).toBeGreaterThan(0)
    expect(texts(avec.ops)).toEqual([])
  })
})
