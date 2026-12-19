/**
 * captureBusy — LA RÈGLE QUI NEUTRALISE LA LECTURE PENDANT UN EXPORT, écrite une fois pour les barres de lecture
 * et le bouton d'export : l'export de CETTE capture travaille-t-il ? Faux quand le navigateur ne sait pas encoder
 * (pas d'export). Un garde-rail (`ui/exportBusy.guard.test.ts`) interdit de la réécrire à la main.
 */
import { useEffect } from 'react'

import { reportExportActivity } from '@/features/_shared/clips/exportActivity'

import { isExportBusy } from './ReplayExportDialog'
import type { ReplayCapture } from './useReplayCapture'

export function isCaptureBusy(capture: Pick<ReplayCapture, 'videoExport'>): boolean {
  return capture.videoExport ? isExportBusy(capture.videoExport.state) : false
}

/**
 * Déclare l'export de cette capture au moteur de rendu des clips tant qu'il travaille : aucun clip ne se rend en parallèle
 * d'un export (voir exportActivity). Appelé une fois par capture, là où elle naît.
 */
export function useReportCaptureBusy(capture: Pick<ReplayCapture, 'videoExport'>): void {
  const busy = isCaptureBusy(capture)
  useEffect(() => reportExportActivity(busy), [busy])
}
