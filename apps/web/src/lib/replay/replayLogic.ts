/**
 * replayLogic.ts — logique PURE du rejeu 2D (interpolation, projection, lecture).
 * Sans React ni canvas → testable unitairement (anti-pattern « logique dans le composant »).
 */
import type { ReplayBounds, ReplayMapObject, ReplayPoint } from '@/lib/api/types'

import { matchClock } from './matchClock'
import type { ReplayDocumentReady, ReplayTrackReady } from './replayNormalize'
import type { ReplayCutPoint } from './replayReadyTypes'

export interface XY {
  x: number
  y: number
}

/**
 * Cadence de lecture « 1× » quand l'artefact ne porte pas d'échelle temporelle
 * (frameIntervalMs absent, anciens artefacts) : l'axe T est alors un simple index.
 */
const FALLBACK_FPS = 60

/** Nombre de bandes d'altitude proposées comme « étages ». */
export const FLOOR_BANDS = 3

/**
 * LES LACUNES DE RÉPLICATION (`Point.g`, lot 1.9.13 côté Go ; lues ici depuis le 2026-09-23,
 * lot L1.4 des retours du rejeu, décision Q14). Un point qui porte `g > 0` dit : « avant moi, le
 * film n'a RIEN répliqué pendant `g` ms — ne pas interpoler au travers, ni segment, ni position
 * intermédiaire » (`film/replay/document_aim.go`, champ G). Pendant une lacune, la position (et
 * l'altitude) est donc TENUE au dernier point qui la précède ; la traînée ne relie jamais ses deux
 * côtés ; le dessin du pion la pâlit (`inGapAt`, `layers/replayMarkers.ts`). Avant cette
 * lecture, un pion glissait des dizaines de secondes vers un point lointain (974 lacunes au parc,
 * 222 à plus de 10 m).
 */
function isGapPoint(p: { g?: number }): boolean {
  return (p.g ?? 0) > 0
}

/**
 * Un point qui ROMPT la ligne : une lacune de réplication (`g`) OU la coupure d'une
 * translocation (`cut`, posée par `translocationCuts.ts`). Position, altitude et traînée ne
 * s'interpolent jamais au travers ; seule la lacune pâlit le pion (`inGapAt`) — après une
 * translocation, le joueur est présent et vu.
 */
function breaksLine(p: { g?: number; cut?: boolean }): boolean {
  return isGapPoint(p) || p.cut === true
}

/**
 * bracketAt rend les deux échantillons qui encadrent `t` (`a.t <= t < b.t`), `t` étant
 * STRICTEMENT à l'intérieur de la piste (recherche binaire). L'appelant traite les bords.
 */
function bracketAt<P extends { t: number }>(points: readonly P[], t: number): { a: P; b: P } {
  let lo = 0
  let hi = points.length - 1
  while (hi - lo > 1) {
    const mid = (lo + hi) >> 1
    if (points[mid].t <= t) lo = mid
    else hi = mid
  }
  return { a: points[lo], b: points[hi] }
}

/**
 * positionAt renvoie la position d'une track au temps `t` (index de frame) :
 * - null avant le 1er point échantillonné ;
 * - le dernier point maintenu après le dernier échantillon ;
 * - interpolation linéaire entre deux échantillons connus (recherche binaire) ;
 * - SAUF au travers d'une lacune (`b.g > 0`) : la position est tenue au point qui la précède.
 */
export function positionAt(points: ReplayCutPoint[], t: number): XY | null {
  if (points.length === 0) return null
  const first = points[0]
  if (t <= first.t) return t < first.t ? null : { x: first.x, y: first.y }
  const last = points[points.length - 1]
  if (t >= last.t) return { x: last.x, y: last.y }

  const { a, b } = bracketAt(points, t)
  if (breaksLine(b)) return { x: a.x, y: a.y }
  const span = b.t - a.t
  const f = span === 0 ? 0 : (t - a.t) / span
  return { x: a.x + (b.x - a.x) * f, y: a.y + (b.y - a.y) * f }
}

/**
 * inGapAt dit si l'image `t` tombe DANS une lacune de réplication : strictement après le point
 * qui la précède et avant le point (`g > 0`) qui la clôt. Faux sur un point, avant la vie et
 * après son dernier point.
 */
export function inGapAt(points: readonly ReplayPoint[], t: number): boolean {
  if (points.length < 2 || t <= points[0].t || t >= points[points.length - 1].t) return false
  const { a, b } = bracketAt(points, t)
  return t > a.t && isGapPoint(b)
}

/**
 * trailAt renvoie les points de la traînée d'une track dans la fenêtre [t-window, t]
 * (échantillons bruts) plus la tête interpolée à `t`. Un point qui clôt une lacune REPART la
 * traînée : aucun segment ne relie les deux côtés d'un silence du film.
 */
export function trailAt(points: ReplayCutPoint[], t: number, windowFrames: number): XY[] {
  const start = t - windowFrames
  const out: XY[] = []
  for (const p of points) {
    if (p.t < start) continue
    if (p.t > t) break
    if (breaksLine(p)) out.length = 0
    out.push({ x: p.x, y: p.y })
  }
  const head = positionAt(points, t)
  if (head) {
    const tail = out[out.length - 1]
    if (!tail || tail.x !== head.x || tail.y !== head.y) out.push(head)
  }
  return out
}

/**
 * altitudeAt renvoie le Z interpolé d'une track au temps `t` (0 si l'artefact n'a pas de Z),
 * tenu au travers d'une lacune comme la position.
 */
export function altitudeAt(points: ReplayCutPoint[], t: number): number | null {
  if (points.length === 0) return null
  const first = points[0]
  if (t <= first.t) return t < first.t ? null : (first.z ?? 0)
  const last = points[points.length - 1]
  if (t >= last.t) return last.z ?? 0

  const { a, b } = bracketAt(points, t)
  if (breaksLine(b)) return a.z ?? 0
  const span = b.t - a.t
  const f = span === 0 ? 0 : (t - a.t) / span
  return (a.z ?? 0) + ((b.z ?? 0) - (a.z ?? 0)) * f
}

/**
 * advanceFrame calcule le prochain temps de lecture ; boucle à 0 en fin de rejeu.
 * `deltaFrames` peut être fractionnaire (dt réel × vitesse).
 */
export function advanceFrame(t: number, deltaFrames: number, frameCount: number): number {
  if (frameCount <= 1) return 0
  const next = t + deltaFrames
  if (next >= frameCount - 1) return 0
  return next < 0 ? 0 : next
}

/**
 * worldToCanvas projette une position monde (x,y) dans un rectangle canvas (fit en
 * préservant le ratio, centré, avec marge `pad`). Y est INVERSÉ : le monde a +Y vers le
 * haut, le canvas +Y vers le bas.
 */
export function worldToCanvas(
  p: XY,
  bounds: ReplayBounds,
  width: number,
  height: number,
  pad: number,
): XY {
  const bw = Math.max(bounds.maxX - bounds.minX, 1e-6)
  const bh = Math.max(bounds.maxY - bounds.minY, 1e-6)
  const scale = Math.min((width - 2 * pad) / bw, (height - 2 * pad) / bh)
  const drawW = bw * scale
  const drawH = bh * scale
  const offsetX = (width - drawW) / 2
  const offsetY = (height - drawH) / 2
  return {
    x: offsetX + (p.x - bounds.minX) * scale,
    y: offsetY + (bounds.maxY - p.y) * scale,
  }
}

/**
 * usefulHeight — LA HAUTEUR AU-DELÀ DE LAQUELLE ON N'AJOUTE PLUS DE CARTE, MAIS DU VIDE.
 *
 * Il répond à une question que la hauteur fixe n'avait
 * jamais eu à poser : jusqu'où le terrain gagne-t-il à grandir ? `canvasScale` prend le PLUS
 * PETIT des deux rapports (largeur/largeur de scène, hauteur/hauteur de scène). Passé le point
 * où la largeur devient le facteur limitant, chaque pixel de hauteur en plus n'agrandit plus
 * rien : il ajoute une bande vide au-dessus et au-dessous de la carte.
 *
 * Ce plafond est donc PAR CARTE. Une carte quasi carrée peut occuper beaucoup de hauteur dans
 * une colonne large ; une carte très allongée sature bien avant. C'est ce que le plafond
 * constant ne pouvait pas exprimer.
 */
export function usefulHeight(bounds: ReplayBounds, available: number, pad: number): number {
  const bw = Math.max(bounds.maxX - bounds.minX, 1e-6)
  const bh = Math.max(bounds.maxY - bounds.minY, 1e-6)
  return Math.max((available - 2 * pad) * (bh / bw) + 2 * pad, 2 * pad + 1)
}

/**
 * LES PALIERS DE ZOOM, et pourquoi ce ne sont pas des crans continus.
 *
 * Changer le cadrage fait RECUIRE les quatre calques statiques (le sol et ses ~45 000 cellules
 * en tête). Un zoom continu — la molette — en déclencherait un par cran, donc des dizaines par
 * geste. Des paliers rendent chaque changement rare, prévisible, et NOMMABLE à l'écran : « 2x »
 * se lit, « 1,37x » ne veut rien dire pour qui regarde un match.
 */
export const ZOOM_LEVELS = [1, 1.5, 2, 3] as const
export type ZoomLevel = (typeof ZOOM_LEVELS)[number]

function clamp(v: number, lo: number, hi: number): number {
  return v < lo ? lo : v > hi ? hi : v
}

/**
 * clampCenter — le centre de la fenêtre, ramené là où la fenêtre reste DANS la scène.
 *
 * Exporté séparément de `visibleBounds` parce que l'état du zoom en a besoin sans vouloir les
 * bornes : quand on baisse le zoom, le centre courant peut devenir illégal (une fenêtre plus
 * large ne tient plus aussi près du bord) et il faut le rapprocher AVANT de le stocker — sinon
 * l'état garde une valeur que l'affichage corrige en silence, et les deux divergent.
 *
 * À zoom 1 la fenêtre vaut la scène : les deux bornes du `clamp` se rejoignent, il ne reste
 * qu'une position possible. La croix directionnelle se désactive donc d'elle-même, sans que
 * personne ait à écrire la règle « pas de déplacement à zoom 1 ».
 */
export function clampCenter(
  scene: ReplayBounds,
  zoom: number,
  cx: number,
  cy: number,
): { x: number; y: number } {
  const halfW = Math.max(scene.maxX - scene.minX, 0) / (2 * Math.max(zoom, 1))
  const halfH = Math.max(scene.maxY - scene.minY, 0) / (2 * Math.max(zoom, 1))
  return {
    x: clamp(cx, scene.minX + halfW, scene.maxX - halfW),
    y: clamp(cy, scene.minY + halfH, scene.maxY - halfH),
  }
}

/**
 * visibleBounds — LA FENÊTRE VISIBLE, et c'est TOUT ce que le zoom change.
 *
 * # POURQUOI PAR LES BORNES, ET PAS PAR UNE ÉCHELLE
 *
 * La tentation était d'ajouter `{échelle, panX, panY}` au cadrage et de les appliquer partout.
 * Cela aurait touché `worldToCanvas`, `canvasScale`, le survol, les quatre calques et les
 * infobulles — et surtout introduit DEUX façons de dire où tombe un point du monde, qui
 * auraient divergé au premier oubli.
 *
 * Or la projection est entièrement définie par les BORNES : `worldToCanvas` mappe `bounds` vers
 * la toile. Zoomer, c'est donc rétrécir les bornes ; se déplacer, c'est les translater. Rien
 * d'autre ne bouge — le survol lit la même projection que le dessin, il suit sans une ligne.
 *
 * # CE QUE ÇA RÈGLE GRATUITEMENT
 *
 * Les calques statiques cuisent depuis le cadrage : avec des bornes rétrécies, ils cuisent la
 * FENÊTRE à la résolution de l'écran. Leur surface ne dépend donc PAS du niveau de zoom — la
 * crainte d'une mémoire qui enfle avec le grossissement est évitée par construction, et non par
 * une précaution qu'il faudrait maintenir.
 *
 * # L'ASPECT EST PRÉSERVÉ
 *
 * Les deux dimensions sont divisées par le MÊME facteur. Sans cela, `usefulHeight` (le plafond
 * de hauteur calculé par carte) et le cadrage se contrediraient à chaque palier : la fenêtre
 * réclamerait une forme que la toile ne peut pas lui donner, et la carte flotterait dans des
 * bandes vides qui changeraient de taille à chaque cran.
 *
 * L'amplitude verticale (`minZ`/`maxZ`) traverse inchangée : le zoom est plan, il ne dit rien
 * des étages.
 */
export function visibleBounds(
  scene: ReplayBounds,
  zoom: number,
  cx: number,
  cy: number,
): ReplayBounds {
  const z = Math.max(zoom, 1)
  const halfW = Math.max(scene.maxX - scene.minX, 0) / (2 * z)
  const halfH = Math.max(scene.maxY - scene.minY, 0) / (2 * z)
  const c = clampCenter(scene, z, cx, cy)
  return {
    minX: c.x - halfW,
    maxX: c.x + halfW,
    minY: c.y - halfH,
    maxY: c.y + halfH,
    minZ: scene.minZ,
    maxZ: scene.maxZ,
  }
}

/** Le centre de la scène — la position de départ du cadrage, et celle du retour à 1x. */
export function sceneCenter(scene: ReplayBounds): { x: number; y: number } {
  return { x: (scene.minX + scene.maxX) / 2, y: (scene.minY + scene.maxY) / 2 }
}

/** canvasScale = pixels par unité monde pour le même cadrage que worldToCanvas. */
export function canvasScale(
  bounds: ReplayBounds,
  width: number,
  height: number,
  pad: number,
): number {
  const bw = Math.max(bounds.maxX - bounds.minX, 1e-6)
  const bh = Math.max(bounds.maxY - bounds.minY, 1e-6)
  return Math.min((width - 2 * pad) / bw, (height - 2 * pad) / bh)
}

/**
 * sceneBounds cadre la scène.
 *
 * AVEC UN SOL RECONSTRUIT, LE CADRE EST LA ZONE JOUÉE. La structure d'une carte couvre
 * ±250 m (skybox, décor lointain) là où les joueurs en parcourent 50 : cadrer sur elle
 * réduirait le terrain à un timbre au centre de l'écran. C'est aussi le cadrage du POC.
 *
 * `hasMapImage` ÉTEND CETTE MÊME RÈGLE AU FOND DE CARTE, et le défaut qu'elle corrige était
 * visible à l'écran (2026-08-26) : quand une image est posée, `ReplayCanvas` ne dessine PAS
 * les props Forge (ils sont le `else if` du fond), mais l'union les gardait au dénominateur
 * du cadre. Le cadre était donc dimensionné sur une matière INVISIBLE, et la carte se
 * réduisait à un timbre dans un canvas vide. Une image de carte est un fond au même titre
 * qu'un sol reconstruit : elle rend les props inutiles au cadrage.
 *
 * SANS SOL NI IMAGE, les props Forge redeviennent le seul fond, et ils débordent de la zone
 * parcourue : on cadre alors sur l'union, sinon ils seraient rognés.
 */
export function sceneBounds(doc: ReplayDocumentReady, hasMapImage = false): ReplayBounds {
  if (hasMapImage || doc.structure?.length) return doc.bounds
  const g = doc.geometryBounds
  if (!g) return doc.bounds
  return {
    minX: Math.min(doc.bounds.minX, g.minX),
    minY: Math.min(doc.bounds.minY, g.minY),
    maxX: Math.max(doc.bounds.maxX, g.maxX),
    maxY: Math.max(doc.bounds.maxY, g.maxY),
    minZ: doc.bounds.minZ,
    maxZ: doc.bounds.maxZ,
  }
}

/**
 * framesPerSecond donne la cadence de lecture « 1× » : le rejeu suit alors le temps réel
 * du match (frameIntervalMs = durée réelle d'une frame). Sans échelle temporelle dans
 * l'artefact, on retombe sur la cadence historique (axe = index de record).
 */
export function framesPerSecond(doc: ReplayDocumentReady): number {
  const interval = doc.frameIntervalMs ?? 0
  return interval > 0 ? 1000 / interval : FALLBACK_FPS
}

/** frameToMs convertit une frame en millisecondes écoulées depuis le début du rejeu. */
export function frameToMs(frame: number, doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>): number {
  const interval = doc.frameIntervalMs ?? 0
  return interval > 0 ? frame * interval : (frame / FALLBACK_FPS) * 1000
}

/**
 * Pas historique d'un rejeu, en ms : celui des artefacts d'avant la cadence variable. Un document qui ne publie pas
 * son pas se lit à ce pas pour convertir une DURÉE en images (seuils, effets, sons), ce qui rend exactement les nombres
 * d'images que portaient ces seuils quand ils s'écrivaient en images. Ne touche pas l'horloge ([FALLBACK_FPS]).
 */
export const HISTORICAL_FRAME_INTERVAL_MS = 100

/** durationFrameMs : la durée d'une image pour convertir une durée en images (pas du document, sinon le pas historique). */
export function durationFrameMs(doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>): number {
  const interval = doc.frameIntervalMs ?? 0
  return interval > 0 ? interval : HISTORICAL_FRAME_INTERVAL_MS
}

/**
 * durationToFrames convertit une DURÉE (seuil, effet, tolérance de son) en images. À distinguer de [msToFrames], qui est
 * l'inverse de [frameToMs] pour un INSTANT de l'horloge de lecture : un document sans pas se lit ici au pas historique.
 */
export function durationToFrames(ms: number, doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>): number {
  return ms / durationFrameMs(doc)
}

/** msToFrames convertit un instant de l'horloge de lecture (ms) en nombre de frames (inverse de [frameToMs]). */
export function msToFrames(ms: number, doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>): number {
  const interval = doc.frameIntervalMs ?? 0
  return interval > 0 ? ms / interval : (ms / 1000) * FALLBACK_FPS
}

/**
 * L'ouverture d'un rejeu depuis un lien tactique se place CE DÉLAI AVANT l'événement : le temps de
 * voir venir l'action plutôt que d'arriver sur le coup. Même valeur pour les deux horloges.
 */
export const OUVERTURE_AVANT_EVENEMENT_MS = 5000

/** Ce que la route du rejeu tire d'un lien tactique une fois le document chargé. */
export interface TacticalOpenAtFrame {
  /** La frame à laquelle ouvrir le rejeu, ou `null` : pas de lien, lien malformé, document
   *  pas encore chargé, ou horloge du match non établie (voir `showMissingOriginNotice`). */
  openAtFrame: number | null
  /** `true` quand `clock: 'match'` demandait une conversion que ce document ne permet pas (pas
   *  d'origine du film, donc pas d'horloge du match, cf. `matchClock`) — la route affiche alors
   *  un avis plutôt que d'ouvrir sur un saut approximatif. */
  showMissingOriginNotice: boolean
}

/**
 * resolveTacticalOpenAtFrame — LA fonction que la route du rejeu appelle pour un lien
 * tactique (`?t=&clock=`), du texte brut de l'URL à la frame prête pour `ReplayCanvas.
 * openAtFrame`.
 *
 * LA CLÉ `clock` DIT SUR QUEL AXE `t` EST EXPRIMÉ (même vocabulaire que `TacticalContribution.clock`
 * côté Go, `domain/tactical_cellule.go`) :
 *   - `film`  (temps, routes) : l'axe du film, déjà celui que `msToFrames` consomme ;
 *   - `moment` (temps forts) : le début d'un moment, sur l'axe du film comme `film`, mais SANS le recul de
 *     `OUVERTURE_AVANT_EVENEMENT_MS` : les bornes d'un temps fort portent déjà leur amorce (le clip commence là) ;
 *   - `match` (morts, frags, gagne, isole) : l'axe du match. La conversion est LA soustraction
 *     unique du rejeu, `matchClock(doc).filmMsOfMatchMs` (`t − originMs`) : aucune autre.
 *     Sans origine du film (`matchClock` rend `null`), pas de repli sur zéro — l'écart est un
 *     inconnu de plusieurs secondes, et un saut faux ne se distinguerait pas d'un saut exact :
 *     l'avis `showMissingOriginNotice` le dit.
 *
 * L'instant d'ouverture est reculé de `OUVERTURE_AVANT_EVENEMENT_MS` (sauf `moment`), plancher à l'image zéro.
 *
 * `search.t` EST UNE CHAÎNE (pas un nombre) : cf. la doc de `Route.validateSearch` dans
 * `replay.tsx` — un champ numérique dans le schéma de recherche de CETTE route empoisonnerait
 * le schéma GLOBAL que TanStack Router fusionne entre toutes les routes.
 *
 * `doc` ABSENT (document pas encore chargé) rend `{ openAtFrame: null, showMissingOriginNotice:
 * false }` — PAS un avis : l'avis ne se prononce QUE lorsque le document est là et dit
 * lui-même qu'il n'a pas d'origine. Avant ça, la page est en chargement, pas en défaut.
 */
export function resolveTacticalOpenAtFrame(
  search: { t?: string; clock?: 'match' | 'film' | 'moment' },
  doc: ReplayDocumentReady | undefined,
): TacticalOpenAtFrame {
  const none: TacticalOpenAtFrame = { openAtFrame: null, showMissingOriginNotice: false }
  if (search.t == null || !search.clock || !doc) return none
  const tMs = Number(search.t)
  if (!Number.isFinite(tMs) || tMs < 0) return none
  let filmMs = tMs
  if (search.clock === 'match') {
    // `filmMsOfMatchMs` ne lit pas l'en-tête du match : seule l'origine du film compte ici.
    const horloge = matchClock(doc, null)
    if (!horloge) return { openAtFrame: null, showMissingOriginNotice: true }
    filmMs = horloge.filmMsOfMatchMs(tMs)
  }
  // `moment` : le début d'un temps fort, déjà amorcé par le détecteur — l'ouverture tombe exactement dessus.
  const reculMs = search.clock === 'moment' ? 0 : OUVERTURE_AVANT_EVENEMENT_MS
  const ouvertureMs = Math.max(0, filmMs - reculMs)
  return { openAtFrame: Math.round(msToFrames(ouvertureMs, doc)), showMissingOriginNotice: false }
}

/**
 * formatClock formate une durée en `m:ss` (chronomètre du rejeu). IL TRONQUE, et c'est la
 * convention d'un lecteur : « 1:05 » vaut « on est dans la 66e seconde », pas « on en est à
 * 66 s arrondi ». Toutes les surfaces visibles du rejeu le partagent (horloge, fil des
 * éliminations, marques de la frise) — garde-rail `replayClockFormat.guard.test.ts`.
 *
 * CE QUE CE PARTAGE A CHANGÉ À L'ÉCRAN, et c'est assumé (2026-09-06, revue R1, constat C4 —
 * cinquième exception du lot v2 D) : l'INFOBULLE NATIVE des marques de la frise
 * (`ui/ReplayTimelineTracks.tsx`, `title={m.clock}`) affichait une seconde de PLUS avant ce
 * lot, sur environ une marque sur deux — elle appelait le formateur d'INSTANT de
 * `lib/formatters`, qui ARRONDIT au lieu de tronquer. Le décalage n'était pas un détail
 * d'affichage : la même mort se datait « 1:06 » dans l'infobulle et « 1:05 » dans le fil,
 * sur le même écran. C'est la résolution du résidu P0-6, pas une régression.
 */
export function formatClock(ms: number): string {
  const total = Math.max(Math.floor(ms / 1000), 0)
  const sec = total % 60
  return `${Math.floor(total / 60)}:${sec < 10 ? '0' : ''}${sec}`
}

/** formatSeconds rend un délai court en secondes avec une décimale (virgule décimale FR/EN). */
export function formatSeconds(ms: number): string {
  return `${(Math.max(0, ms) / 1000).toFixed(1)} s`
}

/**
 * READING_FADE — une lecture au plancher d'âge garde la moitié de son opacité : elle
 * s'estompe, elle ne disparaît pas. C'est le `fade` passé à `freshness` par toutes les
 * surfaces des fiches (vitals, armes, inventaire), pour qu'« ancien » se lise pareil partout.
 */
export const READING_FADE = 0.5

/**
 * trackWindow borne la vie d'une track sur l'axe de temps. Les champs sont omitempty
 * côté artefact : startFrame absent = 0, endFrame absent = t du dernier point.
 */
export function trackWindow(track: ReplayTrackReady): { start: number; end: number } {
  const last = track.points[track.points.length - 1]
  return {
    start: track.startFrame ?? 0,
    end: track.endFrame ?? (last ? last.t : 0),
  }
}

/** isAliveAt indique si la vie de la track couvre la frame (sinon : ne rien dessiner). */
export function isAliveAt(track: ReplayTrackReady, frame: number): boolean {
  const w = trackWindow(track)
  return frame >= w.start && frame <= w.end
}

/**
 * HeldReading — une mesure du film et SON ÂGE, en frames.
 *
 * POURQUOI L'ÂGE VOYAGE AVEC LA VALEUR. Le flux est différentiel : le film ne retransmet une
 * grandeur que lorsqu'elle CHANGE. Ce qui est à l'écran entre deux transmissions est donc la
 * DERNIÈRE lecture connue, pas l'état de l'instant. Afficher l'une pour l'autre sans le dire
 * a produit un défaut réel, observé à 1:06 sur un joueur dont l'état affiché datait de 9,7 s.
 * La mesure qui a fondé la correction dit que ce n'est pas un cas rare : sur les 21 899 fiches
 * d'un match, l'âge médian de la lecture est de 8,4 s et 7,1 % seulement ont moins d'une
 * seconde. Une mesure ancienne doit donc PÂLIR, jamais disparaître ni se faire passer pour
 * fraîche.
 */
export interface HeldReading {
  value: number
  /** Âge de la lecture, en frames. 0 = mesurée à cette image même. */
  age: number
}

/**
 * heldReading rend la dernière valeur transmise au plus tard à `frame`, avec son âge, ou null
 * si aucune n'existe dans la fenêtre `maxAge`.
 *
 * `pick` doit rendre `undefined` pour « non transmis ». ATTENTION : `0` est une VALEUR — un
 * bouclier nul est l'information la plus utile du champ. Tester la véracité au lieu de
 * `undefined` effacerait précisément le cas qui compte.
 */
export function heldReading(
  points: ReplayPoint[],
  frame: number,
  pick: (p: ReplayPoint) => number | undefined,
  maxAge: number,
): HeldReading | null {
  let i = lastIndexAt(points, frame)
  while (i >= 0) {
    const p = points[i]
    const age = frame - p.t
    if (age > maxAge) return null
    const v = pick(p)
    if (v !== undefined) return { value: v, age }
    i--
  }
  return null
}

/**
 * lastIndexAt rend l'index du dernier point d'horodatage <= t (-1 si aucun), par dichotomie.
 *
 * SIGNATURE ÉLARGIE LE 2026-09-03 (schéma 31) : elle ne lit QUE `t`, et la série de visée d'un
 * occupant de véhicule (`ReplayVehicleAim`, sans `x`/`y`) a exactement le même besoin. L'élargir
 * évite une seconde dichotomie copiée dans `vehiclesLayer.ts` (règle « ≤ 2 copies ») ; un
 * `ReplayPoint[]` reste assignable tel quel.
 */
export function lastIndexAt(points: readonly { t: number }[], t: number): number {
  if (points.length === 0 || t < points[0].t) return -1
  let lo = 0
  let hi = points.length - 1
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1
    if (points[mid].t <= t) lo = mid
    else hi = mid - 1
  }
  return lo
}

/**
 * freshness convertit un âge en facteur d'opacité dans [1 - fade, 1] : franc quand la mesure
 * vient d'arriver, atténué quand elle date. C'est la même graduation partout dans le rejeu —
 * cône de visée, bouclier, inventaire — pour qu'« ancien » se lise toujours de la même façon.
 *
 * L'âge peut être NÉGATIF (lecture d'une image-clé à venir, cf. loadoutAt) : une lecture
 * éloignée dans le temps est une lecture éloignée, quel que soit le sens — l'estompage porte
 * sur la valeur absolue.
 */
export function freshness(age: number, hold: number, fade: number): number {
  if (hold <= 0) return 1
  return 1 - fade * Math.min(1, Math.abs(age) / hold)
}

/** altitudeRatio normalise un Z dans [0,1] sur l'amplitude verticale connue (0,5 si plate). */
export function altitudeRatio(z: number, minZ: number, maxZ: number): number {
  const span = maxZ - minZ
  if (!(span > 1e-6)) return 0.5
  const r = (z - minZ) / span
  return r < 0 ? 0 : r > 1 ? 1 : r
}

/** floorOf renvoie l'index de tranche d'altitude (0 = bas) pour un Z donné. */
export function floorOf(z: number, minZ: number, maxZ: number, bands = FLOOR_BANDS): number {
  const idx = Math.floor(altitudeRatio(z, minZ, maxZ) * bands)
  return idx >= bands ? bands - 1 : idx
}

/**
 * footprint renvoie les 4 coins MONDE de l'emprise d'un prop Forge (rectangle centré sur
 * (x,y), de taille (dx,dy), tourné de `yaw` degrés autour de la verticale). Renvoie une
 * liste vide si l'objet n'a pas d'emprise : le rendu tombe alors sur un simple point.
 */
export function footprint(o: ReplayMapObject): XY[] {
  const dx = o.dx ?? 0
  const dy = o.dy ?? 0
  if (dx <= 0 || dy <= 0) return []
  const rad = ((o.yaw ?? 0) * Math.PI) / 180
  const cos = Math.cos(rad)
  const sin = Math.sin(rad)
  const hx = dx / 2
  const hy = dy / 2
  return [
    [-hx, -hy],
    [hx, -hy],
    [hx, hy],
    [-hx, hy],
  ].map(([ux, uy]) => ({
    x: o.x + ux * cos - uy * sin,
    y: o.y + ux * sin + uy * cos,
  }))
}

/**
 * canvasToWorld — L'INVERSE EXACT de `worldToCanvas`.
 *
 * Il existe pour UNE raison : savoir quel point du monde se trouve sous le pointeur, afin que la
 * molette grossisse VERS le curseur. Sans lui, la molette ne pourrait que grossir vers le centre
 * de la fenêtre — c'est-à-dire déplacer sous la souris ce qu'on visait avec elle.
 *
 * Il reprend la formule de `worldToCanvas` à l'envers, terme pour terme, et le test d'aller-
 * retour est ce qui garantit qu'ils ne divergeront pas : deux projections écrites séparément
 * finissent toujours par se contredire d'un demi-pixel, et un demi-pixel de dérive à chaque cran
 * de molette devient un décalage franc en cinq crans.
 */
export function canvasToWorld(
  c: XY,
  bounds: ReplayBounds,
  width: number,
  height: number,
  pad: number,
): XY {
  const bw = Math.max(bounds.maxX - bounds.minX, 1e-6)
  const bh = Math.max(bounds.maxY - bounds.minY, 1e-6)
  const scale = Math.min((width - 2 * pad) / bw, (height - 2 * pad) / bh)
  if (!(scale > 0)) return { x: bounds.minX, y: bounds.maxY }
  const offsetX = (width - bw * scale) / 2
  const offsetY = (height - bh * scale) / 2
  return {
    x: bounds.minX + (c.x - offsetX) / scale,
    y: bounds.maxY - (c.y - offsetY) / scale,
  }
}

/**
 * zoomTowards — le centre qui laisse un point du monde IMMOBILE à l'écran quand le zoom change.
 *
 * La formule tient en une ligne, et elle se démontre : un point `p` est à la même position
 * RELATIVE dans la fenêtre avant et après si son écart au centre est divisé par le même facteur
 * que la fenêtre elle-même. D'où `c' = p + (c - p) x (zoomAvant / zoomApres)`.
 *
 * C'est ce qui fait qu'une molette « attrape » l'endroit qu'on vise au lieu de le chasser.
 */
export function zoomTowards(
  center: XY,
  point: XY,
  fromZoom: number,
  toZoom: number,
): XY {
  const k = Math.max(fromZoom, 1) / Math.max(toZoom, 1)
  return { x: point.x + (center.x - point.x) * k, y: point.y + (center.y - point.y) * k }
}

/**
 * layerOffset — OÙ POSER UN CALQUE DÉJÀ CUIT quand le cadrage a bougé depuis sa cuisson.
 *
 * # POURQUOI IL EXISTE
 *
 * Pendant un glisser, le cadrage change à chaque mouvement de pointeur. Recuire les calques
 * statiques à cette cadence est hors de question — le sol reconstruit fait ~45 000 cellules.
 * Mais un glisser est une TRANSLATION PURE : la même image, posée ailleurs. Il suffit donc de
 * recopier le calque cuit avec un décalage, et c'est EXACT — pas une approximation qu'on
 * corrigerait après coup.
 *
 * # COMMENT
 *
 * Le pixel (0,0) du calque cuit désigne un point du monde, celui que SA projection y plaçait.
 * On demande où ce même point tombe dans la projection COURANTE : c'est le décalage. Les deux
 * projections partagent leur échelle tant que le zoom n'a pas changé (mêmes dimensions de
 * fenêtre), donc le résultat est une translation et rien d'autre.
 *
 * Au changement de ZOOM, l'échelle diffère et un décalage ne suffirait plus : c'est pourquoi
 * l'appelant ne gèle la cuisson que pendant un glisser, jamais pendant un zoom.
 */
export function layerOffset(
  cooked: { bounds: ReplayBounds; width: number; height: number; pad: number } | null,
  view: { bounds: ReplayBounds; width: number; height: number; pad: number },
): XY {
  if (!cooked) return { x: 0, y: 0 }
  const p = canvasToWorld({ x: 0, y: 0 }, cooked.bounds, cooked.width, cooked.height, cooked.pad)
  return worldToCanvas(p, view.bounds, view.width, view.height, view.pad)
}

/**
 * frameBounds — LA SCÈNE ÉLARGIE JUSQU'À LA FORME DE LA TOILE.
 *
 * # LE DÉFAUT QU'IL CORRIGE (retour utilisateur du 2026-09-03)
 *
 * « Quand je zoome c'est croppé alors que le bloc du replay est assez grand. »
 *
 * La toile épousait le ratio de la SCÈNE. Quand la hauteur est bornée par l'écran — le cas
 * courant — cette toile est alors plus étroite que le bloc, et il reste des marges vides à
 * gauche et à droite. En zoomant, l'image grossit dans cette toile étroite et se coupe à ses
 * bords, pendant que la place disponible juste à côté ne sert à rien.
 *
 * # LA CORRECTION
 *
 * La toile prend TOUTE la largeur du bloc, et c'est la fenêtre visible qui adopte la forme de la
 * toile — élargie sur l'axe non limitant jusqu'à contenir la scène. Les bandes vides d'hier
 * deviennent de l'espace monde : à grossissement 1 le rendu est le même, mais dès qu'on zoome,
 * la fenêtre rétrécit depuis ce cadre-là et remplit la toile entière.
 *
 * # POURQUOI LE CADRE, ET PAS LA SCÈNE, EST LA RÉFÉRENCE DU ZOOM
 *
 * Tout ce qui borne le cadrage — `clampCenter`, `visibleBounds` — doit travailler sur CE
 * rectangle. Borner sur la scène laisserait le déplacement s'arrêter avant les bords de ce qu'on
 * voit, et le zoom repartirait d'une forme qui n'est pas celle de la toile : la fenêtre
 * redeviendrait plus étroite qu'elle, et le recadrage réapparaîtrait au premier cran.
 */
export function frameBounds(
  scene: ReplayBounds,
  width: number,
  height: number,
  pad: number,
): ReplayBounds {
  const bw = Math.max(scene.maxX - scene.minX, 1e-6)
  const bh = Math.max(scene.maxY - scene.minY, 1e-6)
  const cw = Math.max(width - 2 * pad, 1)
  const ch = Math.max(height - 2 * pad, 1)
  // Les mètres par pixel qu'impose l'axe LIMITANT : c'est lui qui décide de l'échelle, et
  // l'autre axe reçoit le surplus en espace monde plutôt qu'en bande vide.
  const mpp = Math.max(bw / cw, bh / ch)
  const halfW = (cw * mpp) / 2
  const halfH = (ch * mpp) / 2
  const cx = (scene.minX + scene.maxX) / 2
  const cy = (scene.minY + scene.maxY) / 2
  return {
    minX: cx - halfW,
    maxX: cx + halfW,
    minY: cy - halfH,
    maxY: cy + halfH,
    minZ: scene.minZ,
    maxZ: scene.maxZ,
  }
}
