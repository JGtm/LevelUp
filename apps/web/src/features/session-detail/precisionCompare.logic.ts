/**
 * Ordre commun des armes de la comparaison de deux sessions (plan de l'affichage de la précision, D-5 et 4.3).
 *
 * Les deux colonnes montrent les mêmes armes dans le même ordre : l'ordre se calcule UNE fois, sur les deux sessions
 * réunies, puis chaque colonne le lit avec ses propres lignes. Une arme que la session n'a pas utilisée garde sa
 * place, grisée (`precisionOffRow`). La fonction reçoit toujours (principale, comparée), jamais « moi, l'autre » :
 * deux armes à égalité se rangent alors pareil dans les deux colonnes.
 */
import {
  PRECISION_DETAIL,
  precisionComparator,
  precisionLineRow,
  precisionOffRow,
  type PrecisionOffReason,
  type PrecisionRow,
  type PrecisionSort,
} from '@/components/precision/precisionBlock.logic'
import type { PrecisionBlock, PrecisionLine } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

export interface ComparedWeapon {
  key: string
  label: string
}

/** Clé d'une arme dans une comparaison : l'identifiant de l'arme, à défaut son libellé. */
const weaponKey = (line: PrecisionLine): string => line.weapon_id || line.label

/** Tirs, touches et précision d'une arme sur les deux sessions réunies (précision = touches / tirs réunis). */
type Pooled = { key: string; label: string; shots: number; hits: number; accuracy: number }

function pooledWeapons(blocks: readonly (PrecisionBlock | null | undefined)[]): Pooled[] {
  const byKey = new Map<string, Pooled>()
  for (const block of blocks) {
    for (const line of block?.weapons ?? []) {
      const key = weaponKey(line)
      const seen = byKey.get(key)
      if (seen) {
        seen.shots += line.shots
        seen.hits += line.hits
      } else {
        byKey.set(key, { key, label: line.label, shots: line.shots, hits: line.hits, accuracy: 0 })
      }
    }
  }
  const out = [...byKey.values()]
  for (const p of out) p.accuracy = p.shots > 0 ? p.hits / p.shots : 0
  return out
}

/**
 * L'ordre commun : l'union des armes des deux sessions, rangée par le tri choisi sur les tirs (ou les touches et les
 * tirs, pour la précision) des DEUX sessions réunies. À égalité, l'ordre de la principale puis de la comparée.
 */
export function commonWeaponOrder(
  main: PrecisionBlock | null | undefined,
  compare: PrecisionBlock | null | undefined,
  sort: PrecisionSort,
): ComparedWeapon[] {
  return pooledWeapons([main, compare])
    .sort(precisionComparator(sort))
    .map(({ key, label }) => ({ key, label }))
}

/** Les lignes d'une colonne dans l'ordre commun : une barre pour une arme utilisée, une ligne grisée sinon. */
export function precisionRowsInOrder(
  block: PrecisionBlock,
  order: readonly ComparedWeapon[],
  locale: Locale,
): PrecisionRow[] {
  const own = new Map((block.weapons ?? []).map((line) => [weaponKey(line), line]))
  // Sans détail par arme (film incomplet ou non lu), la session n'a pas « non utilisé » les armes : on ne sait pas.
  const absent: PrecisionOffReason = block.detail === PRECISION_DETAIL.available ? 'not_in_session' : 'film_incomplete'
  return order.map(({ key, label }) => {
    const line = own.get(key)
    return line ? precisionLineRow(line, locale, { key }) : precisionOffRow(key, label, absent)
  })
}
