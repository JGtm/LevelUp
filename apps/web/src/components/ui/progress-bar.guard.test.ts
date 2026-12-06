/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : UNE SEULE BARRE DE PROGRESSION (règle <= 2 copies, CLAUDE.md n° 6).
 *
 * Dix barres écrites à la main recopiaient chacune l'accessibilité, l'arrondi et la couleur, et deux
 * copies presque identiques n'avaient déjà plus la même teinte. `components/ui/progress-bar.tsx` est le seul
 * à porter `role="progressbar"` : en poser un ailleurs sous `src/` rouvre la divergence. Plafond 0 hors du
 * composant ; les tests et les commentaires ne comptent pas.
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

const COMPOSANT = 'components/ui/progress-bar.tsx'
const ROLE = 'progressbar'

/** Vrai pour la chaîne `'progressbar'` (ou `{'progressbar'}` en JSX). */
function estLeRole(node: ts.Node | undefined): boolean {
  if (node === undefined) return false
  if (ts.isStringLiteralLike(node)) return node.text === ROLE
  if (ts.isJsxExpression(node)) return estLeRole(node.expression)
  return false
}

/** `role="progressbar"` en JSX, ou `role: 'progressbar'` dans un objet de propriétés. */
function rolesProgressbar(source: ScannedSource): ScanHit[] {
  if (source.rel === COMPOSANT) return []
  const hits: ScanHit[] = []
  visitAll(source, (node) => {
    const enJsx = ts.isJsxAttribute(node) && node.name.getText(source.sf) === 'role' && estLeRole(node.initializer)
    const enObjet =
      ts.isPropertyAssignment(node) &&
      (ts.isIdentifier(node.name) || ts.isStringLiteral(node.name)) &&
      node.name.text === 'role' &&
      estLeRole(node.initializer)
    if (enJsx || enObjet) hits.push({ file: source.rel, line: lineOf(source, node), detail: node.getText(source.sf) })
  })
  return hits
}

describe('garde-rail : une seule barre de progression', () => {
  it('aucun role="progressbar" hors de components/ui/progress-bar.tsx (plafond 0)', () => {
    const hits = scanSources()
      .filter((s) => s.text.includes(ROLE))
      .flatMap(rolesProgressbar)
    expect(hits, formatHits(hits, 'Poser <ProgressBar> (@/components/ui/progress-bar).')).toEqual([])
  }, SCAN_TIMEOUT_MS)

  it('auto-preuve : le détecteur voit les écritures du rôle, pas un commentaire ni un autre rôle', () => {
    const n = (code: string): number => rolesProgressbar(parseSource('features/x/a.tsx', code)).length
    expect(n('const a = <div role="progressbar" aria-valuenow={1} />')).toBe(1)
    expect(n("const a = <div role={'progressbar'} />")).toBe(1)
    expect(n("const props = { role: 'progressbar', 'aria-valuenow': 1 }")).toBe(1)
    expect(n('// <div role="progressbar" />\nconst a = 1')).toBe(0)
    expect(n('const a = <div role="meter" />')).toBe(0)
    expect(n('const a = <ProgressBar label="x" value={1} />')).toBe(0)
  })

  it('le garde n’est pas fantôme : le composant porte bien le rôle', () => {
    const composant = scanSources({ under: 'components/ui' }).find((s) => s.rel === COMPOSANT)
    expect(composant, 'components/ui/progress-bar.tsx introuvable').toBeDefined()
    expect(composant?.text).toContain(`role="${ROLE}"`)
  })
})
