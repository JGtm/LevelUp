/**
 * PrecisionSortControl — le tri du bloc « Précision » : liste « Nombre de tirs » / « Précision » et
 * bouton du sens. Contrôlé de l'extérieur : la page tient l'état, ce qui permet à la comparaison de deux
 * sessions de ranger ses deux colonnes avec la commande de la seule colonne principale.
 *
 * Le focus reste sur la commande après un changement : ni la liste ni le bouton ne sont remontés.
 */
import { Button } from '@/components/ui/button'
import { Select } from '@/components/ui/select'
import { useAppShellStore } from '@/stores/appShellStore'

import { toggleSortDir, type PrecisionSort, type PrecisionSortKey } from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'

export interface PrecisionSortControlProps {
  value: PrecisionSort
  onChange: (next: PrecisionSort) => void
}

const SORT_KEYS: readonly PrecisionSortKey[] = ['shots', 'accuracy']

export function PrecisionSortControl({ value, onChange }: PrecisionSortControlProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = PRECISION_TEXT[locale]
  const desc = value.dir === 'desc'
  const labels: Record<PrecisionSortKey, string> = { shots: t.sortShots, accuracy: t.sortAccuracy }
  return (
    <span className="inline-flex items-center gap-1.5">
      <Select
        aria-label={t.sortBy}
        value={value.key}
        className="w-auto font-normal"
        onChange={(e) => {
          const key = SORT_KEYS.find((k) => k === e.target.value)
          if (key) onChange({ ...value, key })
        }}
      >
        {SORT_KEYS.map((k) => (
          <option key={k} value={k}>
            {labels[k]}
          </option>
        ))}
      </Select>
      <Button
        type="button"
        variant="outline"
        size="icon"
        className="text-base font-normal"
        aria-label={desc ? t.sortDescAria : t.sortAscAria}
        title={desc ? t.sortDescTitle : t.sortAscTitle}
        onClick={() => onChange({ ...value, dir: toggleSortDir(value.dir) })}
      >
        {desc ? '↓' : '↑'}
      </Button>
    </span>
  )
}
