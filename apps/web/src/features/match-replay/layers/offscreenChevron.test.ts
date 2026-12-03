/**
 * Tests — offscreenChevron (le gabarit de la flèche hors cadre, plan escouade hors cadre B1).
 *
 * Ce que ces tests verrouillent :
 *  - le TRACÉ ferme exactement 4 sommets, dans l'ordre du gabarit fourni par l'utilisateur
 *    (pointe, arrière-gauche, encoche, arrière-droite — la base CONCAVE) ;
 *  - l'ÉCHELLE est celle de l'ÉCRAN (`k`), jamais du canevas — `ctx.scale` porte `k`, pas 1 ;
 *  - le PIVOT est `angle`, tel quel ;
 *  - le REMPLISSAGE est la couleur passée, jamais une couleur d'ici ;
 *  - l'ÉTIQUETTE se pose du côté INTÉRIEUR de la flèche (à l'opposé de `angle`, jamais dans le
 *    prolongement qui la sortirait de la toile) et son encre de contour est celle du thème
 *    passée par l'appelant, jamais un littéral.
 */
import { describe, expect, it } from 'vitest'

import {
  CHEVRON_SIZE_PX,
  drawOffscreenChevron,
  offscreenLabelAnchor,
  queueOffscreenLabel,
} from './offscreenChevron'
import { flushNames } from '../test/flushNames'
import { recordingContext } from '../test/recordingContext'
import { solveWritings, writingsOf } from './writingBoard'

describe('drawOffscreenChevron — le gabarit, à l’échelle de l’écran, pivoté, coloré', () => {
  it('ferme exactement 4 sommets, dans l’ordre du gabarit (base concave)', () => {
    const { ops, ctx } = recordingContext()
    drawOffscreenChevron(ctx, { x: 10, y: 20 }, 0, 1, 'rouge')
    const moveTo = ops.find((o) => o.op === 'moveTo')
    const lineTo = ops.filter((o) => o.op === 'lineTo')
    expect(moveTo?.args).toEqual([1, 0]) // pointe
    expect(lineTo.map((o) => o.args)).toEqual([
      [-0.75, -0.7], // arrière-gauche
      [-0.35, 0], // encoche
      [-0.75, 0.7], // arrière-droite
    ])
    expect(ops.some((o) => o.op === 'closePath')).toBe(true)
  })

  it('translate au point servi, pivote de `angle`, met à l’échelle de l’ÉCRAN (k), jamais du canevas', () => {
    const { ops, ctx } = recordingContext()
    drawOffscreenChevron(ctx, { x: 10, y: 20 }, Math.PI / 3, 2, 'rouge')
    expect(ops.find((o) => o.op === 'translate')?.args).toEqual([10, 20])
    expect(ops.find((o) => o.op === 'rotate')?.args).toEqual([Math.PI / 3])
    // La mise à l'échelle porte `k` (2 ici) : un gabarit déclaré à `CHEVRON_SIZE_PX` en
    // pixels d'écran, jamais un facteur de densité du canevas laissé de côté.
    expect(ops.find((o) => o.op === 'scale')?.args).toEqual([CHEVRON_SIZE_PX * 2, CHEVRON_SIZE_PX * 2])
  })

  it('est rempli de la couleur passée, jamais une couleur d’ici', () => {
    const { ops, ctx } = recordingContext()
    drawOffscreenChevron(ctx, { x: 0, y: 0 }, 0, 1, 'un-token-resolu')
    const fillStyleSets = ops.filter((o) => o.op === 'set fillStyle').map((o) => o.args[0])
    expect(fillStyleSets).toContain('un-token-resolu')
    expect(ops.some((o) => o.op === 'fill')).toBe(true)
  })

  it('encadre son geste de save/restore : l’état ne fuit pas vers les calques suivants', () => {
    const { ops, ctx } = recordingContext()
    drawOffscreenChevron(ctx, { x: 0, y: 0 }, 0, 1, 'rouge')
    expect(ops[0].op).toBe('save')
    expect(ops[ops.length - 1].op).toBe('restore')
  })
})

describe('offscreenLabelAnchor — le côté INTÉRIEUR de la flèche', () => {
  it('flèche pointant à DROITE (angle 0) : l’étiquette se pose à GAUCHE du repère', () => {
    const at = { x: 50, y: 50 }
    const anchor = offscreenLabelAnchor(at, 0, 1)
    expect(anchor.x).toBeLessThan(at.x)
    expect(anchor.y).toBeCloseTo(at.y, 6)
  })

  it('flèche pointant vers le BAS (angle PI/2, canevas +Y bas) : l’étiquette se pose au-DESSUS', () => {
    const at = { x: 50, y: 50 }
    const anchor = offscreenLabelAnchor(at, Math.PI / 2, 1)
    expect(anchor.y).toBeLessThan(at.y)
    expect(anchor.x).toBeCloseTo(at.x, 6)
  })

  it('l’écart grandit avec `k` (échelle de l’écran)', () => {
    const at = { x: 50, y: 50 }
    const a1 = offscreenLabelAnchor(at, 0, 1)
    const a2 = offscreenLabelAnchor(at, 0, 3)
    const gap1 = at.x - a1.x
    const gap2 = at.x - a2.x
    expect(gap2).toBeCloseTo(gap1 * 3, 6)
  })
})

/** Dépose l'étiquette sur la planche, la résout et l'écrit : le chemin d'un calque de pions. */
function peint(at: { x: number; y: number }, text: string, style: Parameters<typeof queueOffscreenLabel>[3], charWidth?: number) {
  const { ops, ctx } = recordingContext(charWidth === undefined ? {} : { charWidth })
  writingsOf(ctx).begin()
  queueOffscreenLabel(ctx, { at, angle: 0 }, text, style, 'encre-equipe')
  flushNames(ctx, { width: 400, height: 300 })
  return ops
}

describe('queueOffscreenLabel — le texte, à l’encre du thème passée par l’appelant', () => {
  it('écrit le texte au double trait (contour puis remplissage), centré sur l’ancre intérieure', () => {
    // Ancre assez à l'intérieur du canevas (400 x 300) pour que l'étiquette tienne sans être ramenée.
    const ops = peint({ x: 200, y: 50 }, 'Joueur903 · 42 m', { k: 1, labelStroke: 'encre-sombre' }, 6)
    const anchor = offscreenLabelAnchor({ x: 200, y: 50 }, 0, 1)
    const stroke = ops.find((o) => o.op === 'strokeText')
    const fill = ops.find((o) => o.op === 'fillText')
    const width = 'Joueur903 · 42 m'.length * 6
    expect(stroke?.args[0]).toBe('Joueur903 · 42 m')
    expect(fill?.args.slice(0, 3)).toEqual(stroke?.args.slice(0, 3))
    // Centré sur l'encre : le départ du texte est à la demi-chasse de l'ancre, la ligne de base sous son centre.
    expect((fill?.args[1] as number) + width / 2).toBeCloseTo(anchor.x, 6)
    expect(fill?.args[2] as number).toBeGreaterThan(anchor.y)
    expect(ops.filter((o) => o.op === 'set strokeStyle').map((o) => o.args[0])).toContain('encre-sombre')
    expect(ops.filter((o) => o.op === 'set fillStyle').map((o) => o.args[0])).toContain('encre-equipe')
  })

  it('`labelStroke` vide (variable de thème absente) : AUCUN strokeText — jamais un contour inventé', () => {
    const ops = peint({ x: 50, y: 50 }, 'X', { k: 1, labelStroke: '' })
    expect(ops.some((o) => o.op === 'strokeText')).toBe(false)
    expect(ops.some((o) => o.op === 'fillText')).toBe(true)
  })

  it('la flèche et son étiquette sont des zones interdites : un nom voisin ne les recouvre pas', () => {
    const { ctx } = recordingContext({ charWidth: 6 })
    const board = writingsOf(ctx)
    board.begin()
    drawOffscreenChevron(ctx, { x: 10, y: 150 }, Math.PI, 1, 'rouge')
    queueOffscreenLabel(ctx, { at: { x: 10, y: 150 }, angle: Math.PI }, 'Joueur · 42 m', { k: 1, labelStroke: 'encre-sombre' }, 'rouge')
    board.addName({ key: 'n', slot: 1, x: 40, y: 140, edge: 5, text: 'Voisin', color: 'bleu', stroke: 'encre-sombre', k: 1 })
    const layout = solveWritings(ctx, board, { width: 400, height: 300, k: 1 }, { bubbles: [], focus: null })
    const [label, name] = [layout.names[0], layout.names[1]]
    expect(label.text).toBe('Joueur · 42 m')
    const overlap = label.rect.x < name.rect.x + name.rect.w && name.rect.x < label.rect.x + label.rect.w && label.rect.y < name.rect.y + name.rect.h && name.rect.y < label.rect.y + label.rect.h
    expect(overlap).toBe(false)
  })
})

describe('queueOffscreenLabel — les icônes de titre devant le texte', () => {
  const CHAR = 6
  const icone = { image: { tag: 'icone' } as unknown as CanvasImageSource, wPx: 16, hPx: 16 }
  const titre = { icon: icone, innerWPx: 12, count: 3, alpha: 1, scale: 1 }
  const at = { x: 200, y: 50 }

  it('pose l’icône, puis le compte, puis le texte, centrés sur l’ancre intérieure', () => {
    const ops = peint(at, 'Joueur · 42 m', { k: 1, labelStroke: 'encre-sombre', titles: [titre] }, CHAR)
    const ordre = ops
      .filter((o) => o.op === 'drawImage' || o.op === 'fillText')
      .map((o) => (o.op === 'drawImage' ? 'icone' : o.args[0]))
    expect(ordre).toEqual(['icone', '3', 'Joueur · 42 m'])
    const anchor = offscreenLabelAnchor(at, 0, 1)
    const [, ix, iy] = ops.find((o) => o.op === 'drawImage')!.args as number[]
    const texte = ops.find((o) => o.op === 'fillText' && o.args[0] === 'Joueur · 42 m')!
    const gauche = ix + 2
    const droite = (texte.args[1] as number) + 'Joueur · 42 m'.length * CHAR
    expect((gauche + droite) / 2).toBeCloseTo(anchor.x, 6)
    // Sur la ligne de l'ancre : l'icône est centrée verticalement sur elle.
    expect(iy + 8).toBeCloseTo(anchor.y, 6)
  })

  it('contourne le compte et le texte à l’encre du thème', () => {
    const ops = peint(at, 'X', { k: 1, labelStroke: 'encre-sombre', titles: [titre] }, CHAR)
    expect(ops.filter((o) => o.op === 'strokeText').map((o) => o.args[0])).toEqual(['3', 'X'])
  })

  it('une liste vide de titres est un texte seul : aucune image', () => {
    const ops = peint(at, 'X', { k: 1, labelStroke: 'encre-sombre', titles: [] }, CHAR)
    expect(ops).toEqual(peint(at, 'X', { k: 1, labelStroke: 'encre-sombre' }, CHAR))
    expect(ops.some((o) => o.op === 'drawImage')).toBe(false)
  })
})
