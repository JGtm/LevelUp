/**
 * scene3dStageLogic.ts — CE QUE LA VUE 3D MONTRE selon l'état de préparation du match : la scène, ou un bandeau à
 * sa place qui dit où en est la préparation. Logique pure, sans React ni scène : les états et les mots du
 * prototype validé (L0.1 à L0.3) s'y lisent un à un.
 *
 * LA SCÈNE S'OUVRE SUR UN MATCH PRÊT, en qualité standard, ou en haute définition quand celle-ci est prête
 * aussi. Tout autre état est un bandeau : jamais une scène qui construit d'elle-même (`autoBuild` reste faux), la
 * file de LevelUp décide. Un échec définitif (carte inconnue, fichiers du jeu absents) n'offre aucune action
 * impossible ; la 2D reste le chemin.
 *
 * LA BARRE DE LA HAUTE DÉFINITION (`highBarOf`) ne se montre que sous la scène : « Passer en haute définition »
 * quand rien n'est demandé, l'avancement et « Annuler » pendant la construction, « Haute définition active » une
 * fois prête. Le bouton n'existe pas quand la demande est impossible (la 3D n'est pas servie).
 */
import type { Replay3DMatchState, Replay3DQuality, Replay3DQualityState } from './replay3dQueries'

/** Sous ce seuil de progression la construction se prépare encore (registre des données) : barre indéterminée. */
const PREPARING_BELOW = 0.01

/** Le bandeau, par état. */
export type BandView =
  | { kind: 'loading' }
  /** La scène ne sert pas ce match (réglage, jeu absent, scène fermée) : un mot, aucune action. */
  | { kind: 'unavailable' }
  | { kind: 'absent' }
  | { kind: 'queued'; waiting: boolean; position: number }
  | { kind: 'building'; preparing: boolean; progress: number }
  | { kind: 'failed'; retryable: boolean; message: string }
  | { kind: 'no_space'; message: string }
  /** Construit dans un format plus ancien : il se refait avant de s'ouvrir. */
  | { kind: 'outdated' }
  | { kind: 'documentError' }
  /** Le paquet de la scène n'a pas pu se charger ou se monter. */
  | { kind: 'loadError' }

export type StageView = { kind: 'scene'; quality: Replay3DQuality } | { kind: 'band'; band: BandView }

/** L'état de lecture du document complet que la scène lit. */
export type DocumentStatus = 'loading' | 'ready' | 'error'

/** bandOf : le bandeau d'une qualité qui n'est pas prête. */
export function bandOf(q: Replay3DQualityState): BandView {
  switch (q.state) {
    case 'queued':
      return { kind: 'queued', waiting: q.waiting_for_game, position: q.position }
    case 'building':
      return {
        kind: 'building',
        preparing: q.step === 'registering' || q.progress < PREPARING_BELOW,
        progress: q.progress,
      }
    case 'failed':
      return { kind: 'failed', retryable: q.retryable, message: q.message }
    case 'no_space':
      return { kind: 'no_space', message: q.message }
    case 'outdated':
      return { kind: 'outdated' }
    case 'unavailable':
      return { kind: 'unavailable' }
    default:
      return { kind: 'absent' }
  }
}

/**
 * stageViewOf décide ce que la vue 3D montre. `state` absent : l'état se lit encore. Un match prêt dont le
 * document n'est pas encore là attend (`loading`) ; un document illisible est un bandeau d'erreur.
 */
export function stageViewOf(state: Replay3DMatchState | undefined, documentStatus: DocumentStatus): StageView {
  if (!state) return { kind: 'band', band: { kind: 'loading' } }
  const quality: Replay3DQuality | null =
    state.high.state === 'ready' ? 'high' : state.standard.state === 'ready' ? 'standard' : null
  if (!quality) return { kind: 'band', band: bandOf(state.standard) }
  if (documentStatus === 'loading') return { kind: 'band', band: { kind: 'loading' } }
  if (documentStatus === 'error') return { kind: 'band', band: { kind: 'documentError' } }
  return { kind: 'scene', quality }
}

/** La barre de la haute définition sous la scène. */
export type HighBar =
  | { kind: 'active' }
  | { kind: 'building'; preparing: boolean; progress: number }
  | { kind: 'queued'; position: number }
  | { kind: 'failed'; retryable: boolean; message: string }
  | { kind: 'no_space'; message: string }
  /** Rien n'est demandé : le bouton « Passer en haute définition ». */
  | { kind: 'offer' }

/** highBarOf : la barre de la haute définition, depuis l'état de cette qualité. */
export function highBarOf(high: Replay3DQualityState): HighBar {
  switch (high.state) {
    case 'ready':
      return { kind: 'active' }
    case 'building':
      return { kind: 'building', preparing: high.step === 'registering' || high.progress < PREPARING_BELOW, progress: high.progress }
    case 'queued':
      return { kind: 'queued', position: high.position }
    case 'failed':
      return { kind: 'failed', retryable: high.retryable, message: high.message }
    case 'no_space':
      return { kind: 'no_space', message: high.message }
    default:
      return { kind: 'offer' }
  }
}

/** Le pourcentage affiché d'une progression de 0 à 1, borné. */
export function percentOf(progress: number): number {
  return Math.min(100, Math.max(0, Math.round(progress * 100)))
}
