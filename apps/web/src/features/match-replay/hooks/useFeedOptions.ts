/**
 * useFeedOptions — LES CASES QUE CE MATCH PROPOSE pour le fil, avec leur nombre de lignes, lues hors de la colonne : le panneau
 * des réglages en tire ce que le match porte (Objectifs seulement avec une ligne d'objectif). C'est la même lecture que la
 * colonne du fil (`useFeedView`) — même liste complète, répliques comprises — mais sans l'instant lu : le fil se règle aussi
 * au Cinéma, où la colonne est cachée.
 */
import { useMemo } from 'react'

import type { FilmAllegiance } from '../../../lib/replay/filmAllegiance'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayLocale } from '../i18n/i18n'
import { withEventLines } from '../model/feedEventLines'
import { availableFeedCategories, type FeedCategoryOption } from '../model/feedFilterLogic'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import { NO_WEAPON_ICONS } from '../model/killSourceIcons'
import { useChatterLines } from './useChatterLines'
import { useFeedEventEntries } from './useFeedEventEntries'

export function useFeedOptions(
  doc: ReplayDocumentReady | null | undefined,
  locale: ReplayLocale,
  allegiance: FilmAllegiance,
  entries: readonly ReplayFeedEntry[],
): readonly FeedCategoryOption[] {
  const campIds = useMemo(() => allegiance.camps.map((c) => c.team), [allegiance])
  // Les pictogrammes d'arme ne changent aucun compte : les lignes de véhicule se comptent avec ou sans.
  const chatter = useChatterLines(doc, locale)
  const events = useFeedEventEntries(doc, locale, NO_WEAPON_ICONS, campIds, chatter)
  return useMemo(() => availableFeedCategories(withEventLines(entries, events)), [entries, events])
}
