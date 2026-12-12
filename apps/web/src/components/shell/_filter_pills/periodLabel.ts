/**
 * Libellé d'une période de filtre pour un texte de contexte (en-tête d'un bloc) : le même que le bouton de la
 * pastille « Période » (`PeriodePill`), bâti sur les clés `common.period.*`. Les pages qui montrent la période
 * choisie (Synthèse, Escouade) passent par cette fonction : un seul endroit écrit « Période : 30 jours ».
 */
import type { PeriodInput } from '@/lib/api/types'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import type { Locale } from '@/lib/i18n/locale'

import { PERIOD_PRESETS, detectActivePreset } from './_hooks'

/** « Toutes les périodes », « Période : 30 jours » (7, 30 ou 90 jours) ou « Période : personnalisée ». */
export function periodContextLabel(period: PeriodInput | undefined, locale: Locale): string {
  const active = detectActivePreset(period)
  if (active === 'all') return formatMessage(commonManifest, 'common.period.all', locale)
  const preset = PERIOD_PRESETS.find((p) => p.id === active)
  if (!preset) return formatMessage(commonManifest, 'common.period.custom_label', locale)
  const label = formatMessage(commonManifest, preset.labelKey, locale)
  return formatMessage(commonManifest, 'common.period.prefix_named', locale, { label })
}
