/**
 * tacticalSettingsModel — CE QUE LE PANNEAU DES RÉGLAGES DU PLAN LIT ET ÉCRIT, en un seul objet (`TacticalSettingsProps`), et ce qui s'en
 * déduit : le contexte qui rend chaque réglage disponible ou grisé, l'état des calques, la remise à zéro et le point « différent de
 * l'origine » du bouton. Sans React : le bouton et le panneau lisent la même chose.
 */
import type { Locale } from '@/lib/i18n/locale'
import { DEFAULT_MAP_BACKGROUND_VARIANT } from '@/lib/replay/mapBackgroundVariant'

import type { TacticalText } from './i18n'
import { LECTURE_REAPPARITIONS, type LectureDuPlan, type ZoneProposee } from './reapparitions.logic'
import type { CalqueSansHauteur } from './reliefPlan.logic'
import type { ReglagesDuPlan } from './TacticalPlanCard'
import {
  type TacticalLayerId,
  type TacticalPanelContext,
  type TacticalSettingId,
} from './tacticalSettings.logic'
import type { OrientationReglable } from './useOrientationDuPlan'
import type { TacticalRelief } from './useTacticalRelief'
import { VIES_VALEURS } from './vies.logic'

/** La zone tenue de la lecture « Réapparitions adverses » : les zones proposées, celles que la coupe retire, le choix. */
export interface ZoneTenue {
  zones: readonly ZoneProposee[]
  horsCoupe: ReadonlySet<number>
  choisie: number | null
  onChoisir: (volumeIndex: number | null) => void
}

/** Tout ce que le panneau lit et écrit, hors de l'état propre à la vue (`reglages`). */
export interface TacticalSettingsProps {
  t: TacticalText
  locale: Locale
  reglages: ReglagesDuPlan
  /** La lecture affichée dans la liste : une question, ou « Réapparitions adverses ». */
  lecture: LectureDuPlan
  relief: TacticalRelief
  orientation: OrientationReglable
  zonesDisponibles: boolean
  /** Une zone est choisie sur le plan : les calques de ses morts ont de quoi se dessiner. */
  zoneChoisie: boolean
  /** Les calques que la coupe laisse entiers (l'infobulle près du mot « Étage »). */
  calquesSansHauteur: readonly CalqueSansHauteur[]
  /** La zone tenue ; absente hors de la lecture des réapparitions. */
  tenue?: ZoneTenue
}

export function contexteDuPanneau(p: TacticalSettingsProps): TacticalPanelContext {
  return {
    forecast: p.reglages.reapparitionsDisponibles ?? false,
    hasZones: p.zonesDisponibles,
    hasMesh: p.relief.floor.state.state === 'ready',
    hasRelief: p.relief.options.includes('relief'),
    squad: p.reglages.escouadeDisponible,
    reapparitions: p.lecture === LECTURE_REAPPARITIONS,
    zoneChosen: p.zoneChoisie,
  }
}

export const HINT_KEY: Record<TacticalSettingId, keyof TacticalText['settings']['hints']> = {
  reading: 'reading',
  held: 'held',
  who: 'who',
  lives: 'lives',
  respawn: 'respawn',
  background: 'background',
  floor: 'floor',
  orient: 'orient',
  heat: 'heat',
  killers: 'killers',
  mates: 'mates',
  zones: 'zones',
}

/** Les trois interrupteurs de calque propres à la vue et celui des zones nommées, lus d'une seule forme. */
export function calquesVisibles(r: ReglagesDuPlan): Record<TacticalLayerId, boolean> {
  return { heat: r.chaleurVisible, killers: r.tueursVisibles, mates: r.coequipiersVisibles, zones: r.zonesVisibles }
}

export function ecrireCalque(r: ReglagesDuPlan, id: TacticalLayerId, visible: boolean) {
  if (id === 'zones') r.onZonesVisiblesChange(visible)
  else r.onCalqueChange(id === 'heat' ? 'chaleur' : id === 'killers' ? 'tueurs' : 'coequipiers', visible)
}

/** Les réglages diffèrent-ils de ceux d'origine ? C'est ce que dit le point du bouton. */
export function reglagesModifies(p: TacticalSettingsProps): boolean {
  const { reglages: r } = p
  return (
    p.lecture !== 'morts' ||
    r.qui !== 'moi' ||
    r.vies !== VIES_VALEURS[0] ||
    r.spawn !== '' ||
    Object.values(calquesVisibles(r)).some((visible) => !visible) ||
    p.relief.style !== DEFAULT_MAP_BACKGROUND_VARIANT ||
    p.relief.floor.cut !== null ||
    p.orientation.retained !== null ||
    (p.tenue?.choisie ?? null) !== null
  )
}

export function remettreLesReglages(p: TacticalSettingsProps) {
  p.reglages.onReset()
  p.relief.setStyle('plan')
  p.relief.floor.selectAll()
  p.orientation.setTurns(null)
  p.tenue?.onChoisir(null)
}
