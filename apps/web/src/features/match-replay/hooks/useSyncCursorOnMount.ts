/**
 * useSyncCursorOnMount — UNE FRISE QUI NAÎT LIT LA POSITION COURANTE.
 *
 * Le curseur, son remplissage et le trait de lecture sont écrits à la main par `useReplayPlayback.writeCursor` à chaque image lue
 * ou à chaque saut, sans rendu React. Une frise remontée (changement de cadre : frise à pistes du Standard <-> frise compacte du
 * Cinéma ; dépliage d'une zone) naît à la valeur de départ de son champ et sans variable sur sa racine : en pause, rien n'écrit
 * plus, et la poignée restait au début de la frise alors que l'horloge et la scène étaient ailleurs.
 *
 * Les deux frises appellent ce hook : à leur montage, avant la peinture, la position courante est reposée sur le champ et sur la
 * racine (`syncCursor` = `writeCursor(frameRef.current)`). Absent (frise montée à la main, sans lecture), il ne fait rien.
 */
import { useLayoutEffect } from 'react'

export function useSyncCursorOnMount(syncCursor: (() => void) | undefined): void {
  useLayoutEffect(() => {
    syncCursor?.()
  }, [syncCursor])
}
