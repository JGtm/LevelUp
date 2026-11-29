/**
 * settingsMigration — LA REPRISE DES PRÉFÉRENCES D'AVANT LES PRÉRÉGLAGES SOUPLES, une fois, sans rien perdre.
 *
 * Les clés `replay-*` des réglages sont relues telles quelles (aucune ne change de nom) ; cette reprise ne règle que
 * ce qui change de sens ou disparaît :
 *
 *  1. LES TRACES DES VIES PRISES DU PRÉRÉGLAGE. Avant, trois traces (apparitions, morts, tueurs) sans clé écrite
 *     prenaient leur défaut du dernier préréglage choisi (« Combat » les allume : morts et tueurs ; « Déplacements » :
 *     apparitions), tant que les treize autres calques étaient encore à l'état de ce préréglage. Un préréglage
 *     couvre désormais ces traces lui-même et la règle de défaut a disparu : la reprise écrit une fois ce que la règle
 *     donnait, pour que la vue du lecteur reste la sienne ;
 *  2. LE GROUPE « VIES » NE SE REPLIE PLUS : la clé de son état replié est effacée ;
 *  3. (version 3, 2026-11-29) LE FILTRE UNIQUE DU FIL DEVIENT DES CASES : le filtre retenu se lit en cases à cocher
 *     (`feedFilterCarryOver`) sans écraser une case déjà posée, puis sa clé est effacée. Les réglages retirés ce jour-là
 *     (choix des familles de répliques, fréquence, « Objets non identifiés ») perdent leur clé : toutes les répliques
 *     s'affichent et les objets non identifiés ne se dessinent plus. Une vue enregistrée ou une épingle qui les porte est lue
 *     sans erreur, le réglage retiré écarté (`savedViews`, `quickAccess`) ;
 *
 * Les clés `replay-relief-lines.<fond>` et `replay-show-wall-plan` n'ont aucun lecteur (les traits du relief sont toujours
 * actifs sur le fond Relief) : elles restent où elles sont, ignorées.
 *
 * La vue active reste sous sa clé d'avant (`replay-view-preset`) : un préréglage s'y lit comme avant. Le préréglage
 * ne verrouille plus rien — si l'état s'en écarte, la vue est « modifiée », et rien n'est réécrit.
 *
 * IDEMPOTENTE : une marque de version est écrite à la fin ; passée la marque, la reprise ne touche plus à rien.
 * Aucune valeur n'est jamais réécrite par-dessus une clé existante.
 */
import { persistPreference, readStoredFlag, readStoredRaw, removePreference } from '@/lib/replay/preferenceStore'

import { casesOfLegacyFeedFilter } from './feedFilterCarryOver'
import { FEED_CATEGORY_KEYS } from './replayPreferences'
import { isPresetId, type PresetId } from './viewPresets'
import { VIEW_ACTIVE_KEY } from './settingsStore'

export const PREFS_VERSION_KEY = 'replay-prefs-version'
const PREFS_VERSION = '3'

/** L'ancienne clé de l'état replié du groupe « Vies ». */
const LIVES_GROUP_OPEN_KEY = 'replay-lives-group-open'

/** L'ancienne clé du filtre unique du fil. */
const LEGACY_FEED_FILTER_KEY = 'replay-feed-filter'

/** Les clés des réglages retirés : cinq familles de répliques, leur fréquence, « Objets non identifiés ». */
const RETIRED_KEYS: readonly string[] = [
  'replay-chatter-family-enemy',
  'replay-chatter-family-shields',
  'replay-chatter-family-squad-down',
  'replay-chatter-family-praise',
  'replay-chatter-family-other',
  'replay-chatter-frequency',
  'replay-show-unnamed-placements',
]

/** Les clés des six cases de lignes du fil, par identifiant de réglage. */
const FEED_CASE_KEYS = {
  feedKills: FEED_CATEGORY_KEYS.kills,
  feedObjectives: FEED_CATEGORY_KEYS.objectives,
  feedPickups: FEED_CATEGORY_KEYS.pickups,
  feedVehicles: FEED_CATEGORY_KEYS.vehicles,
  feedMedals: FEED_CATEGORY_KEYS.medals,
  feedAssists: FEED_CATEGORY_KEYS.assists,
} as const

/** Les trois traces des vies : leur clé, et les préréglages d'avant qui l'allumaient. */
const LEGACY_TRACES: ReadonlyArray<{ key: string; on: readonly PresetId[] }> = [
  { key: 'replay-show-spawns', on: ['deplacements'] },
  { key: 'replay-show-deaths', on: ['combat'] },
  { key: 'replay-show-killers', on: ['combat'] },
]

const ALL: readonly PresetId[] = ['complet', 'combat', 'deplacements', 'objectif']
const CARRIED: readonly PresetId[] = ['complet', 'combat', 'objectif']

/**
 * Les treize calques d'avant les vies : leur clé, leur défaut, et les préréglages d'avant qui les allumaient
 * (la table d'alors, figée ici : c'est elle que la reprise rejoue).
 */
const LEGACY_LAYERS: ReadonlyArray<{ key: string; def: boolean; on: readonly PresetId[] }> = [
  { key: 'replay-show-aim', def: true, on: ['complet', 'combat'] },
  { key: 'replay-show-trail', def: true, on: ALL },
  { key: 'replay-show-zones', def: true, on: ['complet', 'deplacements', 'objectif'] },
  { key: 'replay-show-weapon-pads', def: true, on: ['complet'] },
  { key: 'replay-show-ground-weapons', def: true, on: ['complet'] },
  { key: 'replay-show-vehicles', def: true, on: ['complet', 'combat'] },
  { key: 'replay-show-placements', def: true, on: ['complet'] },
  { key: 'replay-show-dropped-placements', def: true, on: ['complet'] },
  { key: 'replay-show-mode-objectives', def: true, on: CARRIED },
  { key: 'replay-show-flag-carries', def: true, on: CARRIED },
  { key: 'replay-show-vip-crown', def: true, on: CARRIED },
  { key: 'replay-show-skull-carrier', def: true, on: CARRIED },
  { key: 'replay-show-bomb-carrier', def: true, on: CARRIED },
]

/** Écrit, pour chaque trace sans clé, ce que le préréglage retenu lui donnait — si les treize autres calques en sont encore à lui. */
function carryTracesFromPreset(): void {
  const remembered = readStoredRaw(VIEW_ACTIVE_KEY)
  if (!isPresetId(remembered)) return
  const stillThePreset = LEGACY_LAYERS.every((l) => readStoredFlag(l.key, l.def) === l.on.includes(remembered))
  if (!stillThePreset) return
  for (const trace of LEGACY_TRACES) {
    if (trace.on.includes(remembered) && readStoredRaw(trace.key) === null) persistPreference(trace.key, 'true')
  }
}

/** Lit l'ancien filtre unique du fil en cases à cocher, sans écraser une case déjà posée, puis efface sa clé. */
function carryFeedFilterToCases(): void {
  const cases = casesOfLegacyFeedFilter(readStoredRaw(LEGACY_FEED_FILTER_KEY))
  if (cases !== null) {
    for (const [id, key] of Object.entries(FEED_CASE_KEYS)) {
      const on = cases[id as keyof typeof FEED_CASE_KEYS]
      if (on !== undefined && readStoredRaw(key) === null) persistPreference(key, String(on))
    }
  }
  removePreference(LEGACY_FEED_FILTER_KEY)
}

/** Reprend les préférences d'avant, une fois. */
export function migrateReplayPreferences(): void {
  const version = readStoredRaw(PREFS_VERSION_KEY)
  if (version === PREFS_VERSION) return
  // La version 2 a déjà repris les traces des vies : seule une préférence plus ancienne les rejoue.
  if (version !== '2') {
    carryTracesFromPreset()
    removePreference(LIVES_GROUP_OPEN_KEY)
  }
  carryFeedFilterToCases()
  for (const key of RETIRED_KEYS) removePreference(key)
  persistPreference(PREFS_VERSION_KEY, PREFS_VERSION)
}
