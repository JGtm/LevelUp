/**
 * useBarReserve — LA HAUTEUR QUE LA BARRE DE LECTURE POSÉE SUR LE PLAN RÉSERVE AUX CALQUES DU BAS.
 *
 * Au Cinéma la barre flotte sur le bas du plan (fondu, forme fine pendant la lecture : le terrain reprend toute sa hauteur).
 * Ce choix reste ; ce que la barre cache, en revanche, ne doit pas être un calque : la mini-carte de la vue 3D, la légende de
 * la probabilité de réapparition et le fil des éliminations se posent AU-DESSUS d'elle (`transportBarLogic.barReservePx`).
 *
 * LA BARRE MESURE SON NOMBRE DE LIGNES (`useTransportBarLines`), que la toile, qui place les calques, ne connaît pas : la barre
 * RAPPORTE donc sa hauteur par ce contexte, que `ReplayCanvasBlock` fournit à son contenu. Absent (barre montée hors de la toile :
 * tests, autre page) le rapport ne fait rien. Une barre qui disparaît (retour au Standard) rapporte 0.
 */
import { createContext, useContext, useLayoutEffect } from 'react'

/** Qui reçoit la hauteur réservée, en px CSS. */
export type BarReserveReporter = (px: number) => void

export const BarReserveContext = createContext<BarReserveReporter | null>(null)

/** La barre rapporte sa hauteur réservée tant qu'elle est montée. */
export function useReportBarReserve(px: number): void {
  const report = useContext(BarReserveContext)
  useLayoutEffect(() => {
    if (!report) return
    report(px)
    return () => report(0)
  }, [report, px])
}
