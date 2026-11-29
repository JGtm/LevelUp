/**
 * useFeedCategories — LES CASES DU FIL des éliminations et leur état retenu dans le navigateur
 * (`replayPreferences`) : six interrupteurs persistés, plus la septième case, « Répliques », qui est le réglage « Lignes
 * dans le fil » (`useChatterPrefs`) : même état, deux commandes.
 *
 * LES CASES SONT UNE PRÉFÉRENCE PARTAGÉE : le menu du titre du fil, la colonne, l'extrait de la fiche et le panneau des
 * réglages (préréglages, vues enregistrées) lisent la même clé par abonnement et bougent ensemble.
 */
import { useMemo } from 'react'

import { ALL_FEED_CATEGORIES, FEED_CATEGORY_IDS, type FeedCategories, type FeedCategoryId } from '../model/feedFilterLogic'
import { FEED_CATEGORY_KEYS } from './replayPreferences'
import { useChatterPrefs } from './useChatterPrefs'
import { usePersistedFlag } from './usePersistedFlag'

export interface FeedCategoriesState {
  cats: FeedCategories
  /** Coche ou décoche une case. */
  toggle: (id: FeedCategoryId) => void
  /** Coche (ou décoche) les cases demandées, et seulement celles-là : les autres gardent leur état. */
  setMany: (ids: readonly FeedCategoryId[], on: boolean) => void
}

export function useFeedCategories(): FeedCategoriesState {
  const [kills, toggleKills] = usePersistedFlag(FEED_CATEGORY_KEYS.kills, ALL_FEED_CATEGORIES.kills)
  const [objectives, toggleObjectives] = usePersistedFlag(FEED_CATEGORY_KEYS.objectives, ALL_FEED_CATEGORIES.objectives)
  const [pickups, togglePickups] = usePersistedFlag(FEED_CATEGORY_KEYS.pickups, ALL_FEED_CATEGORIES.pickups)
  const [vehicles, toggleVehicles] = usePersistedFlag(FEED_CATEGORY_KEYS.vehicles, ALL_FEED_CATEGORIES.vehicles)
  const [medals, toggleMedals] = usePersistedFlag(FEED_CATEGORY_KEYS.medals, ALL_FEED_CATEGORIES.medals)
  const [assists, toggleAssists] = usePersistedFlag(FEED_CATEGORY_KEYS.assists, ALL_FEED_CATEGORIES.assists)
  const { showFeed: replies, toggleFeed: toggleReplies } = useChatterPrefs()
  const cats = useMemo<FeedCategories>(
    () => ({ kills, objectives, pickups, vehicles, medals, assists, replies }),
    [kills, objectives, pickups, vehicles, medals, assists, replies],
  )
  const toggles: Record<FeedCategoryId, () => void> = {
    kills: toggleKills, objectives: toggleObjectives, pickups: togglePickups,
    vehicles: toggleVehicles, medals: toggleMedals, assists: toggleAssists, replies: toggleReplies,
  }
  return {
    cats,
    toggle: (id) => toggles[id](),
    setMany: (ids, on) => {
      for (const id of FEED_CATEGORY_IDS) if (ids.includes(id) && cats[id] !== on) toggles[id]()
    },
  }
}
