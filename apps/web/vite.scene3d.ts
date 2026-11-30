/**
 * vite.scene3d.ts - la copie du transcodeur Basis de la scène 3D dans le build de LevelUp (L4.4 du plan du rejeu 3D).
 *
 * Le module de la scène (`@jgtm/infinite-theater-3d-scene`) charge ses textures compressées par un transcodeur
 * (`basis_transcoder.js` et `.wasm`) qu'il cherche par `new URL('assets/', import.meta.url)` : un dossier `assets/`
 * à côté du module. Une fois rangé par Vite, le module est un morceau de `<assetsDir>/` : ses voisins sont donc
 * à `<assetsDir>/assets/`, et le build n'y écrit rien de lui-même.
 *
 * Ce plugin y copie les deux fichiers du paquet installé, à chaque build, que la scène soit déjà importée ou non.
 * Si un morceau issu du paquet se range ailleurs que dans `<assetsDir>/`, le build échoue : le transcodeur
 * ne serait plus à côté de lui.
 */
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'

import type { Plugin } from 'vite'

export const SCENE_PACKAGE = '@jgtm/infinite-theater-3d-scene'
export const TRANSCODER_FILES = ['basis_transcoder.js', 'basis_transcoder.wasm'] as const

export function scene3dTranscoder(): Plugin {
  let assetsDir = 'assets'
  return {
    name: 'levelup:scene3d-transcoder',
    apply: 'build',
    configResolved(config) {
      assetsDir = config.build.assetsDir
    },
    generateBundle(_options, bundle) {
      const sourceDir = path.join(path.dirname(createRequire(import.meta.url).resolve(`${SCENE_PACKAGE}/package.json`)), 'assets')
      for (const name of TRANSCODER_FILES) {
        this.emitFile({ type: 'asset', fileName: `${assetsDir}/assets/${name}`, source: readFileSync(path.join(sourceDir, name)) })
      }
      for (const output of Object.values(bundle)) {
        if (output.type !== 'chunk' || !output.moduleIds.some((id) => id.includes(`/node_modules/${SCENE_PACKAGE}/`))) continue
        if (path.posix.dirname(output.fileName) !== assetsDir) {
          this.error(`le morceau ${output.fileName} vient de ${SCENE_PACKAGE} mais n'est pas dans ${assetsDir}/ : son transcodeur ne serait pas à côté de lui`)
        }
      }
    },
  }
}
