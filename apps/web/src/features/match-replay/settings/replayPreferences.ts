/**
 * replayPreferences.ts — LA PORTE des préférences du rejeu : leurs clés, leurs défauts et leurs lectures validées.
 * Le patron de stockage (`lib/replay/preferenceStore` : clé simple, lecture sous try — navigation privée ou storage
 * refusé dégradent en silence vers la valeur par défaut, jamais une erreur affichée ni un plantage) y est réexporté.
 *
 * CENTRALISÉ ICI (CLAUDE.md règle 6, « à la 3e copie, centraliser ») : le tiroir de
 * réglages (décision utilisateur du 16/08) ajoute au son persisté les calques, la vitesse
 * et le filtre de catégories — quatre à six clés qui partagent EXACTEMENT ce patron.
 * useReplaySound et useReplaySettings l'importent tous les deux plutôt que de le
 * recopier une troisième fois chacun de leur côté.
 */
import { DEFAULT_EXPORT_FORMAT_ID, EXPORT_FORMAT_IDS, type ExportFormatId } from '../export/exportFormats'
import { DEFAULT_MAP_BACKGROUND_VARIANT, MAP_BACKGROUND_VARIANTS, type MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'
import { normalizeTurns, QUARTER_TURNS, type QuarterTurns } from '@/lib/replay/orientation'
import {
  persistPreference,
  readStoredChoice,
  readStoredFlag,
  readStoredNumber,
  readStoredRaw,
  removePreference,
  subscribePreference,
} from '@/lib/replay/preferenceStore'

// Le patron de stockage (lecture sous try, abonnés par clé) vit dans `lib/replay/preferenceStore`, partagé avec les
// autres vues 2D ; ce module reste l'unique porte des préférences du rejeu et le réexporte.
export { persistPreference, readStoredChoice, readStoredFlag, readStoredNumber, readStoredRaw, removePreference, subscribePreference }

/**
 * LE FORMAT DE L'EXPORT VIDÉO (plan « formats vidéo standard », décision D4, 2026-09-16) :
 * retenu dans CE navigateur, jamais côté serveur. La lecture est VALIDÉE contre le catalogue
 * (`export/exportFormats.ts`) : absente, inconnue ou écrite par une autre version -> 1080p.
 */
export const EXPORT_FORMAT_KEY = 'replay-export-format'

/** Le format retenu, ou le défaut du catalogue. */
export function readExportFormat(): ExportFormatId {
  return readStoredChoice(EXPORT_FORMAT_KEY, DEFAULT_EXPORT_FORMAT_ID, EXPORT_FORMAT_IDS)
}

/** Retient le format choisi. Stockage refusé : le choix vaut pour la session, sans erreur. */
export function persistExportFormat(id: ExportFormatId): void {
  persistPreference(EXPORT_FORMAT_KEY, id)
}

/**
 * LES CATÉGORIES DU FIL DES ÉLIMINATIONS : une case par catégorie (Éliminations, Objectifs, Armes et bonus, Véhicules,
 * Médailles, Assistances), retenue dans CE navigateur, jamais côté serveur. Toutes cochées par défaut : le fil entier.
 * La septième, Répliques, est le réglage « Lignes dans le fil » (`useChatterPrefs`) : elle n'a pas de clé ici.
 */
export const FEED_CATEGORY_KEYS = {
  kills: 'replay-feed-cat-kills',
  objectives: 'replay-feed-cat-objectives',
  pickups: 'replay-feed-cat-pickups',
  vehicles: 'replay-feed-cat-vehicles',
  medals: 'replay-feed-cat-medals',
  assists: 'replay-feed-cat-assists',
} as const

/**
 * LE FIL DES ÉLIMINATIONS POSÉ SUR LE PLAN (option « Fil des éliminations » du panneau Vue) : un OUI/NON retenu
 * dans CE navigateur, jamais côté serveur, lu et écrit comme les autres interrupteurs par `usePersistedFlag`
 * (`readStoredFlag` ci-dessus : absent ou stockage refusé -> la valeur par défaut). AFFICHÉ par défaut : c'est
 * le fil que le Cinéma montre quand la rangée de fiches est posée. L'option n'a d'effet que
 * là où ce fil peut se poser (le panneau ne la propose pas ailleurs) ; la clé et sa valeur valent pour tous les cadres.
 */
export const PLAN_FEED_KEY = 'replay-show-plan-feed'
export const PLAN_FEED_DEFAULT = true

/**
 * LA BARRE DE SCORE DE LA SCÈNE 3D (scores des deux équipes, chrono, icônes de zone) : un oui/non du panneau Vue, rubrique
 * Carte, proposé dans la vue 3D seulement. AFFICHÉE par défaut, comme dans le jeu. Passée à la scène (`SceneHost.scoreBar`),
 * qui la retire aussi de l'image exportée.
 */
export const SCENE3D_SCORE_BAR_KEY = 'replay-show-scene3d-score-bar'
export const SCENE3D_SCORE_BAR_DEFAULT = true

/**
 * L'ORIENTATION DE LA CARTE (`lib/replay/orientation`) est un réglage PAR CARTE : retenue dans CE
 * navigateur sous `replay-orientation.<mapId>`, jamais côté serveur. Une carte dont l'utilisateur
 * a tourné la vue s'ouvre ainsi toujours tournée, sans toucher aux autres.
 *
 * TROIS ÉTATS : aucun choix retenu (« Auto », règle `autoTurns`), ou un des quatre nombres de
 * quarts de tour (0 compris : un 0 retenu est un choix, pas une absence). La lecture est VALIDÉE
 * contre les quatre positions : absente, hors liste ou écrite par une autre version -> aucun choix.
 * Les valeurs écrites sont celles d'avant l'Auto, lues telles quelles.
 */
export const ORIENTATION_KEY_PREFIX = 'replay-orientation.'

/** Les valeurs écrites : le nombre de quarts de tour, en chaîne (`readStoredChoice` compare des chaînes). */
const ORIENTATION_VALUES: readonly string[] = QUARTER_TURNS.map(String)

/** La clé de stockage de l'orientation d'une carte. */
export function orientationKey(mapId: string): string {
  return `${ORIENTATION_KEY_PREFIX}${mapId}`
}

/** L'orientation retenue pour cette carte, ou `null` quand aucun choix n'est retenu (Auto). */
export function readOrientation(mapId: string): QuarterTurns | null {
  const raw = readStoredChoice(orientationKey(mapId), '', ORIENTATION_VALUES)
  return raw === '' ? null : normalizeTurns(Number(raw))
}

/** Retient l'orientation choisie pour cette carte. Stockage refusé : le choix vaut pour la session. */
export function persistOrientation(mapId: string, turns: QuarterTurns): void {
  persistPreference(orientationKey(mapId), String(turns))
}

/** Efface le choix retenu pour cette carte : elle revient en Auto. */
export function clearOrientation(mapId: string): void {
  removePreference(orientationKey(mapId))
}
/**
 * LE STYLE DU FOND DE CARTE (`lib/replay/mapBackgroundVariant`) : `plan` (défaut, la vue plan à hauteurs),
 * `rendu` ou `relief` (le terrain teinté par hauteur), un réglage GLOBAL — il vaut pour toutes les cartes et les trois vues 2D (rejeu,
 * Tactique, « Occupation du terrain »). Retenu dans CE navigateur, jamais côté serveur. La lecture est
 * VALIDÉE contre les trois valeurs : absente, inconnue ou écrite par une autre version -> `plan` (le défaut).
 * Le choix `plan` ne s'applique qu'à un fond qui porte une image plan, le choix `relief` qu'à un fond qui porte
 * un relief lisible : sinon le plan, puis le rendu, sont servis.
 */
export const BACKGROUND_STYLE_KEY = 'replay-background-style'

/** Le style de fond retenu, ou le plan (le défaut). */
export function readBackgroundStyle(): MapBackgroundVariant {
  return readStoredChoice(BACKGROUND_STYLE_KEY, DEFAULT_MAP_BACKGROUND_VARIANT, MAP_BACKGROUND_VARIANTS)
}

/** Retient le style choisi. Stockage refusé : le choix vaut pour la session, sans erreur. */
export function persistBackgroundStyle(style: MapBackgroundVariant): void {
  persistPreference(BACKGROUND_STYLE_KEY, style)
}

/**
 * LA DIMENSION DU REJEU (`2d` ou `3d`, commutateur à gauche du bouton « Vue ») : retenue dans CE navigateur, jamais
 * côté serveur, valable pour tous les matchs. La lecture est VALIDÉE contre les deux valeurs : absente, inconnue ou
 * écrite par une autre version -> `2d`. Le choix `3d` ne s'applique que si la vue 3D est offerte (`useReplayDimension`).
 */
export const REPLAY_DIMENSION_KEY = 'replay-dimension'
export const REPLAY_DIMENSIONS = ['2d', '3d'] as const
export type ReplayDimension = (typeof REPLAY_DIMENSIONS)[number]

/** La dimension retenue, ou la 2D. */
export function readDimension(): ReplayDimension {
  return readStoredChoice(REPLAY_DIMENSION_KEY, '2d', REPLAY_DIMENSIONS)
}

/** Retient la dimension choisie. Stockage refusé : le choix vaut pour la session, sans erreur. */
export function persistDimension(dimension: ReplayDimension): void {
  persistPreference(REPLAY_DIMENSION_KEY, dimension)
}

/** Lit la valeur qu'un abonné de la clé reçoit (chaîne brute) : tout ce qui n'est pas `3d` vaut `2d`. */
export function dimensionOfStored(raw: string): ReplayDimension {
  return raw === '3d' ? '3d' : '2d'
}
