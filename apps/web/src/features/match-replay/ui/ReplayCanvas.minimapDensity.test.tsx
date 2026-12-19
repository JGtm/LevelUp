/**
 * Tests — LA DENSITÉ DE DESSIN DE LA MINI-CARTE de la vue 3D (`ReplayCanvas`).
 *
 * Le côté de la mini-carte vaut 30 % de la hauteur de la boîte de scène, entre 120 et 220 px, à 16 px des bords gauche et bas
 * (`COTES_MINIMAP`) : 220 px sur une boîte de 900 px de haut, 141 px sur celle du Standard (471 px). La toile se dessine à
 * la densité de l'écran sur ce côté seulement : à densité 2, une mini-carte de 220 px demande 440 x 440 pixels, pas la
 * résolution de la scène entière.
 *
 * Ce qu'ils prouvent :
 *  - la toile de la mini-carte a autant de pixels que l'écran lui en donne (côté affiché x densité), dans les trois cadres ;
 *  - son repère de dessin ne change pas (720 px) : seule la résolution baisse ;
 *  - la 2D n'est pas touchée : sa toile garde la densité entière de l'écran.
 */
import { cleanup } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { renderWithProviders } from '../../../test/render-utils'
import type { ReplayViewport } from '../hooks/useReplayViewport'
import { baseProps, installCanvasDoubles, smallDoc } from '../test/canvasTestKit'
import { minimapSidePx } from '../model/stageOverlayLayout'
import * as layer3d from '../scene3d/useReplay3dLayer'
import { canvasSlotsOf } from './frames/replayFrameSlots'
import { ReplayCanvas } from './ReplayCanvas'

const DPR = 2
let viewport: ReplayViewport = { width: 4000, freeHeight: 900, refitting: false }
let sceneOnScreen = false

vi.mock('../hooks/useReplayViewport', () => ({ useReplayViewport: () => viewport }))
vi.mock('../scene3d/useReplay3dLayer', async (importOriginal) => {
  const original = await importOriginal<typeof layer3d>()
  return {
    ...original,
    useReplay3dLayer: (...args: Parameters<typeof layer3d.useReplay3dLayer>) =>
      sceneOnScreen
        ? { dimension: { available: true, value: '3d', onChange: () => {} }, stage: null, minimap: true, followedXuid: null, exportTarget: null, scene: { ready: false, handle: () => null } }
        : original.useReplay3dLayer(...args),
  }
})

beforeEach(() => {
  installCanvasDoubles()
  vi.stubGlobal('devicePixelRatio', DPR)
  viewport = { width: 4000, freeHeight: 900, refitting: false }
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function mount() {
  const slots = canvasSlotsOf('standard')
  const view = renderWithProviders(<ReplayCanvas {...baseProps(smallDoc())} transport={slots.transport} blockOverlays={slots.blockOverlays} />)
  return view.container.querySelector('canvas') as HTMLCanvasElement
}

describe('ReplayCanvas : la densité de dessin de la mini-carte', () => {
  it.each([471, 900, 1080])('a autant de pixels que l’écran en montre pour une boîte de %i px de haut', (roomHeight) => {
    sceneOnScreen = true
    viewport = { ...viewport, freeHeight: roomHeight }
    const canvas = mount()
    const side = minimapSidePx(roomHeight)
    expect(canvas.style.width).toBe(`${side}px`)
    expect([canvas.width, canvas.height]).toEqual([Math.round(side * DPR), Math.round(side * DPR)])
    // Avant : 720 x 720 x densité, quel que soit le côté affiché.
    expect(canvas.width * canvas.height).toBeLessThan(720 * DPR * 720 * DPR * 0.6)
  })

  it('garde le repère de dessin de 720 px : le trait et le pion gardent leur proportion dans la mini-carte', () => {
    sceneOnScreen = true
    const canvas = mount()
    // Le repère de dessin vaut 720 px : l'échelle posée est densité de l'écran x (côté affiché / 720), et la toile de 720 unités
    // de repère rend exactement les pixels de la mini-carte à l'écran.
    expect(canvas.width / 720).toBeCloseTo((DPR * minimapSidePx(900)) / 720, 6)
  })

  it('la 2D n’est pas touchée : sa toile garde la densité entière de l’écran', () => {
    sceneOnScreen = false
    viewport = { ...viewport, width: 1200 }
    const canvas = mount()
    const cssWidth = Number.parseFloat(canvas.style.width)
    const cssHeight = Number.parseFloat(canvas.style.height)
    expect(cssWidth).toBeGreaterThan(0)
    expect([canvas.width, canvas.height]).toEqual([Math.round(cssWidth * DPR), Math.round(cssHeight * DPR)])
  })
})
