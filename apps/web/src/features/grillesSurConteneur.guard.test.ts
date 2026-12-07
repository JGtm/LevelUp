/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : une grille de page choisit son nombre de colonnes sur la largeur de son conteneur
 * (`@grille-xl/page:grid-cols-3`, seuils nommés de `styles/globals.css`), jamais sur la fenêtre
 * (`xl:grid-cols-3`). Avec un contenu qui va jusqu'à 1 920 px, ou sans plafond, et une barre latérale
 * qui retire ~240 px au bureau, la largeur de la fenêtre ne dit plus rien de celle de la grille.
 *
 * Seules restent sur un préfixe de fenêtre les grilles INTERNES à un composant : contenu d'une carte,
 * d'un dialogue ou d'une infobulle, dont la largeur ne suit pas celle de la page. Chacune est inscrite
 * ci-dessous avec son motif et la date de son inscription. Le décompte ne peut que baisser : une grille
 * convertie se retire de la liste, une nouvelle grille de page se pose sur le conteneur, et aucune entrée
 * ne s'ajoute sans motif.
 */
import { describe, expect, it } from 'vitest'
import { parseSource, scanSources, SCAN_TIMEOUT_MS } from '@/lib/archScan.testutil'

/**
 * Un préfixe de fenêtre devant une classe qui décide des colonnes d'une grille : `sm:` à `2xl:`, leur forme
 * `max-lg:`, ou une valeur libre (`min-[1200px]:`, `max-[900px]:`), devant `grid-cols-`,
 * `[grid-template-columns:…]` ou `col-span-` / `col-start-` / `col-end-`. Les variantes de conteneur
 * (`@grille-xl/page:`, `@max-lg/page:`) n'en sont pas.
 */
const PREFIXE_FENETRE_SUR_COLONNES =
  /(?<![\w@/-])(?:(?:max-)?(?:sm|md|lg|xl|2xl)|(?:min|max)-\[[^\]]+\]):(?:grid-cols-|\[grid-template-columns|col-(?:span|start|end)-)/g

interface GrilleInterne {
  fichier: string
  /** Nombre d'occurrences du préfixe de fenêtre dans le fichier. */
  occurrences: number
  depuis: string
  motif: string
}

const GRILLES_INTERNES: readonly GrilleInterne[] = [
  { fichier: 'components/shell/AboutDialog.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'colonnes du dialogue « À propos »' },
  { fichier: 'features/career/CareerRankingBlock.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'CSR et LUSR côte à côte dans une carte' },
  { fichier: 'features/explorer/ExplorerTargetMedals.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'vignettes de médailles dans une carte' },
  { fichier: 'features/explorer/ExplorerTargetSampleStats.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'anneau et top des armes dans une carte' },
  { fichier: 'features/home/HomePage.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'carrousels de sessions dans la carte des sessions récentes' },
  { fichier: 'features/home/HomePrestigeSection.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'objectifs et arc dans la section Prestige' },
  { fichier: 'features/settings/AccessibilityTab.tsx', occurrences: 2, depuis: '2026-12-02', motif: 'palettes dans une carte de réglages' },
  { fichier: 'features/settings/BackfillCard.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'cases à cocher dans une carte de réglages' },
  { fichier: 'features/setup/PersonalisationDisplay.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'palettes dans une étape de configuration' },
  { fichier: 'features/squad/emprise/PickupSheetsCard.tsx', occurrences: 2, depuis: '2026-12-06', motif: 'fiches des joueurs en colonnes sur des seuils de fenêtre (561 et 1001 px), vus depuis que le motif couvre min-[…] ; à poser sur le conteneur' },
  { fichier: 'features/squad/objectif/ObjectiveSheetsCard.tsx', occurrences: 2, depuis: '2026-12-06', motif: 'fiches des joueurs en colonnes sur des seuils de fenêtre (561 et 1001 px), vus depuis que le motif couvre min-[…] ; à poser sur le conteneur' },
  { fichier: 'features/tactical/TacticalPage.tsx', occurrences: 1, depuis: '2026-12-06', motif: 'cockpit de la Tactique, page en gabarit pleine largeur, colonne des cartes sur un seuil de fenêtre (1400 px) ; à poser sur le conteneur' },
  { fichier: 'features/spartan-customizer/SpartanCustomizerModal.tsx', occurrences: 1, depuis: '2026-12-02', motif: 'sélecteurs de couleur dans un dialogue' },
  { fichier: 'features/_shared/objectiveTotals/ObjectiveTotalsTiles.tsx', occurrences: 2, depuis: '2026-12-02', motif: 'tuiles dans une carte, posée dans une moitié ou une colonne' },
]

function occurrences(texte: string): number {
  return texte.match(PREFIXE_FENETRE_SUR_COLONNES)?.length ?? 0
}

function parFichier(): Map<string, number> {
  const comptes = new Map<string, number>()
  for (const dossier of ['features', 'components']) {
    for (const source of scanSources({ under: dossier })) {
      const n = occurrences(source.text)
      if (n > 0) comptes.set(source.rel, n)
    }
  }
  return comptes
}

describe('garde-rail : les grilles décident sur leur conteneur, pas sur la fenêtre', () => {
  it('seules les grilles internes inscrites gardent un préfixe de fenêtre', () => {
    const attendu = new Map(GRILLES_INTERNES.map((g) => [g.fichier, g.occurrences]))
    const trouve = parFichier()
    const ecarts: string[] = []
    for (const [fichier, n] of trouve) {
      const prevu = attendu.get(fichier) ?? 0
      if (n > prevu) ecarts.push(`${fichier} : ${n} préfixe(s) de fenêtre sur grid-cols-, ${prevu} inscrit(s) — poser la grille sur le conteneur (@grille-…/page:)`)
    }
    for (const [fichier, prevu] of attendu) {
      const n = trouve.get(fichier) ?? 0
      if (n < prevu) ecarts.push(`${fichier} : ${n} trouvé(s), ${prevu} inscrit(s) — retirer ou baisser l'entrée de GRILLES_INTERNES`)
    }
    expect(ecarts, ecarts.join('\n')).toEqual([])
  }, SCAN_TIMEOUT_MS)

  it('chaque entrée porte une date et un motif', () => {
    for (const g of GRILLES_INTERNES) {
      expect(g.depuis, g.fichier).toMatch(/^\d{4}-\d{2}-\d{2}$/)
      expect(g.motif.trim().length, g.fichier).toBeGreaterThan(0)
    }
  })

  it('auto-preuve : le détecteur voit le préfixe de fenêtre, pas la variante de conteneur', () => {
    const n = (code: string): number => occurrences(parseSource('features/x/a.tsx', code).text)
    expect(n('<div className="grid grid-cols-1 xl:grid-cols-3" />')).toBe(1)
    expect(n('<div className="sm:grid-cols-2 lg:grid-cols-[1fr_2fr]" />')).toBe(2)
    expect(n('<div className="2xl:grid-cols-4" />')).toBe(1)
    expect(n('<div className="@grille-xl/page:grid-cols-3" />')).toBe(0)
    expect(n('<div className="@min-[800px]/page:grid-cols-3 grid-cols-2" />')).toBe(0)
  })

  it('auto-preuve : le détecteur voit aussi les écritures qui décidaient encore sur la fenêtre', () => {
    const n = (code: string): number => occurrences(parseSource('features/x/a.tsx', code).text)
    expect(n('<div className="lg:[grid-template-columns:repeat(3,minmax(0,1fr))]" />')).toBe(1)
    expect(n('<div className="max-lg:grid-cols-1" />')).toBe(1)
    expect(n('<div className="min-[1200px]:grid-cols-[1fr_2fr]" />')).toBe(1)
    expect(n('<div className="max-[900px]:[grid-template-columns:1fr]" />')).toBe(1)
    expect(n('<div className="lg:col-span-2" />')).toBe(1)
    expect(n('<div className="md:max-lg:grid-cols-2 xl:col-start-3" />')).toBe(2)
    // Les variantes de conteneur, et les classes qui ne décident pas du nombre de colonnes, restent permises.
    expect(n('<div className="@grille-lg/page:col-span-2 @max-lg/page:grid-cols-1" />')).toBe(0)
    expect(n('<div className="@min-[800px]/page:[grid-template-columns:1fr_2fr]" />')).toBe(0)
    expect(n('<div className="lg:gap-4 xl:flex-row min-[1200px]:p-4" />')).toBe(0)
  })
})
