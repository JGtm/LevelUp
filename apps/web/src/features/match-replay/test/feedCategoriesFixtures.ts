/**
 * feedCategoriesFixtures.ts — LES CASES DU FIL, POSÉES POUR LES TESTS dans le stockage du navigateur : les six cases de lignes
 * et la septième (« Répliques », le réglage « Lignes dans le fil »). Rien ici n'asserte.
 */
import { FEED_CATEGORY_IDS, type FeedCategoryId } from '../model/feedFilterLogic'
import { FEED_CATEGORY_KEYS, persistPreference, removePreference } from '../settings/replayPreferences'

const REPLIES_KEY = 'replay-show-chatter-feed'

function keyOf(id: FeedCategoryId): string {
  return id === 'replies' ? REPLIES_KEY : FEED_CATEGORY_KEYS[id]
}

/** Ne laisse cochées que ces cases : l'équivalent de l'ancien filtre unique. */
export function showOnlyFeed(...ids: FeedCategoryId[]): void {
  for (const id of FEED_CATEGORY_IDS) persistPreference(keyOf(id), String(ids.includes(id)))
}

/** Rend les cases à leur état d'ouverture : toutes cochées. */
export function resetFeedCategories(): void {
  for (const id of FEED_CATEGORY_IDS) removePreference(keyOf(id))
}
