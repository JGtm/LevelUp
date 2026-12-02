/**
 * captureBusy — un export qui travaille se déclare au moteur de rendu des clips, et se libère à la fin ou au démontage :
 * aucun clip ne se rend en parallèle d'un export.
 */
import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { isExportActive } from '@/features/_shared/clips/exportActivity'

import { isCaptureBusy, useReportCaptureBusy } from './captureBusy'
import type { ReplayCapture } from './useReplayCapture'

/** Une capture dont l'export est dans la phase donnée ; `null` : le navigateur ne sait pas encoder. */
function capture(phase: 'idle' | 'prepare' | 'encode' | null): Pick<ReplayCapture, 'videoExport'> {
  return { videoExport: phase === null ? null : ({ state: { phase } } as unknown as ReplayCapture['videoExport']) }
}

describe('isCaptureBusy', () => {
  it('travaille pendant la préparation et l’encodage, pas autrement', () => {
    expect(isCaptureBusy(capture('prepare'))).toBe(true)
    expect(isCaptureBusy(capture('encode'))).toBe(true)
    expect(isCaptureBusy(capture('idle'))).toBe(false)
    expect(isCaptureBusy(capture(null))).toBe(false)
  })
})

describe('useReportCaptureBusy', () => {
  it('déclare l’export tant qu’il travaille, et le libère quand il finit', () => {
    const { rerender } = renderHook(({ c }) => useReportCaptureBusy(c), { initialProps: { c: capture('idle') } })
    expect(isExportActive()).toBe(false)
    rerender({ c: capture('encode') })
    expect(isExportActive()).toBe(true)
    rerender({ c: capture('idle') })
    expect(isExportActive()).toBe(false)
  })

  it('libère l’export au démontage de la page', () => {
    const { unmount } = renderHook(() => useReportCaptureBusy(capture('prepare')))
    expect(isExportActive()).toBe(true)
    unmount()
    expect(isExportActive()).toBe(false)
  })
})
