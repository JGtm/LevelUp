/**
 * Fixtures partagées des tests d'ExplorerMatchesTable (tableau local, colonnes) : une ligne de match, un lot de lignes,
 * les capacités du titre courant et l'état de départ du titre et de la préférence « Waypoint ».
 */
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'
import type { ExplorerMatchRow } from '@/lib/api/types'

/** Force les capabilities du titre courant (fail-open par défaut sinon —
 *  cf. useCapability). Miroir du pattern SquadNetLivesChart.test.tsx. */
export function setTitleCaps(caps: string[]) {
  useAppShellStore.setState({
    currentTitleSlug: 'test_title',
    availableTitles: [
      {
        slug: 'test_title',
        name: 'Test',
        status: 'active',
        capabilities: caps,
        is_default: true,
        effective_hp_to_kill: 225,
        provides_damage_taken: true,
        provides_team_mmr: true,
        provides_max_killing_spree: true,
        offensive_conversion_p80: 0.9,
        defensive_resistance_p80: 1.65,
      },
    ],
  })
}

/** État par défaut (déterministe — n'assume rien de la valeur hydratée depuis
 *  localStorage) : titre par défaut fail-open + préférence Waypoint ON. */
export function resetTitleAndWaypointPref() {
  useAppShellStore.setState({ currentTitleSlug: 'titre_defaut', availableTitles: [] })
  useSettingsDraftStore.setState((s) => ({
    localUiPrefs: { ...s.localUiPrefs, showWaypointColumn: true },
  }))
}

export function makeRow(i: number, overrides: Partial<ExplorerMatchRow> = {}): ExplorerMatchRow {
  return {
    match_id: `match-${i}`,
    start_time: '2026-05-26T12:00:00Z',
    start_time_label: `2026-05-26 12:0${i}`,
    map_ui: `Map${i}`,
    mode_ui: 'Slayer',
    playlist_label: 'Quick Play',
    outcome: 'win',
    outcome_code: 2,
    score_label: '50-30',
    is_with_friends: false,
    experience_type_label: 'PvP',
    kills: 10,
    deaths: 5,
    assists: 3,
    kda: 2.1,
    ...overrides,
  }
}

export function makeRows(n: number): ExplorerMatchRow[] {
  return Array.from({ length: n }, (_, i) => makeRow(i + 1))
}

