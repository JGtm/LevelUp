/**
 * useMatchEndMs — la fin du match, en ms depuis le coup d'envoi, lue sur le film.
 *
 * C'est la fin des trois graphiques tirés du film (score, écart, supériorité numérique) : « Frags cumulés » et
 * « Engagement », tirés d'autres sources, la prennent pour que les cinq partagent le même axe du temps. Même
 * lecture, même clé de cache et même garde d'horloge que ces graphiques (`useMatchReplay`, `matchClock`) :
 * aucun appel de plus. `undefined` sans film ou sans horloge établie : chaque graphique garde alors sa propre fin.
 */
import { useMemo } from 'react'

import { matchClock } from '@/lib/replay/matchClock'
import { useMatchReplay } from '@/lib/replay/queries'

export function useMatchEndMs(
  playerSlug: string,
  matchId: string,
  replayAvailable: boolean,
  t0Ms: number | undefined,
): number | undefined {
  const { data } = useMatchReplay(playerSlug, matchId, replayAvailable)
  return useMemo(() => {
    const clock = matchClock(data, { t0_ms: t0Ms })
    if (!clock) return undefined
    const endMs = clock.gameplayMsOfFrame(clock.frameCount - 1)
    return endMs > 0 ? endMs : undefined
  }, [data, t0Ms])
}
