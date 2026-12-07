/**
 * lifeEndCause.ts — LA CAUSE DE FIN DE VIE PUBLIÉE PAR LE DÉCODEUR.
 *
 * Le décodeur décide pourquoi chaque vie finit (`tracks[].endCause`), avec la règle qu'une vie ne finit par une mort
 * que là où le tableau des scores en compte une : `killed` (mort rattachée à un frag), `died` (mort sans tueur
 * nommé), `filmEnd` (le film s'arrête), `left` (le joueur a quitté la partie), `roundEnd` (fin de manche), `unknown`
 * (aucune lecture ne tranche). Le client lit cette cause au lieu de la deviner (`model/lifeEndProof`).
 *
 * Un document qui ne la porte pas (artefact d'avant le schéma 129) et une cause `unknown` n'ont pas de cause lue :
 * la vie relève alors du REPLI NOMMÉ `legacyLifeEndProof` de `model/lifeEndProof`, l'ancien calcul par le lâcher de
 * commande, le compte à rebours de réapparition et la santé à zéro. `usesFallbackLifeEnd` dit quelles vies s'y
 * trouvent, pour les compter.
 *
 * Fonctions pures, sans React.
 */
import type { ReplayTrackReady } from '../../../lib/replay/replayNormalize'

/** Les causes que le décodeur décide ; `unknown` n'en est pas une pour le client (voir `publishedEndCause`). */
export type PublishedEndCause = 'killed' | 'died' | 'filmEnd' | 'left' | 'roundEnd'

const DECIDED_CAUSES: ReadonlySet<string> = new Set<PublishedEndCause>(['killed', 'died', 'filmEnd', 'left', 'roundEnd'])

/** Les causes qui sont une mort : le tableau des scores en compte une pour cette vie. */
const DEATH_CAUSES: ReadonlySet<string> = new Set<PublishedEndCause>(['killed', 'died'])

/**
 * publishedEndCause rend la cause décidée par le décodeur pour cette vie, ou `null` quand il n'y en a pas :
 * document sans cause, `unknown`, ou valeur que ce client ne connaît pas (une cause ajoutée plus tard).
 */
export function publishedEndCause(track: Pick<ReplayTrackReady, 'endCause'>): PublishedEndCause | null {
  const cause = track.endCause
  return cause !== undefined && DECIDED_CAUSES.has(cause) ? (cause as PublishedEndCause) : null
}

/** Vrai quand la cause publiée est une mort (`killed` ou `died`). */
export function isDeathCause(cause: PublishedEndCause): boolean {
  return DEATH_CAUSES.has(cause)
}

/** Vrai quand la vie n'a pas de cause lue : sa fin relève du repli `legacyLifeEndProof`. */
export function usesFallbackLifeEnd(track: Pick<ReplayTrackReady, 'endCause'>): boolean {
  return publishedEndCause(track) === null
}
