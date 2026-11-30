/**
 * scene3dHostLogic.ts — CE QUE LA PAGE DONNE À LA SCÈNE 3D, en logique pure (sans React ni scène) : les listes
 * « Seul », « Masquer » et « contour renforcé », et le joueur dont la caméra prend le point de vue.
 *
 * LES MÊMES ENSEMBLES QUE LA 2D (L4.7). La 2D tient UN ensemble de joueurs masqués (`PlayerPanelState.hidden`) ;
 * « Seul » n'est que cet ensemble quand il masque tous les joueurs du roster sauf un (`isSolo`). La scène a une
 * liste « seul » à elle (`SceneHost.solo`). La scène nomme un joueur par son xuid et un bot par sa clé de roster
 * `bot:<nom>` (la même que `rosterEntryKey`) : les clés de `ReplayPlayer.xuid` passent telles quelles. Donc :
 *  - quand un seul joueur du roster reste affiché, la scène reçoit `solo = [ce joueur]` (un bot compris : les autres
 *    bots sont alors masqués) ;
 *  - sinon elle reçoit `hidden` = les joueurs masqués ;
 *  - le joueur dont la fiche est ouverte (et qui n'est pas masqué) reçoit le contour renforcé.
 * Tout ce qui n'appartient à aucun joueur reste affiché : c'est la règle de la scène, pas celle d'ici.
 */
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { CameraFollow } from '../model/cameraMenu'
import { trackedPlayerOf, type HiddenPlayers, type PlayerFocus } from '../model/playerPanelLogic'

/** Les trois listes de la scène : des xuid, et des clés `bot:<nom>` pour les bots. */
export interface SceneVisibilityLists {
  solo: string[]
  hidden: string[]
  highlighted: string[]
}

/** Aucune liste : tout le monde est montré, personne n'est en relief. */
export const NO_SCENE_LISTS: SceneVisibilityLists = { solo: [], hidden: [], highlighted: [] }

const BOT_PREFIX = 'bot:'

/** Une clé de roster est un xuid, pas un bot : seul un xuid sert de point de vue à la scène. */
function isSceneXuid(key: string): boolean {
  return key !== '' && !key.startsWith(BOT_PREFIX)
}

/** Une clé de roster que la scène sait nommer (un xuid, ou la clé d'un bot) : tout sauf la clé vide. */
function isSceneKey(key: string): boolean {
  return key !== ''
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
  const highlighted = focus && !focus.hidden && isSceneKey(focus.player.xuid) ? [focus.player.xuid] : []
  if (!hidden || hidden.length === 0) return highlighted.length === 0 ? NO_SCENE_LISTS : { ...NO_SCENE_LISTS, highlighted }
  const hiddenKeys = new Set(hidden.map((p) => p.xuid))
  const shown = players.filter((p) => !hiddenKeys.has(p.xuid))
  if (shown.length === 1 && isSceneKey(shown[0].xuid)) {
    return { solo: [shown[0].xuid], hidden: [], highlighted }
  }
  return { solo: [], hidden: [...hiddenKeys].filter(isSceneKey), highlighted }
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
