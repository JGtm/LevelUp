/**
 * relationsHeatmapView — ce que la grille « Rythme des rencontres » affiche pour chacun de
 * ses trois découpages : cellules, libellés de colonnes, titre d'axe et, pour « Par jour et
 * moment », la mise en page par groupes de jours.
 *
 * Logique pure, sortie du composant (aucune logique métier dans un composant React) pour
 * être testée sans monter ECharts.
 */
import type { RelationsMomentsResponse } from '@/lib/api/types'
import type { RelationsHeatmapMode } from '@/stores/relationsPrefsStore'

import type { PalmaresText } from './i18n'
import type { HeatmapBucketCell } from './RelationsMomentsHeatmap'

type MomentsText = PalmaresText['relations']['moments']

/** Nombre de moments par jour (matin, après-midi, soir, nuit), dans l'ordre du serveur. */
export const MOMENTS_PER_DAY = 4
const DAYS_PER_WEEK = 7
/** Une colonne vide sépare deux jours : elle porte le liseré de la maquette. */
const COLUMNS_PER_DAY_GROUP = MOMENTS_PER_DAY + 1

/** Un groupe de colonnes sous un même en-tête : un jour (`label`) ou un séparateur (`''`). */
export interface DayMomentGroup {
  label: string
  span: number
}

/** Mise en page du découpage « Par jour et moment ». */
export interface DayMomentLayout {
  /** En-têtes de jours posés au-dessus des colonnes, séparateurs compris. */
  groups: DayMomentGroup[]
  /** Étiquette COURTE de chaque colonne (moment), `''` pour un séparateur. */
  columnLabels: string[]
}

export interface RelationsHeatmapView {
  cells: HeatmapBucketCell[]
  /** Identité de chaque colonne, unique ; sert aussi au libellé de l'infobulle. */
  bucketLabels: string[]
  /** Titre de l'axe horizontal et étiquette du créneau dans l'infobulle. */
  bucketTypeLabel: string
  /** Présent seulement pour « Par jour et moment ». */
  dayMoment?: DayMomentLayout
}

const HOUR_COUNT = 24
// Libellés des 24 créneaux horaires (index = heure 0..23). Neutres FR/EN
// (« 00h »…« 23h »), donc hors i18n — aligné sur ExplorerActivityHeatmapChart.
const HOUR_LABELS = Array.from({ length: HOUR_COUNT }, (_, h) => `${String(h).padStart(2, '0')}h`)

/** Jour de semaine du serveur (0=dimanche … 6=samedi) → rang lundi d'abord (lundi=0 … dimanche=6). */
export function mondayFirstDay(dayOfWeek: number): number {
  return (dayOfWeek + 6) % 7
}

/**
 * Colonne d'un (jour, moment) : sept groupes de quatre moments, chacun suivi d'une colonne
 * de séparation sauf le dernier. `dayOfWeek` est celui du serveur (0=dimanche).
 */
export function dayMomentColumn(dayOfWeek: number, moment: number): number {
  return mondayFirstDay(dayOfWeek) * COLUMNS_PER_DAY_GROUP + moment
}

/**
 * Colonnes du découpage « Par jour et moment », lundi d'abord. Les identités sont uniques
 * (le wrapper de grille déduit ses axes de l'ordre d'apparition) : « Lun matin » pour une
 * colonne de moment, une suite d'espaces de longueur croissante pour un séparateur.
 */
export function buildDayMomentLayout(text: MomentsText): { labels: string[]; layout: DayMomentLayout } {
  // text.dayLabels reste en ordre serveur (0=Dim … 6=Sam) : on le fait tourner d'un cran.
  const days = [...text.dayLabels.slice(1), text.dayLabels[0]]
  const labels: string[] = []
  const columnLabels: string[] = []
  const groups: DayMomentGroup[] = []
  days.forEach((day, d) => {
    for (let m = 0; m < MOMENTS_PER_DAY; m++) {
      labels.push(`${day} ${text.momentLabels[m].toLocaleLowerCase()}`)
      columnLabels.push(text.momentShortLabels[m])
    }
    groups.push({ label: day, span: MOMENTS_PER_DAY })
    if (d < DAYS_PER_WEEK - 1) {
      labels.push(' '.repeat(d + 1))
      columnLabels.push('')
      groups.push({ label: '', span: 1 })
    }
  })
  return { labels, layout: { groups, columnLabels } }
}

/** Les trois découpages de la grille, à partir de la réponse du serveur. */
export function buildRelationsHeatmapView(
  mode: RelationsHeatmapMode,
  data: RelationsMomentsResponse | undefined,
  text: MomentsText,
): RelationsHeatmapView {
  if (mode === 'hour') {
    return {
      cells: (data?.heatmap ?? []).map((c) => ({
        xuid: c.xuid,
        gamertag: c.gamertag,
        bucket: c.hour,
        count: c.count,
      })),
      bucketLabels: HOUR_LABELS,
      bucketTypeLabel: text.tooltipHourSlot,
    }
  }
  if (mode === 'day') {
    // Le serveur renvoie day_of_week avec 0=dimanche … 6=samedi : lundi d'abord à l'écran,
    // étiquettes tournées d'un cran en miroir pour rester alignées sur les données.
    return {
      cells: (data?.heatmap_dow ?? []).map((c) => ({
        xuid: c.xuid,
        gamertag: c.gamertag,
        bucket: mondayFirstDay(c.day_of_week),
        count: c.count,
      })),
      bucketLabels: [...text.dayLabels.slice(1), text.dayLabels[0]],
      bucketTypeLabel: text.tooltipDaySlot,
    }
  }
  const { labels, layout } = buildDayMomentLayout(text)
  return {
    cells: (data?.heatmap_day_moment ?? []).map((c) => ({
      xuid: c.xuid,
      gamertag: c.gamertag,
      bucket: dayMomentColumn(c.day_of_week, c.moment),
      count: c.count,
    })),
    bucketLabels: labels,
    bucketTypeLabel: text.tooltipDayMomentSlot,
    dayMoment: layout,
  }
}
