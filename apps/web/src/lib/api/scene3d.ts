/**
 * scene3d.ts — OÙ LA SCÈNE 3D LIT SES DONNÉES. La scène a son propre serveur de fichiers, que le serveur de
 * bureau monte sous `/scene3d` derrière la session de LevelUp (cartes, calques, armes, armures, état des
 * constructions). Elle ne passe pas par le client d'API (`api`) : elle lit son propre préfixe, rendu ici une fois,
 * avec la base de l'API, pour que la page ne l'écrive nulle part.
 */
import { API_BASE_URL } from './client'

/** Le segment sous lequel le serveur monte la scène, sous la base de l'API (`handlers.Scene3DMountPath`). */
export const SCENE3D_MOUNT_PATH = '/scene3d'

/** La base de lecture de la scène : la base de l'API, puis `/scene3d`. */
export function scene3dServerBase(): string {
  return `${API_BASE_URL}${SCENE3D_MOUNT_PATH}`
}
