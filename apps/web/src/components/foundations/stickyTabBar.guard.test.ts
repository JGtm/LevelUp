/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : les pages à onglets propres posent leur ligne d'onglets par `StickyTabBar` /
 * `StickyTabRow` (`components/foundations/StickyTabBar.tsx`), jamais par un balisage à la main.
 * Cinq copies du même balisage (réglages, séries temporelles, aide, administration, fiche du match)
 * avaient chacune leur style et aucune n'était collante ; à la troisième copie, le composant est
 * partagé et ce garde interdit l'ancien littéral (règle des trois copies).
 *
 * Deux contrôles :
 *   1. chaque fichier de page de `PAGES_A_ONGLETS_COLLANTS` importe le composant ;
 *   2. aucun `.tsx` de `features/` ne porte `role="tab"` hors `ROLE_TAB_TOLERE` : une page qui a
 *      besoin d'onglets passe par le composant, seuls les volets et les fenêtres gardent le leur.
 *
 * Les deux listes sont datées. `PAGES_A_ONGLETS_COLLANTS` se complète à chaque migration d'une page
 * (jamais de retrait) ; une entrée de `ROLE_TAB_TOLERE` « page à migrer » disparaît avec la
 * migration de sa page.
 */
import ts from 'typescript'
import { describe, expect, it } from 'vitest'
import {
  formatHits,
  lineOf,
  moduleSpecifiers,
  parseSource,
  SCAN_TIMEOUT_MS,
  scanSources,
  visitAll,
  type ScanHit,
  type ScannedSource,
} from '@/lib/archScan.testutil'

const COMPOSANT = '@/components/foundations/StickyTabBar'

/** Pages dont la ligne d'onglets est un `StickyTabBar` / `StickyTabRow`. */
const PAGES_A_ONGLETS_COLLANTS: readonly string[] = [
  'features/admin/AdminLayout.tsx',
  'features/help/HelpPage.tsx',
  'features/match-view/MatchViewPage.tsx',
  'features/settings/SettingsPage.tsx',
  'features/squad/SquadLayout.tsx',
  'features/timeseries/TimeseriesPage.tsx',
]

/**
 * Fichiers de `features/` autorisés à porter `role="tab"`. Chaque entrée commence par sa date.
 * Les volets et fenêtres ne sont pas des pages : leur liste d'onglets est locale à un panneau qui
 * défile à l'intérieur de lui-même. Les pages à migrer sortent de la liste avec leur migration.
 */
const ROLE_TAB_TOLERE: Readonly<Record<string, string>> = {
  'features/asset-drawer/AssetPanelContent.tsx': '2026-11-29 volet latéral',
  'features/career/CareerHighlightMatchesSection.tsx': '2026-11-29 volet de section',
  'features/feedback-drawer/FeedbackDrawer.tsx': '2026-11-29 tiroir',
  'features/match-replay/settings/ReplayRubricTabs.tsx': '2026-11-29 rubriques d’un panneau de réglages du rejeu',
  'features/spartan-customizer/SpartanCustomizerModal.tsx': '2026-11-29 fenêtre',
}

/** Les `role="tab"` littéraux d'un fichier (attribut JSX `role` valant `"tab"`). */
function roleTabHits(source: ScannedSource): ScanHit[] {
  const hits: ScanHit[] = []
  visitAll(source, (node) => {
    if (!ts.isJsxAttribute(node) || !ts.isIdentifier(node.name) || node.name.text !== 'role') return
    const init = node.initializer
    const value =
      init && ts.isStringLiteral(init)
        ? init.text
        : init && ts.isJsxExpression(init) && init.expression && ts.isStringLiteralLike(init.expression)
          ? init.expression.text
          : null
    if (value === 'tab') hits.push({ file: source.rel, line: lineOf(source, node), detail: 'role="tab"' })
  })
  return hits
}

function importsComposant(source: ScannedSource): boolean {
  return moduleSpecifiers(source).some((m) => m.specifier === COMPOSANT)
}

describe('garde-rail : les onglets des pages passent par StickyTabBar', () => {
  it('chaque page de la liste importe le composant', () => {
    const sources = new Map(scanSources({ under: 'features', tsxOnly: true }).map((s) => [s.rel, s]))
    const manquants = PAGES_A_ONGLETS_COLLANTS.filter((rel) => {
      const source = sources.get(rel)
      return source === undefined || !importsComposant(source)
    })
    expect(manquants, `Pages qui n'importent pas ${COMPOSANT} (ou introuvables) : ${manquants.join(', ')}`).toEqual([])
  }, SCAN_TIMEOUT_MS)

  it('aucun role="tab" dans features/ hors liste datée', () => {
    const hits = scanSources({ under: 'features', tsxOnly: true })
      .filter((s) => !(s.rel in ROLE_TAB_TOLERE))
      .flatMap(roleTabHits)
    expect(
      hits.length,
      formatHits(hits, `Une page à onglets utilise ${COMPOSANT} (StickyTabBar pour des boutons, StickyTabRow autour de liens).`),
    ).toBe(0)
  }, SCAN_TIMEOUT_MS)

  it('la liste datée n’est pas périmée : chaque fichier toléré existe, porte role="tab", et a une date', () => {
    const sources = new Map(scanSources({ under: 'features', tsxOnly: true }).map((s) => [s.rel, s]))
    for (const [rel, raison] of Object.entries(ROLE_TAB_TOLERE)) {
      expect(raison, `${rel} : l'entrée commence par une date`).toMatch(/^\d{4}-\d{2}-\d{2} /)
      const source = sources.get(rel)
      expect(source, `${rel} n'existe plus : retirer l'entrée`).toBeDefined()
      expect(roleTabHits(source as ScannedSource).length, `${rel} ne porte plus role="tab" : retirer l'entrée`).toBeGreaterThan(0)
    }
  }, SCAN_TIMEOUT_MS)

  it('auto-preuve : le détecteur voit role="tab" littéral, pas une autre valeur ni un commentaire', () => {
    const vus = (code: string): number => roleTabHits(parseSource('features/x/A.tsx', code)).length
    expect(vus('const a = <button role="tab">x</button>')).toBe(1)
    expect(vus("const a = <button role={'tab'}>x</button>")).toBe(1)
    expect(vus('const a = <div role="tablist">x</div>')).toBe(0)
    expect(vus('// <button role="tab">\nconst a = 1')).toBe(0)
  })

  it('auto-preuve : l’import du composant est reconnu', () => {
    expect(importsComposant(parseSource('features/x/A.tsx', `import { StickyTabBar } from '${COMPOSANT}'`))).toBe(true)
    expect(importsComposant(parseSource('features/x/A.tsx', "import { X } from '@/components/foundations/PageHeader'"))).toBe(false)
  })
})
