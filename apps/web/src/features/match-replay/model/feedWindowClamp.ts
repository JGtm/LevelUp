/**
 * feedWindowClamp.ts — TOUTE ÉLIMINATION DU FILM ENTRE AU FIL, même datée après la fin affichée.
 *
 * La lecture s'arrête à la fin de la fenêtre de gameplay, et le fil n'écrit que les lignes dont l'instant est
 * inférieur ou égal à l'instant lu (`feedAt`). Une élimination que le film date quelques millisecondes après
 * cette fin n'y entrerait jamais : le fil compterait un frag de moins que la tuile du joueur. Elle est donc
 * ramenée au dernier instant de la fenêtre, où elle s'affiche avec les autres.
 *
 * Pur : ni React ni DOM.
 */
import type { ReplayFeedEntry } from './killFeedLogic'

/**
 * clampFragsToWindowEnd ramène au dernier instant de lecture (`lastMs`, sur l'axe du rejeu) toute ligne de frag
 * datée après lui ; les autres lignes ne bougent pas. Sans fenêtre (`null`), le fil est rendu tel quel. Le fil
 * rendu reste trié.
 */
export function clampFragsToWindowEnd(entries: ReplayFeedEntry[], lastMs: number | null): ReplayFeedEntry[] {
  if (lastMs === null || !entries.some((e) => e.kill !== null && e.replayMs > lastMs)) return entries
  return entries
    .map((e) => (e.kill !== null && e.replayMs > lastMs ? { ...e, replayMs: lastMs, kill: { ...e.kill, replayMs: lastMs } } : e))
    .sort((a, b) => a.replayMs - b.replayMs)
}
