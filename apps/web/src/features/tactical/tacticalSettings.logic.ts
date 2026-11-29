/**
 * tacticalSettings.logic — LA TABLE DES RÉGLAGES DU PLAN et ce qui rend chacun disponible ou grisé. Pur : aucun React, aucune langue
 * (les raisons sont des identifiants que `tacticalSettingsText` met en mots).
 *
 * DOUZE RÉGLAGES EN TROIS RUBRIQUES :
 *   - Lecture  : la lecture, la zone tenue (fille de la lecture), les joueurs, les vies, la réapparition (fille des vies) ;
 *   - Carte    : le fond, la coupe par étage, l'orientation ;
 *   - Calques  : la chaleur, les tueurs et victimes, les coéquipiers et trajets, les zones nommées — sous un maître.
 *
 * RIEN N'EST MASQUÉ : un réglage sans objet reste à sa place, grisé, avec UNE raison. Les raisons viennent de ce que l'écran sait
 * (la carte, le titre, la composition, la zone choisie, la lecture) et jamais d'un identifiant de titre.
 */

import { LECTURE_REAPPARITIONS } from './reapparitions.logic'

/** Les réglages du panneau, dans l'ordre où ils s'affichent. */
export type TacticalSettingId =
  | 'reading'
  | 'held'
  | 'who'
  | 'lives'
  | 'respawn'
  | 'background'
  | 'floor'
  | 'orient'
  | 'heat'
  | 'killers'
  | 'mates'
  | 'zones'

export type TacticalRubricId = 'reading' | 'map' | 'layers'

/** Une ligne du panneau : son réglage, sa rubrique, et le réglage dont elle dépend (retrait commun). */
export interface TacticalRowDef {
  id: TacticalSettingId
  rubric: TacticalRubricId
  child?: true
}

export const TACTICAL_ROWS: readonly TacticalRowDef[] = [
  { id: 'reading', rubric: 'reading' },
  { id: 'held', rubric: 'reading', child: true },
  { id: 'who', rubric: 'reading' },
  { id: 'lives', rubric: 'reading' },
  { id: 'respawn', rubric: 'reading', child: true },
  { id: 'background', rubric: 'map' },
  { id: 'floor', rubric: 'map' },
  { id: 'orient', rubric: 'map' },
  { id: 'heat', rubric: 'layers' },
  { id: 'killers', rubric: 'layers' },
  { id: 'mates', rubric: 'layers' },
  { id: 'zones', rubric: 'layers' },
]

export const TACTICAL_RUBRICS: readonly TacticalRubricId[] = ['reading', 'map', 'layers']

/** Les calques qui s'allument et s'éteignent, sous le maître de leur rubrique. */
export const TACTICAL_LAYERS = ['heat', 'killers', 'mates', 'zones'] as const
export type TacticalLayerId = (typeof TACTICAL_LAYERS)[number]

/** Ce que l'écran sait, et dont dépend la disponibilité de chaque réglage. */
export interface TacticalPanelContext {
  /** Le titre mesure les réapparitions (capacité `spawn_forecast`). */
  forecast: boolean
  /** La carte porte des zones nommées. */
  hasZones: boolean
  /** La carte porte un maillage de navigation : des étages à couper. */
  hasMesh: boolean
  /** La carte offre un relief lisible parmi ses fonds. */
  hasRelief: boolean
  /** La carte porte un relief que la lecture ou le calcul a rendu illisible : le plan est posé à sa place. */
  reliefFailed: boolean
  /** La carte porte une image de plan. */
  hasPlan: boolean
  /** Une composition d'escouade est choisie dans la barre de filtres. */
  squad: boolean
  /** La lecture affichée est « Réapparitions adverses ». */
  reapparitions: boolean
  /** Une zone est choisie sur le plan. */
  zoneChosen: boolean
}

/** La raison d'un réglage grisé ; `tacticalSettingsText` la dit en une phrase. */
export type TacticalReason =
  | 'noMesh'
  | 'noRelief'
  | 'reliefFailed'
  | 'noPlan'
  | 'noZones'
  | 'noForecast'
  | 'noSquad'
  | 'otherReading'
  | 'readingNoLayer'
  | 'readingDrawsZones'
  | 'needsReappReading'
  | 'noZoneChosen'

export interface TacticalAvailability {
  active: boolean
  reason?: TacticalReason
}

const OK: TacticalAvailability = { active: true }

function off(reason: TacticalReason): TacticalAvailability {
  return { active: false, reason }
}

/** La disponibilité d'un réglage : active, ou grisée avec sa raison. */
export function availability(id: TacticalSettingId, ctx: TacticalPanelContext): TacticalAvailability {
  const { reapparitions } = ctx
  switch (id) {
    case 'who':
      return reapparitions ? off('otherReading') : OK
    case 'lives':
    case 'respawn':
      if (!ctx.forecast) return off('noForecast')
      return reapparitions ? off('otherReading') : OK
    case 'held':
      if (!ctx.hasZones) return off('noZones')
      return reapparitions ? OK : off('needsReappReading')
    case 'floor':
      return ctx.hasMesh ? OK : off('noMesh')
    case 'heat':
      return reapparitions ? off('readingNoLayer') : OK
    case 'killers':
    case 'mates':
      if (reapparitions) return off('readingNoLayer')
      return ctx.zoneChosen ? OK : off('noZoneChosen')
    case 'zones':
      if (reapparitions) return off('readingDrawsZones')
      return ctx.hasZones ? OK : off('noZones')
    default:
      return OK
  }
}

/**
 * Une option qui ne peut pas être choisie : elle reste proposée, grisée, avec sa raison. « Escouade » sans composition n'en est PAS une :
 * elle reste cliquable, et le clic ouvre le sélecteur de la barre de filtres.
 */
export function optionReason(id: 'reading' | 'background', value: string, ctx: TacticalPanelContext): TacticalReason | undefined {
  if (id === 'reading' && value === LECTURE_REAPPARITIONS && !ctx.forecast) return 'noForecast'
  if (id === 'background' && value === 'plan' && !ctx.hasPlan) return 'noPlan'
  if (id === 'background' && value === 'relief' && !ctx.hasRelief) return ctx.reliefFailed ? 'reliefFailed' : 'noRelief'
  return undefined
}

/** Les calques que la lecture et la carte laissent allumer : ceux que le maître commande. */
export function availableLayers(ctx: TacticalPanelContext): TacticalLayerId[] {
  return TACTICAL_LAYERS.filter((id) => availability(id, ctx).active)
}

export interface LayersMaster {
  on: number
  total: number
  state: 'all' | 'some' | 'none'
}

/** L'état du maître des calques : tout, une partie, rien — sur les calques disponibles seulement. */
export function layersMaster(ctx: TacticalPanelContext, visible: Readonly<Record<TacticalLayerId, boolean>>): LayersMaster {
  const ids = availableLayers(ctx)
  const on = ids.filter((id) => visible[id]).length
  return { on, total: ids.length, state: on === 0 ? 'none' : on === ids.length ? 'all' : 'some' }
}
