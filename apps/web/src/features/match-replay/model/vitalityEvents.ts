/**
 * vitalityEvents.ts — CE QUE LA VITALITÉ D'UN JOUEUR A FAIT DE NEUF, lu dans les deux dernières mesures. Sans React.
 *
 * Le flux de vitalité est différentiel : une mesure n'est transmise que lorsque la grandeur change, et sa date
 * est celle du changement (`PlayerState.shield.age`). La mesure d'avant se relit dans la même vie, une image
 * avant elle (`heldReading`) : leur différence dit le sens du changement. Une perte récente est un COUP REÇU, un
 * bouclier tombé à zéro est un BRIS, un bouclier qui remonte est une RECHARGE. Rien n'est ajouté aux lectures
 * de la fiche : ce module ne fait que comparer deux mesures qu'elle lit déjà.
 *
 * Les âges sont en images (-1 : aucun événement dans la fenêtre) ; les fenêtres, en images aussi, viennent de la
 * scène (`useCardScene`). Une valeur non mesurée n'est jamais comparée : sans deux mesures, aucun événement.
 */
import { heldReading, type HeldReading } from '../../../lib/replay/replayLogic'
import type { ReplayTrackReady } from '../../../lib/replay/replayNormalize'
import type { PlayerState } from '../../../lib/replay/playerState'

/** Les fenêtres des événements de vitalité, en images. */
export interface VitalityWindows {
  /** Durée d'un coup reçu (halo). */
  hit: number
  /** Durée du bris de bouclier (flash de la barre). */
  brk: number
  /** Une mesure de bouclier plus récente que cela, et en hausse, est une recharge en cours. */
  recharge: number
  /**
   * Jusqu'où, en images, la mesure d'avant se cherche en amont de la dernière. Le report n'a pas de limite dans une
   * vie (non retransmis veut dire inchangé), mais la recherche remonte les points un à un : sans borne, une grandeur
   * jamais transmise la ferait remonter toute la vie à chaque image. Au-delà, le joueur est dit apparu plein.
   */
  lookback: number
}

/** Ce que la vitalité a fait de neuf à une image. */
export interface VitalityEvents {
  /** Images écoulées depuis la dernière perte de bouclier ou de santé ; -1 hors fenêtre. */
  hitAge: number
  /** Images écoulées depuis le bris du bouclier ; -1 hors fenêtre. */
  breakAge: number
  /** Le bouclier remonte, sans être plein. */
  recharging: boolean
}

/** Aucun événement : la valeur partagée d'une fiche calme. */
export const NO_VITALITY_EVENTS: VitalityEvents = Object.freeze({ hitAge: -1, breakAge: -1, recharging: false })

/** Le bouclier à partir duquel il est dit vide : une mesure nulle. */
const EMPTY = 0.001

/**
 * previousOf rend la mesure d'avant celle de `current`, dans la même vie. Sans mesure plus ancienne, le joueur est
 * apparu plein : la valeur d'avant est 1 (le flux ne retransmet pas le plein du départ). La recherche est bornée par
 * `VitalityWindows.lookback`.
 */
function previousOf(
  life: ReplayTrackReady,
  frame: number,
  current: HeldReading,
  lookback: number,
  pick: (p: { sh?: number; hp?: number }) => number | undefined,
): number {
  return heldReading(life.points, frame - current.age - 1, pick, lookback)?.value ?? 1
}

/**
 * vitalityEventsAt compare la dernière mesure du bouclier et celle de la santé à la précédente. Un joueur mort,
 * ou dont le document ne porte pas la vitalité, n'a aucun événement.
 */
export function vitalityEventsAt(
  state: Pick<PlayerState, 'alive' | 'life' | 'shield' | 'health'>,
  frame: number,
  windows: VitalityWindows,
): VitalityEvents {
  const { life, shield, health } = state
  if (!state.alive || !life) return NO_VITALITY_EVENTS
  let hitAge = -1
  let breakAge = -1
  let recharging = false
  if (shield && shield.age <= Math.max(windows.hit, windows.brk, windows.recharge)) {
    const before = previousOf(life, frame, shield, windows.lookback, (p) => p.sh)
    if (shield.value < before) {
      if (shield.age <= windows.hit) hitAge = shield.age
      if (shield.value <= EMPTY && before > EMPTY && shield.age <= windows.brk) breakAge = shield.age
    } else if (shield.value > before && shield.value < 1 && shield.age <= windows.recharge) {
      recharging = true
    }
  }
  if (health && health.age <= windows.hit) {
    const before = previousOf(life, frame, health, windows.lookback, (p) => p.hp)
    if (health.value < before) hitAge = hitAge < 0 ? health.age : Math.min(hitAge, health.age)
  }
  if (hitAge < 0 && breakAge < 0 && !recharging) return NO_VITALITY_EVENTS
  return { hitAge, breakAge, recharging }
}
