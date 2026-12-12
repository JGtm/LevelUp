/**
 * Types du bloc « Précision », à la forme du contrat de l'API (plan de l'affichage de la précision, 3.2).
 *
 * PROVISOIRES : ils tiennent la place des types générés depuis `openapi.yaml` tant que le service ne
 * les sert pas. Quand `lib/api/types.ts` réexporte les types du contrat, ce fichier disparaît et les
 * imports passent sur les réexports (garde `response-types`). Les noms de champs JSON sont figés.
 */

/**
 * État de la part des têtes d'une ligne :
 * - `known` : têtes lues dans le film ;
 * - `unknown` : film incomplet ou sans catégorie de touche ;
 * - `no_head` : arme sans tir à la tête ;
 * - `unavailable` : le titre ne fournit pas la tête (Halo 5).
 */
export type PrecisionHeadState = 'known' | 'unknown' | 'no_head' | 'unavailable'

export interface PrecisionHead {
  state: PrecisionHeadState
  head_hits?: number
  /** Touches des armes à tête : le dénominateur de la part des têtes. */
  base_hits?: number
  /** `head_hits / base_hits`, 0..1. */
  share?: number | null
  /** Part rose de la partie touchée de la barre, 0..1. */
  bar_share?: number | null
}

/** Une ligne du bloc. */
export interface PrecisionLine {
  /**
   * Clé de l'arme : la clé du registre d'armes quand elle existe, sinon l'identifiant du film en `0x`
   * suivi de 16 chiffres. Chaîne, jamais un nombre. Vide ou absente = « Toutes armes ».
   */
  weapon_id?: string
  /** Libellé résolu dans la langue de la requête. */
  label: string
  shots: number
  /** Peut être fractionnaire (parts estimées du décodeur). */
  hits: number
  /** 0..1 (ADR 0006). */
  accuracy: number
  approximate?: boolean
  head: PrecisionHead
}

/** Lecture du détail par arme : `available`, `incomplete` (film insuffisant) ou `unread` (film non lu). */
export type PrecisionDetail = 'available' | 'incomplete' | 'unread'

export interface PrecisionMatchRef {
  match_id: string
  map_label: string
}

/** Le bloc d'un périmètre (un match, une session, une période). */
export interface PrecisionBlock {
  total: PrecisionLine
  weapons: PrecisionLine[]
  /** Capacité du titre : la part des têtes existe. */
  head_capable: boolean
  detail: PrecisionDetail
  match_count: number
  incomplete_matches?: PrecisionMatchRef[]
}
