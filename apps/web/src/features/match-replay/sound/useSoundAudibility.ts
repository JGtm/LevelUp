/**
 * useSoundAudibility — LE FILTRE DES JOUEURS MASQUÉS côté React : une référence que le battement et
 * l'export lisent à l'appel, sans toucher à la piste ni au curseur.
 */
import { useEffect, useMemo, useRef } from 'react'

import type { HiddenPlayers } from '../model/playerPanelLogic'
import type { ReplayAudioPlayer } from './replayAudio'
import { audibleBy } from './soundOwners'

export function useSoundAudibility(
  hidden: HiddenPlayers | null,
  playerRef: { readonly current: ReplayAudioPlayer | null },
) {
  const audible = useMemo(() => audibleBy(hidden), [hidden])
  const audibleRef = useRef(audible)
  useEffect(() => {
    audibleRef.current = audible
    // Une rafale TENUE dure plusieurs secondes : elle ne survit pas au masquage. Les sons brefs
    // déjà partis finissent.
    playerRef.current?.stopHeld()
  }, [audible, playerRef])
  return audibleRef
}
