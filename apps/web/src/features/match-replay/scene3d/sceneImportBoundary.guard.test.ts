/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail : LE PAQUET WEB DE LA SCÈNE 3D NE S'IMPORTE QUE DANS `SceneMount.tsx` (L4.1, D-29).
 *
 * POURQUOI. La scène pèse plus de 2 Mio (three, React embarqué, transcodeur) : un import statique, ou
 * un second import dynamique, la ferait entrer dans le chargement de la 2D ou la chargerait deux fois,
 * avec deux copies de React. Un seul point d'entrée la charge en différé, avec sa feuille de style.
 *
 * LA RÈGLE : aucun fichier de `src/`, hors `SceneMount.tsx`, n'importe le paquet ni sa feuille de style
 * à l'exécution (`import … from`, `import()`, `require`). Un `import type` est effacé à la compilation et
 * reste permis : il ne charge rien. Les types viennent de la déclaration que livre le paquet
 * (`scene3d.d.ts`) : aucune déclaration écrite à la main (`sceneContract.guard.test.ts`).
 */
import { readdirSync } from 'node:fs'
import { readFileSync } from '@/lib/srcFs.testutil'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'

import { racineWeb } from '../test/featureFiles'

const PAQUET = '@jgtm/infinite-theater-3d-scene'
const POINT_D_ENTREE = 'src/features/match-replay/scene3d/SceneMount.tsx'
/** La seule feuille qui importe celle du paquet, pour la ranger dans sa couche. */
const COUCHE_SCENE = 'src/features/match-replay/scene3d/scene3dLayer.css'
const ECHAPPE = PAQUET.replace(/[/.-]/g, '\\$&')

/** Un import d'exécution du paquet : statique (hors `import type`), dynamique, ou `require`. */
const IMPORT_EXECUTION = new RegExp(
  [
    `(?:^|[\\s;])import\\s+(?!type\\b)[^'"]*?from\\s*['"]${ECHAPPE}`,
    `(?:^|[\\s;])import\\s*['"]${ECHAPPE}`,
    `\\bimport\\(\\s*['"]${ECHAPPE}`,
    `\\brequire\\(\\s*['"]${ECHAPPE}`,
  ].join('|'),
  'm',
)

function walk(dir: string): string[] {
  const out: string[] = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) {
      if (entry.name !== 'node_modules') out.push(...walk(full))
    } else if (/\.(ts|tsx)$/.test(entry.name) && !entry.name.endsWith('sceneImportBoundary.guard.test.ts')) {
      out.push(full)
    }
  }
  return out
}

function walkCss(dir: string): string[] {
  const out: string[] = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) out.push(...walkCss(full))
    else if (entry.name.endsWith('.css')) out.push(full)
  }
  return out
}

describe('garde-rail : un seul point d’entrée pour la scène 3D', () => {
  const racine = racineWeb()
  const fichiers = walk(join(racine, 'src')).map((f) => ({
    chemin: relative(racine, f).replace(/\\/g, '/'),
    source: readFileSync(f, 'utf8'),
  }))

  it('aucun fichier hors SceneMount.tsx n’importe le paquet à l’exécution', () => {
    const fautifs = fichiers.filter((f) => f.chemin !== POINT_D_ENTREE && IMPORT_EXECUTION.test(f.source)).map((f) => f.chemin)
    expect(fautifs, `ces fichiers importent la scène sans passer par SceneMount.tsx : [${fautifs.join(', ')}]`).toEqual([])
  })

  it('SceneMount.tsx le charge par import dynamique, jamais statique', () => {
    const source = fichiers.find((f) => f.chemin === POINT_D_ENTREE)?.source ?? ''
    expect(source).toMatch(new RegExp(`\\bimport\\(\\s*['"]${ECHAPPE}['"]`))
    expect(source).toMatch(/\bimport\(\s*['"]\.\/scene3dLayer\.css['"]/)
    expect(source).not.toMatch(new RegExp(`^import\\s+(?!type\\b)[^'"]*from\\s*['"]${ECHAPPE}`, 'm'))
  })

  // LA FEUILLE DE LA SCÈNE EST UNE SECONDE CONSTRUCTION TAILWIND : chargée hors couche, ses utilitaires passaient après
  // ceux de l'application et l'emportaient sur eux dans toute la page (la colonne du rejeu restait `relative` au lieu de
  // passer `absolute` au seuil de la grille, et grandissait avec le fil). Elle n'entre que par `scene3dLayer.css`, dans
  // la couche `scene3d`, que `globals.css` déclare avant les composants et les utilitaires.
  it('la feuille de la scène entre dans la couche scene3d, placée avant les utilitaires de l’application', () => {
    const feuillesDuPaquet = walkCss(join(racine, 'src'))
      .filter((f) => readFileSync(f, 'utf8').includes(PAQUET))
      .map((f) => relative(racine, f).replace(/\\/g, '/'))
    expect(feuillesDuPaquet).toEqual([COUCHE_SCENE])
    const couche = readFileSync(join(racine, COUCHE_SCENE), 'utf8')
    expect(couche).toMatch(new RegExp(`^@import\\s+['"]${ECHAPPE}/scene3d\\.css['"]\\s+layer\\(scene3d\\);`, 'm'))
    const globals = readFileSync(join(racine, 'src/styles/globals.css'), 'utf8')
    const ordre = /^@layer\s+([a-z0-9-]+(?:\s*,\s*[a-z0-9-]+)*)\s*;/m.exec(globals)?.[1].split(/\s*,\s*/) ?? []
    expect(globals.indexOf(`@layer ${ordre.join(', ')};`)).toBeLessThan(globals.indexOf('@import "tailwindcss"'))
    expect(ordre.indexOf('base')).toBeLessThan(ordre.indexOf('scene3d'))
    expect(ordre.indexOf('scene3d')).toBeLessThan(ordre.indexOf('components'))
    expect(ordre.indexOf('scene3d')).toBeLessThan(ordre.indexOf('utilities'))
    expect(ordre[0]).toBe('properties')
  })

  it('auto-preuve : le motif voit les quatre formes d’import d’exécution, pas un import de type', () => {
    const vu = (code: string): boolean => IMPORT_EXECUTION.test(code)
    expect(vu(`import { mountScene } from '${PAQUET}'`)).toBe(true)
    expect(vu(`import '${PAQUET}/scene3d.css'`)).toBe(true)
    expect(vu(`const m = await import('${PAQUET}')`)).toBe(true)
    expect(vu(`const m = require("${PAQUET}")`)).toBe(true)
    expect(vu(`import type { SceneHost } from '${PAQUET}'`)).toBe(false)
    expect(vu(`import { mountScene } from '@autre/paquet'`)).toBe(false)
  })
})
