/**
 * clamp : ramène `v` dans [lo, hi]. Source unique de la borne à trois nombres.
 *
 * Quand `hi < lo` (intervalle inversé), une valeur sous `lo` rend `lo`, une valeur au-dessus de `hi` rend `hi` :
 * l'appelant qui veut que `lo` l'emporte écrit `clamp(v, lo, Math.max(hi, lo))`. Une valeur NaN est rendue telle quelle.
 */
export function clamp(v: number, lo: number, hi: number): number {
  return v < lo ? lo : v > hi ? hi : v
}

/** Comme `clamp`, mais quand `hi < lo` le bord bas l'emporte : le résultat n'est jamais sous `lo`. */
export function clampLowWins(v: number, lo: number, hi: number): number {
  return clamp(v, lo, Math.max(hi, lo))
}
