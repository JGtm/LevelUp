/**
 * soundOwners.ts — À QUI EST CHAQUE SON, et ce que « Seul » / « Masquer » en font entendre.
 *
 * AUCUNE RÈGLE ICI : les parties d'un son sont celles des calques (`focusFilter.ts`), et la
 * décision est leur prédicat unique, `ownershipShown`. Un son s'entend dès que l'un de ses joueurs
 * est affiché ; un son à personne, ou dont le joueur ne se lit pas, reste.
 *
 * Les parties s'écrivent À LA CONSTRUCTION de la piste (le slot lu à l'instant du son : il est
 * réattribué d'une vie à l'autre), indépendamment de qui est masqué ; le filtre passe ensuite, à la
 * lecture et à l'export.
 */
import type { ReplayDocumentReady, ReplayVehicleTrackReady } from '../../../lib/replay/replayNormalize'
import { destructionParties, slotParty } from '../model/focusFilter'
import { buildLivesBySlot } from '../model/livesPosition'
import { ownershipShown, partyOf, type ElementParty, type HiddenPlayers } from '../model/playerPanelLogic'

/** Le son n'est à personne : annonceur, zone, socle, bombe armée. */
export const NO_OWNER: ElementParty[] = []

export interface SoundOwnerResolver {
  /** Le joueur qui tient ce slot à cette image ; `xuid` quand le document le nomme aussi. */
  slot: (slot: number, frame: number, xuid?: string) => ElementParty[]
  /** Les joueurs que le document nomme par leur xuid. */
  xuids: (...xuids: (string | undefined)[]) => ElementParty[]
  /** Les occupants d'un véhicule détruit et celui qui l'a détruit. */
  destruction: (track: ReplayVehicleTrackReady, frame: number) => ElementParty[]
}

function present(parties: (ElementParty | null)[]): ElementParty[] {
  return parties.filter((p): p is ElementParty => p !== null)
}

const NO_TRACKS: ReplayDocumentReady['tracks'] = []

/** Les vies par slot d'un document, rangées une fois pour tous les producteurs de sons. */
const LIVES = new WeakMap<ReplayDocumentReady['tracks'], ReturnType<typeof buildLivesBySlot>>()

function livesOf(tracks: ReplayDocumentReady['tracks']): ReturnType<typeof buildLivesBySlot> {
  let bySlot = LIVES.get(tracks)
  if (!bySlot) {
    bySlot = buildLivesBySlot(tracks)
    LIVES.set(tracks, bySlot)
  }
  return bySlot
}

export function soundOwnersOf(doc: ReplayDocumentReady): SoundOwnerResolver {
  // Rangées à la première lecture : un producteur sans rien à dater ne lit pas les pistes.
  const lives = () => livesOf(doc.tracks ?? NO_TRACKS)
  return {
    slot: (slot, frame, xuid) => present([partyOf(slotParty(lives(), slot, frame)?.life, xuid)]),
    xuids: (...xuids) => present(xuids.map((x) => partyOf(undefined, x))),
    destruction: (track, frame) => destructionParties(lives(), track, frame),
  }
}

/** Le prédicat « ce son s'entend », pour l'ensemble des joueurs masqués. */
export function audibleBy(hidden: HiddenPlayers | null): (event: { owners?: ElementParty[] }) => boolean {
  const shown = ownershipShown(hidden)
  if (!shown) return () => true
  return (event) => shown(event.owners ?? NO_OWNER)
}
