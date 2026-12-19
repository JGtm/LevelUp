import type { WatcherPlayerStatus } from '@/lib/api/types'

/**
 * Clé de ligne de chaque joueur surveillé. Le serveur peut lister un même joueur plusieurs fois (une entrée par titre suivi) :
 * la clé est l'identifiant (xuid, sinon gamertag) suivi du rang de l'entrée parmi celles du même identifiant, dans l'ordre reçu.
 * Calculée sur la liste reçue, elle reste la même quand le tri réordonne les lignes.
 */
export function watcherRowKeys(players: readonly WatcherPlayerStatus[]): Map<WatcherPlayerStatus, string> {
  const seen = new Map<string, number>()
  const keys = new Map<WatcherPlayerStatus, string>()
  for (const p of players) {
    const id = p.xuid || p.gamertag
    const rank = seen.get(id) ?? 0
    seen.set(id, rank + 1)
    keys.set(p, `${id}#${rank}`)
  }
  return keys
}
