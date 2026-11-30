/**
 * export3dFrames.test.ts — l'export de la vue 3D : la scène est prise puis rendue, attend la fin de ses chargements
 * (puis rend l'image une seconde fois), est rendue à l'écran sur TOUS les chemins, et une scène absente ne retombe
 * jamais sur la toile 2D.
 */
import type { Replay3DExportSource } from '@jgtm/infinite-theater-3d-scene'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { recordingContext } from '../test/recordingContext'
import { open3dExport, type Scene3dExportTarget } from './export3dFrames'

const PAINT = { family: 'sans-serif', stroke: '#000' }
const DOC = { frameIntervalMs: 50 }

// jsdom n'a pas de contexte 2D : le contexte enregistreur du dépôt en tient lieu.
beforeEach(() => {
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(
    (() => recordingContext().ctx) as unknown as HTMLCanvasElement['getContext'],
  )
})
afterEach(() => vi.restoreAllMocks())

function fakeSource(opts: { pending?: Promise<boolean> | null } = {}) {
  const calls: string[] = []
  const rendered = document.createElement('canvas')
  rendered.width = 8
  rendered.height = 4
  const source: Replay3DExportSource = {
    players: [],
    beginExport: vi.fn(() => void calls.push('begin')),
    exportFrame: vi.fn((frame: number) => {
      calls.push(`frame:${frame}`)
      return rendered
    }),
    exportTags: vi.fn(() => []),
    exportPendingLoads: vi.fn(() => opts.pending ?? null),
    endExport: vi.fn(() => void calls.push('end')),
  }
  return { source, calls }
}

const target = (source: Replay3DExportSource | null): Scene3dExportTarget => ({ source: () => source, camera: 'tp', pov: 'x-a' })

describe('open3dExport', () => {
  it('prend la scène à la taille du fichier, avec la caméra et le joueur de l’écran', async () => {
    const { source } = fakeSource()
    const frames = await open3dExport(target(source), DOC, { width: 1920, height: 1080 }, 40, PAINT)
    expect(frames).not.toBeNull()
    expect(source.beginExport).toHaveBeenCalledWith({ width: 1920, height: 1080, camera: 'tp', pov: 'x-a', frame: 40, frameMs: 50 })
    frames?.end()
  })

  it('scène non chargée : null, rien n’est pris', async () => {
    expect(await open3dExport(target(null), DOC, { width: 8, height: 4 }, 0, PAINT)).toBeNull()
  })

  it('une image rend la scène à cet instant, dans une toile de la taille du fichier', async () => {
    const { source } = fakeSource()
    const frames = await open3dExport(target(source), DOC, { width: 16, height: 9 }, 0, PAINT)
    const out = await frames!.frameAt(12)
    expect(source.exportFrame).toHaveBeenCalledWith(12)
    expect([out.width, out.height]).toEqual([16, 9])
    frames!.end()
  })

  it('un chargement en cours est attendu, puis l’image est rendue une seconde fois', async () => {
    const pending = Promise.resolve(false)
    const { source, calls } = fakeSource({ pending })
    const frames = await open3dExport(target(source), DOC, { width: 8, height: 4 }, 5, PAINT)
    calls.length = 0
    await frames!.frameAt(6)
    expect(calls).toEqual(['frame:6', 'frame:6'])
    frames!.end()
  })

  it('la surimpression est peinte après l’image et les étiquettes', async () => {
    const { source } = fakeSource()
    const frames = await open3dExport(target(source), DOC, { width: 8, height: 4 }, 0, PAINT)
    const paintOver = vi.fn()
    await frames!.frameAt(1, paintOver)
    expect(paintOver).toHaveBeenCalledWith(expect.anything(), 8, 4)
    frames!.end()
  })

  it('la scène est rendue à l’écran une seule fois, même si `end` est appelé deux fois', async () => {
    const { source } = fakeSource()
    const frames = await open3dExport(target(source), DOC, { width: 8, height: 4 }, 0, PAINT)
    frames!.end()
    frames!.end()
    expect(source.endExport).toHaveBeenCalledTimes(1)
  })

  it('un rendu qui échoue au départ rend la scène à l’écran avant de remonter l’erreur', async () => {
    const { source } = fakeSource()
    source.exportFrame = vi.fn(() => {
      throw new Error('rendu impossible')
    })
    await expect(open3dExport(target(source), DOC, { width: 8, height: 4 }, 0, PAINT)).rejects.toThrow('rendu impossible')
    expect(source.endExport).toHaveBeenCalledTimes(1)
  })
})
