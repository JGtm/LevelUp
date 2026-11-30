/**
 * Replay3dBand.test.tsx — le bandeau de la vue 3D se ferme par sa croix (`onClose`, qui rend la vue 2D) : sans elle, un
 * match dont la 3D attend (film absent, file) laissait le bandeau sur la toile 2D sans autre sortie que le menu « Vue ».
 */
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { Replay3dBand } from './Replay3dBand'

describe('Replay3dBand', () => {
  it('la croix ferme le bandeau', () => {
    const onClose = vi.fn()
    render(
      <Replay3dBand
        band={{ kind: 'failed', retryable: true, message: 'Film absent de l’archive.' }}
        commands={{ prepare: vi.fn(), cancel: vi.fn(), freeSpace: vi.fn() }}
        locale="fr"
        onClose={onClose}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Revenir à la vue 2D' }))
    expect(onClose).toHaveBeenCalledTimes(1)
  })
})
