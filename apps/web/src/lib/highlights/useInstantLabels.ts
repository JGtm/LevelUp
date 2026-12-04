/**
 * useInstantLabels — les libellés des colonnes « à l'instant » qui existent déjà dans les mappings du titre :
 * « FDA » / « KDA » (champ `kda`) et « Égalité » / « Tie » (issue `tie`). Le dictionnaire d'`instantText` ne les
 * redit pas ; les colonnes les reçoivent de ce crochet (objet stable tant que les libellés ne changent pas).
 */
import { useMemo } from 'react'

import { useFieldLabel, useOutcomeLabel } from '@/lib/i18n/fieldMappings'

/** Les libellés tirés des mappings, passés à `buildInstantColumns`. */
export interface InstantLabels {
  /** Nom de la colonne du net (champ `kda`). */
  fda: string
  /** Libellé de la dominance à égalité (issue `tie`). */
  tie: string
}

export function useInstantLabels(): InstantLabels {
  const fda = useFieldLabel('kda')
  const tie = useOutcomeLabel('tie')
  return useMemo(() => ({ fda, tie }), [fda, tie])
}
