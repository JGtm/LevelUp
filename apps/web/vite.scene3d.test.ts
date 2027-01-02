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

import { SCENE_PACKAGE, TRANSCODER_FILES, scene3dTranscoder, sceneAssetFiles, sceneBundled } from './vite.scene3d.ts'

const ENTRY = '\0scene-entry'
/** Le chargement gardé par le drapeau de build, tel que le fait SceneMount. */
const GARDE = `if (__SCENE3D_BUNDLED__) { import(${JSON.stringify(SCENE_PACKAGE)}).then((m) => console.log(m)) }`

/** Construit une entrée minimale en mémoire ; `code` est le module d'entrée. */
async function buildEntry(code: string, options: { bundled?: boolean } = {}): Promise<Rollup.OutputBundle['x'][]> {
  const result = (await build({
    root: import.meta.dirname,
    configFile: false,
    logLevel: 'silent',
    plugins: [
      { name: 'entree-virtuelle', resolveId: (id) => (id === ENTRY ? ENTRY : null), load: (id) => (id === ENTRY ? code : null) },
      scene3dTranscoder({ bundled: options.bundled ?? true }),
    ],
    define: { __SCENE3D_BUNDLED__: JSON.stringify(options.bundled ?? true) },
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

  it('range aussi chaque worker du paquet sous assets/assets/, là où le module les démarre', async () => {
    const workers = sceneAssetFiles().filter((name) => /Worker3d-[\w-]+\.js$/.test(name))
    expect(workers.length, 'le paquet de la scène ne livre aucun worker').toBeGreaterThan(0)
    const sortie = await buildEntry('export const rien = 1')
    for (const name of workers) expect(sortie.some((o) => o.type === 'asset' && o.fileName === `assets/assets/${name}`), name).toBe(true)
    const module = readFileSync(path.join(sourceDir, '..', 'scene3d.js'), 'utf8')
    for (const name of workers) expect(module, name).toContain(`new URL("assets/${name}", import.meta.url)`)
  })

  it('chaque worker que la scène démarre est un fichier de la sortie, jamais une adresse data:, et ses morceaux sont pris', async () => {
    const workers = sceneAssetFiles().filter((name) => /Worker3d-[\w-]+\.js$/.test(name))
    const sortie = await buildEntry(`import(${JSON.stringify(SCENE_PACKAGE)}).then((m) => console.log(m))`)
    const code = sortie.map((o) => (o.type === 'chunk' ? o.code : '')).join('\n')
    expect(code).not.toContain('data:text/javascript')
    const adresses = [...code.matchAll(/["'`]\/(assets\/[\w-]+Worker3d-[\w-]+\.js)["'`]/g)].map((m) => m[1])
    for (const name of workers) {
      const prefixe = `assets/${name.replace(/\.js$/, '')}-`
      const adresse = adresses.find((a) => a.startsWith(prefixe))
      expect(adresse, `${name} n'est référencé par aucune adresse de la sortie`).toBeDefined()
      expect(sortie.some((o) => o.type === 'asset' && o.fileName === adresse), adresse).toBe(true)
    }
    // Les morceaux posés à la racine du paquet entrent dans la sortie : aucun import relatif ne reste sans fichier.
    for (const chunk of sortie) {
      if (chunk.type !== 'chunk') continue
      for (const imported of [...chunk.imports, ...chunk.dynamicImports]) {
        expect(sortie.some((o) => o.fileName === imported), `${chunk.fileName} importe ${imported}`).toBe(true)
      }
    }
  }, 120_000)

  it('le morceau de la scène est dans assets/, donc voisin de assets/assets/ où se trouve le transcodeur', async () => {
    const sortie = await buildEntry(`import(${JSON.stringify(SCENE_PACKAGE)}).then((m) => console.log(m))`)
    const morceauxScene = sortie.filter((o) => o.type === 'chunk' && o.moduleIds.some((id) => id.includes(`/node_modules/${SCENE_PACKAGE}/`)))
    expect(morceauxScene.length).toBeGreaterThan(0)
    for (const morceau of morceauxScene) expect(path.posix.dirname(morceau.fileName)).toBe('assets')
    expect(sortie.some((o) => o.fileName === 'assets/assets/basis_transcoder.wasm')).toBe(true)
  })

  it('profil hébergé : ni morceau de la scène ni transcodeur quand le code gardé par le drapeau ne part pas', async () => {
    const sortie = await buildEntry(GARDE, { bundled: false })
    expect(sortie.filter((o) => o.type === 'chunk' && o.moduleIds.some((id) => id.includes(SCENE_PACKAGE)))).toEqual([])
    expect(sortie.filter((o) => o.fileName.includes('basis_transcoder'))).toEqual([])
  })

  it('profil bureau : le même code garde le morceau de la scène et le transcodeur', async () => {
    const sortie = await buildEntry(GARDE, { bundled: true })
    expect(sortie.some((o) => o.type === 'chunk' && o.moduleIds.some((id) => id.includes(SCENE_PACKAGE)))).toBe(true)
    expect(sortie.some((o) => o.fileName === 'assets/assets/basis_transcoder.wasm')).toBe(true)
  })

  it('profil hébergé : un import non gardé de la scène fait échouer le build', async () => {
    await expect(buildEntry(`import(${JSON.stringify(SCENE_PACKAGE)}).then((m) => console.log(m))`, { bundled: false })).rejects.toThrow(/hébergé/)
  })
})

describe('sceneBundled', () => {
  it('le build vaut hébergé par défaut et ne garde la scène que pour la cible bureau', () => {
    expect(sceneBundled('build', undefined)).toBe(false)
    expect(sceneBundled('build', 'hosted')).toBe(false)
    expect(sceneBundled('build', 'desktop')).toBe(true)
  })
  it('le serveur de développement et les tests gardent la scène', () => {
    expect(sceneBundled('serve', undefined)).toBe(true)
  })
  it('une cible inconnue est refusée', () => {
    expect(() => sceneBundled('build', 'bureau')).toThrow(/LEVELUP_WEB_TARGET/)
  })
})
