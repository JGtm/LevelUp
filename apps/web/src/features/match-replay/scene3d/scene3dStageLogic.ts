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
 * LA HAUTE DÉFINITION (`highBarOf`, `qualitySegmentOf`) ne se montre que sur la scène, dans le segment SD / HD :
 * un clic sur HD la demande, l’avancement s’écrit dans le segment et un nouveau clic l’annule ; une fois prête, SD et
 * HD basculent sans attente. Le segment n’existe pas quand la scène n’est pas à l’écran.
 */
import type { CameraMode3d } from '@jgtm/infinite-theater-3d-scene'

import type { Replay3DMatchState, Replay3DQuality, Replay3DQualityState } from './replay3dQueries'

/** Sous ce seuil de progression la construction se prépare encore (registre des données) : barre indéterminée. */
const PREPARING_BELOW = 0.01

/** Le bandeau, par état. */
export type BandView =
  | { kind: 'loading' }
  /** La scène ne sert pas ce match (réglage, jeu absent, scène fermée) : un mot, aucune action. */
  | { kind: 'unavailable' }
  /** La scène s'ouvre encore au démarrage de l'application : la page relit l'état. */
  | { kind: 'starting' }
  | { kind: 'absent' }
  /** `download` : le texte du serveur quand le téléchargement du jeu retient la demande. */
  | { kind: 'queued'; waiting: boolean; position: number; download?: string }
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

/** Où en est le chargement de la scène montée (`LoadState` du paquet) ; `null` : la scène n'a encore rien annoncé. */
export type SceneLoadKind = 'loading' | 'ready' | 'error'

/** Ce que la lecture automatique regarde de la vue 3D (`autoplayHeldBy3d`). */
export interface AutoplayHoldInput {
  /** La vue 3D est offerte et retenue par le réglage. */
  prefers3d: boolean
  /** La vue 3D s'ouvre sur ce match (`useEffectiveDimension`). */
  want3d: boolean
  /** Ce que la vue 3D montre, échec de chargement du paquet compris. */
  view: StageView
  /** Le document de la scène est arrivé. */
  documentArrived: boolean
  load: SceneLoadKind | null
}

/**
 * autoplayHeldBy3d : la lecture automatique attend-elle la vue 3D ? Vrai tant que la vue 3D retenue se décide encore
 * (l'état du match se lit), qu'un bandeau tient la place de la scène demandée sur ce match (lien, segment : génération,
 * file, échec ; la toile 2D reste visible derrière sans se lire) ou que la scène charge (paquet, carte, document). Faux
 * dès que la 3D ne s'ouvre pas sur ce match (la 2D est la vue) ou que la scène a fini, prête ou en échec. « Lecture »
 * reste permis pendant l'attente, et revenir en 2D la lève.
 */
export function autoplayHeldBy3d(i: AutoplayHoldInput): boolean {
  if (!i.prefers3d) return false
  if (i.view.kind === 'band') return i.want3d || i.view.band.kind === 'loading'
  if (!i.want3d) return false
  if (i.load === 'error') return false
  return !i.documentArrived || i.load !== 'ready'
}

/** Le texte d'une demande retenue par le téléchargement du jeu ; rien sinon. */
function downloadOf(q: Replay3DQualityState): { download?: string } {
  return q.waiting_for_download ? { download: q.message } : {}
}

/** bandOf : le bandeau d'une qualité qui n'est pas prête. */
export function bandOf(q: Replay3DQualityState): BandView {
  switch (q.state) {
    case 'queued':
      return { kind: 'queued', waiting: q.waiting_for_game, position: q.position, ...downloadOf(q) }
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
    case 'starting':
      return { kind: 'starting' }
    default:
      return { kind: 'absent' }
  }
}

/**
 * stageViewOf décide ce que la vue 3D montre. `state` absent : l'état se lit encore. Un match prêt montre la
 * scène dès que son état le dit, sans attendre le document (`loading` : elle se monte et prépare la carte pendant
 * qu'il arrive) ; un document illisible est un bandeau d'erreur.
 */
export function stageViewOf(state: Replay3DMatchState | undefined, documentStatus: DocumentStatus): StageView {
  if (!state) return { kind: 'band', band: { kind: 'loading' } }
  const quality: Replay3DQuality | null =
    state.high.state === 'ready' ? 'high' : state.standard.state === 'ready' ? 'standard' : null
  if (!quality) return { kind: 'band', band: bandOf(state.standard) }
  if (documentStatus === 'error') return { kind: 'band', band: { kind: 'documentError' } }
  return { kind: 'scene', quality }
}

/** L’état de la haute définition, lu par le segment SD / HD. */
export type HighBar =
  | { kind: 'active' }
  | { kind: 'building'; preparing: boolean; progress: number }
  | { kind: 'queued'; position: number; download?: string }
  | { kind: 'failed'; retryable: boolean; message: string }
  | { kind: 'no_space'; message: string }
  /** Rien n'est demandé : un clic sur HD demande la haute définition. */
  | { kind: 'offer' }

/** highBarOf : l’état de la haute définition, depuis l’état de cette qualité. */
export function highBarOf(high: Replay3DQualityState): HighBar {
  switch (high.state) {
    case 'ready':
      return { kind: 'active' }
    case 'building':
      return { kind: 'building', preparing: high.step === 'registering' || high.progress < PREPARING_BELOW, progress: high.progress }
    case 'queued':
      return { kind: 'queued', position: high.position, ...downloadOf(high) }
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

/** La qualité que la scène affiche, choisie dans le segment SD / HD. */
export type SceneQuality = Replay3DQuality

/** La marque du segment HD : rien, l'attente, l'avancement, ou l'échec (triangle si un geste reste, croix sinon). */
type HighMark = 'none' | 'queued' | 'preparing' | 'building' | 'warning' | 'failed'

/** Ce que fait un clic sur HD : demander la HD, l'annuler, l'afficher, ou ouvrir le détail d'un échec. */
type HighClick = 'prepare' | 'cancel' | 'show' | 'detail'

export interface QualitySegment {
  /** La position cochée du segment : la qualité réellement affichée. */
  shown: SceneQuality
  /** SD n'est offert que si la qualité standard est prête : la scène ne lit jamais une qualité absente. */
  standardOffered: boolean
  mark: HighMark
  click: HighClick
}

/**
 * qualitySegmentOf : le segment SD / HD depuis l'état de la haute définition et le choix de l'utilisateur. Une HD
 * prête s'affiche tant que l'utilisateur ne choisit pas SD ; tout autre état laisse la scène en standard. Un échec qui
 * admet un nouvel essai ou une place à libérer porte le triangle ; un échec définitif porte la croix.
 */
export function qualitySegmentOf(high: HighBar, chosen: SceneQuality, standardReady: boolean): QualitySegment {
  const seg = (shown: SceneQuality, mark: HighMark, click: HighClick): QualitySegment => ({
    shown, standardOffered: standardReady, mark, click,
  })
  switch (high.kind) {
    case 'active':
      return seg(standardReady ? chosen : 'high', 'none', 'show')
    case 'queued':
      return seg('standard', 'queued', 'cancel')
    case 'building':
      return seg('standard', high.preparing ? 'preparing' : 'building', 'cancel')
    case 'failed':
      return high.retryable ? seg('standard', 'warning', 'prepare') : seg('standard', 'failed', 'detail')
    case 'no_space':
      return seg('standard', 'warning', 'detail')
    case 'offer':
      return seg('standard', 'none', 'prepare')
  }
}

/**
 * LA CAMÉRA ET LA VUE DE DESSUS, une seule règle. `mode` est la caméra retenue (première personne, troisième personne,
 * libre) ; `top` dit si la vue de dessus est active. La vue de dessus est un INTERRUPTEUR : « Dessus » la bascule, et la
 * caméra retenue revient avec la vue 3D quand on la quitte.
 */
export interface CameraState {
  mode: CameraMode3d
  top: boolean
}

/** Choisir une caméra quitte la vue de dessus : on revient à la vue 3D avec cette caméra. */
export function cameraAfterPick(_state: CameraState, picked: CameraMode3d): CameraState {
  return { mode: picked, top: false }
}

/** « Dessus » bascule la vue de dessus et garde la caméra retenue. */
export function cameraAfterTopToggle(state: CameraState): CameraState {
  return { mode: state.mode, top: !state.top }
}

/** La caméra qui se montre active : aucune pendant la vue de dessus, c'est « Dessus » qui l'est. */
export function activeCameraOf(state: CameraState): CameraMode3d | null {
  return state.top ? null : state.mode
}
