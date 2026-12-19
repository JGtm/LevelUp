/**
 * Somme de lignes du bloc « Précision » : la ligne de tête d'un rôle (Synthèse filtrée, Sessions par rôle). Elle
 * reprend les règles du total du serveur (`weaponprecision/block.go`) appliquées aux lignes données : tirs et touches
 * additionnés, précision = touches / tirs, approximative dès qu'une ligne l'est, zones additionnées zone par zone sur
 * les seules lignes aux zones connues (« sans zone » comprise), têtes tirées de ces zones (part = têtes / touches aux
 * zones connues). Sans ligne aux zones connues : zones indisponibles si toutes le sont (titre sans zones), inconnues
 * sinon, jamais 0.
 */
import type { PrecisionHead, PrecisionLine, PrecisionZones } from '@/lib/api/types'

const ZONE_FIELDS = ['head', 'chest', 'pelvis', 'left_arm', 'right_arm', 'left_leg', 'right_leg', 'none'] as const

function sumZones(lines: readonly PrecisionLine[]): PrecisionZones {
  const known = lines.filter((l) => l.zones.state === 'known')
  if (known.length === 0) {
    const unavailable = lines.length > 0 && lines.every((l) => l.zones.state === 'unavailable')
    return { state: unavailable ? 'unavailable' : 'unknown' }
  }
  const zones: PrecisionZones = { state: 'known', hits: 0 }
  for (const l of known) {
    zones.hits = (zones.hits ?? 0) + (l.zones.hits ?? 0)
    for (const f of ZONE_FIELDS) zones[f] = (zones[f] ?? 0) + (l.zones[f] ?? 0)
  }
  return (zones.hits ?? 0) > 0 ? zones : { state: 'unknown' }
}

function headOfZones(zones: PrecisionZones): PrecisionHead {
  if (zones.state === 'unavailable') return { state: 'unavailable' }
  if (zones.state !== 'known') return { state: 'unknown' }
  const hits = zones.hits ?? 0
  return { state: 'known', head_hits: Math.round(zones.head ?? 0), share: hits > 0 ? (zones.head ?? 0) / hits : 0 }
}

/** La ligne somme de `lines`, nommée `label`. Sans ligne : zéro tir, zones inconnues. */
export function sumPrecisionLines(lines: readonly PrecisionLine[], label: string): PrecisionLine {
  const shots = lines.reduce((n, l) => n + l.shots, 0)
  const hits = lines.reduce((n, l) => n + l.hits, 0)
  const zones = sumZones(lines)
  return {
    label,
    shots,
    hits,
    accuracy: shots > 0 ? hits / shots : 0,
    ...(lines.some((l) => l.approximate) ? { approximate: true } : {}),
    head: headOfZones(zones),
    zones,
  }
}
