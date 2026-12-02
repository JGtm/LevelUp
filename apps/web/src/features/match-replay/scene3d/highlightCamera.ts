/**
 * highlightCamera — LA CAMÉRA DE LA SCÈNE 3D APRÈS UN SAUT SUR UN TEMPS FORT.
 *
 * Sauter sur un moment et suivre son joueur n'a de sens qu'à la première personne ou derrière lui. En vue de
 * dessus ou en caméra libre, le joueur du moment n'est pas ce qu'on voit : la caméra passe en première
 * personne, et la vue de dessus se quitte. La première et la troisième personne suivent déjà le joueur
 * (`followedXuid`) : rien ne change.
 */
import type { CameraMode3d } from '@jgtm/infinite-theater-3d-scene'

/** La caméra de la scène : le mode, et la vue de dessus (un choix à part du mode). */
export interface CameraState3d {
  mode: CameraMode3d
  top: boolean
}

export function cameraAfterHighlight(state: CameraState3d): CameraState3d {
  if (state.top || state.mode === 'free') return { mode: 'fp', top: false }
  return state
}
