// @vitest-environment node
/**
 * Test du plugin de copie du transcodeur de la scène 3D : un vrai `vite build` (en mémoire) range les deux
 * fichiers du transcodeur à côté du morceau de la scène, tel que le module les cherche.
 */
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'
import { build, type Rollup } from 'vite'
import { describe, expect, it } from 'vitest'

import { SCENE_PACKAGE, TRANSCODER_FILES, scene3dTranscoder } from './vite.scene3d.ts'

const ENTRY = '\0scene-entry'

/** Construit une entrée minimale en mémoire ; `code` est le module d'entrée. */
async function buildEntry(code: string): Promise<Rollup.OutputBundle['x'][]> {
  const result = (await build({
    root: import.meta.dirname,
    configFile: false,
    logLevel: 'silent',
    plugins: [
      { name: 'entree-virtuelle', resolveId: (id) => (id === ENTRY ? ENTRY : null), load: (id) => (id === ENTRY ? code : null) },
      scene3dTranscoder(),
    ],
    build: { write: false, rollupOptions: { input: ENTRY } },
  })) as Rollup.RollupOutput | Rollup.RollupOutput[]
  return (Array.isArray(result) ? result : [result]).flatMap((r) => r.output)
}

describe('scene3dTranscoder', () => {
  const sourceDir = path.join(path.dirname(createRequire(import.meta.url).resolve(`${SCENE_PACKAGE}/package.json`)), 'assets')

  it('range basis_transcoder.js et .wasm sous assets/assets/, octet pour octet, même sans la scène dans le graphe', async () => {
    const sortie = await buildEntry('export const rien = 1')
    for (const name of TRANSCODER_FILES) {
      const asset = sortie.find((o) => o.fileName === `assets/assets/${name}`)
      expect(asset?.type, `${name} absent de la sortie`).toBe('asset')
      const octets = Buffer.from((asset as Rollup.OutputAsset).source)
      expect(octets.equals(readFileSync(path.join(sourceDir, name)))).toBe(true)
    }
  })

  it('le morceau de la scène est dans assets/, donc voisin de assets/assets/ où se trouve le transcodeur', async () => {
    const sortie = await buildEntry(`import(${JSON.stringify(SCENE_PACKAGE)}).then((m) => console.log(m))`)
    const morceauxScene = sortie.filter((o) => o.type === 'chunk' && o.moduleIds.some((id) => id.includes(`/node_modules/${SCENE_PACKAGE}/`)))
    expect(morceauxScene.length).toBeGreaterThan(0)
    for (const morceau of morceauxScene) expect(path.posix.dirname(morceau.fileName)).toBe('assets')
    expect(sortie.some((o) => o.fileName === 'assets/assets/basis_transcoder.wasm')).toBe(true)
  })
})
