/**
 * ClipPickBoxes — LA CASE À COCHER D'UN MOMENT et la case « tout cocher » de l'en-tête de colonne. Une case n'existe que
 * pour un moment qui se génère encore (sans clip, ou dont le clip a échoué ou a été annulé : la case permet de relancer) :
 * pour les autres la cellule reste vide. « Tout cocher » prend les moments de la page affichée ; elle est cochée quand ils
 * le sont tous, partielle quand certains le sont.
 */
import { useEffect, useRef } from 'react'

import type { PickedMoment } from './clipSelectionStore'
import { isSelectable } from './clipStateLogic'
import type { ClipSupport } from './useClips'

const BOX_CLASS = 'h-4 w-4 cursor-pointer align-middle accent-primary'

export function ClipPickBox({ support, moment, label }: { support: ClipSupport; moment: PickedMoment; label: string }) {
  if (!isSelectable(support.stateOf(moment.matchId, moment.momentId))) return null
  return (
    <input
      type="checkbox"
      className={BOX_CLASS}
      checked={moment.key in support.picked}
      onChange={() => support.toggle(moment)}
      aria-label={label}
    />
  )
}

export function ClipPickAllBox({ support, moments }: { support: ClipSupport; moments: readonly PickedMoment[] }) {
  const ref = useRef<HTMLInputElement>(null)
  const open = moments.filter((m) => isSelectable(support.stateOf(m.matchId, m.momentId)))
  const picked = open.filter((m) => m.key in support.picked).length
  const all = open.length > 0 && picked === open.length
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = picked > 0 && !all
  }, [picked, all])
  if (open.length === 0) return null
  return (
    <input
      ref={ref}
      type="checkbox"
      className={BOX_CLASS}
      checked={all}
      onChange={() => support.setMany(open, !all)}
      aria-label={support.t.pickAll}
    />
  )
}
