/**
 * matchRoleTimeline.logic — logique pure de la carte « MVP / LVP au fil du match ».
 *
 * Le serveur sert les tranches (le titulaire de chaque rôle à la fin de chaque tranche, sur les statistiques
 * cumulées depuis le coup d'envoi) et, par joueur, le temps passé MVP, LVP et classé. Ce module en tire :
 *   - une case par joueur et par tranche (rôle tenu, ou vide avant l'arrivée du joueur) ;
 *   - les temps par rôle, en secondes, lus chez le serveur (jamais recalculés depuis les cases : la dernière
 *     tranche est alignée sur le badge de fin de match côté serveur) ;
 *   - les trois repères Début, Milieu, Fin ;
 *   - l'ordre des joueurs, celui du tableau des scores, bots compris.
 *
 * `null` = pas de carte (le titre ne sert pas la mesure). `empty` = bloc en pointillé : jamais une grille
 * vide, jamais un zéro.
 */
import type { MatchRoleTimeline, MatchScoreboardRow } from '@/lib/api/types'
import type { RoleKey } from '@/lib/charts/roles/model'

import { orderedScoreboardRows } from './MatchScoreboard.logic'

const MS_PER_SECOND = 1000

/** Nombre de repères de phase : Début, Milieu, Fin. */
export const ROLE_PHASE_COUNT = 3

/**
 * Hauteur plancher du corps de la carte, en pixels : celle d'une grille de huit joueurs (repères de phase +
 * huit lignes). La grille et les deux blocs sans rôle la prennent, pour que la carte ne change pas de taille.
 */
export const ROLE_TIMELINE_MIN_HEIGHT_PX = 232

/** 0 = début, 1 = milieu, 2 = fin. */
export type RolePhase = 0 | 1 | 2

export interface RoleGridCellModel {
  /** `<xuid>:<index de tranche>`. */
  key: string
  /** Rôle tenu à la fin de la tranche ; `null` avant l'arrivée du joueur au classement. */
  role: RoleKey | null
  startMs: number
  endMs: number
  phase: RolePhase
}

export interface RoleGridPlayerModel {
  xuid: string
  gamertag: string
  isMe: boolean
  isBot: boolean
  cells: RoleGridCellModel[]
  /** Secondes passées dans chaque rôle ; `none` = temps classé moins MVP et LVP. */
  totals: Record<RoleKey, number>
}

export type RoleTimelineModel =
  | {
      kind: 'grid'
      rows: RoleGridPlayerModel[]
      /** Nombre de tranches de chaque phase (somme = nombre de tranches). */
      phaseCounts: [number, number, number]
      estimated: boolean
    }
  | { kind: 'empty'; reason: 'no_film' | 'unmeasured' }

/** Phase de la tranche `index` parmi `count` : trois tiers, le reste tombant dans le milieu puis la fin. */
export function phaseOfSlice(index: number, count: number): RolePhase {
  if (count <= 0) return 0
  return Math.min(ROLE_PHASE_COUNT - 1, Math.floor((index * ROLE_PHASE_COUNT) / count)) as RolePhase
}

/**
 * Le modèle de la carte, ou `null` quand le serveur n'a pas servi le bloc (titre sans la mesure : la carte
 * est absente). Un joueur mesuré que le tableau des scores ne nomme pas est écarté : sans nom, sa ligne
 * ne se lirait pas.
 */
export function buildRoleTimelineModel(
  block: MatchRoleTimeline | undefined,
  scoreboard: readonly MatchScoreboardRow[],
): RoleTimelineModel | null {
  if (!block) return null
  if (block.status === 'no_film') return { kind: 'empty', reason: 'no_film' }
  const slices = block.slices ?? []
  const players = new Map((block.players ?? []).map((p) => [p.xuid, p]))
  if (block.status !== 'measured' || slices.length === 0 || players.size === 0) {
    return { kind: 'empty', reason: 'unmeasured' }
  }

  const rows: RoleGridPlayerModel[] = []
  for (const line of orderedScoreboardRows(scoreboard)) {
    const time = players.get(line.xuid)
    if (!time) continue
    rows.push({
      xuid: line.xuid,
      gamertag: line.gamertag,
      isMe: line.is_me,
      isBot: line.is_bot === true,
      cells: slices.map((s, i) => ({
        key: `${line.xuid}:${i}`,
        role:
          s.start_ms < time.joined_ms
            ? null
            : s.mvp_xuid === line.xuid
              ? 'mvp'
              : s.lvp_xuid === line.xuid
                ? 'lvp'
                : 'none',
        startMs: s.start_ms,
        endMs: s.end_ms,
        phase: phaseOfSlice(i, slices.length),
      })),
      totals: {
        mvp: time.mvp_ms / MS_PER_SECOND,
        lvp: time.lvp_ms / MS_PER_SECOND,
        none: Math.max(0, time.ranked_ms - time.mvp_ms - time.lvp_ms) / MS_PER_SECOND,
      },
    })
  }
  if (rows.length === 0) return { kind: 'empty', reason: 'unmeasured' }

  const phaseCounts: [number, number, number] = [0, 0, 0]
  for (let i = 0; i < slices.length; i++) phaseCounts[phaseOfSlice(i, slices.length)] += 1
  return { kind: 'grid', rows, phaseCounts, estimated: block.estimated === true }
}
