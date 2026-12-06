/**
 * La surface en iframe et l'adresse de la page de rendu : l'iframe est posé hors écran sans être masqué, il lit l'état que la
 * page publie dans son document, et l'adresse porte les réglages du clip, le xuid cité.
 */
import { afterEach, describe, expect, it } from 'vitest'

import { CLIP_RENDER_ATTRIBUTE, type ClipPageWindow } from '../renderPageContract'
import { task } from '../clips.testutil'
import { clipRenderSearch, clipRenderUrl } from './clipRenderSurface'
import { createIframeSurface } from './iframeSurface'

afterEach(() => {
  document.body.innerHTML = ''
})

function frame(): HTMLIFrameElement {
  const el = document.querySelector('iframe')
  if (!el) throw new Error('aucun iframe')
  return el
}

/** Fait publier à la page de l'iframe ce qu'elle publie : l'attribut, puis le résultat et le fichier. */
function publish(status: string, win: Partial<Pick<ClipPageWindow, '__clipRenderResult' | '__clipRenderBlob'>> = {}) {
  const el = frame()
  const doc = el.contentDocument
  if (!doc) throw new Error('iframe sans document')
  // Une page qui se charge n'a pas encore de racine : celle de la page de rendu apparaît avec son premier état.
  if (!doc.documentElement) doc.appendChild(doc.createElement('html'))
  doc.documentElement.setAttribute(CLIP_RENDER_ATTRIBUTE, status)
  Object.assign(el.contentWindow as ClipPageWindow, win)
}

describe('clipRenderUrl', () => {
  const T = task()

  it('ouvre la page de rejeu du match du joueur suivi, avec les réglages du clip', () => {
    const url = clipRenderUrl(T)
    expect(url.startsWith(`/t/${T.title_slug}/players/${T.player_slug}/matches/${T.match_id}/replay?`)).toBe(true)
    expect(clipRenderSearch(T)).toEqual({
      clip: 'render',
      clipStart: '120000',
      clipEnd: '135000',
      clipFps: '60',
      clipRes: '1080',
      clipRules: 'moment',
      clipPov: '1000000000000001',
      clipActs: '125000,130500',
    })
  })

  it('cite le xuid : un nombre de 16 chiffres perdrait sa précision', () => {
    expect(clipRenderUrl(T)).toContain('clipPov=%221000000000000001%22')
  })

  it('n’écrit pas de liste d’actes vide', () => {
    expect(clipRenderSearch(task({ acts_ms: null }))).not.toHaveProperty('clipActs')
    expect(clipRenderSearch(task({ acts_ms: [] }))).not.toHaveProperty('clipActs')
  })

  it('écrit la nature du moment quand la tâche la porte', () => {
    expect(clipRenderSearch(task({ kind: 'clutch' }))).toHaveProperty('clipKind', 'clutch')
    expect(clipRenderSearch(task({}))).not.toHaveProperty('clipKind')
  })

  it('encode le match et le joueur', () => {
    expect(clipRenderUrl(task({ match_id: 'a/b', player_slug: 'mon joueur' }))).toContain('/players/mon%20joueur/matches/a%2Fb/replay')
  })
})

describe('createIframeSurface', () => {
  it('ouvre la page de rendu dans un iframe hors écran, jamais masqué par display', () => {
    const s = createIframeSurface()
    s.open(task())
    const el = frame()
    expect(el.getAttribute('src')).toBe(clipRenderUrl(task()))
    expect(el.style.left).toBe('-10000px')
    expect(el.style.width).toBe('1280px')
    expect(el.style.display).not.toBe('none')
    expect(el.getAttribute('aria-hidden')).toBe('true')
  })

  it('n’a qu’un iframe à la fois, et le retire à la fermeture', () => {
    const s = createIframeSurface()
    s.open(task())
    s.open(task({ job_id: 'job-2' }))
    expect(document.querySelectorAll('iframe')).toHaveLength(1)
    s.close()
    expect(document.querySelectorAll('iframe')).toHaveLength(0)
    s.close()
  })

  it('lit ce que la page publie : chargement, avancement, fin avec le fichier', () => {
    const s = createIframeSurface()
    expect(s.snapshot()).toEqual({ kind: 'loading' })
    s.open(task())
    expect(s.snapshot()).toEqual({ kind: 'loading' })
    publish('loading')
    expect(s.snapshot()).toEqual({ kind: 'loading' })
    publish('rendering:12/900')
    expect(s.snapshot()).toEqual({ kind: 'rendering', done: 12, total: 900 })
    const blob = new Blob(['mp4'])
    publish('done', { __clipRenderResult: { ok: true }, __clipRenderBlob: blob })
    expect(s.snapshot()).toEqual({ kind: 'done', blob })
  })

  it('rend la raison d’une panne de la page, de préférence celle de son résultat', () => {
    const s = createIframeSurface()
    s.open(task())
    publish('error:video-unsupported')
    expect(s.snapshot()).toEqual({ kind: 'error', reason: 'video-unsupported' })
    publish('error:render-failed', { __clipRenderResult: { ok: false, error: { code: 'scene-error', message: 'x' } } })
    expect(s.snapshot()).toEqual({ kind: 'error', reason: 'scene-error' })
  })

  it('une page finie sans fichier rend `done` sans fichier ; un résultat en échec est une panne', () => {
    const s = createIframeSurface()
    s.open(task())
    publish('done', { __clipRenderResult: { ok: true } })
    expect(s.snapshot()).toEqual({ kind: 'done', blob: null })
    publish('done', { __clipRenderResult: { ok: false } })
    expect(s.snapshot()).toEqual({ kind: 'error', reason: 'render-failed' })
  })
})
