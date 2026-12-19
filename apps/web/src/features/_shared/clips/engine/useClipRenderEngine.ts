/**
 * useClipRenderEngine — MONTE LE MOTEUR DE RENDU DES CLIPS tant que `enabled` : un moteur (`createClipRenderEngine`) sur
 * l'iframe hors écran, un pas toutes les 500 ms, et la relecture de la file et de la galerie quand un clip change d'état.
 */
import { useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

import { queryKeys } from '@/lib/query/keys'

import { isExportActive } from '../exportActivity'
import { clipEngineApi } from './clipEngineApi'
import { createClipRenderEngine } from './createClipRenderEngine'
import { TICK_MS } from './clipRenderMachine'
import { createIframeSurface } from './iframeSurface'

export function useClipRenderEngine(enabled: boolean): void {
  const qc = useQueryClient()
  useEffect(() => {
    if (!enabled) return
    const engine = createClipRenderEngine({
      api: clipEngineApi,
      surface: createIframeSurface(),
      now: () => Date.now(),
      exportActive: isExportActive,
      refresh: (playerSlug) => {
        void qc.invalidateQueries({ queryKey: queryKeys.clipQueueAll })
        void qc.invalidateQueries({ queryKey: queryKeys.mediaBase(playerSlug) })
      },
    })
    const timer = setInterval(engine.tick, TICK_MS)
    return () => {
      clearInterval(timer)
      engine.stop()
    }
  }, [enabled, qc])
}
