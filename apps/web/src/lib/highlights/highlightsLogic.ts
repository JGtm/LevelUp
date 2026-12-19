/**
 * highlightsLogic — CE QUE LA PAGE DU MATCH ET LE REJEU LISENT D'UNE RÉPONSE DE TEMPS FORTS, hors de tout
 * composant : l'état à montrer, l'instant à écrire, la recherche du lien de rejeu.
 *
 * LES TROIS ISSUES D'ERREUR NE SE CONFONDENT PAS :
 *  - 404 `highlights_not_available` : le match n'a pas (encore) de fichier de temps forts : rien n'a été cherché
 *    (rejeu pas encore généré, rattrapage pas encore passé). L'écran dit « pas encore calculés », jamais « aucun
 *    moment » : c'est l'état `pending`, distinct de `empty` (fichier lu, aucun moment) ;
 *  - 503 `capability_not_supported` : le titre n'a pas de temps forts. L'écran n'en parle pas du tout : un
 *    bloc qui dirait « aucun temps fort » sur un titre qui n'en aura jamais mentirait ;
 *  - tout autre échec : un incident, que l'écran dit comme tel (jamais un état vide qui le déguiserait).
 *
 * Le serveur sert les moments dans l'ordre du rejeu ; `sortedMoments` le garantit côté client sans muter la
 * liste reçue (elle vit dans le cache de requêtes).
 */
import { apiErrorCode } from '@/lib/api/client'
import type { HighlightMoment, MatchHighlightsPage } from '@/lib/api/types'

/** Les codes d'erreur de la route (contrat de `GET .../highlights`). */
const CODE_NOT_AVAILABLE = 'highlights_not_available'
const CODE_CAPABILITY_ABSENT = 'capability_not_supported'

export type HighlightsAvailability =
  /** Le titre n'a pas de temps forts : rien à montrer, pas même un état vide. */
  | { kind: 'hidden' }
  | { kind: 'loading' }
  /** Le fichier de temps forts est lu et ne porte aucun moment. */
  | { kind: 'empty' }
  /** Pas de fichier de temps forts pour ce match : le détecteur n'est pas encore passé. */
  | { kind: 'pending' }
  /** Un incident de lecture, autre que l'absence du fichier. */
  | { kind: 'error' }
  | {
      kind: 'ready'
      moments: readonly HighlightMoment[]
      /** Le chrono du match est lu : les moments portent `start_match_ms`. */
      clockKnown: boolean
    }

export interface HighlightsAvailabilityInput {
  /** Le titre déclare la capacité `highlights` (bootstrap). */
  capability: boolean
  isPending: boolean
  error: unknown
  data: MatchHighlightsPage | undefined
}

/** sortedMoments ordonne par début de rejeu (stable, sur une copie). */
export function sortedMoments(moments: readonly HighlightMoment[]): HighlightMoment[] {
  return [...moments].sort((a, b) => a.start_replay_ms - b.start_replay_ms)
}

export function highlightsAvailability(input: HighlightsAvailabilityInput): HighlightsAvailability {
  const { capability, isPending, error, data } = input
  if (!capability) return { kind: 'hidden' }
  if (error) {
    const code = apiErrorCode(error)
    if (code === CODE_NOT_AVAILABLE) return { kind: 'pending' }
    if (code === CODE_CAPABILITY_ABSENT) return { kind: 'hidden' }
    return { kind: 'error' }
  }
  if (isPending || !data) return { kind: 'loading' }
  const moments = data.moments ?? []
  if (moments.length === 0) return { kind: 'empty' }
  return { kind: 'ready', moments: sortedMoments(moments), clockKnown: data.clock_known }
}

/**
 * momentClockMs : l'instant à écrire pour un moment, en millisecondes — le chrono du match quand il est lu
 * (le coup d'envoi se lit 0:00), sinon l'instant du rejeu. Un chrono à zéro est le coup d'envoi, pas une
 * absence : le test est sur `undefined`, jamais sur la valeur.
 */
export function momentClockMs(moment: HighlightMoment): number {
  return moment.start_match_ms ?? moment.start_replay_ms
}

/**
 * La recherche du lien « Voir dans le rejeu » : le début du moment sur l'axe du film (`clock=moment`, sans le
 * recul de cinq secondes des liens tactiques : les bornes d'un moment portent déjà leur amorce) et le joueur
 * du moment, que la caméra suit à l'ouverture. `t` et `follow` sont des chaînes (cf. la route du rejeu).
 */
export function momentReplayLinkSearch(moment: HighlightMoment): {
  t: string
  clock: 'moment'
  follow: string
} {
  return { t: String(moment.start_replay_ms), clock: 'moment', follow: moment.xuid }
}
