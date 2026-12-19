/**
 * highlightsLogic — la logique PURE de l'onglet « Temps forts » : le corps de la requête, la clé de
 * cache, le tri, et la forme des lignes du tableau. Aucun composant, aucun hook : les composants rendent
 * ce que ces fonctions décident.
 */
import type { SortingState } from '@tanstack/react-table'

import { normalizeExplorerTableRows } from '@/features/explorer/explorerTableRows'
import type {
  ExplorerMatchRow,
  FilterContextInput,
  HighlightMoment,
  HighlightsScopeQuery,
  HighlightsScopeResponse,
  SessionLabelEntry,
  SessionOption,
  TeammateOption,
} from '@/lib/api/types'

/** Lignes par page : celle de l'Explorer. */
export const HIGHLIGHTS_PAGE_SIZE = 20

/** Le tri d'arrivée : les matchs les plus récents d'abord, comme le serveur sans `sort_field`. */
export const HIGHLIGHTS_SORTING_DEFAUT: SortingState = [{ id: 'start_time', desc: true }]

/** Une ligne du tableau : les colonnes du match au format de l'Explorer, et le moment de la ligne. */
export interface HighlightRow extends ExplorerMatchRow {
  moment: HighlightMoment
}

/**
 * Les lignes servies, au format que `ExplorerMatchesTable` attend. Le serveur rend une ligne par moment ;
 * les colonnes du match se répètent d'une ligne à l'autre d'un même match.
 */
export function highlightRows(items: HighlightsScopeResponse['table']['items'] | undefined): HighlightRow[] {
  const rows = items ?? []
  const matchs = normalizeExplorerTableRows(rows.map((r) => r.match))
  return rows.map((r, i) => ({ ...matchs[i], moment: r.moment }))
}

/** Le moment d'une ligne du tableau, ou `undefined` pour une ligne qui n'en porte pas. */
export function momentOf(row: ExplorerMatchRow): HighlightMoment | undefined {
  return (row as Partial<HighlightRow>).moment
}

/** Les sessions offertes au sélecteur : toutes, solo et escouade, dans l'ordre servi (la plus récente d'abord). */
export function sessionsDuSelecteur(options: readonly SessionOption[]): SessionLabelEntry[] {
  return options.map((o) => ({ label: o.label, started_at: o.started_at_utc, ended_at: o.ended_at_utc, match_count: o.match_count }))
}

/** Sépare les sessions choisies en solo et en escouade ; une étiquette que les options ne connaissent plus est écartée. */
export function repartirSessions(
  labels: readonly string[],
  options: readonly SessionOption[],
): { solo: string[]; squad: string[] } {
  const squadOf = new Map(options.map((o) => [o.label, o.is_squad]))
  const out: { solo: string[]; squad: string[] } = { solo: [], squad: [] }
  for (const label of labels) {
    const squad = squadOf.get(label)
    if (squad === undefined) continue
    ;(squad ? out.squad : out.solo).push(label)
  }
  return out
}

/** Les paramètres de la requête qui disent QUOI lister (tout sauf la page et le tri). */
export interface HighlightsScope {
  filters: FilterContextInput
  /** Labels des sessions solo choisies (`SessionMultiSelect`). */
  soloSessions: readonly string[]
  /** Labels des sessions d'escouade choisies : elles gardent tous les matchs de leur label. */
  squadSessions?: readonly string[]
  /** Xuids des coéquipiers dont on liste aussi les moments ; vide = le joueur actif seul. */
  teammateXuids: readonly string[]
}

/**
 * Le corps de POST .../pages/highlights/query. Les listes sont TRIÉES : l'ordre de choix de l'utilisateur
 * ne doit pas fabriquer deux requêtes (donc deux clés de cache) pour un même périmètre.
 */
export function buildHighlightsRequest(
  scope: HighlightsScope,
  page: number,
  sorting: SortingState,
): HighlightsScopeQuery {
  const tri = sorting[0]
  return {
    filters: scope.filters,
    picked_solo_session_labels: [...scope.soloSessions].sort(),
    picked_squad_session_labels: [...(scope.squadSessions ?? [])].sort(),
    teammate_xuids: [...scope.teammateXuids].sort(),
    pagination: { page, page_size: HIGHLIGHTS_PAGE_SIZE },
    ...(tri ? { sort_field: tri.id, sort_dir: tri.desc ? ('desc' as const) : ('asc' as const) } : {}),
  }
}

/** La clé de cache d'une requête : son corps, tel qu'envoyé. */
export function highlightsRequestKey(request: HighlightsScopeQuery): string {
  return JSON.stringify(request)
}

/** La clé du seul périmètre : change quand il faut revenir à la première page. */
export function highlightsScopeKey(scope: HighlightsScope): string {
  return JSON.stringify({
    f: scope.filters,
    s: [...scope.soloSessions].sort(),
    q: [...(scope.squadSessions ?? [])].sort(),
    t: [...scope.teammateXuids].sort(),
  })
}

/**
 * Le chrono du match auquel le moment commence, en ms, ou `null` quand le chrono n'est pas lu pour ce
 * match : l'axe du rejeu n'est PAS le chrono du match (il compte aussi l'avant-match), le donner pour tel
 * serait une fausse heure.
 */
export function momentClockMs(moment: HighlightMoment): number | null {
  return moment.start_match_ms ?? null
}

/**
 * Où ouvrir le rejeu pour ce moment : au chrono du match quand il est lu, sinon sur l'axe du film. Les
 * deux horloges sont celles que la route du rejeu sait convertir (`?t=<ms>&clock=match|film`).
 */
export function momentReplaySearch(moment: HighlightMoment): { t: string; clock: 'match' | 'film' } {
  if (moment.start_match_ms != null) return { t: String(moment.start_match_ms), clock: 'match' }
  return { t: String(moment.start_replay_ms), clock: 'film' }
}

// --- Les amis seuls dans le sélecteur -----------------------------------------------------------------
// Le serveur ne liste que les moments du joueur actif et de ses amis (`service/highlights/audience.go`) :
// proposer un coéquipier qui n'est pas ami donnerait une composition sans aucune ligne.

const cle = (gamertag: string) => gamertag.trim().toLowerCase()

/** amisSeulement — les propositions du sélecteur qui sont des amis déclarés (casse ignorée). */
export function amisSeulement(options: readonly TeammateOption[], amis: readonly string[]): TeammateOption[] {
  const connus = new Set(amis.map(cle))
  return options.filter((o) => connus.has(cle(o.gamertag)))
}

/** coequipiersAmis — d'une composition, les seuls amis déclarés, dans leur ordre. */
export function coequipiersAmis(gamertags: readonly string[], amis: readonly string[]): string[] {
  const connus = new Set(amis.map(cle))
  return gamertags.filter((g) => connus.has(cle(g)))
}

/** Pourquoi le sélecteur n'a rien à proposer. */
export type VideDuSelecteur = 'aucun-ami' | 'aucun-coequipier-ami' | 'amis-illisibles'

/**
 * videDuSelecteur — la raison d'un sélecteur sans proposition, ou null quand il en a. Une liste d'amis
 * illisible ne se présente pas comme une liste vide : la cause n'est pas la même.
 */
export function videDuSelecteur(
  propositions: number,
  amis: readonly string[],
  amisIllisibles: boolean,
): VideDuSelecteur | null {
  if (propositions > 0) return null
  if (amisIllisibles) return 'amis-illisibles'
  return amis.length === 0 ? 'aucun-ami' : 'aucun-coequipier-ami'
}
