import { afterEach, describe, expect, it } from 'vitest'

import { isExportActive, reportExportActivity } from './exportActivity'
import { CLIP_RENDER_ATTRIBUTE, clipStatusText, parseClipStatus, type ClipStatus } from './renderPageContract'

describe('exportActivity', () => {
  const releases: (() => void)[] = []
  afterEach(() => {
    releases.splice(0).forEach((r) => r())
  })

  it('dit qu’un export travaille tant qu’une déclaration est tenue', () => {
    expect(isExportActive()).toBe(false)
    releases.push(reportExportActivity(true))
    expect(isExportActive()).toBe(true)
    releases.splice(0).forEach((r) => r())
    expect(isExportActive()).toBe(false)
  })

  it('compte les déclarations simultanées, chacune se libère une fois', () => {
    const a = reportExportActivity(true)
    const b = reportExportActivity(true)
    a()
    a()
    expect(isExportActive()).toBe(true)
    b()
    expect(isExportActive()).toBe(false)
  })

  it('ne déclare rien quand l’export ne travaille pas', () => {
    reportExportActivity(false)()
    expect(isExportActive()).toBe(false)
  })
})

describe('renderPageContract', () => {
  it('relit chaque état que la page publie', () => {
    const states: ClipStatus[] = [
      { kind: 'loading' },
      { kind: 'rendering', done: 12, total: 900 },
      { kind: 'done' },
      { kind: 'error', reason: 'scene-timeout' },
    ]
    for (const s of states) expect(parseClipStatus(clipStatusText(s))).toEqual(s)
  })

  it('ne lit pas ce qu’il ne connaît pas', () => {
    expect(parseClipStatus(null)).toBeNull()
    expect(parseClipStatus('')).toBeNull()
    expect(parseClipStatus('rendering:abc')).toBeNull()
    expect(parseClipStatus('autre')).toBeNull()
    expect(parseClipStatus('error:')).toEqual({ kind: 'error', reason: 'unknown' })
  })

  it('nomme l’attribut du document', () => {
    expect(CLIP_RENDER_ATTRIBUTE).toBe('data-clip-render')
  })
})
