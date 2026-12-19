/**
 * feedFilterLogic.ts — LES CATÉGORIES DU FIL des éliminations : une case à cocher par catégorie. Logique pure, aucune
 * chaîne d'interface (les libellés vivent dans `i18n/`).
 *
 * LE FILTRE NE PORTE QUE SUR LA LISTE AFFICHÉE. `filterFeedEntries` rend une liste neuve et ne touche jamais
 * `model.feed` : la frise et les effets de mort lisent ce fil-là, entier.
 *
 * UNE LIGNE PORTE UNE OU PLUSIEURS CATÉGORIES (`categoriesOfEntry`) et se montre dès que l'une d'elles est cochée :
 *  - un frag : Éliminations, plus Médailles s'il en porte, Assistances si son assistance est NOMMÉE, Objectifs s'il porte
 *    le badge « porteur » (la ligne d'objectif s'y est repliée) ou une élimination liée à l'objectif ;
 *  - une médaille seule : Médailles ; une mort sans tueur : Éliminations ;
 *  - une ligne d'événement : sa famille (Objectifs, Armes et bonus, Véhicules, Répliques).
 * Toutes cochées, le fil est entier ; décocher une catégorie en retire les lignes qui ne portent QUE celle-là. « Tout
 * sauf Éliminations » garde donc un frag qui porte une médaille tant que Médailles est cochée : les cases isolent
 * aussi (seules Médailles cochée, on lit les médailles et les frags qui en portent).
 *
 * « Répliques » est le réglage « Lignes dans le fil » du panneau : même état, deux commandes. Les lignes de réplique
 * sont donc toujours dans la liste complète (le menu les compte), et c'est la case qui les retient ou non.
 *
 * LE MENU. Toutes les catégories sont proposées ; Objectifs (un Assassin n'a aucune ligne d'objectif) et Répliques (le
 * film n'en porte aucune) sans ligne dans le match restent à leur place, grisées (`availableFeedCategories`).
 */
import type { ReplayFeedEntry } from './killFeedLogic'

/** Les catégories, dans l'ordre du menu. */
export const FEED_CATEGORY_IDS = ['kills', 'objectives', 'pickups', 'vehicles', 'medals', 'assists', 'replies'] as const

export type FeedCategoryId = (typeof FEED_CATEGORY_IDS)[number]

/** L'état des cases : une valeur par catégorie. */
export type FeedCategories = Readonly<Record<FeedCategoryId, boolean>>

/** Toutes les cases cochées : l'état d'ouverture, le fil entier. */
export const ALL_FEED_CATEGORIES: FeedCategories = {
  kills: true, objectives: true, pickups: true, vehicles: true, medals: true, assists: true, replies: true,
}

/**
 * Les catégories qui n'existent que si le match a au moins une ligne de leur famille : Objectifs (un Assassin n'en a
 * aucune) et Répliques (le film n'en porte aucune).
 */
const CONDITIONAL_CATEGORIES: readonly FeedCategoryId[] = ['objectives', 'replies']

/** Une entrée du menu : la catégorie, son nombre de lignes dans TOUT le match, et si le match en porte. */
export interface FeedCategoryOption {
  id: FeedCategoryId
  count: number
  /** Faux : aucune ligne de cette famille dans le match ; la case reste là, grisée. */
  available: boolean
}

/** Les catégories d'une ligne, dans l'ordre du menu. Une ligne sans catégorie propre (présence) suit les éliminations. */
export function categoriesOfEntry(entry: ReplayFeedEntry): FeedCategoryId[] {
  const out = new Set<FeedCategoryId>()
  if (entry.kill !== null) {
    out.add('kills')
    if (entry.kill.medals.length > 0) out.add('medals')
    if (entry.kill.assistState === 'named') out.add('assists')
    if (entry.flagCarrierKill === true || (entry.objectiveKills?.length ?? 0) > 0) out.add('objectives')
  }
  if (entry.medal !== null) out.add('medals')
  if (entry.event) out.add(entry.event.family)
  if (out.size === 0) out.add('kills')
  return FEED_CATEGORY_IDS.filter((id) => out.has(id))
}

/** Vrai quand la ligne porte une catégorie cochée. */
export function matchesFeedCategories(entry: ReplayFeedEntry, cats: FeedCategories): boolean {
  return categoriesOfEntry(entry).some((id) => cats[id])
}

/** Le nombre de lignes de chaque catégorie dans la liste complète du match. */
export function countByFeedCategory(entries: readonly ReplayFeedEntry[]): Record<FeedCategoryId, number> {
  const counts = Object.fromEntries(FEED_CATEGORY_IDS.map((id) => [id, 0])) as Record<FeedCategoryId, number>
  for (const e of entries) for (const id of categoriesOfEntry(e)) counts[id]++
  return counts
}

/** Les entrées du menu pour ce match : toutes, les catégories sans ligne possible marquées indisponibles. */
export function availableFeedCategories(entries: readonly ReplayFeedEntry[]): FeedCategoryOption[] {
  const counts = countByFeedCategory(entries)
  return FEED_CATEGORY_IDS.map((id) => ({
    id,
    count: counts[id],
    available: !CONDITIONAL_CATEGORIES.includes(id) || counts[id] > 0,
  }))
}

/** La liste affichée : les lignes du fil qui portent une catégorie cochée. Liste neuve, fil intact. */
export function filterFeedEntries(entries: readonly ReplayFeedEntry[], cats: FeedCategories): ReplayFeedEntry[] {
  return entries.filter((e) => matchesFeedCategories(e, cats))
}

/** Ce que dit le titre du fil : toutes les catégories proposées cochées, aucune, ou « n sur m ». */
export type FeedCategoriesSummary =
  | { kind: 'all' }
  | { kind: 'none' }
  | { kind: 'some'; on: number; total: number }

export function summarizeFeedCategories(options: readonly FeedCategoryOption[], cats: FeedCategories): FeedCategoriesSummary {
  const offered = options.filter((o) => o.available)
  const on = offered.filter((o) => cats[o.id]).length
  if (on === offered.length) return { kind: 'all' }
  if (on === 0) return { kind: 'none' }
  return { kind: 'some', on, total: offered.length }
}
