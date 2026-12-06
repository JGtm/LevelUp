/**
 * Tests — useReliefView : le fond Relief, ses traits et la coupe par étage d'une vue 2D sans panneau « Vue ».
 *
 * Les fichiers (`useReliefFiles`) et le calculateur (`useReliefRender`) sont remplacés par des doubles : ce qui se
 * teste est la DÉCISION — quels fonds sont proposés, quand l'image des hauteurs est demandée, ce qui est posé à la
 * place du fond de base, et le repli sur le plan, journalisé, sur toute erreur du relief.
 */
import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { quantizeCut, type ReliefFrame, type ReliefRenderRequest } from './relief'
import { fourBlocksScene, reliefData } from './relief/reliefScene.testutil'
import type { ReliefFiles, ReliefFilesSource } from './reliefQueries'
import type { ReliefRender } from './useReliefRender'
import { useReliefView, type ReliefViewOptions } from './useReliefView'

const mocks = vi.hoisted(() => ({ files: vi.fn(), render: vi.fn(), painted: vi.fn() }))
vi.mock('./reliefQueries', () => ({ useReliefFiles: mocks.files }))
vi.mock('./useReliefRender', () => ({ useReliefRender: mocks.render }))
vi.mock('./relief/reliefBackground', () => ({
  ReliefCanvases: class {
    reliefImage = () => 'canvas-relief'
    maskedImage = (_f: unknown, _i: unknown, plan: boolean) => {
      mocks.painted()
      return plan ? 'canvas-masque-plan' : 'canvas-masque-rendu'
    }
  },
}))

const SOURCE: ReliefFilesSource = { dataKey: ['d'], dataPath: '/d', imageKey: ['i'], imagePath: '/i' }
const BASE = 'image-de-base' as unknown as CanvasImageSource
const INK = { base: '#6b7078', outline: '#ffffff', halo: '#000000' }

function frame(over: Partial<ReliefFrame> = {}): ReliefFrame {
  const empty = { points: new Float32Array(0), offsets: new Uint32Array(1) }
  return { width: 40, height: 10, cut: null, image: new Uint8ClampedArray(4), alpha: null, planAlpha: null, lines: { steps: empty, contours: empty, under: empty, treads: empty, walls: empty }, ...over }
}

function files(over: Partial<ReliefFiles> = {}): ReliefFiles {
  return { data: fourBlocksScene().data, blob: new Blob(), loading: false, error: null, ...over }
}

function options(over: Partial<ReliefViewOptions> = {}): ReliefViewOptions {
  return {
    files: SOURCE,
    cut: null,
    onCut: vi.fn(),
    style: 'plan',
    wanted: 'plan',
    planAvailable: true,
    turns: 0,
    ink: INK,
    baseImage: BASE,
    baseIsPlan: true,
    ...over,
  }
}

const lastRequest = (): ReliefRenderRequest | null => mocks.render.mock.calls.at(-1)?.[2] ?? null
const lastNeedImage = (): boolean => mocks.files.mock.calls.at(-1)?.[1]

const FRAMES = new Map<number | null, ReliefFrame>()

/** Le calculateur rend la frame de la coupe demandée (arrondie au quart d'unité) : celle que la vue attend, la même d'un rendu à l'autre (une frame est un état). */
function readyFor(request: ReliefRenderRequest | null): ReliefRender {
  const cut = request?.cut == null ? null : quantizeCut(request.cut)
  if (!FRAMES.has(cut)) FRAMES.set(cut, frame({ cut }))
  return { status: 'ready', info: { width: 40, height: 10, hasMesh: true }, frame: FRAMES.get(cut) as ReliefFrame, error: null }
}

beforeEach(() => {
  mocks.painted.mockReset()
  mocks.files.mockReset().mockReturnValue(files())
  mocks.render.mockReset().mockImplementation((_data, _blob, request) => readyFor(request))
})

afterEach(() => vi.restoreAllMocks())

describe('les fonds proposés', () => {
  it('Plan, Rendu, Relief quand la carte offre un plan et un relief lisible', () => {
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.options).toEqual(['plan', 'rendu', 'relief'])
    expect(result.current.selected).toBe('plan')
  })

  it('une carte sans relief offert (files nul) ne propose que Plan, Rendu, et ne demande aucune image', () => {
    const { result } = renderHook(() => useReliefView(options({ files: null })))
    expect(result.current.options).toEqual(['plan', 'rendu'])
    expect(lastNeedImage()).toBe(false)
    expect(lastRequest()).toBeNull()
  })

  it('le relief voulu est celui qui est retenu quand il est lisible', () => {
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.selected).toBe('relief')
    expect(result.current.surface?.image).toBe('canvas-relief')
    expect(result.current.reliefShown).toBe(true)
  })
})

describe('l’image des hauteurs n’est demandée que quand une commande s’en sert', () => {
  it('fond Plan, pas de traits, pas de coupe : non', () => {
    renderHook(() => useReliefView(options()))
    expect(lastNeedImage()).toBe(false)
  })

  it('fond Relief : oui, avec la base de teinte', () => {
    renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(lastNeedImage()).toBe(true)
    expect(lastRequest()?.base).toBe(INK.base)
  })

  it('fond Relief : les traits sont demandés avec lui, sans aucun interrupteur', () => {
    renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(lastRequest()).toMatchObject({ lines: true })
  })

  it('fond Plan ou Rendu : jamais de traits, donc aucune image demandée', () => {
    renderHook(() => useReliefView(options({ style: 'plan', wanted: 'plan' })))
    expect(lastNeedImage()).toBe(false)
    renderHook(() => useReliefView(options({ style: 'rendu', wanted: 'rendu' })))
    expect(lastNeedImage()).toBe(false)
  })

  it('coupe choisie sur un fond Plan : oui, et les masques sont demandés', () => {
    renderHook(() => useReliefView(options({ cut: 2.2 })))
    expect(lastNeedImage()).toBe(true)
    expect(lastRequest()).toMatchObject({ cut: 2.2, masks: true })
  })
})

describe('ce qui prend la place du fond de base', () => {
  it('sous coupe, le plan est modulé par le masque du plan', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2 })))
    expect(result.current.surface?.image).toBe('canvas-masque-plan')
    expect(result.current.reliefShown).toBe(false)
  })

  it('sous coupe, le rendu est modulé par le masque du rendu', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2, style: 'rendu', wanted: 'rendu', baseIsPlan: false })))
    expect(result.current.surface?.image).toBe('canvas-masque-rendu')
  })

  it('sans coupe, le fond de base reste seul posé', () => {
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.surface).toBeNull()
  })

  it('sous coupe mais le fond de base pas encore décodé : le fond de base reste posé', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2, baseImage: null })))
    expect(result.current.surface).toBeNull()
  })

  it('une nouvelle frame change la surface, même quand le canvas réutilisé est le même', () => {
    const { result, rerender } = renderHook(() => useReliefView(options({ cut: 2.2 })))
    const first = result.current.surface
    mocks.render.mockReturnValue({ status: 'ready', info: null, frame: frame({ cut: 2.25 }), error: null })
    rerender()
    expect(result.current.surface?.image).toBe(first?.image)
    expect(result.current.surface).not.toBe(first)
  })
})

describe('repli sur le plan, journalisé', () => {
  it('une erreur de lecture des fichiers : le plan est retenu, le relief n’est plus proposé, un journal est écrit', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.files.mockReturnValue(files({ data: null, blob: null, error: new Error('version inconnue') }))
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.selected).toBe('plan')
    expect(result.current.options).toEqual(['plan', 'rendu'])
    expect(result.current.surface).toBeNull()
    expect(warn).toHaveBeenCalledWith(expect.stringContaining('[relief-view]'))
    expect(warn.mock.calls[0][0]).toContain('version inconnue')
  })

  it('une panne du calculateur : même repli', () => {
    mocks.render.mockReturnValue({ status: 'failed', info: null, frame: null, error: new Error('worker') } satisfies ReliefRender)
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.selected).toBe('plan')
    expect(result.current.options).not.toContain('relief')
    expect(result.current.surface).toBeNull()
  })

  it('sans image plan non plus, le repli est le rendu', () => {
    mocks.files.mockReturnValue(files({ data: null, blob: null, error: new Error('x') }))
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief', planAvailable: false })))
    expect(result.current.selected).toBe('rendu')
    expect(result.current.options).toEqual([])
  })
})

describe('la commande d’étage', () => {
  it('des étages : les rangs et le maillage pour juger des positions', () => {
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.floor.state.state).toBe('ready')
    expect(result.current.mesh).not.toBeNull()
    expect(result.current.meshPercent).toBe(25)
  })

  it('carte sans maillage : aucune commande d’étage, ni maillage ; le relief reste', () => {
    mocks.files.mockReturnValue(files({ data: reliefData({ width: 4, height: 4, degradations: ['sans-maillage'] }) }))
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.floor.state).toEqual({ state: 'noMesh' })
    expect(result.current.floor.cut).toBeNull()
    expect(result.current.mesh).toBeNull()
    expect(result.current.options).toContain('relief')
  })

  it('les gestes passent par onCut : étage exact, hauteur libre arrondie au quart d’unité, « Tout »', () => {
    const onCut = vi.fn()
    const { result } = renderHook(() => useReliefView(options({ onCut })))
    result.current.floor.selectRank(2.2)
    result.current.floor.setHeight(1.13)
    result.current.floor.selectAll()
    expect(onCut.mock.calls).toEqual([[2.2], [1.25], [null]])
  })

  it('relief pas encore lu : aucune commande', () => {
    mocks.files.mockReturnValue(files({ data: null, blob: null, loading: true }))
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.floor.state).toEqual({ state: 'none' })
  })
})

describe('les traits', () => {
  it('hors du fond Relief : aucun calque de traits', () => {
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.linesLayer).toBeNull()
  })

  it('sur le fond Relief, une fois la frame rendue : le calque porte le calage, le liseré et les encres', () => {
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.linesLayer?.calibration.widthPx).toBe(40)
    expect(result.current.linesLayer?.ink.outline).toBe(INK.outline)
    expect(result.current.linesLayer?.ink.underHalo).toBe(INK.halo)
    expect(result.current.linesLayer?.ink.under).not.toBe(result.current.linesLayer?.ink.wall)
    expect(result.current.linesLayer?.under).toBeDefined()
  })
})

describe('une seule peinture par changement de coupe', () => {
  const staleFrame = (cut: number | null): ReliefRender => ({ status: 'ready', info: null, frame: readyFor({ cut } as ReliefRenderRequest).frame, error: null })

  it('la frame de l’ancienne coupe ne se peint pas : la surface précédente reste posée jusqu’à la bonne', () => {
    let cut: number | null = 2.2
    const { result, rerender } = renderHook(() => useReliefView(options({ cut })))
    const before = result.current.surface
    expect(before?.image).toBe('canvas-masque-plan')
    expect(mocks.painted).toHaveBeenCalledTimes(1)
    // La coupe change ; le calculateur n'a pas encore rendu : la frame en place porte encore l'ancienne coupe.
    cut = 4.4
    mocks.render.mockReturnValue(staleFrame(2.25))
    rerender()
    expect(result.current.surface).toBe(before)
    expect(mocks.painted).toHaveBeenCalledTimes(1)
    // La bonne frame arrive : une peinture, une nouvelle surface.
    mocks.render.mockReturnValue(staleFrame(4.5))
    rerender()
    expect(mocks.painted).toHaveBeenCalledTimes(2)
    expect(result.current.surface).not.toBe(before)
    expect(result.current.surface?.frame.cut).toBe(4.5)
  })

  it('revenir à « Tout » rend le fond de base, sans surface retenue', () => {
    let cut: number | null = 2.2
    const { result, rerender } = renderHook(() => useReliefView(options({ cut })))
    expect(result.current.surface).not.toBeNull()
    cut = null
    mocks.render.mockImplementation((_d, _b, request) => readyFor(request))
    rerender()
    expect(result.current.surface).toBeNull()
  })

  it('un changement de fond avec une coupe garde la surface tant que le nouveau fond de base n’est pas décodé', () => {
    let base: CanvasImageSource | null = BASE
    const { result, rerender } = renderHook(() => useReliefView(options({ cut: 2.2, baseImage: base })))
    const before = result.current.surface
    expect(before).not.toBeNull()
    base = null
    rerender()
    expect(result.current.surface).toBe(before)
  })

  it('une autre carte ne montre jamais la surface retenue de la précédente', () => {
    let source: ReliefFilesSource = SOURCE
    const { result, rerender } = renderHook(() => useReliefView(options({ cut: 2.2, files: source })))
    expect(result.current.surface).not.toBeNull()
    source = { ...SOURCE, dataKey: ['autre'], dataPath: '/autre' }
    mocks.render.mockReturnValue({ status: 'ready', info: null, frame: null, error: null })
    rerender()
    expect(result.current.surface).toBeNull()
  })
})

describe('la surface en retard : `pending`', () => {
  it('rien à préparer sans coupe ni fond Relief : jamais en attente', () => {
    const { result } = renderHook(() => useReliefView(options()))
    expect(result.current.pending).toBe(false)
  })

  it('la bonne frame est là : plus en attente', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2 })))
    expect(result.current.pending).toBe(false)
  })

  it('la coupe change et la frame de l’ancienne coupe est encore en place : en attente, la surface précédente reste posée', () => {
    let cut: number | null = 2.2
    const { result, rerender } = renderHook(() => useReliefView(options({ cut })))
    const avant = result.current.surface
    cut = 4.4
    mocks.render.mockReturnValue({ status: 'ready', info: null, frame: readyFor({ cut: 2.2 } as ReliefRenderRequest).frame, error: null })
    rerender()
    expect(result.current.pending).toBe(true)
    expect(result.current.surface).toBe(avant)
    mocks.render.mockReturnValue({ status: 'ready', info: null, frame: readyFor({ cut: 4.4 } as ReliefRenderRequest).frame, error: null })
    rerender()
    expect(result.current.pending).toBe(false)
  })

  it('le fond de base de la coupe n’est pas encore décodé : en attente, sans surface ni saut', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2, baseImage: null })))
    expect(result.current.pending).toBe(true)
    expect(result.current.surface).toBeNull()
  })

  it('le relief se charge (aucune frame encore) : en attente tant que le fond Relief est voulu', () => {
    mocks.render.mockReturnValue({ status: 'loading', info: null, frame: null, error: null })
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.pending).toBe(true)
  })

  it('un relief illisible n’attend rien : le repli sur le plan est posé, sans attente éternelle', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.render.mockReturnValue({ status: 'failed', info: null, frame: null, error: new Error('worker') })
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.pending).toBe(false)
  })

  it('une carte sans relief offert n’attend rien non plus', () => {
    const { result } = renderHook(() => useReliefView(options({ files: null, cut: 2.2 })))
    expect(result.current.pending).toBe(false)
  })
})

describe('le fond de base perdu : plus d’attente', () => {
  it('une coupe choisie dont le fond de base a échoué : rien n’est attendu, le fond de base reste posé', () => {
    const { result } = renderHook(() => useReliefView(options({ cut: 2.2, baseImage: null, baseFailed: true })))
    expect(result.current.pending).toBe(false)
    expect(result.current.surface).toBeNull()
  })

  it('la surface retenue n’est plus montrée une fois le fond de base perdu : le repli est le fond de base', () => {
    let failed = false
    const { result, rerender } = renderHook(() => useReliefView(options({ cut: 2.2, baseFailed: failed })))
    expect(result.current.surface).not.toBeNull()
    failed = true
    rerender()
    expect(result.current.surface).toBeNull()
    expect(result.current.pending).toBe(false)
  })

  it('le fond Relief n’a pas besoin du fond de base : un échec du fond de base ne l’attend ni ne le retire', () => {
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief', baseImage: null, baseFailed: true })))
    expect(result.current.pending).toBe(false)
    expect(result.current.surface?.image).toBe('canvas-relief')
  })

  it('le relief offert mais illisible se dit : « reliefFailed », sans être une carte sans relief', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.render.mockReturnValue({ status: 'failed', info: null, frame: null, error: new Error('worker') })
    const { result } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    expect(result.current.reliefFailed).toBe(true)
    expect(result.current.pending).toBe(false)
    expect(result.current.options).toEqual(['plan', 'rendu'])
  })

  it('une carte sans relief offert n’est pas un relief en échec', () => {
    const { result } = renderHook(() => useReliefView(options({ files: null })))
    expect(result.current.reliefFailed).toBe(false)
  })

  it('une lecture de fichiers en échec : repli sur le plan, journalisé UNE fois, plus d’attente', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    mocks.files.mockReturnValue(files({ data: null, blob: null, error: new Error('404') }))
    mocks.render.mockReturnValue({ status: 'idle', info: null, frame: null, error: null })
    const { result, rerender } = renderHook(() => useReliefView(options({ style: 'relief', wanted: 'relief' })))
    rerender()
    expect(result.current.pending).toBe(false)
    expect(result.current.reliefFailed).toBe(true)
    expect(warn.mock.calls.filter(([m]) => String(m).includes('[relief-view]'))).toHaveLength(1)
  })
})
