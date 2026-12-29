/**
 * scene3dStageLogic.test.ts — ce que la vue 3D montre selon l'état de préparation : la scène sur un match prêt, un
 * bandeau pour tout le reste ; la barre de la haute définition.
 */
import { describe, expect, it } from 'vitest'

import { matchInFlight, type Replay3DMatchState, type Replay3DQualityState } from './replay3dQueries'
import { autoplayHeldBy3d, bandOf, highBarOf, percentOf, qualitySegmentOf, stageViewOf, activeCameraOf, cameraAfterPick, cameraAfterTopToggle } from './scene3dStageLogic'

const q = (over: Partial<Replay3DQualityState> = {}): Replay3DQualityState => ({
  state: 'absent', position: 0, progress: 0, waiting_for_game: false, waiting_for_download: false, retryable: false, message: '', ...over,
})
const match = (standard: Partial<Replay3DQualityState>, high: Partial<Replay3DQualityState> = {}): Replay3DMatchState => ({
  standard: q(standard), high: q(high),
})

describe('bandOf', () => {
  it('file : attente de la partie ou rang', () => {
    expect(bandOf(q({ state: 'queued', waiting_for_game: true, position: 3 }))).toEqual({ kind: 'queued', waiting: true, position: 3 })
    const held = q({ state: 'queued', waiting_for_download: true, position: 1, message: 'Téléchargement.' })
    expect(bandOf(held)).toEqual({ kind: 'queued', waiting: false, position: 1, download: 'Téléchargement.' })
    expect(highBarOf(held)).toEqual({ kind: 'queued', position: 1, download: 'Téléchargement.' })
  })

  it('construction : « préparation » à l’étape d’enregistrement ou sous 1 %, sinon le pourcentage', () => {
    expect(bandOf(q({ state: 'building', step: 'registering', progress: 0.5 }))).toMatchObject({ preparing: true })
    expect(bandOf(q({ state: 'building', step: 'building', progress: 0.005 }))).toMatchObject({ preparing: true })
    expect(bandOf(q({ state: 'building', step: 'building', progress: 0.42 }))).toEqual({ kind: 'building', preparing: false, progress: 0.42 })
  })

  it('échec : le texte du serveur et la possibilité de réessayer ; place : son texte', () => {
    expect(bandOf(q({ state: 'failed', retryable: true, message: 'Raté.' }))).toEqual({ kind: 'failed', retryable: true, message: 'Raté.' })
    expect(bandOf(q({ state: 'no_space', message: 'Il manque 3 Go.' }))).toEqual({ kind: 'no_space', message: 'Il manque 3 Go.' })
  })

  it('ancien format, non servi, jamais généré', () => {
    expect(bandOf(q({ state: 'outdated' })).kind).toBe('outdated')
    expect(bandOf(q({ state: 'unavailable' })).kind).toBe('unavailable')
    expect(bandOf(q({ state: 'absent' })).kind).toBe('absent')
  })

  it('scène qui démarre : un bandeau d’attente, relu par la page (jamais « non disponible »)', () => {
    expect(bandOf(q({ state: 'starting' }))).toEqual({ kind: 'starting' })
    expect(matchInFlight(match({ state: 'starting' }, { state: 'starting' }))).toBe(true)
    expect(matchInFlight(match({ state: 'unavailable' }, { state: 'unavailable' }))).toBe(false)
  })
})

describe('stageViewOf', () => {
  it('état en lecture : chargement', () => {
    expect(stageViewOf(undefined, 'loading')).toEqual({ kind: 'band', band: { kind: 'loading' } })
  })

  it('standard prêt, document lu : la scène en qualité standard', () => {
    expect(stageViewOf(match({ state: 'ready' }), 'ready')).toEqual({ kind: 'scene', quality: 'standard' })
  })

  it('haute définition prête : la scène en haute définition', () => {
    expect(stageViewOf(match({ state: 'ready' }, { state: 'ready' }), 'ready')).toEqual({ kind: 'scene', quality: 'high' })
  })

  it('prêt mais document en lecture ou illisible : la scène (montée sans document), puis le bandeau d’erreur', () => {
    expect(stageViewOf(match({ state: 'ready' }), 'loading')).toEqual({ kind: 'scene', quality: 'standard' })
    expect(stageViewOf(match({ state: 'ready' }), 'error')).toEqual({ kind: 'band', band: { kind: 'documentError' } })
  })

  it('standard non prêt : le bandeau de son état, même si la haute définition est en file', () => {
    expect(stageViewOf(match({ state: 'queued', position: 2 }, { state: 'queued' }), 'ready')).toEqual({
      kind: 'band', band: { kind: 'queued', waiting: false, position: 2 },
    })
  })
})

describe('highBarOf', () => {
  it('rien de demandé : l’offre', () => {
    expect(highBarOf(q()).kind).toBe('offer')
  })

  it('en file, en construction, prête', () => {
    expect(highBarOf(q({ state: 'queued', position: 1 }))).toEqual({ kind: 'queued', position: 1 })
    expect(highBarOf(q({ state: 'building', step: 'building', progress: 0.3 }))).toEqual({ kind: 'building', preparing: false, progress: 0.3 })
    expect(highBarOf(q({ state: 'ready' })).kind).toBe('active')
  })

  it('échec et manque de place gardent le texte du serveur', () => {
    expect(highBarOf(q({ state: 'failed', retryable: false, message: 'Non.' }))).toEqual({ kind: 'failed', retryable: false, message: 'Non.' })
    expect(highBarOf(q({ state: 'no_space', message: 'Place.' })).kind).toBe('no_space')
  })
})

describe('percentOf', () => {
  it('arrondit et borne', () => {
    expect(percentOf(0.426)).toBe(43)
    expect(percentOf(-1)).toBe(0)
    expect(percentOf(3)).toBe(100)
  })
})

describe('qualitySegmentOf', () => {
  it('HD prête : affichée par défaut, SD reprend la main sur choix, sans SD si le standard manque', () => {
    expect(qualitySegmentOf({ kind: 'active' }, 'high', true)).toEqual({ shown: 'high', standardOffered: true, mark: 'none', click: 'show' })
    expect(qualitySegmentOf({ kind: 'active' }, 'standard', true).shown).toBe('standard')
    expect(qualitySegmentOf({ kind: 'active' }, 'standard', false)).toMatchObject({ shown: 'high', standardOffered: false })
  })

  it('attente et génération : la scène reste en standard, un clic sur HD annule', () => {
    expect(qualitySegmentOf({ kind: 'queued', position: 2 }, 'high', true)).toMatchObject({ shown: 'standard', mark: 'queued', click: 'cancel' })
    expect(qualitySegmentOf({ kind: 'building', preparing: true, progress: 0 }, 'high', true).mark).toBe('preparing')
    expect(qualitySegmentOf({ kind: 'building', preparing: false, progress: 0.4 }, 'high', true)).toMatchObject({ mark: 'building', click: 'cancel' })
  })

  it('échecs : triangle quand un geste reste (réessayer, libérer la place), croix pour l’échec définitif', () => {
    expect(qualitySegmentOf({ kind: 'failed', retryable: true, message: '' }, 'high', true)).toMatchObject({ mark: 'warning', click: 'prepare' })
    expect(qualitySegmentOf({ kind: 'no_space', message: '' }, 'high', true)).toMatchObject({ mark: 'warning', click: 'detail' })
    expect(qualitySegmentOf({ kind: 'failed', retryable: false, message: '' }, 'high', true)).toMatchObject({ mark: 'failed', click: 'detail' })
  })

  it('rien de demandé : SD affiché, un clic sur HD demande la haute définition', () => {
    expect(qualitySegmentOf({ kind: 'offer' }, 'high', true)).toEqual({ shown: 'standard', standardOffered: true, mark: 'none', click: 'prepare' })
  })
})

describe('caméra et vue de dessus', () => {
  const MODES = ['fp', 'tp', 'free'] as const

  it.each(MODES)('choisir la caméra « %s » depuis la vue de dessus quitte la vue de dessus et revient à la vue 3D avec elle', (picked) => {
    const apres = cameraAfterPick({ mode: 'tp', top: true }, picked)
    expect(apres).toEqual({ mode: picked, top: false })
    expect(activeCameraOf(apres)).toBe(picked)
  })

  it('choisir une caméra hors vue de dessus ne change que la caméra', () => {
    expect(cameraAfterPick({ mode: 'fp', top: false }, 'free')).toEqual({ mode: 'free', top: false })
  })

  it('« Dessus » est un interrupteur : il garde la caméra retenue et la rend en quittant', () => {
    const dessus = cameraAfterTopToggle({ mode: 'free', top: false })
    expect(dessus).toEqual({ mode: 'free', top: true })
    expect(cameraAfterTopToggle(dessus)).toEqual({ mode: 'free', top: false })
  })

  it('aucune caméra n’est active pendant la vue de dessus ; hors vue de dessus, c’est la caméra retenue', () => {
    for (const mode of MODES) {
      expect(activeCameraOf({ mode, top: true })).toBeNull()
      expect(activeCameraOf({ mode, top: false })).toBe(mode)
    }
  })
})

describe('autoplayHeldBy3d', () => {
  const scene = { kind: 'scene', quality: 'standard' } as const
  const base = { prefers3d: true, want3d: true, view: scene, documentArrived: true, load: 'ready' } as const

  it('2D retenue : jamais d attente', () => {
    expect(autoplayHeldBy3d({ ...base, prefers3d: false, want3d: false, load: null })).toBe(false)
  })

  it('l état du match se lit encore : attente', () => {
    expect(autoplayHeldBy3d({ ...base, want3d: false, view: { kind: 'band', band: { kind: 'loading' } }, load: null })).toBe(true)
  })

  it('un bandeau tient la place de la scène demandée sur ce match : attente, la 2D ne se lit pas d elle-même', () => {
    const bands = [
      { kind: 'absent' }, { kind: 'queued', waiting: false, position: 1 }, { kind: 'building', preparing: false, progress: 0.4 },
      { kind: 'outdated' }, { kind: 'starting' }, { kind: 'failed', retryable: true, message: '' }, { kind: 'loadError' },
    ] as const
    for (const band of bands) {
      expect(autoplayHeldBy3d({ ...base, view: { kind: 'band', band }, load: null })).toBe(true)
    }
  })

  it('3D retenue mais non ouverte sur ce match (pas prête, ni lien ni choix) : la lecture part en 2D', () => {
    expect(autoplayHeldBy3d({ ...base, want3d: false, view: { kind: 'band', band: { kind: 'absent' } }, load: null })).toBe(false)
    expect(autoplayHeldBy3d({ ...base, want3d: false, view: { kind: 'band', band: { kind: 'building', preparing: false, progress: 0.4 } }, load: null })).toBe(false)
  })

  it('la 3D ne s ouvre pas sur ce match : pas d attente', () => {
    expect(autoplayHeldBy3d({ ...base, want3d: false })).toBe(false)
  })

  it('scène qui charge, ou document absent : attente ; scène prête ou en échec : la lecture part', () => {
    expect(autoplayHeldBy3d({ ...base, load: null })).toBe(true)
    expect(autoplayHeldBy3d({ ...base, load: 'loading' })).toBe(true)
    expect(autoplayHeldBy3d({ ...base, documentArrived: false })).toBe(true)
    expect(autoplayHeldBy3d(base)).toBe(false)
    expect(autoplayHeldBy3d({ ...base, load: 'error', documentArrived: false })).toBe(false)
  })
})
