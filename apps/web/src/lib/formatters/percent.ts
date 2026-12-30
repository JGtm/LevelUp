/**
 * Helper canonique pour formater un ratio (0..1) en pourcentage affiché.
 *
 * ADR 0006 (canonical-indicators-and-units) : l'API renvoie toujours un
 * ratio 0..1 pour les indicateurs (win_rate, accuracy, etc.). Le formatage
 * `*100` + arrondi décimal se fait UNIQUEMENT à l'affichage côté front.
 *
 * Entier, sans décimale. Une part à décimales passe par `formatNumber` (`./number`), qui prend la langue.
 */

/**
 * Ratio 0..1 en pourcentage entier, espace avant le « % » ; valeur invalide → `fallback`.
 *
 * @example
 *   formatPercent(0.5532)        // "55 %"
 *   formatPercent(null)          // "—"
 */
export function formatPercent(ratio: number | null | undefined, fallback = '—'): string {
  if (ratio == null || Number.isNaN(ratio)) return fallback
  return `${Math.round(ratio * 100)} %`
}

/**
 * Pourcentage ENTIER compact SANS espace avant le « % » — pour les cellules de
 * tableaux/briefings denses (ex: "55%"). Distinct de formatPercent (décimales +
 * espace typographique FR). Prend un ratio 0..1.
 *
 * @example
 *   formatPercentInt(0.5532)   // "55%"
 */
export function formatPercentInt(ratio: number | null | undefined, fallback = '—'): string {
  if (ratio == null || !Number.isFinite(ratio)) {
    return fallback
  }
  return `${Math.round(ratio * 100)}%`
}
