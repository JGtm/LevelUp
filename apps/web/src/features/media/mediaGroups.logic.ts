/**
 * mediaGroups.logic — LE REGROUPEMENT DES MÉDIAS d'une page de la galerie, hors de tout composant : par auteur, par carte, par
 * mode, par session (médias contigus à moins de 30 minutes) et par match. Le serveur trie la page selon le regroupement ; ces
 * fonctions en font des groupes à titre, dans l'ordre où ils apparaissent.
 *
 * « PAR MATCH » ne change pas la mosaïque : les vignettes gardent leur gabarit, seul leur fond et leur contour changent
 * (`MediaMatchBands`). Le serveur ne connaît pas ce regroupement : le tri de la page est celui de la galerie, et les médias
 * d'un même match, contigus dans un tri par date, sont ici rassemblés dans la page. Les médias sans match forment un dernier
 * groupe, sans bande.
 */
import type { ManifestLocale } from '@/lib/i18n/format'
import { intlLocale } from '@/lib/formatters'
import type { NormalizedMediaItem } from '@/lib/api/types'

import type { MediaText } from './i18n'

// Une session = run de matchs séparés par ≤ 30 minutes (heuristique alignée
// sur la définition session_id de stats.duckdb).
const SESSION_GAP_MS = 30 * 60 * 1000

/** La valeur du regroupement « Par match » : le serveur ne la reçoit pas. */
export const GROUP_BY_MATCH = 'match'

/** Clé du groupe des médias sans match. */
export const NO_MATCH_GROUP_KEY = 'match:__none__'

export interface MediaGroup {
  key: string
  label: string
  items: NormalizedMediaItem[]
}

function itemTimestamp(item: NormalizedMediaItem): number | null {
  const raw = item.capture_end_utc ?? item.match_start_time
  if (!raw) return null
  const t = new Date(raw).getTime()
  return Number.isNaN(t) ? null : t
}

function buildSessionGroups(items: NormalizedMediaItem[], text: MediaText, locale: ManifestLocale): MediaGroup[] {
  if (items.length === 0) return []
  const formatter = new Intl.DateTimeFormat(intlLocale(locale), {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })

  // Le backend trie déjà par DESC (groupBy=session = timeOrderExpr DESC).
  // On regroupe les items contigus dont l'écart de timestamp est ≤ SESSION_GAP_MS.
  const groups: MediaGroup[] = []
  let currentGroup: MediaGroup | null = null
  let lastTs: number | null = null

  for (const item of items) {
    const ts = itemTimestamp(item)
    if (ts === null) {
      // pas de timestamp → bucket "session inconnue", à part
      const orphan = groups.find((g) => g.key === 'session:__none__')
      if (orphan) {
        orphan.items.push(item)
      } else {
        groups.push({ key: 'session:__none__', label: text.groupSection.unknownSession, items: [item] })
      }
      continue
    }
    const tooFar = lastTs === null || Math.abs(lastTs - ts) > SESSION_GAP_MS
    if (!currentGroup || tooFar) {
      currentGroup = {
        key: `session:${ts}`,
        label: `${text.groupSection.sessionOfPrefix} ${formatter.format(new Date(ts))}`,
        items: [],
      }
      groups.push(currentGroup)
    }
    currentGroup.items.push(item)
    lastTs = ts
  }
  return groups
}

function buildSimpleGroups(items: NormalizedMediaItem[], groupBy: string, text: MediaText): MediaGroup[] {
  if (items.length === 0) return []
  const order: string[] = []
  const map = new Map<string, MediaGroup>()
  for (const item of items) {
    let key: string
    let label: string
    switch (groupBy) {
      case 'owner': {
        const owner = item.owner_gamertag?.trim() || ''
        key = owner ? `owner:${owner}` : 'owner:__none__'
        label = owner || text.groupSection.unknownOwner
        break
      }
      case 'map': {
        const mapName = item.map_name?.trim() || ''
        key = mapName ? `map:${mapName}` : 'map:__none__'
        label = mapName || text.groupSection.unknownMap
        break
      }
      case 'mode': {
        const modeName = item.mode_name?.trim() || ''
        key = modeName ? `mode:${modeName}` : 'mode:__none__'
        label = modeName || text.groupSection.unknownMode
        break
      }
      default:
        return [{ key: '__all__', label: '', items }]
    }
    let group = map.get(key)
    if (!group) {
      group = { key, label, items: [] }
      map.set(key, group)
      order.push(key)
    }
    group.items.push(item)
  }
  return order.map((key) => map.get(key) as MediaGroup)
}

/**
 * Un groupe par match, dans l'ordre où chaque match apparaît dans la page ; les médias sans match en dernier. Aucun libellé :
 * la vignette porte déjà sa carte et sa date.
 */
function buildMatchGroups(items: NormalizedMediaItem[]): MediaGroup[] {
  const byMatch = new Map<string, MediaGroup>()
  const orphans: NormalizedMediaItem[] = []
  for (const item of items) {
    if (!item.match_id) {
      orphans.push(item)
      continue
    }
    const key = `match:${item.match_id}`
    const group = byMatch.get(key) ?? { key, label: '', items: [] }
    group.items.push(item)
    byMatch.set(key, group)
  }
  const groups = [...byMatch.values()]
  if (orphans.length > 0) groups.push({ key: NO_MATCH_GROUP_KEY, label: '', items: orphans })
  return groups
}

export function buildGroups(items: NormalizedMediaItem[], groupBy: string, text: MediaText, locale: ManifestLocale): MediaGroup[] {
  if (!groupBy || items.length === 0) {
    return [{ key: '__all__', label: '', items }]
  }
  if (groupBy === GROUP_BY_MATCH) return buildMatchGroups(items)
  if (groupBy === 'session') return buildSessionGroups(items, text, locale)
  return buildSimpleGroups(items, groupBy, text)
}
