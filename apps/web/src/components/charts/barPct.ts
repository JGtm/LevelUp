/** Position d'une valeur sur une piste de 0 à `max`, en pourcentage CSS borné à 0-100. */
export function clampPct(v: number, max: number): string {
  return `${Math.min(100, Math.max(0, (v / max) * 100))}%`
}
