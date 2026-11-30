/**
 * tacticalSettingsText — les mots du panneau des réglages du plan et du plein cadre (manifeste `tactical.settings.*` et
 * `tactical.frame.*`). Fusionné dans `getTacticalText` (i18n.ts) ; un fichier à part pour ne pas grossir celui des autres surfaces de
 * l'onglet. Une aide ou une raison tient en une phrase.
 */
import type { TacticalManifestKey } from '@/lib/i18n/generated/tactical'

import type { TacticalReason } from './tacticalSettings.logic'

type Formateur = (key: TacticalManifestKey, values?: Record<string, unknown>) => string

/** Les aides d'une phrase des douze réglages (infobulle d'une ligne disponible). */
function aides(m: Formateur) {
  return {
    reading: m('tactical.settings.hint_reading'),
    held: m('tactical.settings.hint_held'),
    who: m('tactical.settings.hint_who'),
    lives: m('tactical.settings.hint_lives'),
    respawn: m('tactical.settings.hint_respawn'),
    background: m('tactical.settings.hint_background'),
    floor: m('tactical.settings.hint_floor'),
    orient: m('tactical.settings.hint_orient'),
    heat: m('tactical.settings.hint_heat'),
    killers: m('tactical.settings.hint_killers'),
    mates: m('tactical.settings.hint_mates'),
    zones: m('tactical.settings.hint_zones'),
  }
}

export function getTacticalSettingsText(m: Formateur) {
  const reasons: Record<TacticalReason, string> = {
    noMesh: m('tactical.settings.reason_no_mesh'),
    noRelief: m('tactical.settings.reason_no_relief'),
    reliefFailed: m('tactical.settings.reason_relief_failed'),
    noPlan: m('tactical.settings.reason_no_plan'),
    noZones: m('tactical.settings.reason_no_zones'),
    noForecast: m('tactical.settings.reason_no_forecast'),
    noSquad: m('tactical.settings.reason_no_squad'),
    otherReading: m('tactical.settings.reason_other_reading'),
    readingNoLayer: m('tactical.settings.reason_reading_no_layer'),
    readingDrawsZones: m('tactical.settings.reason_reading_draws_zones'),
    needsReappReading: m('tactical.settings.reason_needs_reapp_reading'),
    noZoneChosen: m('tactical.settings.reason_no_zone_chosen'),
  }
  return {
    settings: {
      button: m('tactical.settings.button'),
      buttonDiffers: m('tactical.settings.button_differs'),
      panelTitle: m('tactical.settings.panel_title'),
      close: m('tactical.settings.close'),
      footer: {
        reset: m('tactical.settings.reset'),
        resetHint: m('tactical.settings.reset_hint'),
        resetAsk: m('tactical.settings.reset_ask'),
        resetConfirm: m('tactical.settings.reset_confirm'),
        cancel: m('tactical.settings.cancel'),
      },
      statusReset: m('tactical.settings.status_reset'),
      count: (on: number, total: number) => m('tactical.settings.count', { on, total }),
      master: (rubric: string) => m('tactical.settings.master', { rubric }),
      rubrics: {
        reading: { label: m('tactical.settings.rubric_reading'), hint: m('tactical.settings.rubric_reading_hint') },
        map: { label: m('tactical.settings.rubric_map'), hint: m('tactical.settings.rubric_map_hint') },
        layers: { label: m('tactical.settings.rubric_layers'), hint: m('tactical.settings.rubric_layers_hint') },
      },
      labels: {
        orient: m('tactical.settings.label_orient'),
        heat: m('tactical.settings.label_heat'),
        killers: m('tactical.settings.label_killers'),
        mates: m('tactical.settings.label_mates'),
      },
      hints: aides(m),
      orientAuto: m('tactical.settings.orient_auto'),
      orientAutoHint: m('tactical.settings.orient_auto_hint'),
      // Une aide par quart de tour : 0, 90, 180, 270 degrés.
      orientHints: [
        m('tactical.settings.orient_0_hint'),
        m('tactical.settings.orient_1_hint'),
        m('tactical.settings.orient_2_hint'),
        m('tactical.settings.orient_3_hint'),
      ],
      backgroundHints: { plan: m('tactical.settings.bg_plan_hint'), rendu: m('tactical.settings.bg_render_hint') },
      whoHints: {
        moi: m('tactical.settings.who_me_hint'),
        escouade: m('tactical.settings.who_squad_hint'),
        adv: m('tactical.settings.who_opponents_hint'),
      },
      livesHints: { depart: m('tactical.settings.lives_start_hint'), toutes: m('tactical.settings.lives_all_hint') },
      reasons,
      floorChip: (floor: string) => m('tactical.settings.floor_chip', { floor }),
    },
    frame: {
      enter: m('tactical.frame.enter'),
      exit: m('tactical.frame.exit'),
      exitKey: m('tactical.frame.exit_key'),
      analysis: m('tactical.frame.analysis'),
      analysisOpen: m('tactical.frame.analysis_open'),
      analysisClose: m('tactical.frame.analysis_close'),
      mapMenu: m('tactical.frame.map_menu'),
    },
  }
}
