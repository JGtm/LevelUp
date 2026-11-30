/**
 * scene3dHostLogic.ts — CE QUE LA PAGE DONNE À LA SCÈNE 3D, en logique pure (sans React ni scène) : les listes
 * « Seul », « Masquer » et « contour renforcé », et le joueur dont la caméra prend le point de vue.
 *
 * LES MÊMES ENSEMBLES QUE LA 2D (L4.7). La 2D tient UN ensemble de joueurs masqués (`PlayerPanelState.hidden`) ;
 * « Seul » n'est que cet ensemble quand il masque tous les joueurs du roster sauf un (`isSolo`). La scène a une
 * liste « seul » à elle (`SceneHost.solo`), ce qui compte pour un bot : un bot n'a pas de xuid, une liste
 * « masquer » ne peut pas le nommer, un « seul » le masque. Donc :
 *  - quand un seul joueur du roster reste affiché ET qu'il a un xuid, la scène reçoit `solo = [ce joueur]` ;
 *  - sinon elle reçoit `hidden` = les joueurs masqués qui ont un xuid ;
 *  - le joueur dont la fiche est ouverte (et qui n'est pas masqué) reçoit le contour renforcé.
 * Tout ce qui n'appartient à aucun joueur reste affiché : c'est la règle de la scène, pas celle d'ici. Les clés de
 * roster d'un bot (`bot:<nom>`) ne sont jamais passées : la scène ne nomme que des xuid.
 */
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { CameraFollow } from '../model/cameraMenu'
import { trackedPlayerOf, type HiddenPlayers, type PlayerFocus } from '../model/playerPanelLogic'

/** Les trois listes de la scène : des xuid, jamais une clé de bot. */
export interface SceneVisibilityLists {
  solo: string[]
  hidden: string[]
  highlighted: string[]
}

/** Aucune liste : tout le monde est montré, personne n'est en relief. */
export const NO_SCENE_LISTS: SceneVisibilityLists = { solo: [], hidden: [], highlighted: [] }

const BOT_PREFIX = 'bot:'

/** Une clé de roster nomme un joueur que la scène peut nommer : un xuid, pas un bot. */
function isSceneXuid(key: string): boolean {
  return key !== '' && !key.startsWith(BOT_PREFIX)
}

/**
 * sceneListsOf traduit l'état du panneau de joueur en listes de la scène. `hidden` : les joueurs masqués du panneau
 * (`null` = personne) ; `focus` : le joueur de la fiche ouverte (`null` = aucune fiche).
 */
export function sceneListsOf(
  players: readonly ReplayPlayer[],
  hidden: HiddenPlayers | null,
  focus: PlayerFocus | null,
): SceneVisibilityLists {
  const highlighted = focus && !focus.hidden && isSceneXuid(focus.player.xuid) ? [focus.player.xuid] : []
  if (!hidden || hidden.length === 0) return highlighted.length === 0 ? NO_SCENE_LISTS : { ...NO_SCENE_LISTS, highlighted }
  const hiddenKeys = new Set(hidden.map((p) => p.xuid))
  const shown = players.filter((p) => !hiddenKeys.has(p.xuid))
  if (shown.length === 1 && isSceneXuid(shown[0].xuid)) {
    return { solo: [shown[0].xuid], hidden: [], highlighted }
  }
  return { solo: [], hidden: [...hiddenKeys].filter(isSceneXuid), highlighted }
}

/**
 * followedXuidOf rend le joueur dont la scène prend le point de vue : celui que la caméra de la page suit
 * (« Suivre ce joueur »), sinon le joueur regardé par la page. `null` : personne, ou un bot, que la scène ne nomme pas.
 */
export function followedXuidOf(
  camera: Pick<CameraFollow, 'player'>,
  viewpoint: string | null,
  players: readonly ReplayPlayer[],
): string | null {
  const key = camera.player?.xuid ?? trackedPlayerOf(viewpoint, players)?.xuid ?? viewpoint
  return key && isSceneXuid(key) ? key : null
}
