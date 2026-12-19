/**
 * Tests — la barre de lecture rapporte à la toile la hauteur qu'elle réserve aux calques du bas (`useBarReserve`).
 */
import { renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'

import { BarReserveContext, useReportBarReserve } from './useBarReserve'

describe('useReportBarReserve', () => {
  it('rapporte sa hauteur au montage, la change quand elle change, et rapporte 0 quand la barre disparaît', () => {
    const report = vi.fn()
    const wrapper = ({ children }: { children: ReactNode }) => <BarReserveContext.Provider value={report}>{children}</BarReserveContext.Provider>
    const { rerender, unmount } = renderHook(({ px }) => useReportBarReserve(px), { wrapper, initialProps: { px: 57 } })
    expect(report).toHaveBeenLastCalledWith(57)
    rerender({ px: 77 })
    expect(report).toHaveBeenLastCalledWith(77)
    unmount()
    expect(report).toHaveBeenLastCalledWith(0)
  })

  it('hors de la toile (aucun destinataire), il ne fait rien et ne casse rien', () => {
    expect(() => renderHook(() => useReportBarReserve(57))).not.toThrow()
  })
})
