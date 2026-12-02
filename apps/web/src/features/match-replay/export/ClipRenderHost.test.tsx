/**
 * ClipRenderHost.test.tsx — la page de rendu : la boîte hors cadre, les refus publiés dans le document, le départ et
 * l'annulation du déroulé. Le déroulé lui-même (`runClipRender`) est éprouvé à part.
 */
import { render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { CLIP_RENDER_ATTRIBUTE, readClipOutcome, type ClipRequest } from './clipRenderContract'
import { ClipRenderHost } from './ClipRenderHost'
import { runClipRender } from './clipRenderRun'

vi.mock('./clipRenderRun', () => ({ runClipRender: vi.fn(async () => {}) }))

const REQUEST: ClipRequest = { startMs: 1000, endMs: 9000, fps: 60, pov: null, rules: 'exact', size: { width: 1920, height: 1080 }, actsMs: [] }
const attribute = () => document.documentElement.getAttribute(CLIP_RENDER_ATTRIBUTE)

beforeEach(() => vi.mocked(runClipRender).mockClear())
afterEach(() => {
  document.documentElement.removeAttribute(CLIP_RENDER_ATTRIBUTE)
  delete (window as unknown as Record<string, unknown>).__clipRenderResult
})

describe('ClipRenderHost', () => {
  it('monte la toile dans une boîte hors de l’écran, cachée aux lecteurs d’écran', () => {
    const { getByTestId } = render(<ClipRenderHost parsed={{ ok: true, request: REQUEST }} blocked={null} stage={<p>toile</p>} />)
    const box = getByTestId('clip-render-stage')
    expect(box.textContent).toBe('toile')
    expect(box.getAttribute('aria-hidden')).toBe('true')
    expect(box.style.left).toBe('-10000px')
    expect(box.style.position).toBe('fixed')
  })

  it('lance le déroulé avec la demande, et l’annule au démontage', () => {
    const { unmount } = render(<ClipRenderHost parsed={{ ok: true, request: REQUEST }} blocked={null} stage={null} />)
    expect(runClipRender).toHaveBeenCalledTimes(1)
    const options = vi.mocked(runClipRender).mock.calls[0][0]
    expect(options.request).toBe(REQUEST)
    expect(options.signal.aborted).toBe(false)
    unmount()
    expect(options.signal.aborted).toBe(true)
  })

  it('ne relance pas le déroulé quand la toile arrive', () => {
    const parsed = { ok: true, request: REQUEST } as const
    const { rerender } = render(<ClipRenderHost parsed={parsed} blocked={null} stage={null} />)
    rerender(<ClipRenderHost parsed={parsed} blocked={null} stage={<p>toile</p>} />)
    expect(runClipRender).toHaveBeenCalledTimes(1)
  })

  it('une demande illisible se publie sans rien lancer', () => {
    render(<ClipRenderHost parsed={{ ok: false, reason: 'bad-window' }} blocked={null} stage={null} />)
    expect(attribute()).toBe('error:bad-window')
    expect(readClipOutcome()).toMatchObject({ ok: false, error: { code: 'bad-window' } })
    expect(runClipRender).not.toHaveBeenCalled()
  })

  it('un match sans rejeu arrête le rendu : replay-missing', () => {
    render(<ClipRenderHost parsed={{ ok: true, request: REQUEST }} blocked="empty" stage={null} />)
    expect(attribute()).toBe('error:replay-missing')
    expect(runClipRender).not.toHaveBeenCalled()
  })

  it('un rejeu qui ne se charge pas arrête le rendu : replay-load', () => {
    render(<ClipRenderHost parsed={{ ok: true, request: REQUEST }} blocked="error" stage={null} />)
    expect(attribute()).toBe('error:replay-load')
  })

  it('un rejeu qui se révèle absent après le départ annule le déroulé', () => {
    const parsed = { ok: true, request: REQUEST } as const
    const { rerender } = render(<ClipRenderHost parsed={parsed} blocked={null} stage={null} />)
    const signal = vi.mocked(runClipRender).mock.calls[0][0].signal
    rerender(<ClipRenderHost parsed={parsed} blocked="empty" stage={null} />)
    expect(signal.aborted).toBe(true)
    expect(attribute()).toBe('error:replay-missing')
  })
})
