/**
 * Tests — LA BOÎTE ET LES CADRES DE LA TOILE QUAND LA SCÈNE 3D EST À L'ÉCRAN (`ReplayCanvas`).
 *
 * Ce qu'ils prouvent :
 *  - le viewport mesure la BOÎTE dont on règle la hauteur, jamais la toile 2D (devenue mini-carte, sortie du flux) :
 *    mesurée sur la mini-carte, la hauteur oscillait et se faussait ;
 *  - la boîte de la scène est au 16:9 et suit la place offerte, sans le plafond de la 2D (720 px) ;
 *  - la commande de zoom et la probabilité de réapparition sont absentes en 3D, présentes en 2D.
 */
import { cleanup } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { renderWithProviders } from '../../../test/render-utils'
import type { ReplayViewport } from '../hooks/useReplayViewport'
import * as forecast from '../layers/useReplayRespawnForecast'
import * as availability from '../settings/filmLayerAvailability'
import { REPLAY_TEXT } from '../i18n/i18n'
import { baseProps, installCanvasDoubles, smallDoc } from '../test/canvasTestKit'
import * as layer3d from '../scene3d/useReplay3dLayer'
import { canvasSlotsOf } from './frames/replayFrameSlots'
import { ReplayCanvas } from './ReplayCanvas'

const viewportCalls: { boxRef: { current: HTMLElement | null } }[] = []
let viewport: ReplayViewport = { width: 1600, freeHeight: 720, roomHeight: 900, refitting: false }
let sceneOnScreen = false
const forecastEnabled: boolean[] = []
const forecastOffered: boolean[] = []

vi.mock('../hooks/useReplayViewport', () => ({
  useReplayViewport: (_container: unknown, boxRef: { current: HTMLElement | null }) => {
    viewportCalls.push({ boxRef })
    return viewport
  },
}))

vi.mock('../scene3d/useReplay3dLayer', async (importOriginal) => {
  const original = await importOriginal<typeof layer3d>()
  return {
    ...original,
    useReplay3dLayer: (...args: Parameters<typeof layer3d.useReplay3dLayer>) =>
      sceneOnScreen
        ? { dimension: { available: true, value: '3d', onChange: () => {} }, stage: null, minimap: true, followedXuid: null, exportTarget: null }
        : original.useReplay3dLayer(...args),
  }
})

vi.mock('../layers/useReplayRespawnForecast', async (importOriginal) => {
  const original = await importOriginal<typeof forecast>()
  return {
    ...original,
    useReplayRespawnForecast: (o: Parameters<typeof forecast.useReplayRespawnForecast>[0]) => {
      forecastEnabled.push(o.enabled)
      // La réponse est servie : le calque a de quoi se proposer, c'est la vue qui décide de l'offrir.
      return { ...original.useReplayRespawnForecast(o), available: true }
    },
  }
})

vi.mock('../settings/filmLayerAvailability', async (importOriginal) => {
  const original = await importOriginal<typeof availability>()
  return {
    ...original,
    filmLayerAvailability: (s: Parameters<typeof availability.filmLayerAvailability>[0]) => {
      const out = original.filmLayerAvailability(s)
      forecastOffered.push(out.respawnForecast || out.respawnForecastRefusal !== null)
      return out
    },
  }
})

beforeEach(() => {
  installCanvasDoubles()
  forecastOffered.length = 0
  viewportCalls.length = 0
  forecastEnabled.length = 0
  viewport = { width: 1600, freeHeight: 720, roomHeight: 900, refitting: false }
  sceneOnScreen = false
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function mount() {
  const props = baseProps(smallDoc())
  const slots = canvasSlotsOf('standard')
  const view = renderWithProviders(<ReplayCanvas {...props} transport={slots.transport} blockOverlays={slots.blockOverlays} />)
  const canvas = view.container.querySelector('canvas') as HTMLCanvasElement
  return { view, canvas, box: canvas.parentElement as HTMLElement }
}

const zoomGroup = (root: HTMLElement) => root.querySelector(`[role="group"][aria-label="${REPLAY_TEXT.fr.zoomGroup}"]`)

describe('ReplayCanvas : la scène 3D à l’écran', () => {
  beforeEach(() => {
    sceneOnScreen = true
  })

  it('le viewport mesure la boîte réglée, pas la mini-carte sortie du flux', () => {
    const { canvas, box } = mount()
    const measured = viewportCalls[viewportCalls.length - 1].boxRef.current
    expect(measured).toBe(box)
    expect(measured).not.toBe(canvas)
  })

  it('la boîte est au 16:9 de la place offerte, au-delà du plafond de la 2D', () => {
    const { box } = mount()
    expect(box.style.width).toBe('1600px')
    expect(box.style.height).toBe('900px')
    expect(viewport.freeHeight).toBeLessThan(900)
  })

  it('une fenêtre plus large mais pas plus haute ne change pas la hauteur : l’image reste au 16:9', () => {
    viewport = { ...viewport, width: 2400, roomHeight: 800 }
    const { box } = mount()
    expect(box.style.height).toBe('800px')
    expect(box.style.width).toBe('1422px')
  })

  it('la mini-carte reste hors flux et la commande de zoom est absente', () => {
    const { canvas, view } = mount()
    expect(canvas.className).toContain('absolute')
    expect(zoomGroup(view.container)).toBeNull()
  })

  it('l’interrupteur de la probabilité de réapparition et son motif de refus ne sont pas proposés', () => {
    mount()
    expect(forecastOffered.length).toBeGreaterThan(0)
    expect(forecastOffered.every((offered) => offered === false)).toBe(true)
  })

  it('la probabilité de réapparition est éteinte', () => {
    mount()
    expect(forecastEnabled.length).toBeGreaterThan(0)
    expect(forecastEnabled.every((on) => on === false)).toBe(true)
  })
})

describe('ReplayCanvas : la 2D', () => {
  it('le viewport mesure la boîte, qui garde la hauteur de la toile (aucune hauteur imposée)', () => {
    const { canvas, box } = mount()
    expect(viewportCalls[viewportCalls.length - 1].boxRef.current).toBe(box)
    expect(box.style.height).toBe('')
    expect(canvas.className).toBe('block')
  })

  it('garde la commande de zoom et la probabilité de réapparition', () => {
    const { view } = mount()
    expect(zoomGroup(view.container)).not.toBeNull()
    expect(forecastEnabled.some((on) => on === true)).toBe(true)
    expect(forecastOffered.some((offered) => offered)).toBe(true)
  })
})
