/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail (CLAUDE.md n° 6) : LE CONTRAT DE LA SCÈNE 3D EST CELUI QUE LIVRE LE PAQUET, JAMAIS UN RACCORD ÉCRIT À LA MAIN.
 *
 * POURQUOI. Deux pannes sont venues de deux raccords de LevelUp : une déclaration de types du paquet écrite à
 * la main (un champ d'encre manquait, le compilateur ne pouvait pas le voir) et une copie de la frontière de la
 * scène qui préparait le document avant de le lui passer (la copie a dérivé de l'original). Le paquet livre
 * maintenant sa déclaration (`scene3d.d.ts`, champ `types`) et prépare lui-même le document brut du serveur
 * (`host.document`, type `ServedReplayDocument`).
 *
 * LES DEUX RÈGLES, sur `apps/web/src` et les `.d.ts` de la racine d'`apps/web` :
 *  1. aucun fichier ne déclare le module du paquet (`declare module '@jgtm/infinite-theater-3d-scene'`, sous-chemins
 *     compris) : une déclaration locale masquerait celle du paquet, et les écarts redeviendraient invisibles ;
 *  2. aucun fichier ne réintroduit une préparation du document pour la scène : ni un module `sceneDocument`,
 *     `sceneBoundary` ou `sceneFullRate`, ni leurs fonctions (`sceneDocumentOf`, `sceneTracks`, `sceneProjectiles`,
 *     `sceneGrenades`, `decodeFullRate`, `decodeFullRateFlight`), ni, dans `scene3d/`, la frontière de la 2D
 *     (`normalizeReplayDocument`) : le document de la scène est le document brut, tel que le serveur le sert.
 *
 * Les mots de règle 2 sont des identifiants (bornés par `\b`) : un commentaire qui les nomme les ferait échouer,
 * il faut le reformuler.
 */
import { readdirSync } from 'node:fs'
import { readFileSync } from '@/lib/srcFs.testutil'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'

import { racineWeb } from '../test/featureFiles'

const PAQUET = '@jgtm/infinite-theater-3d-scene'
const ECHAPPE = PAQUET.replace(/[/.-]/g, '\\$&')
const CE_FICHIER = 'sceneContract.guard.test.ts'
const DOSSIER_SCENE = 'src/features/match-replay/scene3d/'

/** Une déclaration du module du paquet ou d'un de ses sous-chemins. */
const DECLARATION_DU_PAQUET = new RegExp(`\\bdeclare\\s+module\\s*['"]${ECHAPPE}(?:/[^'"]*)?['"]`)

/** Un identifiant ou un module de la préparation du document pour la scène. */
const PREPARATION_DU_DOCUMENT =
  /\b(?:sceneDocumentOf|sceneTracks|sceneProjectiles|sceneGrenades|decodeFullRate|decodeFullRateFlight)\b|\bscene(?:Document|Boundary|FullRate)\b/

/** La frontière de la 2D, interdite dans `scene3d/`. */
const FRONTIERE_DE_LA_2D = /\bnormalizeReplayDocument\b/

function walk(dir: string): string[] {
  const out: string[] = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) out.push(...walk(full))
    else if (/\.(ts|tsx)$/.test(entry.name) && entry.name !== CE_FICHIER) out.push(full)
  }
  return out
}

describe('garde-rail : le contrat de la scène 3D vient du paquet', () => {
  const racine = racineWeb()
  const sources = [
    ...readdirSync(racine).filter((n) => n.endsWith('.d.ts')).map((n) => join(racine, n)),
    ...walk(join(racine, 'src')),
  ].map((f) => ({ chemin: relative(racine, f).replace(/\\/g, '/'), source: readFileSync(f, 'utf8') }))

  it('couvre bien les fichiers de la scène (le garde ne tourne pas à vide)', () => {
    expect(sources.some((f) => f.chemin === `${DOSSIER_SCENE}SceneMount.tsx`)).toBe(true)
  })

  it('aucun fichier ne déclare le module du paquet', () => {
    const fautifs = sources.filter((f) => DECLARATION_DU_PAQUET.test(f.source)).map((f) => f.chemin)
    expect(fautifs, `le paquet livre sa déclaration : supprimer ces déclarations écrites à la main [${fautifs.join(', ')}]`).toEqual([])
  })

  it('aucun fichier ne prépare le document pour la scène', () => {
    const fautifs = sources.filter((f) => PREPARATION_DU_DOCUMENT.test(f.source)).map((f) => f.chemin)
    expect(fautifs, `la scène prépare elle-même le document brut (host.document) : [${fautifs.join(', ')}]`).toEqual([])
  })

  it('scene3d/ n’emploie pas la frontière de la 2D pour la scène', () => {
    const fautifs = sources
      .filter((f) => f.chemin.startsWith(DOSSIER_SCENE) && FRONTIERE_DE_LA_2D.test(f.source))
      .map((f) => f.chemin)
    expect(fautifs, `la scène lit le document brut, pas celui de la frontière de la 2D : [${fautifs.join(', ')}]`).toEqual([])
  })

  it('auto-preuve : les motifs voient les formes interdites, pas les voisines', () => {
    expect(DECLARATION_DU_PAQUET.test(`declare module '${PAQUET}' {`)).toBe(true)
    expect(DECLARATION_DU_PAQUET.test(`declare module "${PAQUET}/scene3d.css"`)).toBe(true)
    expect(DECLARATION_DU_PAQUET.test(`declare module '@autre/paquet'`)).toBe(false)
    expect(DECLARATION_DU_PAQUET.test(`import type { SceneHost } from '${PAQUET}'`)).toBe(false)
    expect(PREPARATION_DU_DOCUMENT.test(`import { sceneDocumentOf } from './sceneDocument'`)).toBe(true)
    expect(PREPARATION_DU_DOCUMENT.test(`const t = decodeFullRate(raw)`)).toBe(true)
    expect(PREPARATION_DU_DOCUMENT.test(`import { sceneActionOf } from './scene3dAction'`)).toBe(false)
    expect(FRONTIERE_DE_LA_2D.test(`import { normalizeReplayDocument } from './replayNormalize'`)).toBe(true)
    expect(FRONTIERE_DE_LA_2D.test(`normalizeMapObjectives(raw)`)).toBe(false)
  })
})
