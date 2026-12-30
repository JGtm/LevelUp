/**
 * Libellé d'une période de filtre pour un texte de contexte (en-tête d'un bloc) : le même que le bouton de la
 * pastille « Période » (`PeriodePill`), bâti sur les clés `common.period.*`. Les pages qui montrent la période
 * choisie (Synthèse, Escouade) passent par cette fonction : un seul endroit écrit « Période : 30 jours ».
 */
import type { PeriodInput } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters/intlLocale'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import type { Locale } from '@/lib/i18n/locale'
import { sessionLabelText } from '@/lib/sessions/sessionLabels'

import { PERIOD_PRESETS, detectActivePreset } from './_hooks'

export interface PeriodContextOptions {
  /** Sessions choisies : elles passent avant la période (une session = son libellé, plusieurs = leur nombre). */
  sessions?: readonly string[] | null
  /** Période bornée : « Du 12 nov. 2026 au 12 déc. 2026 » au lieu du libellé de pastille (Escouade). */
  boundedAsDates?: boolean
}

function formatDate(iso: string, locale: Locale): string {
  const d = new Date(`${iso}T00:00:00Z`)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleDateString(intlLocale(locale), { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
}

/**
 * « Toutes les périodes », « Période : 30 jours » (7, 30 ou 90 jours) ou « Période : personnalisée » ;
 * avec `options`, les sessions choisies et les dates d'une période bornée.
 */
export function periodContextLabel(
  period: PeriodInput | undefined | null,
  locale: Locale,
  options: PeriodContextOptions = {},
): string {
  const picked = options.sessions ?? []
  if (picked.length === 1) return formatMessage(commonManifest, 'common.period.context_session', locale, { label: sessionLabelText(picked[0], locale) })
  if (picked.length > 1) return formatMessage(commonManifest, 'common.period.context_sessions', locale, { count: picked.length })
  const start = period?.start_date
  const end = period?.end_date
  if (options.boundedAsDates && start && end) {
    return formatMessage(commonManifest, 'common.period.context_range', locale, {
      start: formatDate(start, locale),
      end: formatDate(end, locale),
    })
  }
  const active = detectActivePreset(period ?? undefined)
  if (active === 'all') return formatMessage(commonManifest, 'common.period.all', locale)
  const preset = PERIOD_PRESETS.find((p) => p.id === active)
  if (!preset) return formatMessage(commonManifest, 'common.period.custom_label', locale)
  const label = formatMessage(commonManifest, preset.labelKey, locale)
  return formatMessage(commonManifest, 'common.period.prefix_named', locale, { label })
}
