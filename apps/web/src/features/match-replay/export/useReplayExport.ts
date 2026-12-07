/**
 * useReplayExport — LA BOUCLE QUI RECALCULE LE FILM, et la couture React autour d'elle.
 *
 * # LA DIFFÉRENCE AVEC L'ENREGISTREMENT, EN UNE PHRASE
 *
 * `useReplayCapture` FILME l'écran : il subit le temps réel. Ce hook RECALCULE le film — il
 * pose une image, la peint, l'encode, et passe à la suivante aussi vite que la machine suit.
 * Un match de dix minutes sort en une minute au lieu de dix, et la durée du fichier ne dépend
 * jamais du temps de calcul (les horodatages sont posés, cf. `replayVideoEncoder.ts`).
 *
 * Ce qui rend cela possible est une propriété du canvas, pas une astuce : `draw()` est une
 * FONCTION PURE de `frameRef.current`. Poser l'image puis appeler `draw()` peint exactement
 * cette image, autant de fois qu'on veut, dans n'importe quel ordre.
 *
 * # TROIS PIÈGES, TOUS MESURÉS PLUTÔT QUE SUPPOSÉS
 *
 * 1. NE JAMAIS RENDRE LA MAIN PAR UN MINUTEUR. `setTimeout` et `requestAnimationFrame` sont
 *    bridés en onglet caché — 673 ms de latence moyenne pour le premier, jamais déclenché pour
 *    le second — et un export dure des minutes pendant lesquelles l'utilisateur va ailleurs.
 *    C'est `yieldToEvents()` (cf. `eventLoopYield.ts`), et rien d'autre.
 * 2. LES COULEURS DOIVENT ÊTRE RÉSOLUES AVANT D'ATTEINDRE LA TOILE. Un `fillStyle` qui reçoit
 *    `var(--primary)` est SILENCIEUSEMENT IGNORÉ : le contexte garde la couleur précédente,
 *    sans erreur, et le panneau sort dans une teinte au hasard. Vérifié dans le navigateur le
 *    2026-08-28. D'où `resolveToken` / `readInk` ici, et un peintre qui ne lit rien.
 * 3. LA LECTURE DOIT S'ARRÊTER. La boucle d'animation écrit `frameRef` elle aussi ; les deux
 *    en même temps se disputeraient le curseur et l'export peindrait n'importe quoi.
 *
 * # L'ÉCRAN N'EST PAS ÉPARGNÉ, ET C'EST VOULU
 *
 * La boucle peint dans la TOILE VISIBLE. L'utilisateur voit donc le match défiler très vite
 * pendant l'export — ce n'est pas un défaut mais la seule preuve visible que quelque chose se
 * passe, et cela évite une seconde toile de la taille de la première. À la fin, quoi qu'il
 * arrive, l'image d'avant l'export est reposée et repeinte.
 *
 * # LE CLIP A TOUJOURS LA MÊME APPARENCE (2026-09-16, décisions D8/D9)
 *
 * Fond noir pur, et TOUTES les encres — scène, calques cuits, vignettes, panneaux — lues dans le
 * thème SOMBRE (`layers/themeInk.ts`), sans toucher au thème de la page. La toile VISIBLE montre
 * donc le rendu sombre pendant l'export (y compris en thème clair) : c'est accepté, et tout
 * revient aux encres de la page à la fin, sur tous les chemins.
 *
 * # LE FICHIER SORT AU FORMAT CHOISI, PAS À LA TAILLE DE L'ÉCRAN (2026-09-16)
 *
 * Pendant l'export, la toile se MET EN PAGE dans le cadre 16:9 du format (`exportFormats.ts`,
 * `exportLayoutStore.ts`) et se rend à sa densité : 1920x1080 ou 1280x720, quels que soient la
 * fenêtre et le `devicePixelRatio`. À l'écran, la boîte de la toile ne change pas de taille :
 * l'image 16:9 y est inscrite sans déformation (`object-fit: contain`, cf. `ReplayView.screen`),
 * et la page retrouve sa mise en page d'écran à la fin, sur tous les chemins.
 */
import { useCallback, useEffect, useRef, useState, type RefObject } from 'react'

import { teamTintStyles } from '@/features/match-view/teamColor'
import { meXUIDOf } from '@/features/match-view/xuidMeta'
import { resolveToken } from '@/lib/accessibility/resolveToken'
import { teamLogoPath } from '@/lib/halo/teamNames'
import type { MatchScoreboardRow } from '@/lib/api/types'
import type { FilmAllegiance } from '@/lib/replay/filmAllegiance'
import type { ReplayScoreDocument } from '@/lib/replay/scoreTimeline'



import { readInk } from '../layers/canvasInk'
import { yieldToEvents } from './eventLoopYield'
import {
  buildOverlayPanelSource,
  type ExportOutcome,
  type OverlayPanelSource,
} from './exportOverlayPanels'
import { paintOverlayPanel, type OverlayFonts, type OverlayInk } from './overlayPaint'
import { mixReplayAudio, soundUrlOf, type MixedTracks, type SoundFamily } from '../sound/replayAudioMix'
import { formatClock, frameToMs } from '../../../lib/replay/replayLogic'
import { buildCaptureFilename, triggerDownload } from './replayCapture'
import { tintedIconCanvas } from '../layers/replayDraw'
import {
  END_HOLD_MS,
  buildExportPlan,
  defaultExportBounds,
  exportProgressPct,
  type ExportBounds,
  type ExportPlan,
} from './replayExportPlan'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { EXPORT_FPS, canExportVideo, openVideoExport, type VideoExportSink } from './replayVideoEncoder'
import { displayClockMs, type ReplayWindowBounds } from '../model/replayWindow'
import { exportFormatOf, exportLayoutFor, type ExportFormatId, type ExportFraming } from './exportFormats'
import { canvasPixelRatio, requestExportLayout, waitForExportLayout } from './exportLayoutStore'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { ReplaySoundEvent } from '../sound/replaySoundVariants'
import type { EnginePlan } from '../sound/vehicleEngineSound'
import { readVictory } from '../model/victoryLogic'
import { open3dExport, readTagPaint, type Scene3dExportTarget, type Scene3dFrames } from './export3dFrames'

/** Cadence de publication de la progression, en images encodées. */
const PROGRESS_EVERY = 15

export interface ReplayExportOptions {
  canvasRef: RefObject<HTMLCanvasElement | null>
  /** L'image courante, PARTAGÉE avec le dessin : la boucle l'écrit, `draw()` la lit. */
  frameRef: RefObject<number>
  /** Le tracé d'une image, tel que le canvas le publie. */
  redraw: () => void
  /** Met la lecture en pause. Appelé AVANT la boucle (cf. piège 3 de l'en-tête). */
  pause: () => void
  doc: ReplayDocumentReady & ReplayScoreDocument
  playWindow: ReplayWindowBounds | null
  scoreboard: readonly MatchScoreboardRow[]
  /** L'allégeance lue dans le film, vue du point de vue (`model.allegiance`) : le panneau de fin. */
  allegiance: FilmAllegiance
  /**
   * Le verdict du match, DÉJÀ complété du mot que l'écran montre (`viewedLabel`, résolu par
   * `useReplayCapture` depuis les mappings du titre). `null` = pas d'écran de fin, comme le DOM.
   */
  outcome: ExportOutcome | null
  /**
   * LE POINT DE VUE de la page (2026-09-06) : l'export rend CE QUE L'ÉCRAN MONTRE (décision 12
   * du plan « frise, point de vue ») — panneau de victoire compris. La personne qui exporte a
   * choisi ce qu'elle regarde. `null` : le joueur de la page.
   *
   * OBLIGATOIRE DEPUIS LE 2026-09-07 (revue F4, dernier maillon de la chaîne) : `useReplayCapture`
   * le relaie déjà, mais optionnel ici, l'oubli de ce relais-là restait silencieux — le clip
   * serait sorti au camp du joueur de la page pendant que l'écran suivait le joueur choisi.
   * Requis, l'oubli est une erreur de compilation.
   */
  viewpoint: string | null
  titleSlug: string
  locale: ReplayLocale
  /**
   * LA PISTE SONORE DU REJEU, telle que la page la joue (`useReplaySound.exportTrack`). Absente
   * = clip muet. Elle n'est PAS reconstruite par l'export : c'est ce qui garantit qu'un clip
   * n'invente aucun son et n'en manque aucun.
   */
  soundTrack?: () => {
    timeline: readonly ReplaySoundEvent[]
    endMatchStems: readonly string[]
    variationPercent: number
    distancePercent: number
    /** Quels stems sont de la voix, lesquels de la musique (cf. `useReplaySound.exportTrack`). */
    families: { voice: readonly string[]; music: readonly string[] }
    /** Le plan MOTEUR des véhicules — états continus, mixés par `vehicleEngineMix.ts`. */
    engines: readonly EnginePlan[]
  }
  /** Le volume réglé dans la page. Le mixage le suit, même haut-parleurs coupés (décision D6). */
  soundVolume?: number
  /**
   * LE PALIER DE ZOOM À L'ÉCRAN (1 = carte entière). Il ne sert qu'au DIALOGUE, qui ne propose le
   * choix du cadrage que sur une carte zoomée (décision D6 du plan « formats vidéo »). Absent : 1.
   */
  zoomLevel?: number
  /**
   * LE SON DE LA PAGE EST-IL ALLUMÉ ? Il ne sert qu'au DIALOGUE : la case « Inclure le son » s'ouvre sur l'état du son de la
   * page (un son coupé à l'écran donne un clip muet par défaut, jamais une surprise). Absent : allumé, le défaut d'avant.
   */
  soundOn?: boolean
  /**
   * LA VUE 3D EST À L'ÉCRAN (D-17) : les images du clip viennent de la scène (`export3dFrames`), rendue à la taille du
   * fichier ; la toile 2D n'est pas peinte (elle n'est que la mini-carte) et la mise en page d'export ne la touche pas.
   * Absent ou `null` : la 2D, comme avant.
   */
  scene3d?: Scene3dExportTarget | null
}

/** Ce que l'appelant choisit au moment de lancer. Le son est INCLUS par défaut (décision D6). */
export interface ExportRunOptions {
  sound?: boolean
  /** Le format du fichier ; absent -> le défaut du catalogue (1080p, décision D2). */
  format?: ExportFormatId
  /** Le cadrage de la carte ; absent -> « carte entière » (décision D6). */
  framing?: ExportFraming
}

/** L'état que le dialogue affiche. `total` vaut 0 tant qu'aucun export n'a démarré. */
/**
 * LES CINQ ETATS D'UN EXPORT, et pourquoi ils ne se resument pas a « en cours / pas en cours ».
 *
 * `prepare` est celui qui manquait et qui coutait le plus cher a l'utilisateur : entre le clic
 * et la premiere image encodee, il faut attendre les polices, charger le logo, DECODER tous les
 * fichiers sons, RENDRE le mixage hors ligne et ENCODER la piste AAC. Sur un match charge en
 * sons, cela fait plusieurs secondes pendant lesquelles la barre affichait « Image 0 / 18000 »
 * sans bouger — c'est-a-dire exactement l'instant ou l'on se demande si ca a plante.
 *
 * `done` manquait aussi : le dialogue redevenait le formulaire et le fichier tombait dans les
 * telechargements sans qu'un mot ne le dise.
 */
export type ExportPhase = 'idle' | 'prepare' | 'encode' | 'done' | 'failed'

export interface ReplayExportState {
  phase: ExportPhase
  done: number
  total: number
  pct: number
  /**
   * Temps restant ESTIME, en millisecondes, ou `undefined` tant qu'aucune image n'est encodee.
   * Fiable ici parce que le cout par image est tres regulier : meme toile, meme encodeur, et
   * un dessin dont la charge ne depend pas de l'instant du match.
   */
  etaMs?: number
  /** Le nom du fichier depose, en phase `done`. */
  filename?: string
  /**
   * `true` = le son etait demande mais le navigateur a REFUSE la piste : le clip est muet, et
   * il faut le dire. Un clip silencieux qu'on croyait sonore se decouvre au montage.
   */
  mutedFallback?: boolean
  /** Le message technique de l'echec, pour la console et pour l'utilisateur averti. */
  message?: string
}

export interface ReplayExport {
  /** `false` = pas de WebCodecs : c'est l'enregistrement temps réel qui reprend la main. */
  supported: boolean
  state: ReplayExportState
  /** La plage proposée par défaut : la fenêtre de gameplay entière. */
  defaultBounds: () => ExportBounds
  run: (bounds: ExportBounds, options?: ExportRunOptions) => Promise<void>
  /** Le palier de zoom de l'écran, relayé pour le dialogue (cf. `ReplayExportOptions.zoomLevel`). */
  zoomLevel: number
  /** Le son de la page, relayé pour le dialogue (cf. `ReplayExportOptions.soundOn`). */
  soundOn: boolean
  cancel: () => void
  /**
   * L'HORLOGE DE MATCH d'une image, prête à afficher. Portée par l'export et non par le
   * dialogue : le recalage sur la fenêtre de gameplay demande le document ET la fenêtre, que
   * le dialogue n'a aucune raison de recevoir — et qui coûteraient deux props au canvas, déjà
   * à son plafond de taille.
   */
  clockOf: (frame: number) => string
  /** La durée du CLIP pour ces bornes, formatée. Même raison, même endroit. */
  lengthClock: (bounds: ExportBounds) => string
}

const IDLE: ReplayExportState = { phase: 'idle', done: 0, total: 0, pct: 0 }

/** Nombre d'images encodees avant de risquer une estimation : sous ce seuil, elle danserait. */
const ETA_MIN_ENCODED = 30

/** Les encres du thème, résolues UNE fois par export (cf. piège 2 de l'en-tête). */
function readOverlayInk(): OverlayInk {
  return {
    background: readInk('--background'),
    foreground: readInk('--foreground'),
    muted: readInk('--muted-foreground'),
    border: readInk('--border'),
    card: readInk('--card'),
  }
}

/** Les familles de police de la page. Le repli n'est atteint que si le thème perd ses vars. */
function readOverlayFonts(): OverlayFonts {
  const root = getComputedStyle(document.documentElement)
  const sans = root.getPropertyValue('--sans').trim()
  const mono = root.getPropertyValue('--mono').trim()
  return { sans: sans || 'system-ui, sans-serif', mono: mono || 'ui-monospace, monospace' }
}

/** Charge le filigrane et le TEINTE. `null` partout ailleurs : le panneau reste entier. */
async function loadTeamLogo(
  titleSlug: string,
  teamID: number | null | undefined,
  color: string,
): Promise<HTMLCanvasElement | null> {
  const src = teamLogoPath(titleSlug, teamID)
  if (!src) return null
  const img = await new Promise<HTMLImageElement | null>((resolve) => {
    const el = new Image()
    el.onload = () => resolve(el)
    // Un `team_id` sans asset publié répond 404 : silence, pas de filigrane, pas d'erreur.
    el.onerror = () => resolve(null)
    el.src = src
  })
  return img ? tintedIconCanvas(img, color) : null
}

/** Prépare tout ce qui ne change pas d'une image à l'autre. Hors React : aucun état ici. */
async function buildSource(o: ReplayExportOptions, ink: OverlayInk): Promise<OverlayPanelSource> {
  // LA COULEUR EST CELLE QUE L'UTILISATEUR A RÉGLÉE (décision D1 du DOM) : l'écran de fin est
  // TOUJOURS celui de son camp, donc toujours `team-ally`, surchargeable par l'accessibilité.
  const teamColor = resolveToken('team-ally')
  const victory = readVictory(o.allegiance, o.outcome?.code, meXUIDOf(o.scoreboard), o.viewpoint)
  const logo = victory?.mine
    ? await loadTeamLogo(o.titleSlug, victory.mine.teamID, teamColor)
    : null
  const tint = teamTintStyles(teamColor)
  return buildOverlayPanelSource({
    doc: o.doc,
    scoreboard: o.scoreboard,
    allegiance: o.allegiance,
    playWindow: o.playWindow,
    outcome: o.outcome,
    viewpoint: o.viewpoint,
    locale: o.locale,
    ink,
    teamStyle: { background: tint.background, border: tint.border },
    logo,
  })
}

/**
 * Peint UNE image de l'export : le terrain, la surimpression s'il y en a une, puis le FOND.
 *
 * LE FOND SE POSE EN DERNIER, DESSOUS (`destination-over`). Le cadre 16:9 déborde la carte dès
 * que ses proportions diffèrent, et la toile y est TRANSPARENTE : H.264 n'a pas de canal alpha,
 * et ce que devient un pixel transparent dans une `VideoFrame` dépend du navigateur. Le fond est
 * donc PEINT, et il est NOIR PUR quel que soit le thème (`--replay-export-backdrop`, décision
 * D8) : un fichier ne change pas d'apparence selon la préférence d'interface de qui l'exporte.
 */
function paintExportFrame(
  canvas: HTMLCanvasElement,
  o: ReplayExportOptions,
  source: OverlayPanelSource,
  paint: OverlayPaintContext,
  frame: number,
): void {
  o.frameRef.current = frame
  o.redraw()
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const panel = source.panelAt(frame)
  // LA MISE À L'ÉCHELLE SE REPOSE ICI, elle ne se suppose pas : `draw()` la pose au début de
  // son tracé, mais rien ne garantit dans quel état ses calques la laissent. MÊME DENSITÉ QUE LE
  // TRACÉ — celle du format : la surimpression se met en page dans le même cadre logique.
  const dpr = canvasPixelRatio()
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  if (panel) paintOverlayPanel(ctx, { width: canvas.width / dpr, height: canvas.height / dpr }, panel, paint.fonts, paint.ink)
  ctx.setTransform(1, 0, 0, 1, 0, 0)
  ctx.globalCompositeOperation = 'destination-over'
  ctx.fillStyle = paint.backdrop
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.globalCompositeOperation = 'source-over'
}

export function useReplayExport(o: ReplayExportOptions): ReplayExport {
  const [state, setState] = useState<ReplayExportState>(IDLE)
  const cancelRef = useRef(false)
  const runningRef = useRef(false)
  // LE DÉMONTAGE ANNULE, ET NE TÉLÉCHARGE RIEN. Même invariant que l'enregistrement temps réel
  // juste à côté (`useReplayCapture`, `liveRef`) : quitter la page d'un match pendant un export
  // ne doit pas déposer, trois minutes plus tard, le fichier d'un match qu'on a quitté.
  const liveRef = useRef(true)
  useEffect(() => {
    liveRef.current = true
    return () => {
      liveRef.current = false
      cancelRef.current = true
    }
  }, [])

  const cancel = useCallback(() => {
    cancelRef.current = true
  }, [])

  const defaultBounds = useCallback(
    () => defaultExportBounds(o.doc, o.playWindow),
    [o.doc, o.playWindow],
  )

  const run = useCallback(
    async (bounds: ExportBounds, options?: ExportRunOptions) => {
      const canvas = o.canvasRef.current
      // `runningRef` est posé SYNCHRONEMENT, avant le moindre `await` : c'est ce qui rend le
      // double-clic sur « Exporter » inoffensif.
      if (!canvas || runningRef.current || !canExportVideo()) return
      runningRef.current = true
      cancelRef.current = false
      o.pause()
      // L'IMAGE D'AVANT L'EXPORT est mise de côté MAINTENANT : la boucle va écrire `frameRef`
      // des milliers de fois, et l'utilisateur doit retrouver son rejeu où il l'avait laissé.
      const resume = o.frameRef.current
      // Un premier plan SANS maintien : il donne la duree de la plage, dont le mixage a besoin.
      let plan = buildExportPlan(bounds, o.doc)
      // PHASE 1 : la preparation. La barre n'affiche pas « image 0 » — elle dit ce qu'on fait.
      setState({ phase: 'prepare', done: 0, total: plan.frames.length, pct: 0 })
      let sink: VideoExportSink | null = null
      const format = exportFormatOf(options?.format)
      const scene3d = o.scene3d ?? null
      let frames3d: Scene3dFrames | null = null
      try {
        // LA TOILE EST TENUE DÈS LE DÉBUT DE LA PRÉPARATION (décision D7) : la demande éteint les
        // gestes de cadrage et le survol tout de suite, pas seulement une fois les sons décodés —
        // un zoom glissé pendant la préparation changerait sinon le cadrage du clip.
        if (!scene3d) requestExportLayout(exportLayoutFor(format, options?.framing))
        // Les polices AVANT la première image : sans cette attente, le début du clip écrirait
        // les surimpressions dans une police de repli, et le reste dans la bonne.
        await document.fonts.ready
        // LES ENCRES SE LISENT APRÈS LA DEMANDE : elles sont alors celles du THÈME SOMBRE (décision
        // D9, cf. `themeInk.ts`), comme celles de la scène que React re-résout au même moment.
        const ink = readOverlayInk()
        const fonts = readOverlayFonts()
        const backdrop = readInk('--replay-export-backdrop')
        const source = await buildSource(o, ink)
        // LE SON SE MIXE AVANT D'OUVRIR LE CONTENEUR : le MP4 annonce ses pistes une fois pour
        // toutes, donc il faut savoir AVANT s'il y en aura une. Le mixage hors ligne est rapide
        // (il ne joue rien, il calcule), et il rend `null` s'il n'y a rien a mixer.
        // LA TOILE PASSE AU FORMAT DU FICHIER (2026-09-16) : mise en page dans le cadre 16:9 du
        // format et rendu a sa densite (`exportLayoutFor`), l'ecran et son `devicePixelRatio`
        // n'entrent plus nulle part. La mise en page (demandee en tete du `try`) passe par un rendu
        // React : on ATTEND que la toile soit reellement au format avant d'ouvrir l'encodeur —
        // d'ou l'ordre : demande, attente, ouverture.
        if (!scene3d) await waitForExportLayout(canvas, format, o.redraw)
        const mix = options?.sound === false ? null : await mixExportAudio(o, bounds, plan)
        // LE MAINTIEN SE CALCULE UNE FOIS LE SON CONNU (cf. `holdMsFor`), et le plan se refait :
        // la derniere image doit tenir assez longtemps pour qu'on lise le verdict, et au moins
        // aussi longtemps que le son continue.
        plan = buildExportPlan(bounds, o.doc, EXPORT_FPS, holdMsFor(o, bounds, plan, mix))
        // EN 3D, LA SCÈNE EST PRISE ICI (après le son : le rendu bloque l'écran) et attend la fin de ses chargements.
        if (scene3d) {
          frames3d = await open3dExport(scene3d, o.doc, format, bounds.startFrame, readTagPaint())
          if (!frames3d) {
            fail(setState, REPLAY_TEXT[o.locale].scene3d.exportSceneNotLoaded)
            return
          }
        }
        sink = await openVideoExport({
          width: format.width,
          height: format.height,
          audioTracks: mix ? trackNames(mix, o.locale) : undefined,
        })
        if (!sink) {
          // Configuration refusée par le navigateur : ce n'est pas une panne, c'est une
          // capacité absente — mais l'utilisateur doit le voir, pas regarder une barre
          // disparaître sans un mot.
          fail(setState, 'configuration video refusee par le navigateur')
          return
        }
        // LE SON DEMANDE MAIS IMPOSSIBLE NE SE TAIT PAS : le navigateur peut avoir l'API et
        // REFUSER la configuration AAC. Le clip sort muet — mieux qu'un export perdu — et la
        // phase finale le dit.
        const muet = mix !== null && !sink.audioEnabled
        if (muet) console.warn('[replay-export] piste sonore refusee par le navigateur, clip muet')
        if (mix && sink.audioEnabled) await sink.addAudioTracks(exportTracks(mix, o.locale))
        // PHASE 2 : l'encodage. C'est seulement ici que le compte d'images veut dire quelque
        // chose, et que le temps restant peut s'estimer.
        const total = plan.frames.length
        const debut = performance.now()
        setState({ phase: 'encode', done: 0, total, pct: 0 })
        const paintFrame = framePainter(canvas, o, source, { ink, fonts, backdrop }, frames3d)
        const ok = await encodeAll(plan.frames, {
          paintFrame,
          cancelled: () => cancelRef.current,
          progress: (done) =>
            setState({
              phase: 'encode',
              done,
              total,
              pct: exportProgressPct(done, total),
              etaMs: etaFor(done, total, performance.now() - debut),
            }),
          sink,
        })
        const clip = ok ? await sink.finish() : null
        // `sink` n'est lâché QUE si `finish()` l'a refermé. Sur annulation il reste ici, et
        // c'est le `finally` qui l'abandonne — sans quoi l'encodeur et son muxeur restaient
        // ouverts après un clic sur « Annuler ».
        if (ok) sink = null
        // LE DÉMONTAGE NE TÉLÉCHARGE PAS : le clip est assemblé (l'encodeur doit être vidé
        // proprement quoi qu'il arrive) mais il ne part pas vers un onglet qui a changé de page.
        const filename = exportFilename(o, bounds)
        if (clip && liveRef.current) triggerDownload(clip, filename)
        // PHASE 3 : le fichier est depose, et on le DIT avec son nom. Une annulation, elle,
        // ramene au formulaire — il n'y a rien a annoncer d'un geste qu'on vient de faire.
        setState(clip ? { phase: 'done', done: total, total, pct: 100, filename, mutedFallback: muet } : IDLE)
      } catch (err) {
        // JAMAIS D'ÉCHEC MUET (règle 3 du dépôt : logger AVANT toute dégradation). Sans ce
        // bloc, une panne d'encodeur faisait disparaître la barre de progression sans un mot,
        // sans fichier et sans trace — et laissait l'encodeur ouvert jusqu'à la fermeture de
        // l'onglet.
        console.error('[replay-export] export interrompu', err)
        fail(setState, err instanceof Error ? err.message : String(err))
      } finally {
        // LA MISE EN PAGE D'ECRAN REVIENT, sur TOUS les chemins : laissee en place, la page
        // resterait dessinee au cadre du format jusqu'au prochain remontage. Le trace ci-dessous
        // repose l'image d'avant ; le rendu React qui suit la repeint a la taille de l'ecran.
        frames3d?.end()
        requestExportLayout(null)
        // L'ENCODEUR SE REFERME SUR TOUS LES CHEMINS : `sink` n'est remis à `null` qu'une fois
        // le fichier assemblé. S'il est encore là, c'est qu'on sort par une erreur ou une
        // annulation, et il retient un muxeur entier en mémoire.
        sink?.abort()
        runningRef.current = false
        o.frameRef.current = resume
        o.redraw()
      }
    },
    [o],
  )

  const clockOf = useCallback(
    (frame: number) => formatClock(displayClockMs(frameToMs(frame, o.doc), o.playWindow)),
    [o.doc, o.playWindow],
  )
  const lengthClock = useCallback(
    (b: ExportBounds) => formatClock(frameToMs(b.endFrame, o.doc) - frameToMs(b.startFrame, o.doc)),
    [o.doc],
  )

  const zoomLevel = o.zoomLevel ?? 1
  const soundOn = o.soundOn ?? true
  return { supported: canExportVideo(), state, defaultBounds, run, cancel, clockOf, lengthClock, zoomLevel, soundOn }
}

/**
 * fail pose l'état d'échec. L'export s'arrête, mais le dialogue RESTE ouvert et le dit — c'est
 * la seule différence qui compte entre « ça n'a pas marché » et « il ne s'est rien passé ».
 */
function fail(setState: (s: ReplayExportState) => void, message: string): void {
  setState({ phase: 'failed', done: 0, total: 0, pct: 0, message })
}

/**
 * etaFor estime le temps restant depuis la cadence DEJA constatee.
 *
 * `undefined` sous `ETA_MIN_ENCODED` : une estimation batie sur trois images danserait d'un
 * facteur dix a chaque rafraichissement, et une estimation qui saute est pire que pas
 * d'estimation.
 */
function etaFor(done: number, total: number, elapsedMs: number): number | undefined {
  if (done < ETA_MIN_ENCODED || elapsedMs <= 0) return undefined
  return Math.max(0, Math.round((elapsedMs / done) * (total - done)))
}

/**
 * Les deux moities de la peinture, REGROUPEES : elles voyagent toujours ensemble, et les
 * separer poussait quatre signatures a six parametres (seuil du depot : cinq).
 */
interface OverlayPaintContext {
  ink: OverlayInk
  fonts: OverlayFonts
  /** Le fond de la vidéo, sous toute l'image (cf. `paintExportFrame`). */
  backdrop: string
}

/** Ce dont la boucle a besoin en plus des images : comment en peindre une, où pousser, et quand s'arrêter. */
interface EncodeHooks {
  /** Peint l'image `frame` et rend la toile à encoder (la toile 2D, ou la toile composée de la scène 3D). */
  paintFrame: (frame: number) => Promise<HTMLCanvasElement>
  cancelled: () => boolean
  progress: (done: number) => void
  sink: { addFrame: (c: HTMLCanvasElement, i: number) => Promise<void> }
}

/**
 * encodeAll parcourt le plan. HORS du hook (règle des 80 lignes du dépôt) et hors React : elle
 * ne touche à aucun état, elle publie par rappel.
 *
 * Rend `false` si l'utilisateur a annulé — c'est ce qui décide, chez l'appelant, entre remettre
 * un fichier et n'en remettre aucun.
 */
async function encodeAll(frames: readonly number[], hooks: EncodeHooks): Promise<boolean> {
  for (let i = 0; i < frames.length; i++) {
    if (hooks.cancelled()) return false
    await hooks.sink.addFrame(await hooks.paintFrame(frames[i]), i)
    if (i % PROGRESS_EVERY !== 0) continue
    hooks.progress(i)
    // LA MAIN REVIENT À LA PAGE ICI, et par le canal non bridé : sans cela la barre de
    // progression ne se peindrait jamais, et « Annuler » ne serait jamais lu.
    await yieldToEvents()
  }
  hooks.progress(frames.length)
  return true
}

/** framePainter : la peinture d'une image du clip, celle de la scène 3D quand elle est prise, sinon celle de la toile 2D. */
function framePainter(
  canvas: HTMLCanvasElement,
  o: ReplayExportOptions,
  source: OverlayPanelSource,
  paint: OverlayPaintContext,
  frames3d: Scene3dFrames | null,
): (frame: number) => Promise<HTMLCanvasElement> {
  if (frames3d) return scene3dPainter(frames3d, source, paint)
  return async (frame) => {
    paintExportFrame(canvas, o, source, paint, frame)
    return canvas
  }
}

/**
 * scene3dPainter peint une image du clip EN 3D : l'image de la scène, ses étiquettes, puis la surimpression du verdict
 * quand l'instant la porte (le même panneau que la 2D). Pas de fond peint : l'image de la scène est pleine.
 */
function scene3dPainter(
  frames: Scene3dFrames,
  source: OverlayPanelSource,
  paint: Pick<OverlayPaintContext, 'ink' | 'fonts'>,
): (frame: number) => Promise<HTMLCanvasElement> {
  return (frame) =>
    frames.frameAt(frame, (ctx, width, height) => {
      const panel = source.panelAt(frame)
      if (panel) paintOverlayPanel(ctx, { width, height }, panel, paint.fonts, paint.ink)
    })
}

/**
 * exportFilename nomme le clip sur SES DEUX BORNES (décision D9 du plan).
 *
 * `filenameFor` de la capture ne connaît qu'un instant — celui de `frameRef`, qui vaut la borne
 * de FIN au moment où le fichier part. Deux exports de plages différentes qui partagent leur
 * fin porteraient alors le même nom et s'écraseraient dans le dossier de téléchargements.
 */
function exportFilename(o: ReplayExportOptions, bounds: ExportBounds): string {
  return buildCaptureFilename(
    o.doc.matchId,
    frameToMs(bounds.startFrame, o.doc),
    'mp4',
    new Date(),
    frameToMs(bounds.endFrame, o.doc),
  )
}

/**
 * mixExportAudio rend la piste sonore de la plage, ou `null` s'il n'y a rien à mixer.
 *
 * LES BORNES PASSENT EN MILLISECONDES DE FILM, pas en images : la piste sonore est horodatée
 * sur l'horloge du rejeu (celle du fil et des fiches), jamais sur l'axe des images.
 */
async function mixExportAudio(
  o: ReplayExportOptions,
  bounds: ExportBounds,
  plan: ExportPlan,
): Promise<MixedTracks | null> {
  // LA PISTE SE LIT ICI, au lancement : elle porte des reglages d'instance qui vivent dans des
  // refs, et les lire au rendu rendrait des valeurs arbitraires.
  const track = o.soundTrack?.()
  // Une piste sans événement mais avec un MOTEUR de véhicule dans la plage se mixe quand même.
  if (!track || (track.timeline.length === 0 && track.engines.length === 0)) return null
  const startMs = frameToMs(bounds.startFrame, o.doc)
  return mixReplayAudio(
    track.timeline,
    { startMs, endMs: startMs + plan.durationMs },
    {
      variationPercent: track.variationPercent,
      distancePercent: track.distancePercent,
      // LA CONCLUSION N'EST FOURNIE QUE SI LA PLAGE ATTEINT VRAIMENT LA FIN DU MATCH. Sans
      // cette garde, un extrait des minutes 2 a 4 se terminait sur la voix d'annonceur et la
      // fanfare de victoire : le son affirmait un fait faux sur l'extrait.
      endMatchStems: reachesMatchEnd(o, bounds) ? track.endMatchStems : [],
      families: track.families,
      engines: track.engines,
      volume: o.soundVolume ?? 1,
      urlOf: soundUrlOf,
    },
  )
}

/**
 * holdMsFor — combien de temps la DERNIERE image doit rester a l'ecran, apres la plage.
 *
 * DEUX RAISONS, et on prend la plus longue. (1) L'ecran de fin de match ne se peint qu'A la
 * borne : sans maintien, le clip se terminait sur un eclair de 1/30 s de verdict. (2) Le son
 * deborde souvent la borne — une fanfare de fin dure jusqu'a 11 s — et une piste sonore qui
 * joue apres la derniere image laisse le lecteur sur un ecran mort.
 *
 * Aucune des deux ne s'applique a un extrait muet de milieu de match : il s'arrete net, ce qui
 * est le comportement attendu d'un extrait.
 */
function holdMsFor(
  o: ReplayExportOptions,
  bounds: ExportBounds,
  plan: ExportPlan,
  mix: MixedTracks | null,
): number {
  const verdict = reachesMatchEnd(o, bounds) ? END_HOLD_MS : 0
  const son = mix ? mix.full.duration * 1000 - plan.durationMs : 0
  return Math.max(verdict, son, 0)
}

/**
 * reachesMatchEnd — la plage va-t-elle jusqu'au bout du MATCH ?
 *
 * Sans fenetre de gameplay etablie, on ne sait pas ou le match finit : on repond NON. Poser une
 * fanfare de victoire sur une plage dont on ignore si elle est la fin serait affirmer ce qu'on
 * ne sait pas.
 */
function reachesMatchEnd(o: ReplayExportOptions, bounds: ExportBounds): boolean {
  if (!o.playWindow) return false
  return bounds.endFrame >= o.playWindow.endFrame
}

/**
 * LE NOM DES PISTES, ET LEUR ORDRE. Le MIXAGE COMPLET EN PREMIER — c'est la seule que joue un
 * lecteur ordinaire, et un navigateur n'expose meme pas les autres. Les familles suivent, pour
 * qui ouvre le clip dans un montage.
 */
function exportTracks(mix: MixedTracks, locale: ReplayLocale): { name: string; buffer: AudioBuffer }[] {
  const t = REPLAY_TEXT[locale]
  const nom: Record<SoundFamily, string> = {
    sfx: t.exportTrackSfx,
    voice: t.exportTrackVoice,
    music: t.exportTrackMusic,
  }
  return [
    { name: t.exportTrackMix, buffer: mix.full },
    ...mix.families.map((f) => ({ name: nom[f.family], buffer: f.buffer })),
  ]
}

/** Les seuls NOMS, pour declarer les pistes avant d'avoir quoi que ce soit a y ecrire. */
function trackNames(mix: MixedTracks, locale: ReplayLocale): string[] {
  return exportTracks(mix, locale).map((p) => p.name)
}
