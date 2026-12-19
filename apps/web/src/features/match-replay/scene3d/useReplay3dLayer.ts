/**
 * useReplay3dLayer — LA COUCHE 3D DU CANEVAS : tout ce que le canevas du rejeu a besoin de savoir pour offrir la vue
 * 3D à la place de sa toile, sans en porter la logique.
 *
 * Il tient le choix 2D / 3D (`useReplayDimension`), la préparation du match (`useReplay3dPreparation`), la caméra
 * de la scène (première personne, troisième personne, libre, vue du dessus), et fabrique l'objet que la scène reçoit
 * de la page (`SceneHost`) : le document du bureau EXACTEMENT comme le serveur le sert (la scène le prépare elle-même,
 * l'hôte n'en copie rien), l'horloge de la page (`frameRef`), le joueur suivi, la langue, l'action déjà calculée pour la 2D
 * (les tirs datés par ce document, `sceneActionOf`), et les listes « Seul », « Masquer » et « contour renforcé » (`scene3dHostLogic`).
 *
 * LA MINI-CARTE EST LA VUE 2D DE LEVELUP (D-34) : la toile 2D, réduite dans un coin de la vue 3D, sur la même
 * horloge ; celle de la scène est éteinte (`minimap: false`). LE FIL DES ÉLIMINATIONS EST AUSSI CELUI DE LEVELUP : celui
 * de la scène est éteint (`killFeed: false`), un seul fil à l'écran. La mini-carte ne se réduit que lorsque la scène est à l'écran ;
 * pendant un bandeau, la toile 2D garde sa place et reste utilisable. Elle se centre sur le joueur que la scène suit
 * (`followedXuid`) et ne montre que la portée de son radar (`model/minimapFrame`).
 *
 * L'EXPORT PREND LA SCÈNE (D-17) : `exportTarget` donne à l'export la source de la scène (image par image), sa caméra
 * et son joueur suivi ; `null` en 2D et tant que la scène n'est pas à l'écran.
 */
import { useCallback, useMemo, useRef, useState, type RefObject } from 'react'

import type { CameraMode3d, LoadState, SceneHandle, SceneView3d } from '@jgtm/infinite-theater-3d-scene'

import { scene3dServerBase } from '@/lib/api/scene3d'
import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { Scene3dExportTarget } from '../export/export3dFrames'
import type { ReplayLocale } from '../i18n/i18n'
import type { CameraFollow } from '../model/cameraMenu'
import type { HiddenPlayers, PlayerFocus } from '../model/playerPanelLogic'
import type { ReplayWindowBounds } from '../model/replayWindow'
import { setDimensionOpening, useDimensionOpening } from '../settings/dimensionOpening'
import { useReplayDimension, type ReplayDimension, type ReplayDimensionState } from '../settings/useReplayDimension'
import { useClipRenderMode } from '../export/clipRenderBridge'
import { cameraAfterHighlight } from './highlightCamera'
import type { PageSceneHost } from './SceneMount'
import { sceneActionOf, type PageAction } from './scene3dAction'
import { followedXuidOf, sceneListsOf } from './scene3dHostLogic'
import {
  activeCameraOf, autoplayHeldBy3d, cameraAfterPick, cameraAfterTopToggle, type CameraState, type SceneLoadKind, type SceneQuality, type StageView,
} from './scene3dStageLogic'
import { useReplay3dPreparation, type Replay3dCommands } from './useReplay3dPreparation'
import type { Vue3dScene } from './useVue3dBackground'
import type { HighBar } from './scene3dStageLogic'

export interface Replay3dLayerInput {
  playerSlug: string | undefined
  matchId: string | undefined
  frameRef: RefObject<number>
  locale: ReplayLocale
  /** L'action que la 2D a déjà calculée (`useScene3dAction`). */
  action: PageAction
  playWindow: ReplayWindowBounds | null
  players: readonly ReplayPlayer[]
  /** Le joueur regardé par la page (point de vue) ; `null` : celui de la page. */
  viewpoint: string | null
  cameraFollow: CameraFollow
  playerFocus: PlayerFocus | null
  hiddenPlayers: HiddenPlayers | null
  /** La barre de score de la scène (réglage « Barre de score » du panneau Vue). */
  scoreBar: boolean
}

/** Ce que le composant de la couche reçoit. */
export interface Replay3dStageProps {
  view: StageView
  /** Le match affiché : la réduction du bandeau de génération ne passe pas d'un match à l'autre. */
  matchId: string | undefined
  host: PageSceneHost | null
  high: HighBar | null
  commands: Replay3dCommands
  /** `mode` : la caméra retenue ; `active` : celle que les boutons montrent actifs (aucune pendant la vue de dessus, cf. `cameraAfterPick`). */
  camera: { mode: CameraMode3d; active: CameraMode3d | null; setMode: (mode: CameraMode3d) => void; top: boolean; toggleTop: () => void }
  /** Le choix SD / HD : une HD prête s'affiche tant que l'utilisateur ne choisit pas SD. */
  quality: { chosen: SceneQuality; choose: (quality: SceneQuality) => void; standardReady: boolean }
  /** La scène est montée mais son document n'est pas arrivé : le chargement reste affiché par-dessus, la scène ne dessine rien. */
  documentPending: boolean
  /** Le paquet de la scène n'a pas pu se charger : le bandeau le dit. */
  loadFailed: boolean
  onError: (error: unknown) => void
  onHandle: (handle: SceneHandle | null) => void
}

export interface Replay3dLayer {
  dimension: ReplayDimensionState
  /** Les propriétés de la couche quand la vue 3D est choisie ; `null` en 2D. */
  stage: Replay3dStageProps | null
  /** La toile 2D se réduit en mini-carte : la scène est à l'écran. */
  minimap: boolean
  /** Le joueur que la scène suit (xuid), que la mini-carte cadre ; `null` = personne, ou un bot que la scène ne nomme pas. */
  followedXuid: string | null
  /** Ce que l'export prend à la scène ; `null` quand la scène n'est pas à l'écran (l'export reste celui de la 2D). */
  exportTarget: Scene3dExportTarget | null
  /**
   * La caméra se met en position de suivre un joueur après un saut sur son temps fort : première personne si elle
   * était en vue de dessus ou libre (`cameraAfterHighlight`). Sans effet en 2D : la caméra de la scène n'est pas
   * touchée tant que la scène n'est pas choisie.
   */
  settleCamera: () => void
  /** La scène : a-t-elle chargé sa carte, et sa poignée (`useVue3dBackground` lui demande l'image de la carte vue de dessus). */
  scene: Vue3dScene
  /** La lecture automatique attend : la vue 3D se décide, se prépare derrière son bandeau ou charge (`autoplayHeldBy3d`). */
  holdsAutoplay: boolean
}

/**
 * LA 3D NE S'OUVRE D'ELLE-MÊME QUE SUR UN MATCH QUI L'A : le choix 3D retenu ouvre la scène quand le rejeu 3D du match
 * est prêt ; sinon la vue reste la 2D, et le segment le montre. Choisir 3D sur ce match (segment) ouvre la vue 3D même
 * sans rejeu prêt, avec son bandeau (générer, file, échec) ; ce choix vaut pour ce match seulement, comme un lien
 * `?view=3d`. Revenir en 2D depuis le bandeau ne change pas le choix retenu ; depuis une scène prête, il le remplace.
 */
function useEffectiveDimension(dimension: ReplayDimensionState, matchId: string, ready: boolean) {
  const [chosenFor, setChosenFor] = useState<string | null>(null)
  const linked = useDimensionOpening() === '3d'
  const want3d = dimension.available && dimension.value === '3d' && (ready || linked || chosenFor === matchId)
  const { onChange: change } = dimension
  const onChange = useCallback(
    (value: ReplayDimension) => {
      setChosenFor(value === '3d' ? matchId : null)
      if (value === '2d') setDimensionOpening(null)
      if (value === '3d' || ready) change(value)
    },
    [matchId, ready, change],
  )
  const effective: ReplayDimensionState = { available: dimension.available, value: want3d ? '3d' : '2d', onChange }
  return { dimension: effective, want3d }
}

/**
 * La clé de carte que l'hôte donne à la scène pour ce match. Tant que la scène n'est pas ouverte (`open` faux), c'est la
 * dernière clé rendue par le serveur. Une fois ouverte (montée, document ou non), la clé est figée pour cette ouverture :
 * elle nomme le travail que la scène a lancé, et une clé qui apparaît (ou change) pendant que la scène est montée ne
 * change pas l'identité de sa carte, que la scène rechargerait ; elle sert à l'ouverture suivante.
 */
function useMapKeyOf(matchId: string, served: string | undefined, open: boolean): string | undefined {
  const [kept, setKept] = useState<{ matchId: string; key: string | undefined; frozen: boolean } | null>(null)
  let next = kept
  if (kept?.matchId !== matchId) next = { matchId, key: served, frozen: open }
  else if (!kept.frozen) next = { matchId, key: served ?? kept.key, frozen: open }
  else if (!open) next = { matchId, key: served ?? kept.key, frozen: false }
  if (next !== kept && (next?.key !== kept?.key || next?.frozen !== kept?.frozen || next?.matchId !== kept?.matchId)) setKept(next)
  return next?.key
}

export function useReplay3dLayer(input: Replay3dLayerInput): Replay3dLayer {
  const { playerSlug = '', matchId = '', frameRef, locale, action, playWindow, players, viewpoint, cameraFollow, playerFocus, hiddenPlayers, scoreBar } = input
  const chosen = useReplayDimension()
  const prefers3d = chosen.available && chosen.value === '3d'
  const prep = useReplay3dPreparation(playerSlug, matchId, prefers3d)
  const ready = prep.state?.standard.state === 'ready' || prep.state?.high.state === 'ready'
  const { dimension, want3d } = useEffectiveDimension(chosen, matchId, ready)
  const [cameraState, setCameraState] = useState<CameraState>({ mode: 'fp', top: false })
  const { mode, top } = cameraState
  const [chosenQuality, setChosenQuality] = useState<SceneQuality>('high')
  const [loadFailed, setLoadFailed] = useState(false)
  const handleRef = useRef<SceneHandle | null>(null)
  // OÙ EN EST LE CHARGEMENT DE LA SCÈNE : l'état qu'elle annonce (`onLoadState`) ; il retombe quand la scène se démonte.
  const [loadKind, setLoadKind] = useState<SceneLoadKind | null>(null)
  const sceneReady = loadKind === 'ready'
  const onLoadState = useCallback((state: LoadState) => setLoadKind(state.kind), [])
  const onHandle = useCallback((handle: SceneHandle | null) => {
    handleRef.current = handle
    if (!handle) setLoadKind(null)
  }, [])
  const sceneHandle = useCallback(() => handleRef.current, [])
  const sceneState = useMemo<Vue3dScene>(() => ({ ready: sceneReady, handle: sceneHandle }), [sceneReady, sceneHandle])
  const onError = useCallback((error: unknown) => {
    console.error('[replay-3d] la scène n’a pas pu se charger', error)
    setLoadFailed(true)
  }, [])
  const exportSource = useCallback(() => handleRef.current?.exportSource() ?? null, [])
  const setMode = useCallback((picked: CameraMode3d) => setCameraState((s) => cameraAfterPick(s, picked)), [])
  const toggleTop = useCallback(() => setCameraState(cameraAfterTopToggle), [])

  const lists = useMemo(() => sceneListsOf(players, hiddenPlayers, playerFocus), [players, hiddenPlayers, playerFocus])
  const followedXuid = followedXuidOf(cameraFollow, viewpoint, players)
  const standardReady = prep.state?.standard.state === 'ready'
  const highReady = prep.state?.high.state === 'ready'
  const quality: SceneQuality = highReady && (chosenQuality === 'high' || !standardReady) ? 'high' : 'standard'
  const view: SceneView3d = top ? 'top' : '3d'
  const served = prep.document
  // La carte du match : la scène garde la carte chargée sous cette clé, un autre match de la carte la retrouve.
  // Figée tant que la scène est ouverte (`useMapKeyOf`).
  const mapKey = useMapKeyOf(matchId, prep.state?.map_key || undefined, prep.view.kind === 'scene')
  // UN CLIP RESSEMBLE AU JEU : la scène garde son radar et son fil, LevelUp n'en ajoute aucun (`ClipRenderHost`).
  const clip = useClipRenderMode()
  const sceneAction = useMemo(() => sceneActionOf(action, served), [action, served])
  // L'hôte existe dès que la vue est la scène : sans document tant qu'il n'est pas arrivé, puis avec, par la même scène.
  const host = useMemo<PageSceneHost | null>(
    () =>
      prep.view.kind === 'scene'
        ? {
            serverBase: scene3dServerBase(), matchId, document: served, frameRef: frameRef as { current: number }, followedXuid,
            cameraMode: mode, view, quality, locale, action: sceneAction, playWindow, mapKey,
            solo: lists.solo, hidden: lists.hidden, highlighted: lists.highlighted, minimap: clip, killFeed: clip, scoreBar: clip || scoreBar, onLoadState,
          }
        : null,
    [prep.view.kind, served, sceneAction, matchId, frameRef, followedXuid, mode, view, quality, locale, playWindow, mapKey, lists, clip, scoreBar, onLoadState],
  )

  const stageView: StageView = loadFailed ? { kind: 'band', band: { kind: 'loadError' } } : prep.view
  // À L'ÉCRAN : la scène dessine, donc son document est là ; avant, la toile 2D garde sa place.
  const onScreen = want3d && stageView.kind === 'scene' && host !== null && served !== undefined
  const holdsAutoplay = autoplayHeldBy3d({ prefers3d, want3d, view: stageView, documentArrived: served !== undefined, load: loadKind })
  const exportTarget = useMemo<Scene3dExportTarget | null>(
    () => (onScreen ? { source: exportSource, camera: mode, pov: followedXuid } : null),
    [onScreen, exportSource, mode, followedXuid],
  )
  const settleCamera = () => {
    if (!want3d) return
    setCameraState((s) => {
      const next = cameraAfterHighlight(s)
      return next.mode === s.mode && next.top === s.top ? s : { ...s, mode: next.mode, top: next.top }
    })
  }
  if (!want3d) return { dimension, stage: null, minimap: false, followedXuid, exportTarget, settleCamera, scene: sceneState, holdsAutoplay }
  return {
    dimension,
    stage: {
      view: stageView, matchId, host, high: prep.high, commands: prep.commands,
      camera: { mode, active: activeCameraOf(cameraState), setMode, top, toggleTop },
      quality: { chosen: chosenQuality, choose: setChosenQuality, standardReady },
      documentPending: prep.documentPending, loadFailed, onError, onHandle,
    },
    minimap: onScreen && !clip,
    followedXuid,
    exportTarget,
    settleCamera,
    scene: sceneState,
    holdsAutoplay,
  }
}
