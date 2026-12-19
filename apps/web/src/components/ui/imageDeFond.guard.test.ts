/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : une image de fond cadrée s'affiche par `ImageDeFondCadree` (`components/ui/`), jamais par
 * `bg-cover` ni par un `backgroundImage` qui pointe une image. Le composant garde l'image à sa taille
 * d'origine et remplit les côtés d'une copie floutée ; un `background-size: cover` la réagrandit au-delà de
 * 100 % en étirant l'image.
 *
 * Périmètre : `features/` et `components/`, hors tests et hors du composant lui-même. Sont refusés,
 * quelle que soit l'écriture :
 *  - la classe `bg-cover` (chaîne, gabarit, JSX, avec ou sans variante `sm:`) ;
 *  - une propriété `backgroundImage` / `background-image` / `background` dont la valeur contient
 *    `url(` : littéral, gabarit, concaténation, ou identifiant déclaré dans le même fichier ;
 *  - une affectation `x.style.backgroundImage = ...` de même nature ;
 *  - une classe Tailwind `bg-[url(...)]` et une déclaration CSS en chaîne `background-image: url(...)`.
 *
 * Un dégradé (`linear-gradient(...)`) n'est pas une image : il reste permis.
 */
import { describe, expect, it } from 'vitest'
import ts from 'typescript'
import {
  formatHits,
  isUnder,
  lineOf,
  parseSource,
  SCAN_TIMEOUT_MS,
  scanSources,
  visitAll,
  type ScanHit,
  type ScannedSource,
} from '@/lib/archScan.testutil'

const PERIMETRE = ['features/', 'components/']
const COMPOSANT = 'components/ui/ImageDeFondCadree'

/**
 * Sprites : un fond `url(...)` positionné (feuille de sprites), pas une image de fond cadrée. Le
 * cadrage n'a pas de sens pour eux, la taille d'une cellule de feuille est exacte. Chaque entrée
 * porte la date de son inscription et se retire quand le fichier ne déclare plus de sprite.
 */
const EXCEPTIONS_SPRITES: ReadonlyArray<{ fichier: string; depuis: string; motif: string }> = [
  { fichier: 'components/ui/MedalIcon.tsx', depuis: '2026-12-02', motif: 'cellule d une feuille de sprites de médailles' },
  { fichier: 'features/asset-drawer/AssetCard.tsx', depuis: '2026-12-02', motif: 'cellule d une feuille de sprites d assets' },
]

const CLASSE_BG_COVER = /(?:^|[\s:'"`])bg-cover(?=$|[\s'"`!])/
const CLASSE_BG_URL = /(?:^|[\s:'"`])bg-\[url\(/
const CSS_EN_CHAINE = /background(?:-image)?\s*:[^;]*url\(/

const PROPRIETES_FOND = new Set(['backgroundImage', 'background-image', 'background'])

function nomDePropriete(nom: ts.PropertyName | ts.Expression): string | null {
  if (ts.isIdentifier(nom) || ts.isStringLiteralLike(nom)) return nom.text
  return null
}

/** Identifiants déclarés dans le fichier dont l'initialiseur contient `url(`. */
function identifiantsAvecUrl(source: ScannedSource): Set<string> {
  const noms = new Set<string>()
  visitAll(source, (node) => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer?.getText(source.sf).includes('url(')) {
      noms.add(node.name.text)
    }
  })
  return noms
}

function valeurPointeUneImage(source: ScannedSource, valeur: ts.Expression, avecUrl: ReadonlySet<string>): boolean {
  if (valeur.getText(source.sf).includes('url(')) return true
  return ts.isIdentifier(valeur) && avecUrl.has(valeur.text)
}

function fondsParImage(source: ScannedSource): ScanHit[] {
  const hits: ScanHit[] = []
  const avecUrl = identifiantsAvecUrl(source)
  const noter = (node: ts.Node, detail: string): void => {
    hits.push({ file: source.rel, line: lineOf(source, node), detail })
  }
  visitAll(source, (node) => {
    if (ts.isStringLiteralLike(node) || ts.isTemplateLiteralToken(node) || ts.isJsxText(node)) {
      const texte = node.text
      if (CLASSE_BG_COVER.test(texte)) noter(node, 'classe bg-cover')
      if (CLASSE_BG_URL.test(texte)) noter(node, 'classe bg-[url(...)]')
      if (CSS_EN_CHAINE.test(texte)) noter(node, 'déclaration CSS background avec url(')
    }
    if (ts.isPropertyAssignment(node) || ts.isShorthandPropertyAssignment(node)) {
      const nom = nomDePropriete(node.name)
      if (nom === null || !PROPRIETES_FOND.has(nom)) return
      const valeur = ts.isPropertyAssignment(node) ? node.initializer : node.name
      if (valeurPointeUneImage(source, valeur, avecUrl)) noter(node, `propriété ${nom} avec url(`)
    }
    if (ts.isBinaryExpression(node) && node.operatorToken.kind === ts.SyntaxKind.EqualsToken) {
      const gauche = node.left
      const nom = ts.isPropertyAccessExpression(gauche)
        ? gauche.name.text
        : ts.isElementAccessExpression(gauche) && ts.isStringLiteralLike(gauche.argumentExpression)
          ? gauche.argumentExpression.text
          : null
      if (nom !== null && PROPRIETES_FOND.has(nom) && valeurPointeUneImage(source, node.right, avecUrl)) {
        noter(node, `affectation ${nom} avec url(`)
      }
    }
  })
  return hits
}

const HINT =
  "Afficher l'image par `ImageDeFondCadree` (components/ui/ImageDeFondCadree.tsx) : taille d'origine, côtés floutés. Un sprite de feuille s'inscrit dans EXCEPTIONS_SPRITES avec sa date et son motif."

const dansLePerimetre = (rel: string): boolean => isUnder(rel, PERIMETRE) && !rel.startsWith(COMPOSANT)

describe('garde-rail : les images de fond passent par ImageDeFondCadree', () => {
  const sources = scanSources().filter((s) => dansLePerimetre(s.rel))
  const sprites = new Set(EXCEPTIONS_SPRITES.map((e) => e.fichier))

  it('aucun bg-cover ni backgroundImage url( hors du composant et des sprites inscrits', () => {
    const hits = sources.filter((s) => !sprites.has(s.rel)).flatMap(fondsParImage)
    expect(hits.length, formatHits(hits, HINT)).toBe(0)
  }, SCAN_TIMEOUT_MS)

  it('chaque exception de sprite est datée, motivée, et le fichier déclare encore un fond url(', () => {
    for (const e of EXCEPTIONS_SPRITES) {
      expect(e.depuis, e.fichier).toMatch(/^\d{4}-\d{2}-\d{2}$/)
      expect(e.motif.length, e.fichier).toBeGreaterThan(0)
      const source = sources.find((s) => s.rel === e.fichier)
      expect(source, `${e.fichier} est introuvable`).toBeDefined()
      expect(fondsParImage(source as ScannedSource).length, `${e.fichier} n'a plus de fond url( : retirer l'exception`).toBeGreaterThan(0)
    }
  }, SCAN_TIMEOUT_MS)

  it('auto-preuve : le détecteur voit les écritures du fond, pas un dégradé ni un commentaire', () => {
    const vu = (code: string): number => fondsParImage(parseSource('features/x/a.tsx', code)).length
    expect(vu('const a = <div className="rounded bg-cover bg-center" />')).toBe(1)
    expect(vu("const a = <div className={`p-2 sm:bg-cover ${x}`} />")).toBe(1)
    expect(vu("const a = <div style={{ backgroundImage: `url(${src})` }} />")).toBe(1)
    expect(vu("const a = <div style={{ backgroundImage: \"url('/a.webp')\" }} />")).toBe(1)
    expect(vu("const a = { 'background-image': 'url(' + src + ')' }")).toBe(1)
    expect(vu("const a = { background: 'url(/a.png) center' }")).toBe(1)
    expect(vu("const fond = `url(${src})`\nconst a = <div style={{ backgroundImage: fond }} />")).toBe(1)
    expect(vu("const backgroundImage = `url(${src})`\nconst a = { backgroundImage }")).toBe(1)
    expect(vu("el.style.backgroundImage = `url(${src})`")).toBe(1)
    expect(vu("el.style['backgroundImage'] = 'url(a.png)'")).toBe(1)
    expect(vu('const a = <div className="bg-[url(/a.png)]" />')).toBe(1)
    expect(vu("const a = 'background-image: url(a.png); color: red'")).toBe(1)
    expect(vu("const a = <div style={{ backgroundImage: `linear-gradient(to right, ${a}, ${b})` }} />")).toBe(0)
    expect(vu("const a = <div style={{ maskImage: `url(${src})` }} />")).toBe(0)
    expect(vu("// bg-cover et backgroundImage: url(a.png)\nconst a = 1")).toBe(0)
    expect(vu('const a = <div className="bg-card bg-coverage" />')).toBe(0)
  })

  it('le garde n’est pas fantôme : le périmètre est lu et les sprites y sont vus', () => {
    expect(sources.length).toBeGreaterThan(100)
    const vusSprites = sources.filter((s) => sprites.has(s.rel)).length
    expect(vusSprites).toBe(EXCEPTIONS_SPRITES.length)
  }, SCAN_TIMEOUT_MS)
})
