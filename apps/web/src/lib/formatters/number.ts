/**
 * Nombres affichés, dans la langue de l'interface : « 1,25 » en français, « 1.25 » en anglais.
 *
 * Seul endroit où un nombre à décimales devient du texte : `toFixed` écrit toujours un point
 * (garde-rail `nombresDansLaLangue.guard.test.ts`).
 *
 * Décimales (ADR 0006) : compteurs 0, pourcentages 1, ratios (FDA, frags/morts) 2.
 */

import type { ManifestLocale } from '@/lib/i18n/format'
import { intlLocale } from './intlLocale'
import type { Locale } from './date'

const formats = new Map<string, Intl.NumberFormat>()

/** Un `Intl.NumberFormat` coûte cher à construire : un par langue et par nombre de décimales. */
function numberFormat(locale: Locale, decimals: number): Intl.NumberFormat {
  const key = `${locale}|${decimals}`
  let nf = formats.get(key)
  if (!nf) {
    nf = new Intl.NumberFormat(intlLocale(locale as ManifestLocale), {
      minimumFractionDigits: decimals,
      maximumFractionDigits: decimals,
    })
    formats.set(key, nf)
  }
  return nf
}

/**
 * Nombre à N décimales, séparateurs de la langue. `locale` : langue de l'interface (« fr ») ou étiquette
 * Intl (« fr-FR »).
 *
 * @example
 *   formatNumber(12345.678, 'fr', 1)   // "12 345,7"
 *   formatNumber(12345.678, 'en', 0)   // "12,346"
 *   formatNumber(null, 'fr')           // "—"
 */
export function formatNumber(
  value: number | null | undefined,
  locale: Locale,
  decimals = 0,
  fallback = '—',
): string {
  if (value == null || !Number.isFinite(value)) return fallback
  return numberFormat(locale, decimals).format(value)
}

/**
 * Format d'un delta SIGNÉ à N décimales avec préfixe explicite et glyphe UNIQUE
 * '−' (U+2212, jamais le tiret ASCII) : le signe doit rester lisible sans dépendre
 * de la seule couleur. Zéro → '±0' / '±0,00' (jamais '-0'). null/undefined/non
 * fini → '' (un delta absent n'affiche rien). La langue n'est facultative que sans décimale.
 *
 * Source UNIQUE des deltas signés à décimales fixes (delta de rang CSR/LUSR, deltas
 * de briefing) — garde-rail `signed-format.guard.test.ts`. NE PAS confondre avec
 * `formatSignedPoints` (points entiers '±0 pts', @/lib/baseline) ni avec le
 * `formatDelta` de delta-card (précision dynamique selon magnitude + objet couleur).
 *
 * @example
 *   formatSignedFixed(0.3, 2, 'fr')   // "+0,30"
 *   formatSignedFixed(-1.5, 2, 'en')  // "−1.50"  (U+2212)
 *   formatSignedFixed(0, 2, 'fr')     // "±0,00"
 *   formatSignedFixed(45, 0)          // "+45"
 */
export function formatSignedFixed(value: number | null | undefined, decimals: 0): string
export function formatSignedFixed(value: number | null | undefined, decimals: number, locale: Locale): string
export function formatSignedFixed(value: number | null | undefined, decimals: number, locale?: Locale): string {
  if (value == null || !Number.isFinite(value)) return ''
  const rounded = Number(value.toFixed(decimals))
  const text = (n: number) => (locale === undefined ? n.toFixed(0) : formatNumber(n, locale, decimals))
  if (rounded === 0) return `±${text(0)}`
  return rounded > 0 ? `+${text(rounded)}` : `−${text(-rounded)}`
}

/**
 * Format ratio sub-unitaire (KDA, KDR) avec 2 décimales locale-sensitive.
 *
 * @example
 *   formatRatio(2.345, 'fr-FR')   // "2,35"
 *   formatRatio(null, 'fr-FR')    // "—"
 */
export function formatRatio(
  value: number | null | undefined,
  locale: Locale,
  fallback = '—',
): string {
  return formatNumber(value, locale, 2, fallback)
}

/** Alias domaine — KDA/KDR sont des ratios sub-unitaires. */
export const formatKDA = formatRatio
