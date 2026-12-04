/**
 * useReleaseScene3dOnLeave : la page du rejeu libère la session 3D à son démontage, jamais pendant sa vie (une bascule
 * 2D / 3D démonte la scène, pas la page).
 */
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

const release = vi.hoisted(() => vi.fn())
vi.mock('./SceneMount', () => ({ releaseScene3dSession: release }))

import { useReleaseScene3dOnLeave } from './useReleaseScene3dOnLeave'

/** Une page qui garde la session et montre, ou non, une vue enfant (la scène en 3D, la toile en 2D). */
function Page() {
  useReleaseScene3dOnLeave()
  const [threeD, setThreeD] = useState(true)
  return (
    <>
      <button type="button" onClick={() => setThreeD((v) => !v)}>
        bascule
      </button>
      {threeD ? <div data-testid="scene" /> : <div data-testid="canvas" />}
    </>
  )
}

afterEach(() => {
  cleanup()
  release.mockClear()
})

describe('useReleaseScene3dOnLeave', () => {
  it('ne libère rien pendant la vie de la page, même aux bascules 2D / 3D', () => {
    const { rerender } = render(<Page />)
    const bascule = screen.getByRole('button', { name: 'bascule' })
    fireEvent.click(bascule)
    expect(screen.getByTestId('canvas')).toBeTruthy()
    fireEvent.click(bascule)
    expect(screen.getByTestId('scene')).toBeTruthy()
    rerender(<Page />)
    expect(release).not.toHaveBeenCalled()
  })

  it('libère la session une fois quand on quitte la page', () => {
    const { unmount } = render(<Page />)
    unmount()
    expect(release).toHaveBeenCalledTimes(1)
  })
})
