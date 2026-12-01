/**
 * sceneFullRate.ts — LE PLEIN DÉBIT DU FILM (schémas 109 et 127), relu comme la scène le relit.
 *
 * Jumeau de `web/src/lib/replay/replayFullRate.ts` du dépôt de la scène (JGtm/installation-08, fork de
 * llampwall/infinite-theater-3d, AGPL-3.0-only, termes additionnels de son NOTICE.md) : mêmes entrées, mêmes
 * sorties, même arithmétique. La scène lit `tracks[].fullRate` et `projectiles[].fullRate` DÉJÀ relus ; le
 * serveur les publie en colonnes entières DIFFÉRENTIELLES (la première valeur est absolue, chacune des
 * suivantes est l'écart à la précédente), et la frontière de LevelUp les laisse telles quelles, parce que la 2D
 * ne les lit pas. Ce module les relit une seule fois, dans `sceneDocumentOf`.
 *
 * CE QUE LA RELECTURE RENVOIE, dans les unités du reste du document :
 *  - `t`, `aimT` : l'IMAGE FRACTIONNAIRE de chaque échantillon (millisecondes / `frameIntervalMs`), sur le même
 *    axe que `points[].t` ;
 *  - `x`, `y`, `z` : unités du monde (les valeurs publiées sont des centi-unités) ;
 *  - `h`, `p` : degrés, au quantum du film (cap 360/4096, élévation 360/2048) ;
 *  - `gaps` : les indices des échantillons que précède une rupture.
 * Une colonne absente ou nulle donne un tableau vide : une vie sans visée n'a ni `aimT`, ni `h`, ni `p`.
 */

/** Quanta de cap par tour. */
const HEADING_QUANTA = 4096
/** Quanta d'élévation par tour, centrés sur la moitié. */
const PITCH_QUANTA = 2048

/** Une colonne différentielle telle que le serveur la publie : absente ou nulle = vide. */
type Column = readonly number[] | null | undefined

/** Le plein débit d'une vie tel que le serveur le publie (schéma 109), colonnes différentielles. */
export interface RawFullRateTrack {
  t?: Column
  x?: Column
  y?: Column
  z?: Column
  gaps?: Column
  aimT?: Column
  h?: Column
  p?: Column
}

/** Le plein débit d'une vie, relu. */
export interface FullRateTrack {
  t: number[]
  x: number[]
  y: number[]
  z: number[]
  gaps: number[]
  aimT: number[]
  h: number[]
  p: number[]
}

/** Le vol d'un projectile tel que le serveur le publie (schéma 127), colonnes différentielles. */
export interface RawFullRateFlight {
  t?: Column
  x?: Column
  y?: Column
  z?: Column
}

/** Le vol d'un projectile, relu : `t` en images fractionnaires, `x`/`y`/`z` en unités du monde. */
export interface FullRateFlight {
  t: number[]
  x: number[]
  y: number[]
  z: number[]
}

/**
 * Somme cumulée d'une colonne différentielle, divisée par `divisor`. La somme reste ENTIÈRE et la division vient
 * en dernier : `1234 / 100` rend exactement le nombre que `JSON.parse("12.34")` rend pour un point de grille.
 */
function cumulate(col: Column, divisor: number): number[] {
  const values = col ?? []
  const out = new Array<number>(values.length)
  let acc = 0
  for (let i = 0; i < values.length; i++) {
    acc += values[i]
    out[i] = acc / divisor
  }
  return out
}

/** decodeFullRate relit le plein débit d'une vie ; `frameIntervalMs` est celui du document et fixe l'échelle des images. */
export function decodeFullRate(raw: RawFullRateTrack, frameIntervalMs: number): FullRateTrack {
  return {
    t: cumulate(raw.t, frameIntervalMs),
    x: cumulate(raw.x, 100),
    y: cumulate(raw.y, 100),
    z: cumulate(raw.z, 100),
    gaps: [...(raw.gaps ?? [])],
    aimT: cumulate(raw.aimT, frameIntervalMs),
    h: cumulate(raw.h, 1).map((q) => ((q + 0.5) * 360) / HEADING_QUANTA),
    p: cumulate(raw.p, 1).map((q) => ((q + 0.5) * 360) / PITCH_QUANTA - 180),
  }
}

/** decodeFullRateFlight relit le vol d'un projectile au débit du film : ni visée ni manette, seuls `t`, `x`, `y`, `z`. */
export function decodeFullRateFlight(raw: RawFullRateFlight, frameIntervalMs: number): FullRateFlight {
  return {
    t: cumulate(raw.t, frameIntervalMs),
    x: cumulate(raw.x, 100),
    y: cumulate(raw.y, 100),
    z: cumulate(raw.z, 100),
  }
}
