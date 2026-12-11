// @vitest-environment node
/**
 * Test du serveur de développement : la scène 3D y trouve son transcodeur Basis.
 *
 * Le module de la scène cherche `assets/basis_transcoder.{js,wasm}` à côté de lui (`new URL('assets/', import.meta.url)`).
 * Pré-empaqueté par Vite, il est servi depuis le cache des dépendances, où ce dossier n'existe pas : la demande
 * reçoit la page de l'application, et aucune texture Basis ne se décode (toutes celles des blocs Forge). Le test
 * démarre le vrai serveur de développement (la configuration du projet), lit l'adresse sous laquelle `SceneMount`
 * importe la scène, et demande le transcodeur à côté de cette adresse.
 */
import { mkdtempSync, rmSync } from 'node:fs'
import type { AddressInfo } from 'node:net'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { createServer, type ViteDevServer } from 'vite'
import { afterAll, beforeAll, describe, expect, it } from 'vitest'

import { SCENE_PACKAGE, TRANSCODER_FILES } from './vite.scene3d.ts'

const SCENE_MOUNT = '/src/features/match-replay/scene3d/SceneMount.tsx'

describe('serveur de développement : transcodeur de la scène 3D', () => {
  let server: ViteDevServer
  let origin = ''
  const cacheDir = mkdtempSync(path.join(tmpdir(), 'levelup-vite-scene3d-'))

  beforeAll(async () => {
    server = await createServer({
      root: import.meta.dirname,
      configFile: path.join(import.meta.dirname, 'vite.config.ts'),
      cacheDir,
      logLevel: 'silent',
      server: { host: '127.0.0.1', port: 0, strictPort: false, proxy: {} },
    })
    await server.listen()
    origin = `http://127.0.0.1:${(server.httpServer?.address() as AddressInfo).port}`
  }, 120_000)

  afterAll(async () => {
    await server?.close()
    rmSync(cacheDir, { recursive: true, force: true })
  })

  /** L'adresse sous laquelle la page importe le module de la scène, lue dans `SceneMount` tel que le serveur le sert. */
  async function sceneModuleUrl(): Promise<URL> {
    const mount = await server.transformRequest(SCENE_MOUNT)
    const scene = [...(mount?.code ?? '').matchAll(/import\(\s*["']([^"']+)["']\s*\)/g)].map((m) => m[1]).find((u) => u.includes('infinite-theater-3d-scene') && !/\.css(\?|$)/.test(u))
    expect(scene, `import de ${SCENE_PACKAGE} introuvable dans SceneMount servi`).toBeDefined()
    return new URL(scene as string, origin)
  }

  it("sert le module de la scène depuis son paquet, pas depuis le cache des dépendances", async () => {
    const url = await sceneModuleUrl()
    expect(url.pathname).toContain(`/node_modules/${SCENE_PACKAGE}/`)
  }, 120_000)

  it("laisse intacte l'adresse relative du transcodeur dans le module servi", async () => {
    const response = await fetch(await sceneModuleUrl())
    expect(response.status).toBe(200)
    expect(await response.text()).toMatch(/new URL\(\s*(?:\/\*[^*]*\*\/\s*)?["'`]assets\/["'`],\s*import\.meta\.url\s*\)/)
  }, 120_000)

  it('sert les deux fichiers du transcodeur à côté du module de la scène', async () => {
    const assets = new URL('assets/', await sceneModuleUrl())
    for (const name of TRANSCODER_FILES) {
      const response = await fetch(new URL(name, assets))
      expect(response.status, name).toBe(200)
      expect(response.headers.get('content-type') ?? '', name).not.toContain('text/html')
      const octets = Buffer.from(await response.arrayBuffer())
      if (name.endsWith('.wasm')) expect(octets.subarray(0, 4).toString('latin1'), `${name} n'est pas un module WebAssembly`).toBe('\0asm')
      else expect(octets.toString('utf8'), `${name} n'est pas le transcodeur`).toContain('BASIS')
    }
  }, 120_000)
})
