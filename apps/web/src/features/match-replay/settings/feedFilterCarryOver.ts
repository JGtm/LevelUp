/**
 * feedFilterCarryOver — L'ANCIEN FILTRE UNIQUE DU FIL, lu en cases à cocher : avant le 2026-11-29, le fil montrait UNE
 * famille à la fois (Tout, Éliminations, Objectifs, Armes et bonus, Véhicules, Médailles, Assistances, Répliques). Un filtre
 * retenu par le lecteur, dans le navigateur ou dans une vue enregistrée, se reprend en cases : « Tout » laisse toutes les cases
 * cochées, une famille ne laisse cochée que la sienne. Répliques décoche les six cases de lignes et laisse « Lignes dans le
 * fil » (l'autre nom de la case Répliques) comme il est.
 *
 * LOGIQUE PURE : aucun React, aucun stockage. Le lecteur d'une vue enregistrée (`savedViews`) et la reprise des préférences
 * (`settingsMigration`) la partagent.
 */
import type { SettingId } from './settingsTable'

/** Les six cases de lignes du fil, chacune avec la famille de l'ancien filtre qui l'isolait. */
const CASES: ReadonlyArray<{ id: SettingId; legacy: string }> = [
  { id: 'feedKills', legacy: 'kills' },
  { id: 'feedObjectives', legacy: 'objectives' },
  { id: 'feedPickups', legacy: 'pickups' },
  { id: 'feedVehicles', legacy: 'vehicles' },
  { id: 'feedMedals', legacy: 'medals' },
  { id: 'feedAssists', legacy: 'assists' },
]

/** Les valeurs des cases que dit l'ancien filtre ; `null` pour une valeur que l'ancien filtre n'a jamais portée. */
export function casesOfLegacyFeedFilter(filter: unknown): Partial<Record<SettingId, boolean>> | null {
  if (typeof filter !== 'string') return null
  if (filter !== 'tout' && filter !== 'replies' && !CASES.some((c) => c.legacy === filter)) return null
  return Object.fromEntries(CASES.map((c) => [c.id, filter === 'tout' || c.legacy === filter]))
}
