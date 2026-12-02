/**
 * useReplayCapture — LA COUTURE REACT DE LA CAPTURE : ce que la barre de lecture commande, et
 * ce que le canvas doit lui prêter pour cela.
 *
 * POURQUOI UN HOOK PLUTÔT QU'UN HANDLER DANS LE CANVAS. `ReplayCanvas.tsx` vit sous un seuil
 * de taille (`max-lines` eslint, R5, neuf extractions imposées à ce jour) : tout ce
 * qui n'est pas du DESSIN en sort. Le canvas ne prête donc que sa TOILE, son HORLOGE et son
 * état de lecture, et reçoit en retour un objet unique qu'il repasse tel quel à la barre —
 * exactement le patron du son (`useReplaySound` -> `ReplaySound`), et pour la même raison :
 * brancher une commande de plus ne doit pas coûter une ligne de canvas.
 *
 * CE QUE CE FICHIER NE DÉCIDE PAS : le nom du fichier, le téléchargement et la lecture des
 * pixels sont de la logique pure et vivent dans `replayCapture.ts` ; le choix du conteneur
 * vidéo, dans `replayRecording.ts` ; la piste audio, dans `replayAudio.ts` (le lecteur ouvre
 * une seconde sortie en parallèle des haut-parleurs). Ici, seule la couture.
 *
 * DEUX SOUS-HOOKS, pour la raison écrite dans `useReplaySound.ts` avant lui (CLAUDE.md n° 5,
 * fonction ≤ 80 lignes) : l'image et la vidéo n'ont en commun que leur destination — un
 * fichier — et les mêler dans une seule fonction n'aurait fait qu'une fonction longue.
 *
 * # ON FILME L'ÉCRAN, ET C'EST ASSUMÉ
 *
 * L'enregistrement capture ce que la toile MONTRE, image par image, pendant qu'elle le montre.
 * Changer de vitesse ou déplacer le curseur en cours d'enregistrement se voit donc dans le
 * fichier (décision 4) : ce n'est pas un défaut, c'est le contrat, et l'infobulle du bouton le
 * dit. Un rendu hors écran à vitesse fixe serait un autre produit — et un autre chantier.
 *
 * # UN SEUL CHEMIN DE SORTIE
 *
 * Trois gestes arrêtent l'enregistrement, et les trois passent par `stopRecording` : le second
 * clic sur le bouton, la mise en pause, et la fin du film. C'est ce qui garantit qu'un clip est
 * toujours assemblé et remis une fois — jamais zéro (un enregistrement oublié qui tourne dans
 * le vide), jamais deux (deux téléchargements pour un seul clip). Symétriquement, un clic sur
 * un rejeu EN PAUSE lance la lecture (décision 3) : filmer une image figée n'a aucun sens.
 */
import { useCallback, useEffect, useMemo, useRef, useState, type RefObject } from 'react'

import { buildCaptureFilename, captureCanvasImage, triggerDownload } from './replayCapture'
import { capture3dImage, readTagPaint, type Scene3dExportTarget } from './export3dFrames'
import {
  CAPTURE_FPS,
  canRecordCanvas,
  isVideoTypeSupported,
  pickVideoMimeType,
} from './replayRecording'
import { frameToMs } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { useReplayExport, type ReplayExport, type ReplayExportOptions } from './useReplayExport'
import { usePublishClipRenderSource, type ClipRenderSource } from './clipRenderBridge'
import { useReportCaptureBusy } from './captureBusy'
import type { ExportOutcome } from './exportOverlayPanels'
import { readVictory } from '../model/victoryLogic'
import { useOutcomeMapping } from '@/lib/i18n/fieldMappings'
import type { ReplayWindowBounds } from '../model/replayWindow'
import type { ReplayLocale } from '../i18n/i18n'
import { meXUIDOf } from '@/features/match-view/xuidMeta'
import type { MatchScoreboardRow } from '@/lib/api/types'
import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import type { ReplayScoreDocument } from '@/lib/replay/scoreTimeline'
import { DEFAULT_LOCALE } from '@/lib/i18n/locale'

export interface ReplayCaptureOptions {
  /** La toile du rejeu : c'est elle, et elle seule, qui porte tout ce qui se voit. */
  canvasRef: RefObject<HTMLCanvasElement | null>
  /** Le document : il donne l'identifiant du match et la durée d'une image. */
  doc: ReplayDocumentReady
  /** L'image courante, partagée avec le dessin — lue au clic, jamais au rendu. */
  frameRef: RefObject<number>
  /** L'état de lecture. Sa RETOMBÉE à `false` clôt l'enregistrement (pause, fin du film). */
  playing: boolean
  /** Lance la lecture. Appelé au démarrage si le rejeu est en pause (décision 3). */
  play: () => void
  /**
   * La piste audio du rejeu, DEMANDÉE au démarrage de l'enregistrement (cf. `ReplaySound`).
   * `null` = son coupé ou lecteur pas né : le clip sort muet, ce qui est le cas nominal
   * puisque le son du rejeu est coupé par défaut.
   */
  audioTrack?: () => MediaStreamTrack | null
  /**
   * CE QUE L'EXPORT HORS TEMPS REEL DEMANDE EN PLUS (cf. `useReplayExport`). Absents, seules
   * l'image et la video temps reel restent disponibles — l'export ne se rend simplement pas.
   */
  redraw?: () => void
  playWindow?: ReplayWindowBounds | null
  scoreboard?: readonly MatchScoreboardRow[]
  /**
   * L'allégeance lue dans le film, vue du point de vue (`model.allegiance`) : l'écran de fin du
   * clip. REQUISE, comme le point de vue qu'elle porte.
   */
  allegiance: FilmAllegiance
  /**
   * Le verdict du match : son CODE (`header.outcome_code`) et, sur un mode a manches, le score
   * final servi par l'API. Le MOT, lui, se resout ici meme depuis les mappings du titre
   * (`useViewedOutcome`). Sans verdict, pas d'ecran de fin dans le clip (parite DOM).
   */
  outcome?: ExportOutcome | null
  /**
   * LE POINT DE VUE de la page (2026-09-06) : l'export rend CE QUE L'ÉCRAN MONTRE (décision 12
   * du plan « frise, point de vue ») — panneau de victoire compris. La personne qui exporte a
   * choisi ce qu'elle regarde. `null` : le joueur de la page.
   *
   * OBLIGATOIRE DEPUIS LE 2026-09-07 (revue F4), `null` compris. Optionnel, son oubli chez
   * l'appelant ne faisait rougir AUCUN test — le clip serait sorti au camp du joueur de la page
   * pendant que l'écran suivait le joueur choisi. Requis, l'oubli ne compile plus.
   */
  viewpoint: string | null
  locale?: ReplayLocale
  /** La piste sonore du rejeu et son volume, pour le mixage hors ligne (`useReplaySound`). */
  soundTrack?: ReplayExportOptions['soundTrack']
  soundVolume?: number
  /** Le son de la page est allumé : la case « Inclure le son » de l'export s'ouvre sur cet état. */
  soundOn?: boolean
  /** Le palier de zoom de l'écran, pour le choix du cadrage de l'export (cf. `useReplayExport`). */
  zoomLevel?: number
  /**
   * LA VUE 3D EST À L'ÉCRAN (D-17) : l'image et le clip viennent de la scène (`export3dFrames`), jamais de la toile 2D,
   * qui n'est alors que la mini-carte. Absent ou `null` : la 2D, comme avant. L'enregistrement en temps réel n'existe
   * pas en 3D : la scène se rend image par image, sa toile n'est pas lue par l'hôte.
   */
  scene3d?: Scene3dExportTarget | null
}

/** Ce que la barre de lecture reçoit (même forme que `ReplaySound` : un objet, pas des props). */
export interface ReplayCapture {
  /** Télécharge la scène courante en PNG. Sans toile lisible : ne fait rien, ne casse rien. */
  captureImage: () => void
  /**
   * `false` = ce navigateur ne sait pas filmer une toile (pas de `MediaRecorder`, pas de
   * `captureStream`, ou aucun conteneur accepté). Le bouton ne se rend alors PAS du tout
   * (décision 7) : une commande grisée laisserait croire à une panne réparable.
   */
  recordingSupported: boolean
  recording: boolean
  /** Démarre, ou arrête ET télécharge. Le même bouton, les deux sens. */
  toggleRecording: () => void
  /**
   * L'EXPORT HORS TEMPS RÉEL. `null` quand la page ne lui a pas donné de quoi peindre les
   * surimpressions — la barre de lecture n'affiche alors pas la commande.
   */
  videoExport: ReplayExport | null
}

/** Nomme un fichier de capture sur l'instant de match COURANT, dans l'extension demandée. */
type FilenameFor = (ext: string) => string

/** Le tableau de score absent, en référence STABLE : un `[]` neuf par rendu casserait les mémos. */
const EMPTY_BOARD: readonly MatchScoreboardRow[] = []

/**
 * openRecording assemble le flux, ouvre l'enregistreur et le démarre. HORS REACT : rien ici
 * n'est un état de composant, seulement le graphe média — c'est ce qui garde le hook court.
 *
 * `onClosed` reçoit le clip assemblé (ou `null` si rien n'a été enregistré) et son nom. Il est
 * appelé une seule fois, à la fermeture, et c'est le seul endroit d'où un fichier peut sortir.
 */
function openRecording(
  canvas: HTMLCanvasElement,
  filenameFor: FilenameFor,
  audioTrack: (() => MediaStreamTrack | null) | undefined,
  onClosed: (clip: Blob | null, filename: string) => void,
): MediaRecorder | null {
  const choice = pickVideoMimeType(isVideoTypeSupported)
  if (!choice) return null
  const canvasStream = canvas.captureStream(CAPTURE_FPS)
  // LE SON REJOINT L'IMAGE ICI, ET SEULEMENT ICI (décision 6) : la piste est demandée au
  // DÉMARRAGE, donc activer le son ensuite n'ajoute rien au clip en cours. Sans piste — son
  // coupé, ce qui est le cas par défaut — on enregistre le flux de la toile tel quel.
  const audio = audioTrack?.() ?? null
  const stream =
    audio && typeof MediaStream === 'function'
      ? new MediaStream([...canvasStream.getTracks(), audio])
      : canvasStream
  const recorder = new MediaRecorder(stream, { mimeType: choice.mime })
  const chunks: Blob[] = []
  // Le nom est FIGÉ au démarrage : il porte l'instant où le clip commence, pas celui où il
  // s'arrête. Un clip nommé sur sa fin ne se replacerait pas dans le match.
  const filename = filenameFor(choice.ext)
  recorder.ondataavailable = (e: BlobEvent) => {
    if (e.data && e.data.size > 0) chunks.push(e.data)
  }
  recorder.onstop = () => {
    // LES PISTES DE LA TOILE SE COUPENT ICI, pas avant : la capture doit tourner jusqu'à la
    // dernière tranche, sans quoi le clip perdrait sa fin. LA PISTE AUDIO, elle, N'EST PAS
    // COUPÉE — elle appartient au lecteur de son, qui vit plus longtemps que le clip ; la
    // fermer ici rendrait muet tout enregistrement suivant.
    for (const track of canvasStream.getTracks()) track.stop()
    onClosed(chunks.length > 0 ? new Blob(chunks, { type: choice.mime }) : null, filename)
  }
  recorder.start()
  return recorder
}

/** Sous-hook : la capture d'image. Rien d'asynchrone à tenir, donc pas d'état. */
function useImageCapture(o: ReplayCaptureOptions, filenameFor: FilenameFor): () => void {
  const { canvasRef, doc, frameRef, scene3d } = o
  return useCallback(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    // LE NOM EST FIGÉ AVANT L'ENCODAGE : `toBlob` est asynchrone, et l'image continue de
    // courir pendant ce temps. Nommer après rendrait un fichier daté d'un instant qui n'est
    // pas celui qu'il montre.
    const filename = filenameFor('png')
    // EN 3D, L'IMAGE EST CELLE DE LA SCÈNE ; la toile 2D n'est que sa mini-carte.
    const pending = scene3d ? capture3dImage(scene3d, doc, frameRef.current, readTagPaint()) : captureCanvasImage(canvas)
    void pending.then((blob) => {
      // Pas de blob = toile vierge ou encodage refusé : rien à remettre. Un fichier vide
      // serait pire que pas de fichier (cf. `captureCanvasImage`).
      if (blob) triggerDownload(blob, filename)
    })
  }, [canvasRef, doc, frameRef, scene3d, filenameFor])
}

/** Sous-hook : l'enregistrement vidéo, son état, et ses trois sorties (cf. l'en-tête). */
function useVideoRecording(
  o: ReplayCaptureOptions,
  filenameFor: FilenameFor,
): { supported: boolean; recording: boolean; toggle: () => void } {
  const { canvasRef, playing, play, audioTrack } = o
  const [recording, setRecording] = useState(false)
  const recorderRef = useRef<MediaRecorder | null>(null)
  // LE DÉMONTAGE NE TÉLÉCHARGE PAS. Quitter la page pendant un enregistrement doit refermer
  // l'enregistreur, pas déposer un fichier que plus personne n'attend.
  const liveRef = useRef(true)
  // La capacité ne dépend que du navigateur : elle ne change pas d'un rendu à l'autre.
  const supported = useMemo(() => canRecordCanvas() && !o.scene3d, [o.scene3d])

  const stop = useCallback(() => {
    const recorder = recorderRef.current
    if (!recorder || recorder.state === 'inactive') return
    // L'assemblage et le téléchargement se font dans `onstop` : `stop()` vide d'abord ce que
    // l'encodeur retient encore, et cette dernière tranche arrive APRÈS ce retour.
    recorder.stop()
  }, [])

  const start = useCallback(() => {
    const canvas = canvasRef.current
    if (!canvas || recorderRef.current) return
    const recorder = openRecording(canvas, filenameFor, audioTrack, (clip, filename) => {
      recorderRef.current = null
      setRecording(false)
      if (liveRef.current && clip) triggerDownload(clip, filename)
    })
    if (!recorder) return
    recorderRef.current = recorder
    setRecording(true)
    // FILMER UNE IMAGE FIGÉE N'A AUCUN SENS (décision 3) : un rejeu en pause repart.
    if (!playing) play()
  }, [canvasRef, filenameFor, audioTrack, playing, play])

  // AUTO-ARRÊT SUR LA RETOMBÉE DE LA LECTURE — pause manuelle ou fin du film, c'est le même
  // signal et la même sortie. On guette la TRANSITION, jamais l'état : au démarrage depuis une
  // pause, `playing` vaut encore `false` le temps d'un rendu, et lire l'état arrêterait le
  // clip dans la seconde qui suit son ouverture.
  const wasPlayingRef = useRef(playing)
  useEffect(() => {
    const was = wasPlayingRef.current
    wasPlayingRef.current = playing
    if (was && !playing) stop()
  }, [playing, stop])

  // Démontage : on referme l'enregistreur sans rien déposer (cf. `liveRef`).
  useEffect(() => {
    return () => {
      liveRef.current = false
      const recorder = recorderRef.current
      if (recorder && recorder.state !== 'inactive') recorder.stop()
    }
  }, [])

  const toggle = useCallback(() => {
    if (recorderRef.current) stop()
    else start()
  }, [start, stop])

  return { supported, recording, toggle }
}

export function useReplayCapture(o: ReplayCaptureOptions): ReplayCapture {
  const { doc, frameRef } = o
  // L'INSTANT SE LIT AU MOMENT DU NOMMAGE, jamais au rendu : image et vidéo partagent la même
  // règle de nom (décision 8), et c'est la seule chose qu'elles ont réellement en commun.
  const filenameFor = useCallback<FilenameFor>(
    (ext) => buildCaptureFilename(doc.matchId, frameToMs(frameRef.current, doc), ext, new Date()),
    [doc, frameRef],
  )
  const captureImage = useImageCapture(o, filenameFor)
  const video = useVideoRecording(o, filenameFor)
  const videoExport = useExportSeam(o)
  useReportCaptureBusy({ videoExport })

  return {
    captureImage,
    recordingSupported: video.supported,
    recording: video.recording,
    toggleRecording: video.toggle,
    videoExport,
  }
}

/**
 * useExportSeam branche l'export hors temps réel — quand la page a donné de quoi peindre.
 *
 * LA PAUSE SE FABRIQUE ICI, elle n'est pas un paramètre de plus : `play` est le BASCULEUR de
 * lecture (`togglePlay`), donc l'appeler pendant une lecture met en pause. C'est exactement ce
 * dont l'export a besoin — la boucle d'animation écrit `frameRef` elle aussi, et les deux en
 * même temps se disputeraient le curseur.
 *
 * LE HOOK EST APPELÉ SANS CONDITION, et seul son RÉSULTAT est retenu ou jeté : appeler un hook
 * derrière un `if` est interdit par React, et une page sans surimpressions reste une page qui
 * peut exporter son terrain.
 *
 * C'EST AUSSI ICI QUE LE MOT DU VERDICT SE RÉSOUT (2026-09-07), et pas plus bas : le libellé
 * canonique de l'issue vient d'un HOOK — `useOutcomeMapping`, les mappings du titre — et
 * `exportOverlayPanels` est une fonction pure que la boucle d'export appelle hors React. La
 * couture est la dernière marche où un hook peut encore courir.
 *
 * `useOutcomeMapping` ET PAS `useOutcomeLabel`, qui serait pourtant le hook naturel : celui-ci
 * rend la CLÉ BRUTE quand les mappings du titre ne sont pas chargés (`win`, `loss`), et un
 * panneau d'export ne peut pas se rattraper — le clip encodé garderait le mot `loss` en plein
 * cadre, pour toujours. `useOutcomeMapping` rend `undefined` dans ce cas, ce qui se distingue
 * d'un libellé et fait TAIRE le panneau, exactement comme le DOM.
 */
function useExportSeam(o: ReplayCaptureOptions): ReplayExport | null {
  const { canvasRef, frameRef, doc, playing, play, redraw } = o
  const pause = useCallback(() => {
    if (playing) play()
  }, [playing, play])
  const bidon = useCallback(() => {}, [])
  const outcome = useViewedOutcome(o)
  // LA PAGE DE RENDU D'UN CLIP LIT D'ICI la scène, la piste du son et la pause (`clipRenderBridge`).
  const clipSource = useMemo<ClipRenderSource>(
    () => ({
      doc,
      locale: o.locale ?? DEFAULT_LOCALE,
      scene3d: o.scene3d ?? null,
      soundTrack: o.soundTrack,
      soundVolume: o.soundVolume ?? 1,
      pause,
    }),
    [doc, o.locale, o.scene3d, o.soundTrack, o.soundVolume, pause],
  )
  usePublishClipRenderSource(clipSource)
  const exportable = useReplayExport({
    canvasRef,
    frameRef,
    redraw: redraw ?? bidon,
    pause,
    doc: doc as ReplayDocumentReady & ReplayScoreDocument,
    playWindow: o.playWindow ?? null,
    scoreboard: o.scoreboard ?? [],
    allegiance: o.allegiance,
    outcome,
    viewpoint: o.viewpoint,
    titleSlug: doc.titleSlug ?? '',
    locale: o.locale ?? DEFAULT_LOCALE,
    soundTrack: o.soundTrack,
    soundVolume: o.soundVolume,
    soundOn: o.soundOn,
    zoomLevel: o.zoomLevel,
    scene3d: o.scene3d ?? null,
  })
  return redraw ? exportable : null
}

/**
 * useViewedOutcome complète le verdict de la page avec LE MOT QUE L'ÉCRAN MONTRE.
 *
 * UNE SEULE SOURCE, LES MAPPINGS DU TITRE (2026-09-07) : le libellé de l'issue LUE
 * (`readVictory`, donc déjà permutée quand le sujet est de l'autre camp) tel qu'`outcomes.toml`
 * le publie via `/field-mappings`. C'est mot pour mot ce que peint le DOM.
 *
 * IL Y AVAIT DEUX VOCABULAIRES, et c'est ce que cette règle ferme. Le mot par défaut venait de
 * `header.outcome_label`, fabriqué par une map Go CODÉE EN DUR EN FRANÇAIS ; seul le mot
 * PERMUTÉ passait par `outcomes.toml`. En français les deux coïncidaient — rien ne se voyait ;
 * en anglais le clip aurait dit « Victoire » par défaut et « Loss » vu d'un adversaire. Depuis
 * le 2026-09-07 (D5), le backend ne sert plus AUCUN mot pour l'issue — seulement la clé
 * canonique (win|loss|tie|dnf, cf. `service/outcome_label.go`) — et ne connaît de toute façon
 * qu'un point de vue : le résoudre ici, sur l'issue lue, est ce qui garantit l'unicité.
 *
 * MÊME RÈGLE QUE LE DOM (`ReplayVictoryOverlay`), à la ligne près — c'est la deuxième et
 * dernière copie tolérée (règle n° 6), et l'en-tête d'`exportOverlayPanels` dit déjà pourquoi
 * l'export ne peut pas monter le composant. `null` en sortie quand l'issue n'a pas de libellé
 * (mappings du titre pas encore là) : le panneau se tait, exactement comme le DOM.
 */
function useViewedOutcome(o: ReplayCaptureOptions): ExportOutcome | null {
  const scoreboard = o.scoreboard ?? EMPTY_BOARD
  const reading = useMemo(
    () => readVictory(o.allegiance, o.outcome?.code, meXUIDOf(scoreboard), o.viewpoint),
    [o.allegiance, scoreboard, o.outcome?.code, o.viewpoint],
  )
  const viewedLabel = useOutcomeMapping(reading?.outcome ?? '')?.label ?? null
  return useMemo(
    () => (o.outcome ? { ...o.outcome, viewedLabel } : null),
    [o.outcome, viewedLabel],
  )
}
