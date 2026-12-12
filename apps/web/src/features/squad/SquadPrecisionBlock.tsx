/**
 * SquadPrecisionBlock — le bloc « Précision » de l'Escouade : une ligne par joueur, la liste « Arme »
 * dans l'en-tête, le libellé de la période des filtres en contexte. Pas de tri (4.5).
 *
 * Le choix de l'arme est un état d'affichage local ; les données arrivent par la réponse de la page
 * (`precision`), jamais par une requête propre au bloc.
 */
import { useMemo, useState } from 'react'
import { PrecisionBlock } from '@/components/precision/PrecisionBlock'
import { Select } from '@/components/ui/select'
import type { SquadPrecision } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { useSquadFilterStore } from '@/stores/squadFilterStore'
import type { SquadText } from './i18n'
import {
  resolveWeaponChoice,
  squadPrecisionContext,
  squadPrecisionHeadCapable,
  squadPrecisionRows,
  squadWeaponOptions,
} from './squadPrecision.logic'

interface SquadPrecisionBlockProps {
  precision: SquadPrecision | null | undefined
  /** Ordre de l'escouade : joueur principal d'abord, puis les coéquipiers. */
  playerOrder: readonly string[]
  locale: Locale
  t: SquadText
}

export function SquadPrecisionBlock({ precision, playerOrder, locale, t }: SquadPrecisionBlockProps) {
  const [choice, setChoice] = useState('')
  const filterContext = useSquadFilterStore((s) => s.filterContext)
  const options = useMemo(() => squadWeaponOptions(precision), [precision])
  const weaponId = resolveWeaponChoice(options, choice)
  const rows = useMemo(
    () => squadPrecisionRows(precision, weaponId, playerOrder, locale),
    [precision, weaponId, playerOrder, locale],
  )
  const context = squadPrecisionContext(filterContext, locale, t.precision)
  const tools =
    options.length > 1 ? (
      <Select
        aria-label={t.precision.weaponListLabel}
        value={weaponId}
        className="w-auto font-normal"
        onChange={(e) => setChoice(e.target.value)}
      >
        {options.map((o) => (
          <option key={o.id} value={o.id}>
            {o.label}
          </option>
        ))}
      </Select>
    ) : undefined
  return (
    <PrecisionBlock headCapable={squadPrecisionHeadCapable(precision)} rows={rows} context={context} tools={tools} />
  )
}
