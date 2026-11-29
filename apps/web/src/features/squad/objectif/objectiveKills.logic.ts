/**
 * objectiveKills.logic — le modèle pur de la carte « Éliminations liées à l'objectif » : les matchs à
 * objectif mesurés du bloc, dans l'ordre du scope, et pour chaque joueur ses éliminations par match.
 *
 * Les valeurs (cumul, moyenne par match à objectif, éliminations par match) sont CELLES DU SERVEUR
 * (`block.objective_kills`) : ce modèle ne les recalcule pas, il les range sur un axe commun. Un joueur
 * absent d'un match (il n'y a pas joué) n'a pas de barre : `null`, jamais zéro.
 */
import type { SquadFormesBlock, SquadFormesObjectiveKills } from '@/lib/api/types'

export interface KillsMatch {
  matchId: string
  startTime?: string
  modeLabel?: string
}

export interface KillsPlayer {
  xuid: string
  entry: SquadFormesObjectiveKills
  /** Une valeur par match de l'axe : les éliminations, ou `null` (le joueur n'y a pas de mesure). */
  values: (number | null)[]
}

export interface ObjectiveKillsModel {
  matches: KillsMatch[]
  players: KillsPlayer[]
}

/** Les entrées du serveur rangées sur l'axe des matchs mesurés ; `null` quand il n'y a rien à dire. */
export function buildObjectiveKillsModel(block: SquadFormesBlock | null | undefined): ObjectiveKillsModel | null {
  const entries = (block?.objective_kills ?? []).filter((e) => e.measured_matches > 0)
  if (!block || entries.length === 0) return null
  const measured = new Set(entries.flatMap((e) => (e.matches ?? []).map((m) => m.match_id)))
  const matches: KillsMatch[] = (block.matches ?? [])
    .filter((m) => measured.has(m.match_id))
    .map((m) => ({ matchId: m.match_id, startTime: m.start_time, modeLabel: m.mode_label }))
  const players: KillsPlayer[] = entries.map((entry) => {
    const byMatch = new Map((entry.matches ?? []).map((m) => [m.match_id, m.kills]))
    return { xuid: entry.xuid, entry, values: matches.map((m) => byMatch.get(m.matchId) ?? null) }
  })
  return { matches, players }
}
