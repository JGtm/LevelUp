/**
 * settingsText — LES LIBELLÉS ET LES INFOBULLES de la table des réglages : pour chaque identifiant, le texte que
 * porte son dictionnaire d'origine (calques, vies, relief, chaleur, son…), rangé ici une fois pour le panneau et
 * l'accès rapide. Aucun texte n'est recopié : un libellé se change là où il vit.
 *
 * LES OPTIONS D'UN CHOIX (fond, orientation, couleur des points, chaleur, vies, dessin) suivent la même règle :
 * `choiceText` rend le libellé et l'infobulle d'une option dans la langue de la page.
 *
 * LOGIQUE PURE : aucun React.
 */
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { ReplayText } from '../i18n/i18nContract'
import { normalizeTurns, turnsToDegrees } from '@/lib/replay/orientation'

import type { ReliefText } from '../i18n/relief.i18n'
import { nearestChip } from '@/lib/replay/reliefViewLogic'
import type { Reason, SettingsContext } from './settingsAvailability'
import type { SettingId } from './settingsTable'
import type { ReplayFloorControls } from './viewPanelModel'

export interface SettingText {
  label: string
  hint: string
}

/** Un libellé et une infobulle ; l'infobulle vide laisse la ligne sans titre. */
function entry(label: string, hint = ''): SettingText {
  return { label, hint }
}

/** Le texte de chaque réglage de la table, dans la langue de la page. */
export function settingText(locale: ReplayLocale, id: SettingId): SettingText {
  return TEXTS[id](REPLAY_TEXT[locale])
}

const TEXTS: Readonly<Record<SettingId, (t: ReplayText) => SettingText>> = {
  aim: (t) => entry(t.layerAim, t.layerAimHint),
  trail: (t) => entry(t.layerTrail, t.layerTrailHint),
  colors: (t) => entry(t.markerColorsTitle, t.settings.colorsHint),
  shotFx: (t) => entry(t.layerShotFx, t.layerShotFxHint),
  killFx: (t) => entry(t.layerKillFx, t.layerKillFxHint),
  spawns: (t) => entry(t.lives.layerSpawns, t.lives.layerSpawnsHint),
  deaths: (t) => entry(t.lives.layerDeaths, t.lives.layerDeathsHint),
  killers: (t) => entry(t.lives.layerKillers, t.lives.layerKillersHint),
  livesWho: (t) => entry(t.lives.whoLabel),
  livesWhen: (t) => entry(t.lives.whenLabel),
  forecast: (t) => entry(t.respawnForecast.title, t.respawnForecast.hint),
  forecastDraw: (t) => entry(t.respawnForecast.drawLabel),
  chatterBubbles: (t) => entry(t.chatter.layerBubbles, t.chatter.layerBubblesHint),
  chatterIcon: (t) => entry(t.chatter.layerIcon, t.chatter.layerIconHint),
  bg: (t) => entry(t.layerBackground, t.settings.backgroundHint),
  floor: (t) => entry(t.relief.floorTitle, t.relief.floorInfo),
  floorFollow: (t) => entry(t.relief.floorFollow, t.relief.floorFollowHint),
  orientation: (t) => entry(t.orientationTitle, t.orientationHint),
  zones: (t) => entry(t.layerZones, t.layerZonesHint),
  heatmap: (t) => entry(t.layerHeatmap, t.layerHeatmapHint),
  heatMode: (t) => entry(t.heatmapReading),
  heatSpan: (t) => entry(t.heatmapSpanTitle),
  weaponPads: (t) => entry(t.layerWeaponPads, t.layerWeaponPadsHint),
  groundWeapons: (t) => entry(t.layerGroundWeapons, t.layerGroundWeaponsHint),
  groundSpecial: (t) => entry(t.layerGroundWeaponsSpecialOnly, t.layerGroundWeaponsSpecialOnlyHint),
  groundStarting: (t) => entry(t.layerGroundWeaponsStarting, t.layerGroundWeaponsStartingHint),
  vehicles: (t) => entry(t.layerVehicles, t.layerVehiclesHint),
  placements: (t) => entry(t.layerPlacements, t.layerPlacementsHint),
  placeDropped: (t) => entry(t.layerPlacementsDropped, t.layerPlacementsDroppedHint),
  objectives: (t) => entry(t.layerModeObjectives, t.layerModeObjectivesHint),
  flags: (t) => entry(t.layerFlagCarries, t.layerFlagCarriesHint),
  vip: (t) => entry(t.layerVipCrown, t.layerVipCrownHint),
  skull: (t) => entry(t.layerSkullCarrier, t.layerSkullCarrierHint),
  bomb: (t) => entry(t.layerBombCarrier, t.layerBombCarrierHint),
  planFeed: (t) => entry(t.frames.planFeed, t.frames.planFeedHint),
  scoreBar: (t) => entry(t.scene3d.scoreBar, t.scene3d.scoreBarHint),
  chatterFeed: (t) => entry(t.chatter.layerFeed, t.chatter.layerFeedHint),
  sound: (t) => entry(t.sound, t.soundHint),
  catWeapon: (t) => entry(t.soundCategory.weapon),
  catGrenade: (t) => entry(t.soundCategory.grenade),
  catMelee: (t) => entry(t.soundCategory.melee),
  catEquip: (t) => entry(t.soundCategory.equipment),
  chatterVoice: (t) => entry(t.chatter.layerVoice, t.chatter.layerVoiceHint),
  feedKills: (t) => entry(t.feedFilterLabel.kills),
  feedObjectives: (t) => entry(t.feedFilterLabel.objectives),
  feedPickups: (t) => entry(t.feedFilterLabel.pickups),
  feedVehicles: (t) => entry(t.feedFilterLabel.vehicles),
  feedMedals: (t) => entry(t.feedFilterLabel.medals),
  feedAssists: (t) => entry(t.feedFilterLabel.assists),
}

/** Un libellé d'option par option de chaque choix, et son infobulle quand le dictionnaire en porte une. */
export function choiceText(locale: ReplayLocale, id: SettingId, option: string, meshPercent: number | null = null): SettingText {
  const t = REPLAY_TEXT[locale]
  switch (id) {
    case 'colors':
      return entry(t.markerColorsMode[option as 'team' | 'player'], t.markerColorsHint[option as 'team' | 'player'])
    case 'bg': {
      if (option === 'plan') return entry(t.layerBackgroundPlan, t.layerBackgroundPlanHint)
      if (option === 'rendu') return entry(t.layerBackgroundRender, t.layerBackgroundRenderHint)
      if (option === 'vue3d') return entry(t.relief.vue3d, t.relief.vue3dHint)
      return entry(t.relief.background, meshPercent === null ? t.relief.backgroundHint : t.relief.backgroundMeshFmt(meshPercent))
    }
    case 'orientation':
      return option === 'auto'
        ? entry(t.frames.orientationAuto, t.frames.orientationAutoHint)
        : entry(`${turnsToDegrees(normalizeTurns(Number(option)))}°`, t.orientationHint)
    case 'heatMode':
      return entry(t.heatmapMode[option as 'presence' | 'kills'], t.heatmapModeHint[option as 'presence' | 'kills'])
    case 'heatSpan':
      return entry(t.heatmapSpan[option as 'match' | 'live'], t.heatmapSpanHint[option as 'match' | 'live'])
    case 'livesWho':
      return entry(t.lives.who[option as 'all' | 'team' | 'followed'], t.lives.whoHint[option as 'all' | 'team' | 'followed'])
    case 'livesWhen':
      return entry(t.lives.when[option as 'all' | 'sofar'], t.lives.whenHint[option as 'all' | 'sofar'])
    case 'forecastDraw':
      return entry(t.respawnForecast.draw[option as 'both' | 'zones' | 'points'], t.respawnForecast.drawHint[option as 'both' | 'zones' | 'points'])
    default:
      return entry(option)
  }
}

/** La note sous « Étage de la fiche ouverte » : le rang suivi quand le suivi est allumé ; rien sinon. */
export function followNote(t: ReliefText, floor: ReplayFloorControls): string | null {
  if (!floor.follow.available) return null
  const { state, cut } = floor
  if (!floor.follow.on || state.state !== 'ready' || cut === null) return null
  const named = nearestChip(state.chips, cut)
  return named ? t.floorFollowOnFmt(t.floorRankFmt(named.rank)) : null
}

/** La phrase qui dit pourquoi un réglage est grisé : une phrase courte, au survol et au focus de sa ligne. */
export function reasonText(locale: ReplayLocale, reason: Reason, ctx: SettingsContext): string {
  const r = REPLAY_TEXT[locale].settings.reasons
  if (reason.code === 'parent') return r.parentFmt(reason.parent ? settingText(locale, reason.parent).label : '')
  // Le serveur dit lui-même pourquoi la probabilité n'est pas servie : sa phrase vaut mieux qu'une cause générale.
  if (reason.code === 'forecast') return ctx.film.respawnForecastRefusal ?? r.forecast
  return r[reason.code]
}
