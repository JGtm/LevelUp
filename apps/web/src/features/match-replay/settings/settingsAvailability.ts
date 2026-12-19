/**
 * settingsAvailability — CE QUE LE MATCH, LE CADRE ET LE FOND PROPOSENT, réglage par réglage, déduit de la table
 * (`settingsTable`). RIEN N'EST MASQUÉ : un réglage sans objet sur ce match, ce cadre ou ce fond reste à sa place, grisé, et
 * dit pourquoi en une phrase (`availability`) ; une fille dont la mère est éteinte aussi.
 *
 * DEUX QUESTIONS DISTINCTES, deux fonctions :
 *  - `isProposed` : le match porte-t-il de quoi commander ce réglage ? Elle ne dépend que du film, du cadre et du
 *    fond posé, jamais d'une valeur. Les préréglages, l'état « modifié » et l'écriture de l'interrupteur maître ne regardent
 *    QUE les réglages proposés : un réglage sans objet ne rend pas une vue « modifiée » ;
 *  - `availability` : la commande est-elle utilisable maintenant, et sinon pourquoi ? Elle ajoute la dépendance à la mère
 *    (un choix de dessin n'a rien à dessiner quand son calque est éteint) et les affinages des vies (qui, quand : avec une
 *    trace allumée). Le compte « N sur M » d'une rubrique ne compte que les interrupteurs utilisables.
 *
 * LOGIQUE PURE : aucun React, aucun stockage.
 */
import type { MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'

import type { FilmLayerAvailability } from './filmLayerAvailability'
import {
  defOf, defsOfRubric,
  type RubricId, type SettingId, type SettingValue, type SettingValues,
} from './settingsTable'

/** L'état de la coupe d'étage tel que le relief le publie : rien, carte sans maillage, ou commande prête. */
export type FloorAvailability = 'none' | 'noMesh' | 'ready'

/** Tout ce que le match, le cadre et le fond proposent. */
export interface SettingsContext {
  film: FilmLayerAvailability
  /** Le cadre peut poser le fil des éliminations sur le plan (Cinéma). */
  planFeedAvailable: boolean
  /** La vue 3D est la vue choisie : la barre de score de la scène n'a d'objet qu'alors. */
  scene3dShown: boolean
  /** Les fonds que le match offre ; vide, il n'y a pas de choix. */
  backgroundOptions: readonly MapBackgroundVariant[]
  floor: FloorAvailability
  /** La fiche d'un joueur est ouverte : « Étage de la fiche ouverte » n'a de sens qu'alors. */
  floorFollowReady: boolean
  orientationAvailable: boolean
  soundAvailable: boolean
  /** Les lectures de la carte de chaleur : « éliminations » n'existe que si une mort est localisable. */
  heatKillsAvailable: boolean
  /** Le fil porte au moins une ligne d'objectif (un Assassin n'en a aucune). */
  feedObjectives: boolean
}

/** Le match porte-t-il de quoi commander ce réglage ? */
export function isProposed(id: SettingId, c: SettingsContext): boolean {
  const f = c.film
  switch (id) {
    case 'spawns': return f.lives.spawns
    case 'deaths': return f.lives.deaths
    case 'killers': return f.lives.killers
    case 'livesWho':
    case 'livesWhen': return f.lives.spawns || f.lives.deaths || f.lives.killers
    case 'forecast':
    case 'forecastDraw': return f.respawnForecast
    // Les répliques : la bulle et le fil se proposent dès que le film porte une réplique affichable ; l'icône de voix et la
    // voix, seulement quand une de ces répliques a une voix dans la langue (et, pour la voix, un son à régler).
    case 'chatterBubbles':
    case 'chatterFeed': return f.chatter.lines
    case 'chatterIcon': return f.chatter.voice
    case 'chatterVoice': return f.chatter.voice && c.soundAvailable
    case 'bg': return c.backgroundOptions.length > 0
    case 'floor': return c.floor !== 'none'
    case 'floorFollow': return c.floor === 'ready'
    case 'orientation': return c.orientationAvailable
    case 'zones': return f.zones
    case 'heatMode': return c.heatKillsAvailable
    case 'weaponPads': return f.weaponPads
    case 'groundWeapons':
    case 'groundSpecial':
    case 'groundStarting': return f.groundWeapons
    case 'vehicles': return f.vehicles
    case 'placements': return f.placements.drawable
    case 'placeDropped': return f.placements.drawable && f.placements.dropped
    case 'objectives': return f.modeObjectives
    case 'flags': return f.flagCarries
    case 'vip': return f.vipCrown
    case 'skull': return f.skullCarrier
    case 'bomb': return f.bombCarrier
    case 'planFeed': return c.planFeedAvailable
    case 'scoreBar': return c.scene3dShown
    case 'feedObjectives': return c.feedObjectives
    case 'sound':
    case 'catWeapon':
    case 'catGrenade':
    case 'catMelee':
    case 'catEquip': return c.soundAvailable
    default: return true
  }
}

/**
 * LES PHRASES D'UN RÉGLAGE GRISÉ, une par cause (le texte est dans `settings.i18n.ts`, `reasons`). `frame` dit que le CADRE
 * ne propose pas la chose ; `scene3d`, qu'elle n'existe que dans la vue 3D ; les trois dernières, ce qu'il faut allumer ou ouvrir d'abord ; toutes les autres, que le MATCH
 * ne la porte pas.
 */
export type ReasonCode =
  | 'lives' | 'forecast' | 'background' | 'mesh' | 'orientation' | 'zones' | 'heatKills' | 'pads' | 'groundWeapons'
  | 'vehicles' | 'placements' | 'dropped' | 'objectives' | 'flags' | 'vip' | 'skull' | 'bomb' | 'chatter' | 'voice'
  | 'sound' | 'feedObjectives'
  | 'frame' | 'scene3d'
  | 'livesTrace' | 'sheet' | 'parent'

/** Pourquoi un réglage est grisé ; `parent` nomme la mère à allumer quand c'est elle la cause. */
export interface Reason {
  code: ReasonCode
  parent?: SettingId
}

/** L'état d'utilisation d'un réglage : utilisable, ou grisé avec sa raison. */
export interface Availability {
  active: boolean
  reason: Reason | null
}

const ACTIVE: Availability = { active: true, reason: null }

/** La cause qui rend un réglage non proposé (le match ou le cadre ne le porte pas). */
function missingReason(id: SettingId, c: SettingsContext): ReasonCode {
  const f = c.film
  switch (id) {
    case 'spawns': case 'deaths': case 'killers': case 'livesWho': case 'livesWhen': return 'lives'
    case 'forecast': case 'forecastDraw': return 'forecast'
    case 'chatterBubbles': case 'chatterFeed': return 'chatter'
    case 'chatterIcon': return f.chatter.lines ? 'voice' : 'chatter'
    case 'chatterVoice': return !f.chatter.lines ? 'chatter' : !f.chatter.voice ? 'voice' : 'sound'
    case 'bg': return 'background'
    case 'floor': case 'floorFollow': return 'mesh'
    case 'orientation': return 'orientation'
    case 'zones': return 'zones'
    case 'planFeed': return 'frame'
    case 'scoreBar': return 'scene3d'
    case 'heatMode': return 'heatKills'
    case 'weaponPads': return 'pads'
    case 'groundWeapons': case 'groundSpecial': case 'groundStarting': return 'groundWeapons'
    case 'vehicles': return 'vehicles'
    case 'placements': return 'placements'
    case 'placeDropped': return f.placements.drawable ? 'dropped' : 'placements'
    case 'objectives': return 'objectives'
    case 'flags': return 'flags'
    case 'vip': return 'vip'
    case 'skull': return 'skull'
    case 'bomb': return 'bomb'
    case 'feedObjectives': return 'feedObjectives'
    default: return 'sound'
  }
}

/** La commande est-elle utilisable maintenant, et sinon pourquoi ? */
export function availability(id: SettingId, c: SettingsContext, values: SettingValues): Availability {
  if (!isProposed(id, c)) return { active: false, reason: { code: missingReason(id, c) } }
  // Une carte sans maillage de navigation propose la ligne d'étage, mais rien n'y est commandable.
  if (id === 'floor' && c.floor === 'noMesh') return { active: false, reason: { code: 'mesh' } }
  const def = defOf(id)
  if (def.parent && defOf(def.parent).control === 'toggle' && values[def.parent] === false) {
    return { active: false, reason: { code: 'parent', parent: def.parent } }
  }
  if (id === 'floorFollow' && !c.floorFollowReady) return { active: false, reason: { code: 'sheet' } }
  if (id === 'livesWho' || id === 'livesWhen') {
    const l = c.film.lives
    const traced = (values.spawns === true && l.spawns) || (values.deaths === true && l.deaths) || (values.killers === true && l.killers)
    if (!traced) return { active: false, reason: { code: 'livesTrace' } }
  }
  return ACTIVE
}

/** Les options d'un choix pour CE match (« éliminations » de la chaleur seulement avec une mort localisable). */
export function optionsOf(id: SettingId, c: SettingsContext): readonly string[] {
  const options = defOf(id).options ?? []
  if (id === 'heatMode') return c.heatKillsAvailable ? options : options.filter((o) => o !== 'kills')
  if (id === 'livesWho') return c.film.lives.followedKnown ? options : options.filter((o) => o !== 'followed')
  if (id === 'bg') return c.backgroundOptions
  return options
}

/** L'état de l'interrupteur maître d'une rubrique : ses interrupteurs utilisables, allumés sur total. */
export interface MasterState {
  on: number
  total: number
  state: 'all' | 'some' | 'none'
}

export function masterState(rubric: RubricId, c: SettingsContext, values: SettingValues): MasterState {
  const counted = defsOfRubric(rubric).filter((d) => d.master && availability(d.id, c, values).active)
  const on = counted.filter((d) => values[d.id] === true).length
  const total = counted.length
  return { on, total, state: on === 0 ? 'none' : on === total ? 'all' : 'some' }
}

/**
 * Ce que l'interrupteur maître écrit : chaque interrupteur proposé de la rubrique, à la valeur demandée — y compris une
 * fille dont la mère est éteinte, grisée mais que le maître allume avec elle.
 */
export function masterWrites(rubric: RubricId, c: SettingsContext, on: boolean): ReadonlyArray<readonly [SettingId, SettingValue]> {
  return defsOfRubric(rubric).filter((d) => d.master && isProposed(d.id, c)).map((d) => [d.id, on] as const)
}

/** L'état d'un réglage épinglé : proposé ou grisé, et pourquoi. */
export function pinStatus(id: SettingId, c: SettingsContext): { enabled: boolean; reason: 'frame' | 'match' | null } {
  if (isProposed(id, c)) return { enabled: true, reason: null }
  return { enabled: false, reason: id === 'planFeed' ? 'frame' : 'match' }
}

/**
 * LE MODE DE JEU, tel que le film le laisse lire : l'enjeu que le match porte. C'est la clé à laquelle une vue se
 * rattache (« pour les matchs à drapeau »), lue des capacités du film et non d'un nom de mode : elle ne dépend ni du
 * titre ni de la langue. Le premier enjeu porté l'emporte (un mode à drapeau porte aussi des zones).
 */
export const MATCH_MODE_KEYS = ['flag', 'skull', 'vip', 'bomb', 'zones', 'open'] as const
export type MatchModeKey = (typeof MATCH_MODE_KEYS)[number]

export function matchModeKey(f: FilmLayerAvailability): MatchModeKey {
  if (f.flagCarries) return 'flag'
  if (f.skullCarrier) return 'skull'
  if (f.vipCrown) return 'vip'
  if (f.bombCarrier) return 'bomb'
  if (f.modeObjectives) return 'zones'
  return 'open'
}
