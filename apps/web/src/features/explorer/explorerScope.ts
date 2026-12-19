/**
 * explorerScope — contrat d'état persistable de la page Explorer (mode Matchs).
 *
 * Définit les deux représentations manipulées par `usePageScope` :
 *   - `ExplorerScope`        : état riche consommé par ExplorerPage (Set<string>)
 *   - `EncodedExplorerScope` : forme plate sérialisée en query params d'URL
 *
 * + le schéma Zod `explorerSearchSchema` utilisé par `validateSearch` de la
 *   route (inclut `mode`/`target`, gérés séparément côté composant).
 *
 * Param URL ↔ champ applicatif :
 *   start → startDate · end → endDate · scope → squadScope · mid → matchIDSearch
 *   exp → expTypes · pl → playlists · maps → mapNames · modes → modeNames
 *   perf → perfTiers · skill → skillTiers · outcome → outcomeFilter
 *   replay → replayScope
 *
 * Le tri du tableau (mode Matchs) est CLIENT et éphémère (état interne du tableau,
 * non persisté dans l'URL) — cf. thought_log 2026-07-17.
 *
 * Cf. plan nav-context-unification (Phase 1) et `@/lib/page-scope`.
 */
import { z } from 'zod'

import { dayEndUtc, dayStartUtc } from '@/lib/api/periodWire'
import { csvToSet, setToCsv } from '@/lib/page-scope/serialize'
import type { ExplorerManifestKey } from '@/lib/i18n/generated/explorer'
import {
  labelsFor,
  type MatchFilterLabels,
  type MatchFilterOutcome,
  type MatchNavFilterSpec,
} from '@/lib/match-nav/navContext'

export type SquadScope = '' | 'solo' | 'squad'
/**
 * Présence d'un rejeu : tous / avec (rejeu 2D) / avec 3D (s'ouvre en 3D : rejeu 3D prêt) / sans. `with_3d` n'est
 * proposé qu'au bureau avec « Rejeu 3D » actif : voir [effectiveReplayScope].
 */
export type ReplayScope = '' | 'with' | 'with_3d' | 'without'

/** Les valeurs proposées par le sélecteur « Rejeu », dans l'ordre : `with_3d` seulement quand le rejeu 3D est offert. */
export function replayScopeValues(replay3D: boolean): readonly ReplayScope[] {
  return replay3D ? ['', 'with', 'with_3d', 'without'] : ['', 'with', 'without']
}

/** Le libellé (manifeste Explorateur) de chaque valeur du filtre « Rejeu ». */
export const REPLAY_SCOPE_LABEL_KEY: Record<ReplayScope, ExplorerManifestKey> = {
  '': 'explorer.filters.replay_all',
  with: 'explorer.filters.replay_with',
  with_3d: 'explorer.filters.replay_with_3d',
  without: 'explorer.filters.replay_without',
}

/**
 * La valeur du filtre « Rejeu » réellement appliquée (miroir, URL, charge utile, bandeau des filtres actifs) :
 * un titre sans rejeu neutralise tout ; `with_3d` retombe sur `with` quand le rejeu 3D n'est pas offert (serveur
 * hébergé, réglage inactif) : un lien ou une valeur mémorisée d'un autre poste ne filtre jamais sur une 3D
 * absente. La valeur mémorisée n'est pas effacée.
 */
export function effectiveReplayScope(
  memorised: ReplayScope,
  offered: { replay: boolean; replay3D: boolean },
): ReplayScope {
  if (!offered.replay) return ''
  if (memorised === 'with_3d' && !offered.replay3D) return 'with'
  return memorised
}

/** État riche consommé par ExplorerPage. */
export interface ExplorerScope {
  startDate: string
  endDate: string
  squadScope: SquadScope
  replayScope: ReplayScope
  matchIDSearch: string
  expTypes: Set<string>
  playlists: Set<string>
  mapNames: Set<string>
  modeNames: Set<string>
  perfTiers: Set<string>
  skillTiers: Set<string>
  outcomeFilter: Set<string>
}

/** Forme plate sérialisée en query params (toutes les clés optionnelles). */
export interface EncodedExplorerScope {
  start?: string
  end?: string
  scope?: SquadScope
  replay?: ReplayScope
  mid?: string
  exp?: string
  pl?: string
  maps?: string
  modes?: string
  perf?: string
  skill?: string
  outcome?: string
}

/** Clés de scope dans l'URL (détection cold-start + reset). */
export const EXPLORER_URL_KEYS: readonly (keyof EncodedExplorerScope)[] = [
  'start',
  'end',
  'scope',
  'replay',
  'mid',
  'exp',
  'pl',
  'maps',
  'modes',
  'perf',
  'skill',
  'outcome',
]

/** App → URL. Toutes les clés présentes ; `undefined` pour les valeurs vides
 *  (param omis de l'URL et du miroir). */
export function encodeExplorerScope(s: ExplorerScope): EncodedExplorerScope {
  return {
    start: s.startDate || undefined,
    end: s.endDate || undefined,
    scope: s.squadScope || undefined,
    replay: s.replayScope || undefined,
    mid: s.matchIDSearch || undefined,
    exp: setToCsv(s.expTypes),
    pl: setToCsv(s.playlists),
    maps: setToCsv(s.mapNames),
    modes: setToCsv(s.modeNames),
    perf: setToCsv(s.perfTiers),
    skill: setToCsv(s.skillTiers),
    outcome: setToCsv(s.outcomeFilter),
  }
}

/** URL (partielle) → App. Remplit les défauts pour les params absents. */
export function decodeExplorerScope(raw: Partial<EncodedExplorerScope>): ExplorerScope {
  const sc = raw.scope
  const rp = raw.replay
  return {
    startDate: raw.start ?? '',
    endDate: raw.end ?? '',
    squadScope: sc === 'solo' || sc === 'squad' ? sc : '',
    replayScope: rp === 'with' || rp === 'with_3d' || rp === 'without' ? rp : '',
    matchIDSearch: raw.mid ?? '',
    expTypes: csvToSet(raw.exp),
    playlists: csvToSet(raw.pl),
    mapNames: csvToSet(raw.maps),
    modeNames: csvToSet(raw.modes),
    perfTiers: csvToSet(raw.perf),
    skillTiers: csvToSet(raw.skill),
    outcomeFilter: csvToSet(raw.outcome),
  }
}

/**
 * Schéma de validation du search de la route Explorer.
 * `mode`/`target` (existants, gérés par ExplorerPage) + tous les filtres de
 * scope. Tout est optionnel : un param invalide est ignoré (chaîne libre côté
 * filtres, décodage tolérant dans `decodeExplorerScope`).
 */
export const explorerSearchSchema = z.object({
  mode: z.enum(['matches', 'player']).optional(),
  target: z.string().optional(),
  // xuid optionnel transmis par le Classement : permet à l'Explorer de servir le
  // profil live d'un joueur absent des données locales (cf. goToExplorer).
  targetXuid: z.string().optional(),
  start: z.string().optional(),
  end: z.string().optional(),
  scope: z.enum(['solo', 'squad']).optional(),
  replay: z.enum(['with', 'with_3d', 'without']).optional(),
  mid: z.string().optional(),
  exp: z.string().optional(),
  pl: z.string().optional(),
  maps: z.string().optional(),
  modes: z.string().optional(),
  perf: z.string().optional(),
  skill: z.string().optional(),
  outcome: z.string().optional(),
})

/** Code outcome (DuckDB) → label canonique MatchNavFilterSpec. */
const OUTCOME_CODE_TO_LABEL: Record<string, MatchFilterOutcome> = {
  '2': 'win',
  '3': 'loss',
  '1': 'draw',
  '4': 'dnf',
}

/**
 * Construit un `MatchNavFilterSpec` (nav match-view) depuis le scope Explorer —
 * Phase 4 (connexion des filtres Explorer à la navigation contextuelle).
 *
 * Avant : ExplorerMatchesTable dérivait son filterSpec du `soloFilterStore`
 * (vide en contexte Explorer) → la nav prev/next tombait en chronologie globale
 * dès qu'on ouvrait un match depuis Explorer. Désormais le scope local pilote
 * directement le filterSpec (multi-playlist/mode supportés par le backend Q25
 * depuis la Phase 3).
 *
 * Mapping :
 *   - playlists    → playlist_names (égalité exacte, IN (...) backend)
 *   - modeNames    → mode_categories (cohérent avec le contextDescriptor qui
 *     traite déjà modeNames comme catégorie ; catégorie non résolue = ignorée
 *     côté backend, dégradation gracieuse)
 *   - dates        → date_from/date_to (T00:00:00Z / T23:59:59Z inclusif)
 *   - outcome      → seulement si exactement 1 sélectionné (MatchNavFilterSpec.outcome
 *     est mono-valeur ; multi-outcome → on n'applique pas le filtre)
 *
 * `labels` : libellés affichés (langue de la page) des clés ci-dessus, posés à côté d'elles pour que le
 * compteur de la vue du match nomme le filtre dans la langue de la page ; les clés restent ce qui filtre.
 *
 * Note : la nav in-liste reste portée par `matchIds` (exact) ; ce filterSpec
 * est la couche de durabilité F5/lien partagé. Retourne `undefined` si aucun
 * axe mappable (URL non polluée, fallback Q25 global).
 */
export function explorerScopeToFilterSpec(
  s: ExplorerScope,
  labels?: { playlists?: MatchFilterLabels; modes?: MatchFilterLabels },
): MatchNavFilterSpec | undefined {
  const spec: MatchNavFilterSpec = {}
  if (s.playlists.size > 0) {
    spec.playlist_names = [...s.playlists]
    const names = labelsFor(spec.playlist_names, labels?.playlists)
    if (names) spec.playlist_labels = names
  }
  if (s.modeNames.size > 0) {
    spec.mode_categories = [...s.modeNames]
    const names = labelsFor(spec.mode_categories, labels?.modes)
    if (names) spec.mode_labels = names
  }
  if (s.startDate) spec.date_from = dayStartUtc(s.startDate)
  if (s.endDate) spec.date_to = dayEndUtc(s.endDate)
  if (s.outcomeFilter.size === 1) {
    const [code] = [...s.outcomeFilter]
    const label = code ? OUTCOME_CODE_TO_LABEL[code] : undefined
    if (label) spec.outcome = label
  }
  if (
    !spec.playlist_names &&
    !spec.mode_categories &&
    !spec.date_from &&
    !spec.date_to &&
    !spec.outcome
  ) {
    return undefined
  }
  return spec
}
