/**
 * Tests — useReplayCapture en VUE 3D (D-17) : la capture d'écran vient de la scène (`capture3dImage`), jamais de la toile
 * 2D ; l'enregistrement en temps réel n'est pas offert ; l'export vidéo reçoit la scène. Sans scène, la 2D est
 * inchangée (les tests de `useReplayCapture.test.tsx` le prouvent, sans changement de fichier).
 */
import { renderHook } from '@testing-library/react'
import { QueryClientProvider } from '@tanstack/react-query'
import { createRef, type ReactNode, type RefObject } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { createTestQueryClient } from '@/test/render-utils'
import { NO_ALLEGIANCE } from '@/lib/replay/filmAllegiance'

import { testReplayDoc } from '../test/testDoc'
import { capture3dImage, type Scene3dExportTarget } from './export3dFrames'
import { captureCanvasImage, triggerDownload } from './replayCapture'
import { useReplayCapture } from './useReplayCapture'

vi.mock('./export3dFrames', async (importOriginal) => {
  const vrai = await importOriginal<typeof import('./export3dFrames')>()
  return { ...vrai, capture3dImage: vi.fn() }
})
vi.mock('./replayCapture', async (importOriginal) => {
  const vrai = await importOriginal<typeof import('./replayCapture')>()
  return { ...vrai, captureCanvasImage: vi.fn(), triggerDownload: vi.fn() }
})

const DOC = testReplayDoc({ matchId: 'match-témoin', frameIntervalMs: 50 })
const TARGET: Scene3dExportTarget = { source: () => null, camera: 'fp', pov: 'x-a' }

function Provider({ children }: { children: ReactNode }) {
  return <QueryClientProvider client={createTestQueryClient()}>{children}</QueryClientProvider>
}

function mount(scene3d: Scene3dExportTarget | null) {
  const canvasRef = createRef<HTMLCanvasElement>() as RefObject<HTMLCanvasElement | null>
  canvasRef.current = document.createElement('canvas')
  const frameRef = createRef<number>() as RefObject<number>
  frameRef.current = 40
  return renderHook(
    () =>
      useReplayCapture({
        canvasRef, doc: DOC, frameRef, playing: false, play: vi.fn(), viewpoint: null, allegiance: NO_ALLEGIANCE, scene3d,
      }),
    { wrapper: Provider },
  )
}

beforeEach(() => {
  vi.mocked(capture3dImage).mockReset()
  vi.mocked(captureCanvasImage).mockReset()
  vi.mocked(triggerDownload).mockReset()
})

describe('useReplayCapture en vue 3D', () => {
  it('la capture d’écran prend la scène à l’image lue, jamais la toile 2D, et remet le fichier', async () => {
    const blob = new Blob(['png'])
    vi.mocked(capture3dImage).mockResolvedValue(blob)
    const { result } = mount(TARGET)
    result.current.captureImage()
    await vi.waitFor(() => expect(triggerDownload).toHaveBeenCalledTimes(1))
    expect(capture3dImage).toHaveBeenCalledWith(TARGET, DOC, 40, expect.anything())
    expect(captureCanvasImage).not.toHaveBeenCalled()
    expect(vi.mocked(triggerDownload).mock.calls[0][0]).toBe(blob)
  })

  it('une scène qui ne rend rien ne télécharge rien (jamais un fichier vide)', async () => {
    vi.mocked(capture3dImage).mockResolvedValue(null)
    const { result } = mount(TARGET)
    result.current.captureImage()
    await vi.waitFor(() => expect(capture3dImage).toHaveBeenCalled())
    await Promise.resolve()
    expect(triggerDownload).not.toHaveBeenCalled()
  })

  it('l’enregistrement en temps réel n’est pas offert en 3D', () => {
    expect(mount(TARGET).result.current.recordingSupported).toBe(false)
  })

  it('sans scène : la capture reste celle de la toile 2D', async () => {
    vi.mocked(captureCanvasImage).mockResolvedValue(new Blob(['png']))
    const { result } = mount(null)
    result.current.captureImage()
    await vi.waitFor(() => expect(triggerDownload).toHaveBeenCalledTimes(1))
    expect(capture3dImage).not.toHaveBeenCalled()
  })
})
