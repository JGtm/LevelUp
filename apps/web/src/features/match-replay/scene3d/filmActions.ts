/**
 * filmActions.ts — LES GESTES DU JOUEUR, PAR VIE, tels que la scène 3D les lit.
 *
 * Adapté de `web/src/lib/replay/filmActions.ts` du dépôt de la scène (llampwall/infinite-theater-3d,
 * AGPL-3.0-only, termes additionnels de son NOTICE.md) : la jointure place -> vie et l'ordre de la liste sont
 * les siens, la scène indexe la même liste.
 *
 * Le décodeur publie les gestes (`gestures[]` : `melee`, `throwStart`) et les rechargements (`reloads[]`) sous
 * l'indice du joueur dans le film (`place`, le `filmIndex` du roster), pas sous un slot de piste ; la scène lit
 * par vie. Chaque place se résout donc en la vie que ce joueur a à l'image du message : celle qui a commencé
 * le plus récemment avant elle. Un message dont l'auteur n'a aucune vie à cette image est écarté : aucun slot
 * n'est deviné.
 *
 * L'ORDRE FAIT PARTIE DU CONTRAT : les gestes, puis les rechargements, chacun dans l'ordre du document. Un
 * rechargement écrit plusieurs fois à la même image (`copies`) ressort autant de fois en plus.
 */
import { botKey, rosterEntryKey } from '@/lib/replay/rosterLogic'

/** Un geste d'une vie sur l'axe des images, tel que la scène le lit. */
export interface FilmAction {
  /** Image du message, sur l'axe des pistes. */
  t: number
  /** Instant du message en millisecondes depuis l'origine de la grille. */
  ms: number
  /** Slot de la vie qui agit. */
  slot: number
  /** `reload`, `melee` ou `throwStart`. */
  kind: string
}

/** Ce que la dérivation lit du document stocké (le document servi ne porte pas `ms` ni `copies`). */
export interface FilmActionSource {
  roster?: { xuid?: string; bot?: boolean; name?: string; filmIndex: number }[] | null
  tracks?: { slot: number; xuid?: string; bot?: string; startFrame?: number }[] | null
  gestures?: { kind: string; ms: number; place: number; t: number }[] | null
  reloads?: { copies?: number; ms: number; place: number; t: number }[] | null
}

const RELOAD_KIND = 'reload'

interface Life {
  slot: number
  start: number
}

function livesByPlace(raw: FilmActionSource): Map<number, Life[]> {
  const byKey = new Map<string, Life[]>()
  for (const track of raw.tracks ?? []) {
    const key = track.xuid || (track.bot ? botKey(track.bot) : '')
    if (!key) continue
    const lives = byKey.get(key) ?? []
    lives.push({ slot: track.slot, start: track.startFrame ?? 0 })
    byKey.set(key, lives)
  }
  const out = new Map<number, Life[]>()
  for (const entry of raw.roster ?? []) {
    const lives = byKey.get(rosterEntryKey({ xuid: entry.xuid ?? '', bot: entry.bot, name: entry.name ?? '' }))
    if (lives) out.set(entry.filmIndex, [...lives].sort((a, b) => a.start - b.start))
  }
  return out
}

/** filmActionsOf : les gestes, puis les rechargements, chacun donné à la vie que son auteur a à son image. */
export function filmActionsOf(raw: FilmActionSource): FilmAction[] {
  const lives = livesByPlace(raw)
  const slotAt = (place: number, frame: number): number | undefined => {
    let slot: number | undefined
    for (const life of lives.get(place) ?? []) {
      if (life.start > frame) break
      slot = life.slot
    }
    return slot
  }
  const out: FilmAction[] = []
  for (const g of raw.gestures ?? []) {
    const slot = slotAt(g.place, g.t)
    if (slot !== undefined) out.push({ t: g.t, ms: g.ms, slot, kind: g.kind })
  }
  for (const r of raw.reloads ?? []) {
    const slot = slotAt(r.place, r.t)
    if (slot === undefined) continue
    for (let n = 0; n <= (r.copies ?? 0); n++) out.push({ t: r.t, ms: r.ms, slot, kind: RELOAD_KIND })
  }
  return out
}
