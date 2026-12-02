/**
 * ClipRenderEngine — LE MOTEUR DE RENDU DES CLIPS, monté UNE fois dans la coquille de l'application, seulement quand
 * l'instance rend des clips (capacité `can_render_clips`, application de bureau). Il n'affiche rien : il demande les tâches au
 * serveur, ouvre la page de rendu hors écran, relaie l'avancement et envoie le MP4.
 *
 * LA PAGE DE RENDU EST ELLE-MÊME UNE PAGE DE L'APPLICATION, donc elle monte sa propre coquille : sans la garde « dans un
 * cadre », un moteur s'ouvrirait dans chaque page de rendu, et chacun ouvrirait la suivante.
 */
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import { useClipRenderEngine } from './useClipRenderEngine'

/** La fenêtre est un cadre d'une autre page (la page de rendu d'un clip) : aucun moteur ne s'y monte. */
function inFrame(): boolean {
  try {
    return window.self !== window.top
  } catch {
    // Un cadre d'une autre origine ne lit pas `window.top` : c'est bien un cadre.
    return true
  }
}

export function ClipRenderEngine() {
  const available = useDeploymentCapability('can_render_clips')
  useClipRenderEngine(available && !inFrame())
  return null
}
