/**
 * indexSearch : les recherches d'index par dichotomie sur une liste TRIÉE par `key` (ordre croissant).
 * Source unique du « premier index après un instant » : aucune autre fonction ne recalcule un milieu entier.
 */

/** Le premier index dont la clé est STRICTEMENT supérieure à `x` ; `items.length` s'il n'y en a pas. Vaut aussi le nombre d'éléments de clé <= `x`. */
export function upperBound<T>(items: readonly T[], key: (item: T) => number, x: number): number {
  let lo = 0
  let hi = items.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (key(items[mid]) <= x) lo = mid + 1
    else hi = mid
  }
  return lo
}

/** Le premier index dont la clé est supérieure ou égale à `x` ; `items.length` s'il n'y en a pas. */
export function lowerBound<T>(items: readonly T[], key: (item: T) => number, x: number): number {
  let lo = 0
  let hi = items.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (key(items[mid]) < x) lo = mid + 1
    else hi = mid
  }
  return lo
}

/** Le dernier index dont la clé est <= `x` ; -1 s'il n'y en a pas. */
export function lastIndexAtOrBefore<T>(items: readonly T[], key: (item: T) => number, x: number): number {
  return upperBound(items, key, x) - 1
}
