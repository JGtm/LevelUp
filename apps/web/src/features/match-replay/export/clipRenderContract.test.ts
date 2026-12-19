/**
 * clipRenderContract.test.ts — ce que la page de rendu lit de son adresse et ce qu'elle publie dans le document,
 * pour le harnais de mesure : tout se vérifie sans navigateur ni scène.
 */
import { afterEach, describe, expect, it } from 'vitest'

import {
  CLIP_RENDER_ATTRIBUTE,
  clipStatusText,
  parseClipRequest,
  publishClipOutcome,
  publishClipStatus,
  readClipOutcome,
  type ClipRenderOutcome,
} from './clipRenderContract'

describe('parseClipRequest', () => {
  it('rend null quand l’adresse ne demande pas de rendu', () => {
    expect(parseClipRequest({})).toBeNull()
    expect(parseClipRequest({ clip: undefined, clipStart: '1000', clipEnd: '9000' })).toBeNull()
  })

  it('lit la fenêtre, la cadence, le joueur et le réglage de durée', () => {
    const r = parseClipRequest({
      clip: 'render',
      clipStart: '120000',
      clipEnd: '135000',
      clipFps: '30',
      clipPov: '1000000000000001',
      clipRules: 'exact',
      clipRes: '720',
    })
    expect(r).toEqual({
      ok: true,
      request: {
        startMs: 120000,
        endMs: 135000,
        fps: 30,
        pov: '1000000000000001',
        rules: 'exact',
        size: { width: 1280, height: 720 },
        actsMs: [],
        kind: null,
      },
    })
  })

  it('prend 60 i/s, 1080p et les règles du moment par défaut', () => {
    const r = parseClipRequest({ clip: 'render', clipStart: '1000', clipEnd: '9000' })
    expect(r).toMatchObject({
      ok: true,
      request: { fps: 60, pov: null, rules: 'moment', size: { width: 1920, height: 1080 } },
    })
  })

  it('lit la liste des actes du moment', () => {
    const r = parseClipRequest({ clip: 'render', clipStart: '1000', clipEnd: '9000', clipActs: '2000, 4500,x,7000' })
    expect(r).toMatchObject({ ok: true, request: { actsMs: [2000, 4500, 7000] } })
  })

  it('lit la nature du moment', () => {
    const r = parseClipRequest({ clip: 'render', clipStart: '1000', clipEnd: '9000', clipKind: 'clutch' })
    expect(r).toMatchObject({ ok: true, request: { kind: 'clutch' } })
  })

  it('refuse une fenêtre absente, illisible ou renversée, en nommant la raison', () => {
    expect(parseClipRequest({ clip: 'render' })).toEqual({ ok: false, reason: 'bad-window' })
    expect(parseClipRequest({ clip: 'render', clipStart: 'a', clipEnd: '9' })).toEqual({ ok: false, reason: 'bad-window' })
    expect(parseClipRequest({ clip: 'render', clipStart: '9000', clipEnd: '9000' })).toEqual({ ok: false, reason: 'bad-window' })
    expect(parseClipRequest({ clip: 'render', clipStart: '9000', clipEnd: '1000' })).toEqual({ ok: false, reason: 'bad-window' })
    expect(parseClipRequest({ clip: 'render', clipStart: '-5', clipEnd: '1000' })).toEqual({ ok: false, reason: 'bad-window' })
  })

  it('refuse une cadence ou une résolution hors du choix', () => {
    expect(parseClipRequest({ clip: 'render', clipStart: '0', clipEnd: '9000', clipFps: '24' })).toEqual({ ok: false, reason: 'bad-fps' })
    expect(parseClipRequest({ clip: 'render', clipStart: '0', clipEnd: '9000', clipRes: '4k' })).toEqual({ ok: false, reason: 'bad-size' })
  })
})

describe('clipStatusText', () => {
  it('écrit les quatre états du document', () => {
    expect(clipStatusText({ kind: 'loading' })).toBe('loading')
    expect(clipStatusText({ kind: 'rendering', done: 12, total: 900 })).toBe('rendering:12/900')
    expect(clipStatusText({ kind: 'done' })).toBe('done')
    expect(clipStatusText({ kind: 'error', reason: 'scene-timeout' })).toBe('error:scene-timeout')
  })
})

describe('publication dans le document', () => {
  afterEach(() => {
    document.documentElement.removeAttribute(CLIP_RENDER_ATTRIBUTE)
    delete (window as unknown as Record<string, unknown>).__clipRenderResult
    delete (window as unknown as Record<string, unknown>).__clipRenderBlob
  })

  it('pose l’état sur la racine du document', () => {
    publishClipStatus({ kind: 'rendering', done: 3, total: 90 })
    expect(document.documentElement.getAttribute('data-clip-render')).toBe('rendering:3/90')
    publishClipStatus({ kind: 'done' })
    expect(document.documentElement.getAttribute('data-clip-render')).toBe('done')
  })

  it('publie le résultat et le fichier pour le harnais', () => {
    const blob = new Blob(['mp4'], { type: 'video/mp4' })
    const outcome: ClipRenderOutcome = { ok: true, url: 'blob:x', bytes: 3 }
    publishClipOutcome(outcome, blob)
    expect(readClipOutcome()).toEqual(outcome)
    expect((window as unknown as { __clipRenderBlob?: Blob }).__clipRenderBlob).toBe(blob)
  })

  it('publie une panne sans fichier', () => {
    publishClipOutcome({ ok: false, error: { code: 'scene-timeout', message: 'délai' } })
    expect(readClipOutcome()?.ok).toBe(false)
    expect((window as unknown as { __clipRenderBlob?: Blob }).__clipRenderBlob).toBeUndefined()
  })
})
