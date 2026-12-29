/**
 * vite.scene3d.ts - la copie du transcodeur Basis de la scène 3D dans le build de LevelUp (L4.4 du plan du rejeu 3D).
 *
 * Le module de la scène (`@jgtm/infinite-theater-3d-scene`) charge ses textures compressées par un transcodeur
 * (`basis_transcoder.js` et `.wasm`) qu'il cherche par `new URL('assets/', import.meta.url)` : un dossier `assets/`
 * à côté du module. Une fois rangé par Vite, le module est un morceau de `<assetsDir>/` : ses voisins sont donc
 * à `<assetsDir>/assets/`, et le build n'y écrit rien de lui-même.
 *
 * Ses fils d'exécution (workers : cuisson des corps, lancer de rayons sur les surfaces) se chargent de la même façon,
 * par `new URL('assets/<nom>.js', import.meta.url)`. Sans eux, leur travail tombe sur le fil de la page et la
 * cadence d'affichage chute.
 *
 * Vite relève lui-même ces `new URL` : il range aussi chaque worker en fichier empreint de `<assetsDir>/` et réécrit
 * l'adresse. Sous son seuil d'incorporation, un petit worker deviendrait une adresse `data:` ; le plugin l'interdit
 * pour les fichiers du paquet, pour que tout worker de la scène soit un fichier servi par l'application.
 *
 * Ce plugin y copie tout le dossier `assets/` du paquet installé (transcodeur et workers), à chaque build, que la
 * scène soit déjà importée ou non.
 * Si un morceau issu du paquet se range ailleurs que dans `<assetsDir>/`, le build échoue : le transcodeur
 * ne serait plus à côté de lui.
 *
 * Deux profils de build (`LEVELUP_WEB_TARGET`) : `desktop` embarque la scène et son transcodeur ; `hosted`, le profil
 * par défaut du build, n'embarque ni l'un ni l'autre (le serveur hébergé n'a pas la scène, et ne distribue donc pas son
 * code). Le drapeau `__SCENE3D_BUNDLED__` (`define`) garde l'import dynamique de `SceneMount.tsx` ; un morceau de la
 * scène qui apparaît malgré lui dans un build hébergé fait échouer le build.
 */
import { readdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'

import type { Plugin } from 'vite'

export const SCENE_PACKAGE = '@jgtm/infinite-theater-3d-scene'
export const TRANSCODER_FILES = ['basis_transcoder.js', 'basis_transcoder.wasm'] as const

/** Le dossier `assets/` du paquet installé de la scène. */
export function sceneAssetsDir(): string {
  return path.join(path.dirname(createRequire(import.meta.url).resolve(`${SCENE_PACKAGE}/package.json`)), 'assets')
}

/** Les fichiers du dossier `assets/` du paquet : transcodeur et workers, tous chargés à côté du module. */
export function sceneAssetFiles(dir: string = sceneAssetsDir()): string[] {
  return readdirSync(dir, { withFileTypes: true }).filter((e) => e.isFile()).map((e) => e.name).sort()
}

/**
 * Le serveur de développement sert la scène depuis son paquet, jamais pré-empaquetée : rangée dans le cache des
 * dépendances de Vite, elle chercherait son transcodeur dans ce cache, où il n'existe pas, et aucune texture Basis
 * ne se décoderait (toutes celles des blocs Forge). Le paquet est un module ES autonome : rien à pré-empaqueter.
 */
export const SCENE_OPTIMIZE_DEPS = { exclude: [SCENE_PACKAGE] }

/** Vrai quand le build (ou le serveur de développement, ou les tests) embarque la scène. */
export function sceneBundled(command: 'build' | 'serve', target: string | undefined): boolean {
  if (command !== 'build') return true
  if (target === undefined || target === 'hosted') return false
  if (target === 'desktop') return true
  throw new Error(`LEVELUP_WEB_TARGET vaut "${target}" : "hosted" ou "desktop" attendu`)
}

function isScenePackageChunk(output: { type: string; moduleIds?: string[] }): boolean {
  return output.type === 'chunk' && (output.moduleIds ?? []).some((id) => id.includes(`/node_modules/${SCENE_PACKAGE}/`))
}

export function scene3dTranscoder({ bundled }: { bundled: boolean }): Plugin {
  let assetsDir = 'assets'
  return {
    name: 'levelup:scene3d-transcoder',
    apply: 'build',
    config() {
      // `undefined` laisse le seuil de Vite à tout ce qui ne vient pas du paquet de la scène.
      return { build: { assetsInlineLimit: (file: string) => (file.includes(`/node_modules/${SCENE_PACKAGE}/`) ? false : undefined) } }
    },
    configResolved(config) {
      assetsDir = config.build.assetsDir
    },
    generateBundle(_options, bundle) {
      if (!bundled) {
        for (const output of Object.values(bundle)) {
          if (isScenePackageChunk(output)) this.error(`le morceau ${output.fileName} vient de ${SCENE_PACKAGE} dans un build hébergé : l'import de SceneMount.tsx doit rester derrière __SCENE3D_BUNDLED__`)
        }
        return
      }
      const sourceDir = sceneAssetsDir()
      for (const name of sceneAssetFiles(sourceDir)) {
        this.emitFile({ type: 'asset', fileName: `${assetsDir}/assets/${name}`, source: readFileSync(path.join(sourceDir, name)) })
      }
      for (const output of Object.values(bundle)) {
        if (!isScenePackageChunk(output)) continue
        if (path.posix.dirname(output.fileName) !== assetsDir) {
          this.error(`le morceau ${output.fileName} vient de ${SCENE_PACKAGE} mais n'est pas dans ${assetsDir}/ : son transcodeur et ses workers ne seraient pas à côté de lui`)
        }
      }
    },
  }
}
