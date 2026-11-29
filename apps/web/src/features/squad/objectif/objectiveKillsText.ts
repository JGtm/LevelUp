/**
 * objectiveKillsText.ts — les textes de la carte « Éliminations liées à l'objectif » (Escouade › Emprise,
 * Sessions) — FR et EN. Titres factuels, sans personne ; l'aide ⓘ dit la mesure et son périmètre.
 * Parité FR / EN garantie par le typage `Record<Locale, …>`. Les libellés des tuiles de cumul sont ceux du
 * manifeste `timeseries` (`ObjectiveTotalsTiles`).
 */
import type { Locale } from '@/lib/i18n/locale'

import type { ObjectifNotice } from './objectifStrings'

export interface ObjectiveKillsText {
  title: string
  info: string
  /** Légende de la série d'un joueur seul. */
  seriesSingle: string
  /** Valeur normalisée de la vue compacte (la moyenne par match à objectif). */
  perMatch: string
  /** « 3 matchs à objectif » : le dénominateur de la moyenne. */
  matchesFmt: (n: number) => string
  /** Infobulle d'une barre : match, joueur, éliminations. */
  barTip: (match: string, player: string, kills: number) => string
  axisName: string
  /** Aucun match du scope n'a ses éliminations mesurées. */
  empty: ObjectifNotice
  ariaLabel: string
}

const FR: ObjectiveKillsText = {
  title: 'Éliminations liées à l’objectif, par match à objectif',
  info:
    'Porteurs de drapeau et du crâne, rapatrieurs, attaquants et défenseurs de zone éliminés, tous modes réunis. ' +
    'Une barre par match à objectif ; la moyenne divise par le nombre de matchs où ces éliminations sont mesurées. ' +
    'Les aides sur le VIP se comptent à part, dans les totaux.',
  seriesSingle: 'Éliminations liées à l’objectif',
  perMatch: 'Par match à objectif',
  matchesFmt: (n) => (n > 1 ? `${n} matchs à objectif` : `${n} match à objectif`),
  barTip: (match, player, kills) => `${match}\n${player} : ${kills}`,
  axisName: 'Éliminations d’objectif',
  empty: {
    title: 'Aucune élimination liée à l’objectif mesurée',
    description: 'Aucun match du périmètre n’est en drapeau, zones ou crâne.',
  },
  ariaLabel: 'Éliminations liées à l’objectif, match par match',
}

const EN: ObjectiveKillsText = {
  title: 'Objective kills per objective match',
  info:
    'Flag carriers, skull carriers, flag returners, zone attackers and zone defenders killed, all modes combined. ' +
    'One bar per objective match; the average divides by the number of matches where these kills are measured. ' +
    'VIP assists are counted apart, in the totals.',
  seriesSingle: 'Objective kills',
  perMatch: 'Per objective match',
  matchesFmt: (n) => (n > 1 ? `${n} objective matches` : `${n} objective match`),
  barTip: (match, player, kills) => `${match}\n${player}: ${kills}`,
  axisName: 'Objective kills',
  empty: {
    title: 'No objective kills measured',
    description: 'No match in this scope is flag, zones or skull.',
  },
  ariaLabel: 'Objective kills, match by match',
}

export const OBJECTIVE_KILLS_TEXT: Record<Locale, ObjectiveKillsText> = { fr: FR, en: EN }
