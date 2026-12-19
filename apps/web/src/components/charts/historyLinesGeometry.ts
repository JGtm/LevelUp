/**
 * Géométrie pure de HistoryLines : une valeur de 0 à `max` devient une ordonnée (0 en bas), une place de
 * 0 à 1 devient une abscisse, avec une marge pour que les points ne touchent pas le bord.
 */
const PAD = 4

export const historyGeometry = {
  y(value: number, max: number, height: number): number {
    const clamped = Math.min(max, Math.max(0, value))
    return PAD + (1 - clamped / max) * (height - 2 * PAD)
  },
  x(place: number, width: number): number {
    return PAD + Math.min(1, Math.max(0, place)) * (width - 2 * PAD)
  },
  polyline(points: { x: number; value: number }[], max: number, width: number, height: number): string {
    return points.map((p) => `${historyGeometry.x(p.x, width)},${historyGeometry.y(p.value, max, height)}`).join(' ')
  },
}
