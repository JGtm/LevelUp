/**
 * botKillFeed.ts — LES ÉLIMINATIONS D'UN BOT, ÉCRITES AU FIL COMME CELLES D'UN HUMAIN.
 *
 * La base ne porte aucune élimination dont un bot est l'auteur : sans ce module, la fin de vie de sa victime
 * n'est revendiquée par aucune ligne et le fil écrit « X mort » sans tueur. Le film, lui, les date
 * (`doc.eliminations`, où la frontière a ramené la place du bot à sa clé `bot:<nom>`) : ce module en fait des
 * lignes de frag (« 343 Mickey > Madina97294 ») que `buildFeedEntries` apparie aux fins de vie de leurs victimes
 * comme toutes les autres. Les humains n'y entrent jamais : leurs frags sont déjà dans la base, les doubler
 * les compterait deux fois.
 *
 * L'ARME N'EST PAS LUE. Le film ne dit pas de quoi le bot a tué (l'élimination porte l'instant, les deux
 * joueurs, le tir à la tête et le frag parfait) ; la ligne n'a donc aucune icône d'arme. L'arme que le bot
 * tient à cet instant n'est pas celle du coup mortel (grenade, mêlée) : on ne la devine pas.
 *
 * Pur : ni React ni DOM.
 */
import { stripBotSuffix } from '@/lib/players/displayName'
import { frameToMs } from '@/lib/replay/replayLogic'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'
import { botKey, type ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { ReplayKill } from './killFeedLogic'
import { playersByKey } from './replayAntagonists'

/** Préfixe des clés de bot du film (`botKey`). */
const BOT_KEY_PREFIX = botKey('')

/** Ce que la lecture prend du document : les éliminations (clés du film) et la cadence. */
export type BotKillsDocument = Pick<ReplayDocumentReady, 'eliminations' | 'frameIntervalMs'>

/** Vrai pour une clé de bot du film, ou un joueur que le roster déclare bot. */
function isBotKey(key: string, byKey: ReadonlyMap<string, ReplayPlayer>): boolean {
  return key.startsWith(BOT_KEY_PREFIX) || byKey.get(key)?.bot === true
}

/** Le nom d'un joueur du roster : la feuille d'abord, le nom du film sinon ; vide quand aucun des deux n'existe. */
function nameOf(player: ReplayPlayer | undefined): string {
  return stripBotSuffix(player?.board?.gamertag ?? player?.filmName ?? '')
}

/**
 * botKillsForFeed — les éliminations DONT UN BOT EST L'AUTEUR, en lignes de frag sur l'axe du rejeu, sans arme.
 *
 * Une élimination de bot sans victime est ignorée : aucune victime n'est devinée. La victime est désignée par sa clé du
 * film (le xuid d'un humain, `bot:<nom>` pour un bot), la même que celle des fins de vie que le fil apparie.
 * `teamID` est l'équipe du film du tueur, ou `null` quand elle n'est pas un camp (équipe absente, ou -1 d'un mode sans
 * camps) : comme pour tout lecteur du film, `-1` n'est pas un camp et ne se compte jamais comme tel.
 * `tMs` est l'instant du film : il n'est jamais comparé aux médailles, qui n'appartiennent qu'à des humains.
 */
export function botKillsForFeed(doc: BotKillsDocument, players: readonly ReplayPlayer[]): ReplayKill[] {
  const byKey = playersByKey(players)
  const out: ReplayKill[] = []
  for (const e of doc.eliminations) {
    if (!isBotKey(e.xuid, byKey) || !e.victim) continue
    const killer = byKey.get(e.xuid)
    const victim = byKey.get(e.victim)
    const replayMs = frameToMs(e.t, doc)
    out.push({
      tMs: replayMs,
      replayMs,
      xuid: e.xuid,
      killerGamertag: nameOf(killer),
      teamID: killer?.team !== undefined && killer.team >= 0 ? killer.team : null,
      weaponKey: '',
      weaponLabel: '',
      weaponImageUrl: '',
      weaponTinted: false,
      assistState: '',
      assistGamertag: '',
      assistTeamID: null,
      killerDamagePct: null,
      assistDamagePct: null,
      victimXuid: victim?.xuid ?? e.victim,
      victimGamertag: nameOf(victim),
      medals: [],
    })
  }
  return out
}
