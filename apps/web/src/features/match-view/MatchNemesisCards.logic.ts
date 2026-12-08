/**
 * MatchNemesisCards.logic — némésis et souffre-douleur du joueur de la page du match.
 *
 * DEUX LECTURES, UNE SEULE FONCTION DE COMPTE (`lib/antagonists`, celle du rejeu), au dernier instant :
 *  - `readFilmAntagonists`, quand le rejeu du match existe : le MÊME modèle, le MÊME fil et la MÊME fabrique que la
 *    page de rejeu (`buildReplayModel`, `createReplayAntagonists`). Les bots comptent, dans les deux rôles : leurs
 *    éliminations viennent du film, que la base n'écrit pas. La page et le rejeu rendent le même titulaire ;
 *  - `readMatchAntagonists`, repli NOMMÉ quand le match n'a pas de rejeu (ou que le joueur n'y figure pas) : les
 *    éliminations du fil `combat_tab.highlight_events`. Le fil de la base ne désigne un bot par aucun xuid et n'écrit
 *    aucune élimination dont un bot est l'auteur : sans film, la page ne voit pas les bots ; ce n'est pas une règle de
 *    jeu, c'est ce que ce fil porte. Le fil peut porter une même élimination en double : la fonction commune écarte
 *    les doublons (même tueur, même victime, même instant).
 *
 * Règles de lecture du fil de la base (repli) :
 *  - seule une élimination (`kill`) qui nomme son tueur ET sa victime par un xuid est comptée ;
 *  - une ligne dont le tueur ou la victime est un bot n'a pas de xuid pour lui : elle n'est pas
 *    comptée (le fil ne permet pas de nommer ce bot comme antagoniste) ;
 *  - est adversaire tout autre joueur que le joueur de la page qui n'est pas de son camp
 *    (`team_side` du tableau de score) ; sans camp connu pour le joueur, tout autre joueur ;
 *    un joueur absent du tableau de score n'est pas du camp du joueur.
 */
import {
  readFilmAntagonists,
  type FilmAntagonist,
  type FilmAntagonistsReading,
} from '@/features/match-replay/matchPageAntagonists'
import { buildAntagonists, type AntagonistKill } from '@/lib/antagonists/antagonists'
import type { MatchHighlightEvent, MatchScoreboardRow, MatchViewHeader } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { displayPlayerName } from '@/lib/players/displayName'
import type { ReplayMatchContext } from '@/lib/replay/replayMatchContext'
import type { ReplayDocumentReady } from '@/lib/replay/replayNormalize'

export type MatchAntagonist = FilmAntagonist
export type MatchAntagonistsReading = FilmAntagonistsReading

/** Éliminations du fil dont le tueur et la victime ont un xuid, avec le nom que porte le fil. */
function collectKills(events: readonly MatchHighlightEvent[]): {
  kills: AntagonistKill[]
  nameByXuid: Map<string, string>
} {
  const kills: AntagonistKill[] = []
  const nameByXuid = new Map<string, string>()
  for (const e of events) {
    if ((e.event_type ?? '').toLowerCase() !== 'kill') continue
    if (!e.actor_xuid || !e.victim_xuid || e.event_time_ms == null) continue
    kills.push({ killer: e.actor_xuid, victim: e.victim_xuid, t: e.event_time_ms })
    if (e.actor_gamertag && !nameByXuid.has(e.actor_xuid)) nameByXuid.set(e.actor_xuid, e.actor_gamertag)
    if (e.victim_gamertag && !nameByXuid.has(e.victim_xuid)) nameByXuid.set(e.victim_xuid, e.victim_gamertag)
  }
  return { kills, nameByXuid }
}

export function readMatchAntagonists(
  events: readonly MatchHighlightEvent[],
  scoreboard: readonly MatchScoreboardRow[],
  meXUID: string | null,
): MatchAntagonistsReading {
  if (!meXUID) return { nemesis: null, bully: null }

  const sideByXuid = new Map<string, string | null>()
  const nameByXuid = new Map<string, string>()
  for (const r of scoreboard) {
    sideByXuid.set(r.xuid, r.team_side ?? null)
    if (r.gamertag) nameByXuid.set(r.xuid, r.gamertag)
  }
  const allyTeam = sideByXuid.get(meXUID) ?? null
  const isFoe = (xuid: string): boolean => xuid !== meXUID && (allyTeam == null || sideByXuid.get(xuid) !== allyTeam)

  const fil = collectKills(events)
  const at = buildAntagonists(fil.kills, meXUID, isFoe).at(Number.POSITIVE_INFINITY)
  const named = (xuid: string, count: number): MatchAntagonist => ({
    xuid,
    gamertag: displayPlayerName(nameByXuid.get(xuid) ?? fil.nameByXuid.get(xuid), xuid),
    count,
  })
  return {
    nemesis: at.nemesis ? named(at.nemesis.holder, at.nemesis.count) : null,
    bully: at.victim ? named(at.victim.holder, at.victim.count) : null,
  }
}

/** Ce qu'il faut pour lire les antagonistes d'un joueur du match, rejeu compris. */
export interface PageAntagonistsSource {
  /** Document du rejeu du match, quand il existe. */
  replayDoc: ReplayDocumentReady | null | undefined
  header: MatchViewHeader
  events: readonly MatchHighlightEvent[]
  scoreboard: readonly MatchScoreboardRow[]
  locale: Locale
}

/**
 * readPageAntagonists : la lecture unique de la page du match, pour n'importe quel joueur (`subjectXUID`) : le
 * rejeu quand il existe et que le joueur y figure (les bots comptent), sinon le repli sur le fil de la base.
 * Les cartes de la page et le panneau de détail du joueur passent tous deux par elle.
 */
export function readPageAntagonists(source: PageAntagonistsSource, subjectXUID: string | null): MatchAntagonistsReading {
  const { replayDoc, header, events, scoreboard, locale } = source
  if (replayDoc) {
    const context: ReplayMatchContext = {
      header,
      scoreboard: [...scoreboard],
      highlight_events: [...events],
      media: { media_items: [] },
      source_unavailable: false,
    }
    const fromFilm = readFilmAntagonists(replayDoc, context, subjectXUID, locale)
    if (fromFilm) return fromFilm
  }
  return readMatchAntagonists(events, scoreboard, subjectXUID)
}
