/**
 * useFeedView — LA LISTE DU FIL VUE À L'INSTANT LU, sans aucun rendu : tout affichage du fil (la
 * colonne du Standard, un fil posé sur le plan, un extrait dans la fiche) lit ici la MÊME liste, au lieu
 * de la recomposer chacun de son côté.
 *
 * CE QU'ELLE COMPOSE. Le fil de la page (`entries`, jamais modifié : la frise et les effets de mort
 * le lisent entier) plus les lignes d'événement du document (objectifs, prises, véhicules), passé aux
 * cases cochées du fil (une préférence retenue dans le navigateur, répliques comprises), puis coupé à l'instant lu. Les cases
 * sont partagées : tout affichage qui les lit suit le choix fait dans un autre.
 *
 * L'ORDRE EST CELUI DU FIL : de la plus récente à la plus ancienne. Un affichage qui veut la plus
 * récente en bas renverse la liste ; il ne la refiltre pas.
 *
 * LA LIGNE CHOISIE vient de la mise en valeur du magasin de lecture (`selectedKey`) ; `select` est le
 * geste de clic — la mise en valeur d'abord, puis le saut (pause sur l'image du frag). Il vaut `null`
 * quand le fil est en lecture seule : pas de magasin, ou pas de document où viser une image.
 */
import { useCallback, useMemo } from 'react'

import type { FilmAllegiance } from '../../../lib/replay/filmAllegiance'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayLocale } from '../i18n/i18n'
import { withEventLines } from '../model/feedEventLines'
import {
  availableFeedCategories,
  filterFeedEntries,
  summarizeFeedCategories,
  type FeedCategories,
  type FeedCategoriesSummary,
  type FeedCategoryId,
  type FeedCategoryOption,
} from '../model/feedFilterLogic'
import { chatterShownFor } from '../model/chatterLines'
import { feedAt, type ReplayFeedEntry } from '../model/killFeedLogic'
import { focusTargetOf } from '../model/killFocusLogic'
import { NO_WEAPON_ICONS, type WeaponIconsByKey } from '../model/killSourceIcons'
import { usePlaybackFocus, type PlaybackStore } from '../model/playbackStore'
import type { HiddenPlayers } from '../model/playerPanelLogic'
import { useFeedCategories } from '../settings/useFeedCategories'
import { useChatterLines } from './useChatterLines'
import { useFeedEventEntries } from './useFeedEventEntries'

export interface FeedViewInput {
  /** Le fil aligné de la page (`buildFeedEntries`), TRIÉ : la coupe à l'instant lu s'arrête au premier postérieur. */
  entries: ReplayFeedEntry[]
  /** L'instant lu, sur l'axe BRUT du film : il décide de ce qui est visible. */
  nowMs: number
  /** Le document de rejeu, source des lignes d'événement ; absent : le fil ne porte que `entries`. */
  doc?: ReplayDocumentReady | null
  locale: ReplayLocale
  /** L'allégeance du film : ses camps écrivent le score des lignes de fin de manche. */
  allegiance: FilmAllegiance
  /** Les pictogrammes d'arme du titre, pour les lignes de destruction de véhicule. */
  weaponIcons?: WeaponIconsByKey
  /** Le magasin de lecture de la page : sans lui, aucune ligne n'est choisie ni cliquable. */
  playbackStore?: PlaybackStore
  /** Les joueurs masqués (« Seul », « Masquer ») : une réplique est à son joueur, elle se retire du fil avec lui. Absent = tout se montre. */
  hiddenPlayers?: HiddenPlayers | null
}

export interface FeedView {
  /** Les lignes visibles à l'instant lu, filtrées, de la plus récente à la plus ancienne. */
  lines: ReplayFeedEntry[]
  /** Les cases proposées pour ce match, avec leur nombre de lignes dans tout le match. */
  options: FeedCategoryOption[]
  /** Les cases cochées, ce qu'en dit le titre, et les gestes qui les changent (et les retiennent). */
  categories: FeedCategories
  summary: FeedCategoriesSummary
  toggleCategory: (id: FeedCategoryId) => void
  /** Coche (ou décoche) toutes les cases proposées. */
  setAllCategories: (on: boolean) => void
  /** Aucune case cochée : le fil est vide par choix, pas faute de lignes. */
  noneChecked: boolean
  /** Vrai quand les cases cochées n'ont AUCUNE ligne dans tout le match (et pas seulement à cet instant). */
  matchHasNone: boolean
  /** La clé de la ligne mise en valeur, ou `null`. */
  selectedKey: string | null
  /** Le clic sur une ligne de frag ; `null` quand le fil est en lecture seule. */
  select: ((entry: ReplayFeedEntry) => void) | null
}

export function useFeedView({
  entries,
  nowMs,
  doc,
  locale,
  allegiance,
  weaponIcons = NO_WEAPON_ICONS,
  playbackStore,
  hiddenPlayers = null,
}: FeedViewInput): FeedView {
  const campIds = useMemo(() => allegiance.camps.map((c) => c.team), [allegiance])
  const chatter = useChatterLines(doc, locale)
  const events = useFeedEventEntries(doc, locale, weaponIcons, campIds, chatter)
  const fullFeed = useMemo(() => withEventLines(entries, events), [entries, events])
  const options = useMemo(() => availableFeedCategories(fullFeed), [fullFeed])
  const { cats: categories, toggle: toggleCategory, setMany } = useFeedCategories()
  const summary = useMemo(() => summarizeFeedCategories(options, categories), [options, categories])
  const setAllCategories = useCallback(
    (on: boolean) => setMany(options.filter((o) => o.available).map((o) => o.id), on),
    [options, setMany],
  )
  const kept = useMemo(() => filterFeedEntries(fullFeed, categories), [fullFeed, categories])
  const shown = useMemo(() => {
    const chatterShown = chatterShownFor(hiddenPlayers)
    // Une réplique est à son joueur : masqué, il emporte sa ligne du fil (les autres lignes ne changent pas).
    return chatterShown
      ? kept.filter((e) => e.event?.family !== 'replies' || chatterShown({ xuid: e.event.xuid }))
      : kept
  }, [kept, hiddenPlayers])
  const lines = useMemo(() => feedAt(shown, nowMs), [shown, nowMs])
  const noneChecked = summary.kind === 'none'
  const matchHasNone = kept.length === 0

  const selectedKey = usePlaybackFocus(playbackStore)?.entryKey ?? null
  const selectable = playbackStore !== undefined && doc != null
  const select = useCallback(
    (entry: ReplayFeedEntry) => {
      const target = playbackStore && doc ? focusTargetOf(entry, doc) : null
      if (!playbackStore || !target) return
      playbackStore.focusKill(target)
      playbackStore.requestSeek(target.frame)
    },
    [playbackStore, doc],
  )

  return {
    lines, options, categories, summary, toggleCategory, setAllCategories, noneChecked, matchHasNone, selectedKey,
    select: selectable ? select : null,
  }
}
