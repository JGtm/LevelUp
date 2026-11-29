/**
 * chatterBubbles.ts — LA BULLE D'UNE RÉPLIQUE sur la carte : combien de temps elle vit et quelle réplique porte chaque joueur à
 * cet instant. Logique pure ; la place des bulles est celle de la mise en page commune des écrits (`writingsLayout`), le dessin
 * vit dans `layers/chatterLayer.ts`.
 *
 * LE TEMPS EST CELUI DU FILM : 2,6 s de lecture, fondu d'entrée de 0,15 s, fondu de sortie de 0,5 s. À 0,5× la bulle reste donc 5,2 s à
 * l'écran, à 1× 2,6 s, à 2× 1,3 s. UN PLANCHER D'UNE SECONDE À L'ÉCRAN protège toute vitesse intermédiaire (la vie vaut au moins
 * 1 s de temps de film par unité de vitesse). AU-DELÀ DE 2× (à 4×), AUCUNE BULLE SUR LA CARTE, comme les voix (`soundPlaysAtSpeed`) :
 * à ces vitesses un texte ne se lit plus ; les répliques restent dans le fil. L'âge reste une fonction de l'image seule et de la
 * vitesse : un saut de la frise redonne le même état, le rejeu à l'arrêt garde la bulle. Le mouvement réduit supprime les
 * fondus : la bulle est pleine pendant toute sa vie.
 *
 * UNE BULLE PAR JOUEUR : si un joueur parle de nouveau avant la fin de la première, la plus récente remplace l'ancienne.
 */
import { soundPlaysAtSpeed } from '../sound/replaySoundCursor'
import type { ChatterLine } from './chatterLines'

/** La vie d'une bulle, et ses deux fondus (en ms de film). */
export const CHATTER_LIFE_MS = 2600
export const CHATTER_FADE_IN_MS = 150
export const CHATTER_FADE_OUT_MS = 500
/** Le temps minimal d'une bulle À L'ÉCRAN (ms réelles). */
export const CHATTER_MIN_SCREEN_MS = 1000

/**
 * chatterLifeMs : la vie d'une bulle (ms de film) à la vitesse `speed` — celle du film, jamais moins de `CHATTER_MIN_SCREEN_MS`
 * à l'écran. Une vitesse illisible (0, NaN) vaut 1.
 */
export function chatterLifeMs(speed: number): number {
  return Math.max(CHATTER_LIFE_MS, CHATTER_MIN_SCREEN_MS * readableSpeed(speed))
}

/** Une vitesse lisible : celle qu'on donne, ou 1 quand elle est nulle, négative ou illisible. */
function readableSpeed(speed: number): number {
  return speed > 0 ? speed : 1
}

/** L'opacité d'une bulle `ageMs` (temps de film) après la parole, pour une vie de `lifeMs` ; 0 avant et après sa vie. */
export function chatterAlpha(ageMs: number, lifeMs: number, reducedMotion: boolean): number {
  if (ageMs < 0 || ageMs > lifeMs) return 0
  if (reducedMotion) return 1
  if (ageMs < CHATTER_FADE_IN_MS) return ageMs / CHATTER_FADE_IN_MS
  if (ageMs > lifeMs - CHATTER_FADE_OUT_MS) return Math.max(0, (lifeMs - ageMs) / CHATTER_FADE_OUT_MS)
  return 1
}

/** Une bulle vivante : la réplique, son âge, son opacité. */
export interface LiveChatter {
  line: ChatterLine
  ageMs: number
  alpha: number
}

/**
 * Les bulles vivantes à `frame` : pour chaque joueur, sa réplique la plus récente encore dans sa vie. Une réplique à venir
 * (postérieure à l'image) ne vit pas. `lines` est trié par image, `frameMs` la durée d'une image, `speed` la vitesse de lecture
 * (1 par défaut) : au-delà de 2× aucune bulle ne vit.
 */
export function liveChatter(
  lines: readonly ChatterLine[],
  frame: number,
  frameMs: number,
  reducedMotion: boolean,
  speed = 1,
): LiveChatter[] {
  if (!soundPlaysAtSpeed(readableSpeed(speed))) return []
  const life = chatterLifeMs(speed)
  const latest = new Map<string, LiveChatter>()
  for (const line of lines) {
    if (line.frame > frame) break
    const ageMs = (frame - line.frame) * frameMs
    const alpha = chatterAlpha(ageMs, life, reducedMotion)
    if (alpha <= 0) continue
    latest.set(line.xuid, { line, ageMs, alpha })
  }
  return [...latest.values()]
}
