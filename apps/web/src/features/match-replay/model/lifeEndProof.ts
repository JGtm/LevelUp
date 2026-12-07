/**
 * lifeEndProof.ts — LA PREUVE QU'UNE FIN DE VIE SANS FRAG EST UNE MORT.
 *
 * Une fin de vie qu'aucun frag ne revendique est soit une mort (chute, suicide, source de dégât sans
 * pictogramme), soit une fin de manche : le jeu supprime alors le corps encore commandé et replace les
 * joueurs, sans mort, soit le départ d'un joueur : son corps est supprimé de même et sa présence au
 * tableau se ferme (`model/departureLogic`). Le décodeur distingue la mort des deux autres et publie la cause de
 * chaque fin de vie (`tracks[].endCause`, `model/lifeEndCause`) : le client la lit quand elle existe. Les signaux
 * ci-dessous sont le REPLI NOMMÉ `legacyLifeEndProof`, pour un document qui ne la porte pas et pour une cause
 * `unknown`. Deux de ces signaux (S1 et S2) se confrontent
 * pourtant à une fenêtre de temps étroite autour de la fin de piste (`UNIT_RELEASE_TOL_MS`,
 * `RESPAWN_COUNTDOWN_TOL_MS`) ; S3 n'en a aucune :
 *
 *  - S1, le LÂCHER DE COMMANDE : le joueur lâche la commande de son corps (`endReason === 'released'`,
 *    instant `releaseFrame`). Un corps supprimé encore commandé (`'deleted'`) n'est pas une mort : fin
 *    de manche ou départ, selon que le joueur a une vie ensuite ou que sa présence se ferme.
 *  - S2, le COMPTE À REBOURS : le compte à rebours de réapparition du joueur (`respawnCountdowns[]`)
 *    commence à la fin de la vie. Une fin de manche replace les joueurs sans compte à rebours.
 *  - S3, la SANTÉ À ZÉRO : le film écrit la santé de chaque vie, et sa première ligne à zéro porte `dead`
 *    (`deadReads`, une image par ligne). La ligne appartient à la vie qui la porte, sans fenêtre de temps : elle
 *    prouve les fins que S1 ne date pas (lâcher tardif, fin sans lecture). Un dégât élevé n'est PAS une preuve :
 *    seule la santé lue à zéro l'est.
 *
 * Une vie est prouvée par l'un OU l'autre : les canaux se confirment quand ils sont tous lus, et chacun couvre
 * des films que les autres ne lisent pas.
 *
 * Fonction pure, sans React. Un document qui ne publie ni `endReason` ni `respawnCountdowns` ne prouve rien
 * (`null`) : ses fins de vie sans type n'ont alors ni croix ni ligne « mort » dans le fil (`isDeathLine`).
 */
import { frameToMs, trackWindow } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady, ReplayTrackReady } from '../../../lib/replay/replayNormalize'
import { isDeathCause, publishedEndCause } from './lifeEndCause'

/**
 * Tolérance du lâcher de commande autour de la fin de piste, en ms : de -2 à +6 images de 33 ms, soit
 * l'écart maximal lu sur les morts certaines (vies revendiquées par un frag) de 99 films, aucun au-delà.
 * Écrite en ms pour ne pas dépendre de la cadence du document.
 */
export const UNIT_RELEASE_TOL_MS = { before: 66, after: 200 } as const

/**
 * Tolérance du début du compte à rebours de réapparition autour de la fin de piste, en ms : de -2 à +6
 * images de 33 ms sur les morts certaines des mêmes films ; au-delà de 10 images, le compte est celui d'une
 * autre mort du joueur. Deux canaux, deux mesures : la constante est distincte de celle du lâcher même si
 * les valeurs coïncident.
 */
export const RESPAWN_COUNTDOWN_TOL_MS = { before: 66, after: 200 } as const

/**
 * Le signal qui prouve la mort : `cause` (la cause publiée par le décodeur), `release` (S1), `countdown` (S2),
 * `dead` (S3) ou `null` (rien ne la prouve). Les trois derniers sont ceux du repli `legacyLifeEndProof`.
 */
export type LifeEndProof = 'cause' | 'release' | 'countdown' | 'dead' | null

/** La valeur de `endReason` que publie le décodeur quand le joueur lâche la commande de son corps. */
const END_REASON_RELEASED = 'released'

/**
 * Les débuts de compte à rebours d'un document, par xuid.
 *
 * `starts` : les frames de début (`from`) de chaque joueur résolu `filmIndex` -> roster -> xuid.
 * `unresolved` : les comptes que l'on ne peut attribuer à personne (index de film porté par plusieurs
 * entrées du roster, entrée sans xuid ou bot, index absent du roster) ; ils ne servent pas.
 */
export interface CountdownStarts {
  starts: Map<string, number[]>
  unresolved: number
}

/**
 * countdownStartsByXuid construit, une fois par document, les débuts de compte à rebours de chaque joueur.
 * Un document sans `respawnCountdowns` rend une table vide.
 */
export function countdownStartsByXuid(
  doc: Pick<ReplayDocumentReady, 'roster' | 'respawnCountdowns'>,
): CountdownStarts {
  const starts = new Map<string, number[]>()
  let unresolved = 0
  if (doc.respawnCountdowns.length === 0) return { starts, unresolved }

  const entriesByIndex = new Map<number, typeof doc.roster>()
  for (const r of doc.roster) {
    const list = entriesByIndex.get(r.filmIndex)
    if (list) list.push(r)
    else entriesByIndex.set(r.filmIndex, [r])
  }
  for (const c of doc.respawnCountdowns) {
    const entries = entriesByIndex.get(c.filmIndex)
    const owner = entries?.length === 1 ? entries[0] : undefined
    if (!owner || owner.bot || !owner.xuid) {
      unresolved++
      continue
    }
    const list = starts.get(owner.xuid)
    if (list) list.push(c.from)
    else starts.set(owner.xuid, [c.from])
  }
  return { starts, unresolved }
}

/**
 * deadLivesOf — les vies que le film lit mortes (S3), construites une fois par document : chaque image de
 * `deadReads[xuid]` est rattachée à la vie du joueur dont le début est le plus récent sans dépasser cette image.
 */
export function deadLivesOf(doc: Pick<ReplayDocumentReady, 'tracks' | 'deadReads'>): ReadonlySet<ReplayTrackReady> {
  const dead = new Set<ReplayTrackReady>()
  for (const [xuid, frames] of Object.entries(doc.deadReads)) {
    const lives = doc.tracks.filter((t) => t.xuid === xuid && t.points.length > 0).sort((a, b) => trackWindow(a).start - trackWindow(b).start)
    for (const frame of frames ?? []) {
      const owner = lives.filter((t) => trackWindow(t).start <= frame).pop()
      if (owner) dead.add(owner)
    }
  }
  return dead
}

/** Vrai quand `deltaMs` (instant du signal moins fin de piste) tombe dans la tolérance. */
function withinTolerance(deltaMs: number, tol: { before: number; after: number }): boolean {
  return deltaMs >= -tol.before && deltaMs <= tol.after
}

/**
 * lifeEndProof dit si la fin de la piste est prouvée comme une mort, et par quel signal. La cause que le décodeur
 * publie décide quand elle existe (`model/lifeEndCause`) : `killed` et `died` sont des morts (`'cause'`), `filmEnd`,
 * `left` et `roundEnd` n'en sont pas (`null`), quels que soient le lâcher de commande, le compte à rebours ou la santé
 * lus par ailleurs. Sans cause lue (document plus ancien, `unknown`), la vie relève du repli `legacyLifeEndProof`.
 * `starts` vient de `countdownStartsByXuid`, `dead` de `deadLivesOf` ; ils ne servent qu'au repli.
 */
export function lifeEndProof(
  track: ReplayTrackReady,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  starts: ReadonlyMap<string, readonly number[]>,
  dead: ReadonlySet<ReplayTrackReady>,
): LifeEndProof {
  const cause = publishedEndCause(track)
  if (cause !== null) return isDeathCause(cause) ? 'cause' : null
  return legacyLifeEndProof(track, doc, starts, dead)
}

/**
 * legacyLifeEndProof — LE REPLI NOMMÉ : l'ancien calcul de la preuve d'une mort, pour une vie sans cause publiée.
 * S1 d'abord (il lit la fin de la vie elle-même), puis S2, puis S3 ; un joueur absent de la table des comptes (sans
 * index de film, ou sans compte) n'a que S1 et S3. La fin de piste est celle que le reste du rejeu emploie
 * (`trackWindow(track).end`).
 */
function legacyLifeEndProof(
  track: ReplayTrackReady,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  starts: ReadonlyMap<string, readonly number[]>,
  dead: ReadonlySet<ReplayTrackReady>,
): LifeEndProof {
  const endMs = frameToMs(trackWindow(track).end, doc)

  if (track.endReason === END_REASON_RELEASED && track.releaseFrame !== undefined) {
    if (withinTolerance(frameToMs(track.releaseFrame, doc) - endMs, UNIT_RELEASE_TOL_MS)) return 'release'
  }

  const own = track.xuid ? starts.get(track.xuid) : undefined
  if (own?.some((from) => withinTolerance(frameToMs(from, doc) - endMs, RESPAWN_COUNTDOWN_TOL_MS))) {
    return 'countdown'
  }
  return dead.has(track) ? 'dead' : null
}
