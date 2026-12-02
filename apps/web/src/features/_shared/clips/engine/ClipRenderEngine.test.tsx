/**
 * Le montage du moteur : seulement quand l'instance rend des clips, et jamais dans un cadre (la page de rendu est une page de
 * l'application, qui monte sa propre coquille).
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { render } from '@testing-library/react'

const useEngine = vi.hoisted(() => vi.fn())
vi.mock('./useClipRenderEngine', () => ({ useClipRenderEngine: useEngine }))

import { useAppShellStore } from '@/stores/appShellStore'

import { ClipRenderEngine } from './ClipRenderEngine'

const baseCaps = useAppShellStore.getState().capabilities

function setClips(on: boolean) {
  useAppShellStore.setState({ capabilities: { ...(baseCaps ?? {}), can_render_clips: on } as never })
}

afterEach(() => {
  vi.restoreAllMocks()
  useEngine.mockReset()
  useAppShellStore.setState({ capabilities: baseCaps })
})

describe('ClipRenderEngine', () => {
  it('démarre le moteur quand l’instance rend des clips, et n’affiche rien', () => {
    setClips(true)
    const { container } = render(<ClipRenderEngine />)
    expect(useEngine).toHaveBeenLastCalledWith(true)
    expect(container).toBeEmptyDOMElement()
  })

  it('ne démarre rien sans la capacité de rendu', () => {
    setClips(false)
    render(<ClipRenderEngine />)
    expect(useEngine).toHaveBeenLastCalledWith(false)
  })

  it('ne démarre rien dans un cadre : la page de rendu d’un clip n’ouvre pas de moteur', () => {
    setClips(true)
    const top = vi.spyOn(window, 'top', 'get').mockReturnValue({} as Window & typeof globalThis)
    render(<ClipRenderEngine />)
    expect(useEngine).toHaveBeenLastCalledWith(false)
    top.mockRestore()
  })

  it('ne démarre rien dans un cadre d’une autre origine, dont `top` ne se lit pas', () => {
    setClips(true)
    const top = vi.spyOn(window, 'top', 'get').mockImplementation(() => {
      throw new DOMException('cross-origin', 'SecurityError')
    })
    render(<ClipRenderEngine />)
    expect(useEngine).toHaveBeenLastCalledWith(false)
    top.mockRestore()
  })
})
