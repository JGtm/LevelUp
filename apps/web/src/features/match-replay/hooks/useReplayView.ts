/**
 * useReplayView — LE CADRAGE du rejeu 2D : ce que la carte montre, et dans quel repère.
 *
 * EXTRAIT DE `ReplayCanvas.tsx` LE 2026-08-26 (neuvième extraction imposée par le seuil de
 * taille, `max-lines` eslint, R5). Le canvas était PILE à son plafond de 742 lignes
 * et le lot y branche la CAPTURE (image PNG, enregistrement vidéo) : le seuil impose alors
 * d'extraire AVANT d'ajouter, jamais de relever le nombre — c'est sa raison d'être, et il
 * descend d'autant.
 *
 * POURQUOI CES SIX VALEURS ENSEMBLE, ET PAS D'AUTRES. Elles forment UNE chaîne de décision où
 * chaque maillon dépend du précédent : le FOND retenu (ou écarté) décide des BORNES de la
 * scène, les bornes décident de la LARGEUR de dessin à hauteur fixée, et les deux ensemble
 * donnent la PROJECTION que le dessin et le survol doivent partager — un pointeur qui viserait
 * un autre cadre que celui peint ne toucherait rien. La trame d'altitudes et l'amplitude
 * verticale appartiennent au même repère : elles ne se cuisent que pour lui.
 *
 * CE QUI N'EST PAS ICI dit la frontière aussi bien que ce qui y est : ni le TEMPS de la lecture
 * (`useReplayPlayback`, `useReplayTiming`), ni les ENCRES (`useReplayInks`), ni un seul trait de
 * dessin. Ce hook ne peint rien ; il dit seulement où les choses tombent.
 *
 * LES NOMS SORTENT INCHANGÉS, et c'est délibéré : l'appelant les déstructure tels quels, donc
 * l'extraction n'a pas touché une seule ligne du dessin qui les lit.
 */
import { useMemo } from 'react'

import type { ReplayBounds, ReplayMapBackground, ReplayMapBackgroundCalibration } from '@/lib/api/types'

import { coversPlayedArea } from '../layers/mapBackground'
import { frameBounds, sceneBounds, usefulHeight, visibleBounds } from '../../../lib/replay/replayLogic'
import { minimapBounds, type MinimapRadar } from '../model/minimapFrame'
import { type CanvasView } from '../model/replayView'
import type { MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'
import { orientAbout, orientBounds, viewOrientation, type QuarterTurns } from '@/lib/replay/orientation'
import { useResolvedTurns } from './useResolvedTurns'
import { useZoomResetOnTurns } from '@/lib/replay/useZoomResetOnTurns'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { lockedZoom, useReplayZoom, withManualMove, type ReplayZoom } from './useReplayZoom'
import { useExportLayout } from '../export/exportLayoutStore'

// LA HAUTEUR DE DESSIN N'EST PLUS FIXE (2026-09-02) : elle est le moindre de ce que l'écran
// laisse et de ce que la carte peut utiliser. La largeur, elle, suit toujours le ratio de la
// scène à cette hauteur (cf. `renderWidth`), sans quoi une carte étirée laisserait des marges
// latérales vides. Le PAD est la marge intérieure du cadrage, en px. Les TOKENS des encres du
// canvas vivent avec elles, dans useReplayInks ; les DURÉES, dans useReplayTiming.
//
// PENDANT UN EXPORT (2026-09-16), l'écran ne décide plus rien : la toile prend le cadre logique
// du format choisi (`export/exportFormats.ts`), et la densité de rendu est celle du format
// (`canvasPixelRatio`). Voir `useReplayView` plus bas.
/**
 * LES BORNES DE LA HAUTEUR DU TERRAIN (2026-09-02, cf. `useReplayViewport`).
 *
 * Le PLANCHER est le seuil sous lequel une carte vue du dessus cesse d'etre lisible. En dessous,
 * on laisse la page defiler : le defilement a alors quelque chose a montrer.
 *
 * AUCUN PLAFOND FIXE : la hauteur offerte est celle que la fenetre laisse, et seule la hauteur utile
 * de la carte la borne, PAR CARTE, par `usefulHeight` : au-dela, un pixel de hauteur de plus
 * n'agrandit plus la carte, il ajoute une bande vide (cf. `replayLogic.usefulHeight`). La memoire des
 * quatre calques statiques cuits hors ecran croit avec la surface, que la largeur porte autant que la
 * hauteur : un plafond de hauteur seul ne la borne pas, et une grande fenetre doit donner une grande carte.
 *
 * Le DEFAUT est la hauteur servie avant toute mesure, le temps d'un rendu.
 */
export const CANVAS_HEIGHT_MIN = 360
export const CANVAS_HEIGHT_DEFAULT = 480
export const CANVAS_PAD = 24
/**
 * LA TAILLE DE DESSIN DE LA MINI-CARTE de la vue 3D, en px : le côté du carré de repère dans lequel sa toile est dessinée
 * (comme le radar du jeu, un carré, et non la forme du conteneur). L'écran la réduit au côté affiché ; ce n'est ni une
 * hauteur offerte ni un plafond de mise en page, seulement le repère qui garde les pions et les traits à la proportion
 * d'une mini-carte de 120 px ou plus.
 */
export const MINIMAP_DRAW_PX = 720

/**
 * Le FOND DE CARTE : l'image cuite de la carte, et le calage qui la pose dans le repère
 * monde du rejeu. Les deux voyagent ensemble — une image sans calage ne se superpose à rien,
 * et l'appelant ne doit jamais pouvoir en fournir une seule.
 */
export interface ReplayMapBackgroundLayer {
  calibration: ReplayMapBackgroundCalibration
  /** L'image posée : celle du rendu ou du plan, ou le canvas du relief teinté / d'un fond que la coupe par étage module. */
  image: CanvasImageSource
  /**
   * L'image posée : `plan` (vue plan à hauteurs, qui porte ses murs), `rendu`, `vue3d` ou `relief` (le terrain teinté).
   * Même calage, mêmes dimensions : seul le choix du fond de base du relief dépend de cette valeur.
   */
  variante: MapBackgroundVariant
  /** Le fond porte-t-il une image plan ? Elle fait partie des choix de la commande « Fond ». */
  planAvailable: boolean
  /** Le fond porte-t-il un relief (image des hauteurs et données) ? Le fond « Relief », ses traits et la coupe par étage n'existent que s'il en a un. */
  reliefAvailable: boolean
  /** Le calage servi annonce-t-il l'image Satellite (`vue3d` : la carte vue de dessus par la scène 3D, publiée ou produite au bureau) ? Elle prend alors la place du rendu dans les choix de la commande « Fond ». */
  vue3dAvailable: boolean
  /** L'image plan décodée et le calage qui la pose : le masque des zones nommées (`lib/replay/planMask`) ; `null` = zones entières. */
  zonesClip: { calibration: ReplayMapBackgroundCalibration; image: CanvasImageSource } | null
  /** Les points d'apparition de joueur de la carte (axe « avant » compris) : orientent la goutte d'apparition des vies. */
  spawns?: ReplayMapBackground['spawns']
}

export interface ReplayViewOptions {
  doc: ReplayDocumentReady
  /**
   * LA PORTÉE de ce que le cadrage retient d'une mesure à l'autre (l'état de l'Auto : le plan est-il déjà tourné ?) :
   * le match affiché. Un autre match repart de zéro ; absente = une portée unique.
   */
  scopeKey?: string
  /** Fond de carte figé, tel que la page l'a chargé. Absent = la carte n'en a pas. */
  background?: ReplayMapBackgroundLayer | null
  /**
   * LE CHOIX RETENU POUR L'ORIENTATION DE LA CARTE, en quarts de tour horaires (0 = non tournée, valeur par
   * défaut) ; `null` = aucun choix : l'Auto décide (`useResolvedTurns`), sur la boîte `width` x `freeHeight`.
   * L'orientation EFFECTIVE (`ReplayView.turns`) est celle que les bornes du cadrage et `canvasView` portent :
   * tout ce qui projette par le cadrage — dessin, survol, export, chaleur — suit sans la connaître
   * (cf. `lib/replay/orientation`).
   */
  turns?: QuarterTurns | null
  /** Largeur mesurée du conteneur, en px CSS. 0 = le canvas n'est pas encore mesuré. */
  width: number
  /**
   * La hauteur que L'ÉCRAN laisse au terrain, mesurée par `useReplayViewport` — une OFFRE, pas
   * une décision. Ce hook en retient le moindre entre elle et ce que la carte peut vraiment
   * utiliser : lui seul connaît les bornes de la scène, donc lui seul peut dire à partir de
   * quelle hauteur on n'ajoute plus que du vide.
   */
  freeHeight: number
  /**
   * Appelé à chaque geste MANUEL de cadrage (croix, molette, clavier, glisser, retour) : c'est ce
   * qui arrête « Suivre » (panneau de joueur). Absent = aucun écouteur. Le cadrage programmé
   * (`zoom.focusOn`) ne l'appelle pas.
   */
  onManualMove?: () => void
  /**
   * LA MINI-CARTE DU REJEU 3D : la toile est réduite dans un coin de la vue 3D et se cadre sur le joueur que la scène
   * suit (`model/minimapFrame`). Le cadrage se pose À LA PLACE de celui du zoom, SANS écrire dans son état : le palier
   * et le centre de l'utilisateur sont retrouvés tels quels au retour en 2D, et les gestes de cadrage sont éteints
   * tant que la mini-carte est à l'écran. `null`/absent = la 2D. Sans effet pendant un export. La mini-carte se dessine
   * dans un carré de `MINIMAP_DRAW_PX` px, que l'écran réduit ; la 2D garde sa taille de dessin.
   */
  minimap?: MinimapRadar | null
  /**
   * LE CÔTÉ AFFICHÉ DE LA MINI-CARTE, en px CSS (`overlaysOfView`) ; `null`/absent = 2D, ou pas encore de côté. Il règle la densité
   * de dessin (`CanvasView.pixelScale`) : la toile de `MINIMAP_DRAW_PX` px de repère est dessinée avec autant de pixels
   * que l'écran lui en donne, sans en peindre de 4 à 20 fois plus. Sans effet pendant un export.
   */
  minimapSidePx?: number | null
}

/** Le cadrage complet, dans l'ordre où il se décide. */
export interface ReplayView {
  /** Le fond RETENU (`null` = écarté ou absent) : c'est lui qui décide du reste. */
  mapImage: ReplayMapBackgroundLayer | null
  /** L'orientation EFFECTIVE (choix retenu, sinon Auto) : l'unique point de résolution, lu par tout ce qui tourne avec la carte. */
  turns: QuarterTurns
  /**
   * Les bornes de la scène dans le repère MONDE, avant toute rotation : c'est le repère des
   * données du film (la grille de chaleur s'y accumule). Le cadrage tourné, lui, est
   * `canvasView.bounds`.
   */
  bounds: ReplayBounds
  /** Largeur de dessin en px CSS ; 0 tant que le conteneur n'est pas mesuré. */
  renderWidth: number
  /** Hauteur de dessin RETENUE, en px CSS : `min(offre de l'écran, hauteur utile de la carte)`. */
  renderHeight: number
  /**
   * LA BOÎTE DE LA TOILE À L'ÉCRAN, en px CSS. Hors export, elle vaut la taille de dessin.
   * PENDANT UN EXPORT elle garde la taille d'avant : la toile se dessine au cadre 16:9 du
   * format, et c'est `object-fit: contain` qui l'inscrit dans cette boîte — la page ne saute
   * pas, l'image ne se déforme pas, et une bande du fond de la carte borde le cadre si les
   * proportions de l'écran ne sont pas 16:9.
   */
  screen: { width: number; height: number }
  /** Amplitude verticale de la scène : l'indication d'étage s'y rapporte. */
  zRange: { min: number; max: number }
  /** LA projection, partagée par le dessin et par le survol. */
  canvasView: CanvasView
  /**
   * L'ÉTAT DE NAVIGATION — palier de grossissement et centre. Il vit ICI et non chez l'appelant
   * parce qu'il a besoin des BORNES DE LA SCÈNE pour se borner, et que ces bornes se décident
   * dans ce hook (elles dépendent du fond de carte retenu). Le sortir obligerait l'appelant à
   * les recalculer, donc à tenir une seconde définition de « la scène ».
   */
  zoom: ReplayZoom
}

export function useReplayView({
  doc,
  scopeKey = '',
  background,
  turns: choice = 0,
  width,
  freeHeight,
  onManualMove,
  minimap = null,
  minimapSidePx = null,
}: ReplayViewOptions): ReplayView {
  // LE FOND DE CARTE PREND LA PLACE DU SOL RECONSTRUIT, il ne s'y ajoute pas : l'image
  // porte la carte telle que le jeu la dessine, la trame d'altitudes n'en est que
  // l'approximation. Les superposer ne ferait que voiler la meilleure des deux.
  //
  // Il est ÉCARTÉ quand il ne recouvre pas la zone jouée : un fond qui ne contient pas le
  // terrain n'est pas un défaut d'affichage, c'est le signe que les deux repères ne sont
  // pas le même — mieux vaut alors le sol reconstruit qu'une carte posée à côté des joueurs.
  const mapImage = useMemo(() => {
    if (!background) return null
    return coversPlayedArea(background.calibration, doc.bounds) ? background : null
  }, [background, doc.bounds])
  // Le cadrage se décide APRÈS le fond : une image posée écarte les props du cadre (sceneBounds).
  const bounds = useMemo(() => sceneBounds(doc, mapImage !== null), [doc, mapImage])
  // L'ORIENTATION EFFECTIVE se décide ICI, sur les bornes du monde et la boîte que l'écran offre (jamais sur
  // la mise en page d'un export : le plan ne se retourne pas pendant qu'on l'enregistre).
  const turns = useResolvedTurns(scopeKey, choice, bounds, width, freeHeight)
  // LA SCÈNE TOURNÉE : c'est elle, et non la scène du monde, que la hauteur utile, le cadre et le
  // zoom prennent pour référence — une carte tournée d'un quart de tour échange sa largeur et sa
  // hauteur. Les positions du film, elles, ne sont tournées qu'à la projection (`orient`).
  const sceneTurned = useMemo(() => orientBounds(bounds, turns), [bounds, turns])
  const orient = useMemo(() => viewOrientation(turns, bounds), [turns, bounds])

  // LA HAUTEUR RETENUE — le moindre de ce que l'écran offre et de ce que la carte peut utiliser.
  // Les deux bornes sont indispensables et ne disent pas la même chose : l'offre empêche la page
  // de déborder, la hauteur utile empêche d'ajouter des bandes vides au-dessus et au-dessous
  // d'une carte que la largeur limite déjà. Sur une carte allongée dans une colonne étroite,
  // c'est la seconde qui mord ; sur une carte carrée dans un grand écran, c'est la première.
  const screenHeight = useMemo(
    () =>
      width === 0
        ? freeHeight
        : Math.floor(Math.min(freeHeight, usefulHeight(sceneTurned, width, CANVAS_PAD))),
    [sceneTurned, width, freeHeight],
  )
  // LA TOILE PREND TOUTE LA LARGEUR DU BLOC (2026-09-03, « quand je zoome c'est croppé alors que
  // le bloc du replay est assez grand »). Elle épousait le ratio de la SCÈNE : dès que la hauteur
  // était bornée par l'écran — le cas courant — la toile devenait plus étroite que le bloc, et
  // l'image zoomée se coupait à ses bords pendant que la place d'à côté ne servait à rien.
  //
  // Ce n'est plus la toile qui prend la forme de la scène, c'est la FENÊTRE qui prend la forme de
  // la toile (cf. `frameBounds` juste en dessous).
  const screenWidth = width
  // L'EXPORT REMPLACE L'OFFRE DE L'ÉCRAN PAR LE CADRE DU FORMAT (2026-09-16) : ni la fenêtre ni
  // la hauteur utile de la carte n'entrent dans le fichier. Le cadre de la scène (`frameBounds`)
  // s'élargit alors au 16:9 comme il s'élargit d'ordinaire à la forme de la toile — la carte y
  // est ajustée, entourée du fond si ses proportions diffèrent, jamais rognée ni étirée.
  const exportLayout = useExportLayout()
  // LA MINI-CARTE SE DESSINE DANS UN CARRÉ FIXE (comme le radar du jeu, et non à la forme du conteneur) : `MINIMAP_DRAW_PX`.
  // Le style la réduit au côté affiché (`model/stageOverlayLayout`), donc les pions et les traits
  // gardent leur proportion d'une mini-carte de 120 px ou plus. Sans effet tant que la largeur n'est pas mesurée.
  const squareSide = minimap !== null && screenWidth > 0 ? MINIMAP_DRAW_PX : null
  const renderWidth = exportLayout ? exportLayout.width : (squareSide ?? screenWidth)
  const renderHeight = exportLayout ? exportLayout.height : (squareSide ?? screenHeight)
  const zRange = useMemo(
    () => ({ min: doc.bounds.minZ ?? 0, max: doc.bounds.maxZ ?? 0 }),
    [doc.bounds.minZ, doc.bounds.maxZ],
  )
  // LE CADRAGE, une fois : le dessin ET le survol doivent lire la MÊME projection — un
  // pointeur qui viserait un autre cadre que celui peint ne toucherait rien.
  //
  // LA FENÊTRE VISIBLE REMPLACE LA SCÈNE DANS LA PROJECTION (2026-09-02, zoom). C'est TOUT ce
  // que le zoom change dans ce fichier, et c'est voulu : la projection est entièrement définie
  // par ses bornes, donc rétrécir les bornes suffit à grossir. `worldToCanvas`, `canvasScale`,
  // le survol, le fond de carte et les quatre calques statiques suivent sans une ligne.
  //
  // LA TAILLE DE DESSIN, ELLE, RESTE CALCULÉE SUR LA SCÈNE (`renderWidth`/`renderHeight`
  // ci-dessus) : `visibleBounds` préserve l'aspect, donc le résultat est le même — mais le dire
  // sur la scène garde ces deux valeurs STABLES au zoom. Le terrain ne doit pas changer de
  // taille quand on grossit ; c'est ce qu'on y montre qui change.
  // LE CADRE — la scène élargie à la forme de la toile. C'est LUI, et non la scène, que le zoom
  // rétrécit et que le déplacement borne : sinon la fenêtre resterait plus étroite que la toile,
  // et le recadrage reviendrait au premier cran de grossissement.
  const frame = useMemo(
    () => frameBounds(sceneTurned, renderWidth, renderHeight, CANVAS_PAD),
    [sceneTurned, renderWidth, renderHeight],
  )
  const userZoom = useReplayZoom(frame)
  // UN CHANGEMENT D'ORIENTATION REVIENT À LA CARTE ENTIÈRE (règle partagée avec les autres vues 2D).
  useZoomResetOnTurns(turns, userZoom.reset)
  // PENDANT UN EXPORT (décisions D6/D7, 2026-09-16) : les gestes de cadrage sont éteints, et le
  // cadrage « carte entière » rend la fenêtre à 1x SANS toucher à l'état du zoom — l'utilisateur
  // le retrouve tel quel à la fin. « Cadrage actuel » garde palier et centre.
  const exporting = exportLayout !== null
  const framing = exporting ? null : minimap
  const gestureZoom = exporting || framing ? lockedZoom(userZoom) : userZoom
  const handZoom = onManualMove ? withManualMove(gestureZoom, onManualMove) : gestureZoom
  // LE CADRAGE PROGRAMMÉ PARLE MONDE : « Suivre » donne la position du joueur dans le repère du
  // film, et le zoom raisonne dans celui de la carte tournée. La conversion est ICI, une fois.
  const zoom: ReplayZoom = orient
    ? { ...handZoom, focusOn: (at, minLevel) => handZoom.focusOn(orientAbout(at, orient.turns, orient.pivot), minLevel) }
    : handZoom
  const shownLevel = exportLayout?.framing === 'whole' ? 1 : zoom.level
  const viewBounds = useMemo(
    () => (framing ? minimapBounds(frame, orient, framing) : visibleBounds(frame, shownLevel, zoom.center.x, zoom.center.y)),
    [frame, shownLevel, zoom.center, framing, orient],
  )
  // `exportLayout` EST UNE DÉPENDANCE MÊME QUAND LES TAILLES NE CHANGENT PAS : la densité de
  // rendu, elle, change — un nouveau cadrage force la recuisson des calques statiques à la
  // densité du format (`cookLayer` lit `canvasPixelRatio`), puis à celle de l'écran au retour.
  // LA DENSITÉ DE LA MINI-CARTE : jamais au-delà de celle de l'écran (un pixel de toile par pixel d'écran, au plus), jamais pendant
  // un export, et seulement quand la toile est ce carré fixe (`squareSide`) ; la 2D n'a pas cette clé.
  const pixelScale =
    squareSide !== null && !exporting && minimapSidePx !== null && minimapSidePx > 0
      ? Math.min(1, minimapSidePx / squareSide)
      : undefined
  const canvasView = useMemo(
    () => {
      void exportLayout
      const view: CanvasView = { bounds: viewBounds, width: renderWidth, height: renderHeight, pad: CANVAS_PAD, orient }
      return pixelScale === undefined ? view : { ...view, pixelScale }
    },
    [viewBounds, renderWidth, renderHeight, exportLayout, orient, pixelScale],
  )
  const screen = useMemo(() => ({ width: screenWidth, height: screenHeight }), [screenWidth, screenHeight])

  return { mapImage, turns, bounds, renderWidth, renderHeight, screen, zRange, canvasView, zoom }
}
