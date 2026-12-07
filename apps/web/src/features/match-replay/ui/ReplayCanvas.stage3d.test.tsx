/**
 * Tests — LA BOÎTE ET LES CADRES DE LA TOILE QUAND LA SCÈNE 3D EST À L'ÉCRAN (`ReplayCanvas`).
 *
 * Ce qu'ils prouvent :
 *  - le viewport mesure la BOÎTE dont on règle la hauteur, jamais la toile 2D (devenue mini-carte, sortie du flux) :
 *    mesurée sur la mini-carte, la hauteur oscillait et se faussait ;
 *  - la boîte de la scène est au 16:9 et suit la place offerte, sans le plafond de la 2D (720 px) ;
 *  - la commande de zoom et la probabilité de réapparition sont absentes en 3D, présentes en 2D ;
 *  - la mini-carte est un carré posé dans le coin bas gauche de la boîte de la scène, de la même taille dans les trois
 *    cadres pour une même boîte, dessiné dans un repère carré fixe de 720 px, à la résolution du côté affiché (la 2D garde sa taille et sa densité de dessin) ;
 *  - le fil des éliminations est dans la boîte, au bord gauche et centré en hauteur, et ne recouvre pas la mini-carte.
 */
import { cleanup } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { renderWithProviders } from '../../../test/render-utils'
import { MINIMAP_DRAW_PX } from '../hooks/useReplayView'
import type { ReplayViewport } from '../hooks/useReplayViewport'
import * as forecast from '../layers/useReplayRespawnForecast'
import * as availability from '../settings/filmLayerAvailability'
import { REPLAY_TEXT } from '../i18n/i18n'
import { baseProps, installCanvasDoubles, planFeedViewOf, smallDoc } from '../test/canvasTestKit'
import { makeFrameControl } from '../test/frameControlStub'
import { COTES_FIL_PLAN } from '../model/cotesFilPlan'
import { COTES_BARRE_COMPACTE } from '../model/cotesBarreCompacte'
import { COTES_MINIMAP, minimapSidePx } from '../model/stageOverlayLayout'
import { canvasWidthOf } from '../model/planLayout'
import type { ReplayFrame } from '../model/replayFrame'
import { fitStageBox } from '../model/stageBox'
import * as layer3d from '../scene3d/useReplay3dLayer'
import { canvasSlotsOf } from './frames/replayFrameSlots'
import { ReplayCanvas } from './ReplayCanvas'

const viewportCalls: { boxRef: { current: HTMLElement | null } }[] = []
let viewport: ReplayViewport = { width: 1600, freeHeight: 900, refitting: false }
let sceneOnScreen = false
const forecastEnabled: boolean[] = []
const forecastInsets: (number | undefined)[] = []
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
        ? { dimension: { available: true, value: '3d', onChange: () => {} }, stage: null, minimap: true, followedXuid: null, exportTarget: null, scene: { ready: false, handle: () => null } }
        : original.useReplay3dLayer(...args),
  }
})

vi.mock('../layers/useReplayRespawnForecast', async (importOriginal) => {
  const original = await importOriginal<typeof forecast>()
  return {
    ...original,
    useReplayRespawnForecast: (o: Parameters<typeof forecast.useReplayRespawnForecast>[0]) => {
      forecastEnabled.push(o.enabled)
      forecastInsets.push(o.bottomInsetPx)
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
  forecastInsets.length = 0
  viewport = { width: 1600, freeHeight: 900, refitting: false }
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

type SlotsFrame = Parameters<typeof canvasSlotsOf>[0]

/** Monte la toile dans le cadre donné (barre de lecture comprise : posée sur le plan au Cinéma), fil des éliminations posé sur le plan quand le cadre le porte. */
function mountFrame(frame: SlotsFrame) {
  const doc = smallDoc()
  const slots = canvasSlotsOf(frame, frame === 'cinema' ? planFeedViewOf(doc) : null)
  const view = renderWithProviders(
    <ReplayCanvas {...baseProps(doc)} frameControl={makeFrameControl(frame)} transport={slots.transport} blockOverlays={slots.blockOverlays} stageOverlays={slots.stageOverlays} planFeed={slots.planFeed} />,
  )
  const canvas = view.container.querySelector('canvas') as HTMLCanvasElement
  return { view, canvas, box: canvas.parentElement as HTMLElement }
}

/**
 * La boîte de la scène pour le viewport courant : la colonne mesurée moins les marges de la zone du plan (`canvasWidthOf`),
 * au 16:9 (`fitStageBox`). La toile 2D et la boîte 3D se posent toutes deux dans cette zone.
 */
const stageOf = (frame: ReplayFrame = 'standard') => fitStageBox(canvasWidthOf(viewport.width, frame), viewport.freeHeight)

/** La hauteur que la barre d une ligne réserve en surimpression : sa forme pleine et le liseré du cadre (jsdom mesure une ligne). */
const BARRE_CINEMA_PX = COTES_BARRE_COMPACTE.barreHauteurPx + 1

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

  it('la boîte est au 16:9 de la place offerte, au-delà de 720 px, sans plafond', () => {
    const { box } = mount()
    const stage = stageOf()
    expect(stage.width).toBeGreaterThan(720)
    expect(box.style.width).toBe(`${stage.width}px`)
    expect(box.style.height).toBe(`${stage.height}px`)
    expect(Math.abs(stage.width / stage.height - 16 / 9)).toBeLessThan(0.01)
  })

  it('une fenêtre plus large mais pas plus haute ne change pas la hauteur : l’image reste au 16:9', () => {
    viewport = { ...viewport, width: 2400, freeHeight: 800 }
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

describe('ReplayCanvas : la mini-carte de la scène 3D', () => {
  beforeEach(() => {
    sceneOnScreen = true
  })

  it('est un carré du côté de la règle, à la marge fixe du coin bas gauche de la boîte de la scène', () => {
    const { canvas, box } = mount()
    const side = minimapSidePx(stageOf().height)
    expect(canvas.parentElement).toBe(box)
    expect(canvas.style.width).toBe(`${side}px`)
    expect(canvas.style.height).toBe(`${side}px`)
    expect(canvas.style.left).toBe(`${COTES_MINIMAP.margePx}px`)
    expect(canvas.style.bottom).toBe(`${COTES_MINIMAP.margePx}px`)
  })

  it('se dessine dans un carré, à la résolution du côté affiché (densité de l’écran = 1 ici), pas à la forme du conteneur', () => {
    // Le repère de dessin reste le carré de 720 px (`MINIMAP_DRAW_PX`) ; seule la résolution suit l'affichage (voir
    // `ReplayCanvas.minimapDensity.test.tsx`).
    expect(MINIMAP_DRAW_PX).toBe(720)
    for (const roomHeight of [450, 900]) {
      viewport = { ...viewport, width: 4000, freeHeight: roomHeight }
      const { canvas } = mount()
      expect([canvas.width, canvas.height]).toEqual([minimapSidePx(roomHeight), minimapSidePx(roomHeight)])
      expect(canvas.style.width).toBe(`${minimapSidePx(roomHeight)}px`)
      cleanup()
    }
  })

  it('a la même forme et le même côté dans le Standard et le Cinéma pour une même boîte', () => {
    const standard = mountFrame('standard').canvas
    const forme = (c: HTMLCanvasElement) => [c.style.width, c.style.height, c.style.left, c.width, c.height]
    const dansStandard = forme(standard)
    cleanup()
    expect(forme(mountFrame('cinema').canvas)).toEqual(dansStandard)
  })

  it('Standard : la marge basse est la marge fixe, la barre est sous la scène', () => {
    expect(mountFrame('standard').canvas.style.bottom).toBe(`${COTES_MINIMAP.margePx}px`)
  })

  it('Cinéma : la barre de lecture est posée sur le bas de la scène, la mini-carte est relevée de sa hauteur et son bas reste visible', () => {
    const { canvas, view } = mountFrame('cinema')
    const barre = BARRE_CINEMA_PX
    expect(view.container.querySelector('[data-replay-bar-slot="overlay"]')).not.toBeNull()
    expect(canvas.style.bottom).toBe(`${COTES_MINIMAP.margePx + barre}px`)
    expect(canvas.style.width).toBe(`${minimapSidePx(stageOf('cinema').height)}px`)
  })

  it('suit la hauteur de la boîte : 30 % de sa hauteur, entre le plancher de 120 px et le plafond de 220 px', () => {
    for (const [roomHeight, side] of [[340, 120], [450, 135], [720, 216], [900, 220], [1400, 220]] as const) {
      viewport = { ...viewport, width: 4000, freeHeight: roomHeight }
      const { canvas } = mount()
      expect(canvas.style.width).toBe(`${side}px`)
      cleanup()
    }
  })

  it('le fil des éliminations est dans la boîte, au bord gauche, centré en hauteur', () => {
    const { box, view } = mountFrame('cinema')
    const fil = view.container.querySelector<HTMLElement>('[data-replay-plan-feed]')
    expect(fil).not.toBeNull()
    expect(fil?.parentElement).toBe(box)
    expect(fil?.style.left).toBe(`${COTES_FIL_PLAN.margeGauchePx}px`)
    expect(fil?.style.top).toBe('calc(50% + 0px)')
    expect(fil?.style.transform).toBe('translateY(-50%)')
  })

  it('le fil monte quand la boîte est trop basse pour qu il tienne centré au-dessus de la mini-carte', () => {
    viewport = { ...viewport, width: 4000, freeHeight: 450 }
    const { view } = mountFrame('cinema')
    expect(view.container.querySelector<HTMLElement>('[data-replay-plan-feed]')?.style.top).toMatch(/^calc\(50% - \d+px\)$/)
  })
})

describe('ReplayCanvas : la 2D', () => {
  it('la taille de dessin de la toile ne change pas : le conteneur, pas un carré', () => {
    const { canvas } = mount()
    expect(canvas.style.left).toBe('')
    expect(canvas.width).toBe(canvasWidthOf(viewport.width, 'standard'))
    expect(canvas.height).toBeGreaterThan(0)
    expect(canvas.width).not.toBe(canvas.height)
  })

  it('le fil des éliminations est dans la boîte, au bord gauche et centré, sans décalage', () => {
    const { box, view } = mountFrame('cinema')
    const fil = view.container.querySelector<HTMLElement>('[data-replay-plan-feed]')
    expect(fil?.parentElement).toBe(box)
    expect(fil?.style.top).toBe('calc(50% + 0px)')
    expect(fil?.style.left).toBe(`${COTES_FIL_PLAN.margeGauchePx}px`)
  })

  it('le viewport mesure la boîte, qui garde la hauteur de la toile (aucune hauteur imposée)', () => {
    const { canvas, box } = mount()
    expect(viewportCalls[viewportCalls.length - 1].boxRef.current).toBe(box)
    expect(box.style.height).toBe('')
    expect(canvas.className).toBe('block')
  })

  it('Cinéma : la légende de la probabilité est relevée de la hauteur de la barre posée sur le bas de la toile', () => {
    mountFrame('cinema')
    expect(forecastInsets[forecastInsets.length - 1]).toBe(BARRE_CINEMA_PX)
  })

  it('Standard : la légende garde le bas de la toile, la barre est sous la scène', () => {
    mountFrame('standard')
    expect(forecastInsets.every((inset) => !inset)).toBe(true)
  })

  it('garde la commande de zoom et la probabilité de réapparition', () => {
    const { view } = mount()
    expect(zoomGroup(view.container)).not.toBeNull()
    expect(forecastEnabled.some((on) => on === true)).toBe(true)
    expect(forecastOffered.some((offered) => offered)).toBe(true)
  })
})
