/**
 * knockbackSound.ts — LA POUSSÉE DU RÉPULSEUR, entendue à chaque fois que le film l'écrit.
 *
 * LA SOURCE est le document (schéma 94) : `knockbacks`, une entrée par joueur poussé, datée par la
 * paire de messages du film (`EquipmentObjectKnockedBack` puis `EquipmentKnockbackPlayer`). Le son
 * est CELUI DU RÉPULSEUR DÉJÀ LIVRÉ (`repulsor_kill`, ses trois variantes) : décision de
 * l'utilisateur, « le répulseur est déjà bon » — aucun son nouveau.
 *
 * DEUX DÉDOUBLONNAGES, et ils ne décident d'aucun fait (la poussée est publiée, on choisit seulement
 * combien de fois la faire entendre) :
 *  - UN SOUFFLE, UN SON. Un même usage pousse souvent plusieurs joueurs, écrits dans des paquets
 *    voisins : les poussées d'un même auteur à moins de `KNOCKBACK_SAME_BLAST_MS` de la précédente
 *    ne rejouent pas le son.
 *  - LE KILL SONNE DÉJÀ. Une poussée qui tue fait entendre le son du kill au répulseur
 *    (`KILL_SPRITE_SOUND_STEMS`, vignette `killfeed-56`) au même instant : la poussée se tait quand
 *    un kill au répulseur DU MÊME AUTEUR (le tueur est l'auteur de la poussée, par son xuid) est
 *    programmé à moins de `KNOCKBACK_KILL_DEDUP_MS`. Une poussée dont l'auteur n'est pas nommé ne
 *    se tait pas : on ne la rattache pas au kill d'un autre.
 */
import type { ElementParty } from '../model/playerPanelLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { frameToMs } from '../../../lib/replay/replayLogic'
import { buildLivesBySlot, lifeOfSlotAt } from '../model/livesPosition'
import { soundEvent, type ReplaySoundEvent } from './replaySoundVariants'
import { soundOwnersOf } from './soundOwners'

/** Le stem de la poussée : celui du kill au répulseur, déjà livré. */
export const KNOCKBACK_SOUND_STEM = 'repulsor_kill'

/** Fenêtre d'un même souffle, par auteur : un usage, un son. */
const KNOCKBACK_SAME_BLAST_MS = 300

/** Écart sous lequel un kill au répulseur programmé couvre déjà la poussée. Une image et demie. */
const KNOCKBACK_KILL_DEDUP_MS = 150

/** Un kill au répulseur déjà programmé sur la piste : son instant et son tueur. */
export interface RepulsorKillSound {
  ms: number
  xuid: string
  /** Les joueurs du son du kill : les poussés de ce souffle les rejoignent. */
  owners?: ElementParty[]
}

/**
 * knockbackSoundEvents — un son par souffle publié, sauf quand le kill au répulseur du même auteur et
 * du même instant le fait déjà entendre. `repulsorKills` sont les kills au répulseur DÉJÀ programmés
 * (la catégorie des armes coupée, il n'y en a aucun, et la poussée sonne seule).
 */
export function knockbackSoundEvents(
  doc: ReplayDocumentReady,
  repulsorKills: readonly RepulsorKillSound[],
): ReplaySoundEvent[] {
  const owners = soundOwnersOf(doc)
  const out: ReplaySoundEvent[] = []
  // Le son retenu de chaque auteur : un joueur poussé de plus par le même souffle en devient partie.
  const lastByAuthor = new Map<string, { ms: number; owners?: ElementParty[] }>()
  const lives = buildLivesBySlot(doc.tracks)
  const ordered = [...doc.knockbacks].sort((a, b) => a.t - b.t)
  for (const k of ordered) {
    const ms = frameToMs(k.t, doc)
    const author = k.by != null ? `by:${k.by}` : `pousse:${k.slot}`
    const last = lastByAuthor.get(author)
    const parties = [...owners.slot(k.slot, k.t), ...(k.by != null ? owners.slot(k.by, k.t) : [])]
    if (last !== undefined && ms - last.ms < KNOCKBACK_SAME_BLAST_MS) {
      last.owners?.push(...parties)
      continue
    }
    const xuid = k.by != null ? lifeOfSlotAt(lives, k.by, k.t)?.xuid : undefined
    const kill = xuid
      ? repulsorKills.find((e) => e.xuid === xuid && Math.abs(e.ms - ms) <= KNOCKBACK_KILL_DEDUP_MS)
      : undefined
    if (kill) kill.owners?.push(...parties)
    else out.push(soundEvent(ms, KNOCKBACK_SOUND_STEM, parties))
    lastByAuthor.set(author, { ms, owners: kill ? kill.owners : parties })
  }
  return out
}
