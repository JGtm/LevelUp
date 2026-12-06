/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : UNE SEULE DICHOTOMIE D'INDEX ET UNE SEULE BORNE (règle <= 2 copies, CLAUDE.md n° 6).
 *
 * Deux motifs s'étaient recopiés dans le rejeu web (constat WRM-3) : le milieu entier d'une recherche
 * (`(lo + hi) >> 1`) et la borne à trois nombres (`function clamp(v, lo, hi)`). Les recherches vivent dans
 * `lib/indexSearch.ts`, la borne dans `lib/clamp.ts` ; aucune autre source de `src/` ne les réécrit.
 * Plafond 0, aucune liste d'exceptions.
 */
import ts from 'typescript'
import { describe, expect, it } from 'vitest'
import {
  formatHits,
  lineOf,
  parseSource,
  scanSources,
  SCAN_TIMEOUT_MS,
  visitAll,
  type ScanHit,
  type ScannedSource,
} from '@/lib/archScan.testutil'

const SEARCH_HOME = 'lib/indexSearch.ts'
const CLAMP_HOME = 'lib/clamp.ts'

function unparen(e: ts.Expression): ts.Expression {
  return ts.isParenthesizedExpression(e) ? unparen(e.expression) : e
}

function isSum(e: ts.Expression): boolean {
  const x = unparen(e)
  return ts.isBinaryExpression(x) && x.operatorToken.kind === ts.SyntaxKind.PlusToken
}

/** `(a + b) >> 1` et `(a + b + 1) >>> 1` : le milieu entier d'une dichotomie (le milieu de deux durées s'écrit autrement). */
export function midpointHits(source: ScannedSource): ScanHit[] {
  if (source.rel === SEARCH_HOME) return []
  const hits: ScanHit[] = []
  visitAll(source, (node) => {
    if (!ts.isBinaryExpression(node)) return
    const op = node.operatorToken.kind
    const shift = op === ts.SyntaxKind.GreaterThanGreaterThanToken || op === ts.SyntaxKind.GreaterThanGreaterThanGreaterThanToken
    const one = ts.isNumericLiteral(node.right) && node.right.text === '1'
    if (shift && one && isSum(node.left)) {
      hits.push({ file: source.rel, line: lineOf(source, node), detail: 'milieu entier recopié : upperBound / lowerBound' })
    }
  })
  return hits
}

/** Une fonction `clamp` à trois paramètres déclarée hors de `lib/clamp.ts`. */
export function clampHits(source: ScannedSource): ScanHit[] {
  if (source.rel === CLAMP_HOME) return []
  const hits: ScanHit[] = []
  visitAll(source, (node) => {
    let name: string | undefined
    let params = 0
    if (ts.isFunctionDeclaration(node) && node.name) {
      name = node.name.text
      params = node.parameters.length
    } else if (
      ts.isVariableDeclaration(node) &&
      ts.isIdentifier(node.name) &&
      node.initializer &&
      (ts.isArrowFunction(node.initializer) || ts.isFunctionExpression(node.initializer))
    ) {
      name = node.name.text
      params = node.initializer.parameters.length
    }
    if (name === 'clamp' && params === 3) {
      hits.push({ file: source.rel, line: lineOf(source, node), detail: 'borne recopiée : importer `clamp` de lib/clamp' })
    }
  })
  return hits
}

describe('indexSearch : un seul milieu entier, une seule borne', () => {
  it('aucune dichotomie à milieu entier hors de lib/indexSearch.ts', () => {
    const hits = scanSources().flatMap(midpointHits)
    expect(formatHits(hits, 'Utiliser upperBound, lowerBound ou lastIndexAtOrBefore (lib/indexSearch.ts).')).toBe('')
  }, SCAN_TIMEOUT_MS)

  it('aucune fonction clamp a trois parametres hors de lib/clamp.ts', () => {
    const hits = scanSources().flatMap(clampHits)
    expect(formatHits(hits, 'Importer clamp ou clampLowWins (lib/clamp.ts).')).toBe('')
  }, SCAN_TIMEOUT_MS)

  it('auto-preuve : les detecteurs voient les anciens motifs', () => {
    const bis = parseSource('x.ts', 'const m = (lo + hi) >> 1\nconst n = (lo + hi + 1) >>> 1\nconst k = Math.floor((a + b) / 2)\nconst r = (n - 1) >> 1')
    expect(midpointHits(bis)).toHaveLength(2)
    const c = parseSource('x.ts', 'function clamp(v: number, lo: number, hi: number) { return v }\nconst clamp2 = 1\nconst clamp = (v: number, lo: number, hi: number) => v\nconst solo = (v: number) => v')
    expect(clampHits(c)).toHaveLength(2)
    expect(clampHits(parseSource(CLAMP_HOME, 'export function clamp(a: number, b: number, c: number) { return a }'))).toHaveLength(0)
  })
})
