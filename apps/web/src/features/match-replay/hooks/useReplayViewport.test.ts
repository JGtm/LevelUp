/**
 * Tests — useReplayViewport (la place que l'écran laisse au terrain).
 *
 * CE QU'ILS PROTÈGENT, dans l'ordre d'importance :
 *
 * 1. QUE LE TERRAIN GRANDIT. C'était la demande explicite du 2026-09-02 : sur un grand écran,
 *    une carte servie à 480 px gaspille de la résolution qu'on a déjà téléchargée (les fonds
 *    de carte pèsent jusqu'à 1,4 Mio). Aucun plafond de hauteur : l'offre suit la fenêtre, quelle
 *    que soit sa hauteur : un grand écran donne une grande carte. Un test échoue si un plafond
 *    revient.
 *    (L'export, lui, ne suit plus la toile du tout depuis le 2026-09-16 : il sort au format
 *    choisi, cf. `export/exportFormats.test.ts`.)
 * 2. LE PLANCHER, sous lequel on laisse la page défiler plutôt que rendre une carte illisible.
 * 3. LA QUANTIFICATION ET LE DÉLAI, qui ne sont pas du confort : sans eux, un glissement de bord
 *    de fenêtre recuirait les quatre calques statiques à chaque image.
 * 4. LA CONVERGENCE. Ajuster la hauteur change la hauteur du conteneur, donc réveille le
 *    `ResizeObserver` : si la seconde mesure ne retombait pas sur la première, la boucle ne
 *    s'arrêterait jamais.
 * 6. LES ZONES REPLIABLES : le chrome est compté à leur état final, et leur changement remesure sans délai.
 * 5. LES DEUX SOURCES D'ÉVÉNEMENTS. Rétrécir une fenêtre en HAUTEUR seulement ne change pas la
 *    largeur du conteneur : sans l'écoute de `resize`, rien ne se passerait.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'

import { CANVAS_HEIGHT_DEFAULT, CANVAS_HEIGHT_MIN } from './useReplayView'
import { FOLD_ATTR, FOLD_MS, FOLD_OPEN_ATTR } from './useFoldPresence'
import { fitStageBox } from '../model/stageBox'
import {
  fitCanvasHeight,
  foldChromeShift,
  useReplayViewport,
  VIEWPORT_BOTTOM_MARGIN,
  VIEWPORT_HEIGHT_STEP,
  VIEWPORT_SETTLE_MS,
} from './useReplayViewport'

describe('fitCanvasHeight — quantifier, puis borner', () => {
  it('laisse le terrain DÉPASSER l ancienne constante quand l écran le permet, sans plafond', () => {
    expect(fitCanvasHeight(10_000)).toBe(10_000)
    expect(fitCanvasHeight(1_032)).toBe(1_032)
    expect(fitCanvasHeight(1_032)).toBeGreaterThan(720)
  })

  it('ne descend JAMAIS sous le plancher, si petit que soit l écran', () => {
    expect(fitCanvasHeight(0)).toBe(CANVAS_HEIGHT_MIN)
    expect(fitCanvasHeight(-500)).toBe(CANVAS_HEIGHT_MIN)
  })

  it('quantifie par pas, vers le bas', () => {
    const free = 433
    expect(free % VIEWPORT_HEIGHT_STEP).not.toBe(0)
    const got = fitCanvasHeight(free)
    expect(got % VIEWPORT_HEIGHT_STEP).toBe(0)
    expect(got).toBeLessThanOrEqual(free)
    expect(free - got).toBeLessThan(VIEWPORT_HEIGHT_STEP)
  })

  it('une variation plus petite que le pas ne produit aucune valeur nouvelle', () => {
    const base = 432
    for (let d = 0; d < VIEWPORT_HEIGHT_STEP; d += 1) {
      expect(fitCanvasHeight(base + d)).toBe(fitCanvasHeight(base))
    }
  })
})

// ────────────────────────────────────────────────────────────────────────────
// Le hook lui-même, sur un conteneur simulé.
// ────────────────────────────────────────────────────────────────────────────

/** Ce que le conteneur porte en plus du terrain : marges, frise, barre de lecture. */
const CHROME = 200
const WIDTH = 900
const TOP = 150

let painted = CANVAS_HEIGHT_DEFAULT
let host: HTMLDivElement
let canvasEl: HTMLCanvasElement
let observed: (() => void) | null = null

/**
 * Le conteneur reflète la hauteur PEINTE, comme le vrai DOM : quand le terrain rétrécit, le
 * conteneur rétrécit d'autant. Sans cela, la mesure suivante croirait que le chrome a grandi —
 * et le test de convergence ne prouverait rien.
 */
function mountHost() {
  painted = CANVAS_HEIGHT_DEFAULT
  host = document.createElement('div')
  canvasEl = document.createElement('canvas')
  Object.defineProperty(host, 'offsetHeight', {
    configurable: true,
    get: () => CHROME + painted,
  })
  host.getBoundingClientRect = () =>
    ({ top: TOP, left: 0, width: WIDTH, height: CHROME + painted }) as DOMRect
  canvasEl.getBoundingClientRect = () =>
    ({ top: TOP, left: 0, width: WIDTH, height: painted }) as DOMRect
  host.appendChild(canvasEl)
  document.body.appendChild(host)
}

beforeEach(() => {
  vi.useFakeTimers()
  observed = null
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(cb: () => void) {
        observed = cb
      }
      observe() {}
      disconnect() {
        observed = null
      }
    },
  )
  mountHost()
})

afterEach(() => {
  host.remove()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

/** La hauteur offerte par une fenêtre de `fenetre` px de haut, une fois le haut du conteneur, le chrome et la marge basse retirés. */
function offerte(fenetre: number): number {
  return fitCanvasHeight(fenetre - TOP - CHROME - VIEWPORT_BOTTOM_MARGIN)
}

/** Monte le hook et tient la hauteur peinte à jour, comme le ferait le rendu. */
function renderViewport() {
  const ref = { current: host as HTMLElement | null }
  const canvasRef = { current: canvasEl as HTMLCanvasElement | null }
  const view = renderHook(() => useReplayViewport(ref, canvasRef))
  painted = view.result.current.freeHeight
  return view
}

describe('useReplayViewport', () => {
  it('mesure la largeur du conteneur', () => {
    window.innerHeight = 1200
    const { result } = renderViewport()
    expect(result.current.width).toBe(WIDTH)
  })

  // LA DEMANDE DU 2026-09-02, TENUE PAR UN TEST : sur un grand écran, le terrain doit dépasser
  // l'ancienne constante — sinon on gaspille une résolution déjà téléchargée.
  it('sur un grand écran, il offre PLUS que l ancienne hauteur fixe : tout ce que la fenêtre laisse', () => {
    window.innerHeight = 1200
    const { result } = renderViewport()
    expect(result.current.freeHeight).toBeGreaterThan(CANVAS_HEIGHT_DEFAULT)
    expect(result.current.freeHeight).toBe(offerte(1200))
  })

  it('sur une fenêtre de 1 440 px de haut, il dépasse 720 px : aucun plafond ne borne la carte', () => {
    window.innerHeight = 1440
    const { result } = renderViewport()
    expect(result.current.freeHeight).toBe(offerte(1440))
    expect(result.current.freeHeight).toBeGreaterThan(720)
  })

  it('sur un écran contraint, le terrain rétrécit à ce qui reste', () => {
    window.innerHeight = 800
    const { result } = renderViewport()
    const free = 800 - TOP - CHROME - VIEWPORT_BOTTOM_MARGIN
    expect(result.current.freeHeight).toBe(fitCanvasHeight(free))
    expect(result.current.freeHeight).toBeLessThan(CANVAS_HEIGHT_DEFAULT)
    expect(result.current.freeHeight).toBeGreaterThanOrEqual(CANVAS_HEIGHT_MIN)
  })

  it('sur un écran très court, il s arrête au plancher et laisse la page défiler', () => {
    window.innerHeight = 600
    const { result } = renderViewport()
    expect(result.current.freeHeight).toBe(CANVAS_HEIGHT_MIN)
  })

  // LA SOURCE QUE LE ResizeObserver NE COUVRE PAS : la fenêtre rétrécie en hauteur seule.
  it('suit un rétrécissement VERTICAL de la fenêtre, que l observateur ne voit pas', () => {
    window.innerHeight = 1200
    const { result } = renderViewport()
    expect(result.current.freeHeight).toBe(offerte(1200))

    act(() => {
      window.innerHeight = 800
      window.dispatchEvent(new Event('resize'))
      vi.advanceTimersByTime(VIEWPORT_SETTLE_MS)
    })
    painted = result.current.freeHeight
    expect(result.current.freeHeight).toBe(
      fitCanvasHeight(800 - TOP - CHROME - VIEWPORT_BOTTOM_MARGIN),
    )
  })

  it('ne remesure RIEN avant la fin du délai — un glissement ne cuit qu une fois', () => {
    window.innerHeight = 1200
    const { result } = renderViewport()

    act(() => {
      for (let i = 0; i < 10; i += 1) {
        window.innerHeight = 1200 - i * 40
        window.dispatchEvent(new Event('resize'))
        vi.advanceTimersByTime(VIEWPORT_SETTLE_MS - 10)
      }
    })
    expect(result.current.freeHeight).toBe(offerte(1200))

    act(() => {
      vi.advanceTimersByTime(VIEWPORT_SETTLE_MS)
    })
    expect(result.current.freeHeight).toBeLessThan(offerte(1200))
  })

  // LA BOUCLE QUI DOIT S ARRÊTER : ajuster la hauteur change la taille du conteneur, donc
  // réveille l'observateur. La deuxième mesure doit retomber sur la première.
  it('converge — la mesure déclenchée par son propre ajustement ne bouge plus', () => {
    window.innerHeight = 800
    const { result } = renderViewport()
    const settled = result.current.freeHeight
    expect(settled).toBeLessThan(offerte(1200))

    act(() => {
      observed?.()
      vi.advanceTimersByTime(VIEWPORT_SETTLE_MS)
    })
    expect(result.current.freeHeight).toBe(settled)
  })

  it('se débranche au démontage — plus aucune mesure après', () => {
    window.innerHeight = 1200
    const { result, unmount } = renderViewport()
    const before = result.current.freeHeight
    unmount()
    expect(observed).toBeNull()

    act(() => {
      window.innerHeight = 600
      window.dispatchEvent(new Event('resize'))
      vi.advanceTimersByTime(VIEWPORT_SETTLE_MS * 4)
    })
    expect(result.current.freeHeight).toBe(before)
  })
})

/** Une zone repliable dans le conteneur : sa hauteur du moment, celle de son contenu, son état cible. */
function addFold(open: boolean, current: number, natural: number): HTMLElement {
  const fold = document.createElement('div')
  fold.setAttribute(FOLD_ATTR, '')
  fold.setAttribute(FOLD_OPEN_ATTR, String(open))
  const inner = document.createElement('div')
  fold.appendChild(inner)
  Object.defineProperty(fold, 'offsetHeight', { configurable: true, get: () => current })
  Object.defineProperty(inner, 'scrollHeight', { configurable: true, get: () => natural })
  host.appendChild(fold)
  return fold
}

describe('foldChromeShift — le chrome compté à l’état final des zones repliables', () => {
  it('sans zone : aucun écart', () => {
    expect(foldChromeShift(host)).toBe(0)
  })

  it('ouverte et arrivée : aucun écart', () => {
    addFold(true, 100, 100)
    expect(foldChromeShift(host)).toBe(0)
  })

  it('en train de se replier : la hauteur du moment est retirée', () => {
    addFold(false, 60, 100)
    expect(foldChromeShift(host)).toBe(-60)
  })

  it('en train de s’ouvrir : la hauteur du contenu est ajoutée', () => {
    addFold(true, 0, 100)
    expect(foldChromeShift(host)).toBe(100)
  })
})

describe('useReplayViewport — le repli d’une zone', () => {
  it('replier remesure sans délai, compte la zone à zéro et signale le trajet de la boîte', async () => {
    window.innerHeight = 800
    const fold = addFold(true, 100, 100)
    const { result } = renderViewport()
    const before = result.current.freeHeight
    expect(result.current.refitting).toBe(false)

    await act(async () => {
      fold.setAttribute(FOLD_OPEN_ATTR, 'false')
      await Promise.resolve()
    })
    expect(result.current.freeHeight).toBe(fitCanvasHeight(800 - TOP - (CHROME - 100) - VIEWPORT_BOTTOM_MARGIN))
    expect(result.current.freeHeight).toBeGreaterThan(before)
    expect(result.current.refitting).toBe(true)

    act(() => {
      vi.advanceTimersByTime(FOLD_MS + VIEWPORT_SETTLE_MS)
    })
    expect(result.current.refitting).toBe(false)
  })

  it('mouvement réduit demandé : la hauteur suit, aucun trajet n’est signalé', async () => {
    const matchMedia = window.matchMedia
    window.matchMedia = ((q: string) => ({ ...matchMedia(q), matches: true })) as typeof window.matchMedia
    try {
      window.innerHeight = 800
      const fold = addFold(true, 100, 100)
      const { result } = renderViewport()
      const before = result.current.freeHeight
      await act(async () => {
        fold.setAttribute(FOLD_OPEN_ATTR, 'false')
        await Promise.resolve()
      })
      expect(result.current.freeHeight).toBeGreaterThan(before)
      expect(result.current.refitting).toBe(false)
    } finally {
      window.matchMedia = matchMedia
    }
  })
})

// ────────────────────────────────────────────────────────────────────────────
// La vue 3D : la toile devient une mini-carte hors flux, la boîte de la scène fixe la hauteur.
// ────────────────────────────────────────────────────────────────────────────

const MINIMAP_HEIGHT = 120
const STAGE_WIDTH = 2400

/**
 * Un conteneur en vue 3D : le conteneur compte la BOÎTE de la scène (`stageHeight`), et la mini-carte, sortie du flux,
 * garde sa petite hauteur. Retourne de quoi régler la hauteur de la boîte comme le ferait le rendu.
 */
function mount3d() {
  let stageHeight = CANVAS_HEIGHT_DEFAULT
  const stage = document.createElement('div')
  const minimap = document.createElement('canvas')
  Object.defineProperty(host, 'offsetHeight', { configurable: true, get: () => CHROME + stageHeight })
  host.getBoundingClientRect = () => ({ top: TOP, left: 0, width: STAGE_WIDTH, height: CHROME + stageHeight }) as DOMRect
  stage.getBoundingClientRect = () => ({ top: TOP, left: 0, width: STAGE_WIDTH, height: stageHeight }) as DOMRect
  minimap.getBoundingClientRect = () => ({ top: TOP, left: 0, width: 528, height: MINIMAP_HEIGHT }) as DOMRect
  host.append(stage, minimap)
  return { stage, minimap, setStageHeight: (h: number) => { stageHeight = h } }
}

/** Remesure `steps` fois en réglant la boîte sur la place offerte à chaque fois ; rend la hauteur de boîte de chaque pas. */
function settle3d(measured: 'stage' | 'minimap', steps: number): number[] {
  const rig = mount3d()
  const ref = { current: host as HTMLElement | null }
  const measuredRef = { current: (measured === 'stage' ? rig.stage : rig.minimap) as HTMLElement | null }
  const { result } = renderHook(() => useReplayViewport(ref, measuredRef))
  const heights: number[] = []
  for (let i = 0; i < steps; i += 1) {
    rig.setStageHeight(fitStageBox(result.current.width, result.current.freeHeight).height)
    heights.push(rig.stage.getBoundingClientRect().height)
    act(() => {
      observed?.()
      vi.advanceTimersByTime(VIEWPORT_SETTLE_MS)
    })
  }
  return heights
}

describe('useReplayViewport — la vue 3D', () => {
  beforeEach(() => {
    window.innerHeight = 1200
  })

  it('offre une place au-delà de 720 px sur un grand écran : la boîte de la scène grandit avec la fenêtre, sans plafond', () => {
    const rig = mount3d()
    rig.setStageHeight(0)
    const ref = { current: host as HTMLElement | null }
    const { result } = renderHook(() => useReplayViewport(ref, { current: rig.stage }))
    expect(result.current.freeHeight).toBe(fitCanvasHeight(1200 - TOP - CHROME - VIEWPORT_BOTTOM_MARGIN))
    expect(result.current.freeHeight).toBeGreaterThan(720)
  })

  // LE CHROME NE COMPTE PAS LA BOÎTE : mesuré sur la boîte réglée, il retombe sur la même valeur à chaque mesure.
  it('mesuré sur la boîte de la scène : la hauteur se pose et ne bouge plus, d une mesure à l autre', () => {
    const heights = settle3d('stage', 6)
    expect(new Set(heights.slice(1)).size).toBe(1)
    expect(heights[heights.length - 1]).toBe(fitCanvasHeight(1200 - TOP - CHROME - VIEWPORT_BOTTOM_MARGIN))
  })

  // LE TÉMOIN DU DÉFAUT : sur la mini-carte (hors flux), le chrome est surestimé de l'écart des hauteurs, chaque ajustement
  // déplace la mesure suivante, et la boîte rebondit sans se stabiliser.
  it('mesuré sur la mini-carte hors flux : la hauteur rebondit (ce que la boîte mesurée évite)', () => {
    const heights = settle3d('minimap', 6)
    expect(new Set(heights.slice(1)).size).toBeGreaterThan(1)
  })
})
