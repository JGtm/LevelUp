/**
 * vehiclesPaint.ts — COMMENT un véhicule se peint : son cône de conducteur, son sprite orienté,
 * son losange de repli et les noms empilés de ses occupants.
 *
 * POURQUOI CE FICHIER EXISTE (2026-09-02). `vehiclesLayer.ts` décide CE QU'IL FAUT peindre — la
 * famille est-elle du décor, où est le véhicule à cette image, quel est son cap, qui est à bord,
 * quelle taille lui donner. Ce fichier-ci décide COMMENT : quelles primitives, dans quel ordre,
 * avec quelles encres. Le calque a franchi le seuil de taille du dépôt (CLAUDE.md n°5) en
 * gagnant le CÔNE DE VISÉE DU CONDUCTEUR, et la règle est d'EXTRAIRE plutôt que d'exempter. La
 * couture suit la frontière naturelle (règles pures d'un côté, canvas de l'autre), exactement
 * comme `zoneStatesLayer.ts` / `zoneStatesPaint.ts`.
 *
 * AUCUNE RÈGLE NE DOIT ENTRER ICI : toute décision (visibilité, position, cap, taille, occupants,
 * refus du décor) vient de `vehiclesLayer.ts` et y reste testable sans canvas.
 */
import type { ReplayVehicleRide } from '@/lib/api/types'

import { drawOffscreenChevron } from './offscreenChevron'
import { namedOccupant, queueOccupantOffscreenLabel, queueOccupantName, queueVehicleLabel } from './occupantTitles'
import { project, viewScale, type PlacementView } from './placementShapes'
import { aimLengthScale, drawAimSector } from './replayAimCone'
import { drawRotatedSprite } from './replayDraw'
import { writingsOf } from './writingBoard'
import type { XY } from '../../../lib/replay/replayLogic'
import type { ReplayVehicleTrackReady } from '../../../lib/replay/replayNormalize'
import { edgeMarkFor, OFFSCREEN_MARGIN_PX, type EdgeMark } from '../model/edgeClamp'
import { vehicleChassisHeadingAt, vehicleOccupantAimAt } from '../model/vehiclesAim'
import { turnsOfView } from '../model/replayView'
import {
  vehicleActiveRides,
  vehicleDestructionFrame,
  vehicleIsHidden,
  vehicleIsMapElement,
  vehicleMapElementGlyph,
  vehiclePaintColor,
  vehiclePositionAt,
  vehicleRideColor,
  vehicleScreenAngle,
  vehicleScreenLengthPx,
  vehicleSpriteFamily,
  vehicleSpriteScale,
  vehicleVisibleAt,
} from '../model/vehiclesLayer'
import {
  vehicleCeilPx,
  vehicleEdgeFallbackPx,
  vehicleTurretHalfPx,
  vehicleUnknownHalfPx,
} from '@/lib/replay/screenSizes'
import { drawVehicleDestructionFx } from './vehiclesDestructionPaint'
import type { VehicleStyle, VehicleTime } from './vehiclesPaintTypes'
import { traceDiamond } from './weaponPadsLayer'

export type { PlacementView as VehicleView } from './placementShapes'

/** Les types du calque vivent dans `vehiclesPaintTypes.ts` ; ils restent importables d'ici. */
export type { VehicleSpriteSize, VehicleStyle, VehicleTime } from './vehiclesPaintTypes'

/**
 * drawUnknownVehicleMarker — LE CHÂSSIS NON RÉSOLU : un petit losange neutre, JAMAIS le sprite
 * d'un véhicule voisin (décision de cadrage). Même vocabulaire que les socles (`weaponPadsLayer
 * .traceDiamond`, réutilisée) : un losange dit « objet de la carte, pas un joueur ».
 */
function drawUnknownVehicleMarker(
  ctx: CanvasRenderingContext2D, c: XY, color: string, k: number, halfPx: number,
): void {
  ctx.globalAlpha = 1
  ctx.fillStyle = color
  traceDiamond(ctx, c, halfPx * k)
  ctx.fill()
}

/**
 * drawMapElementTurret — LE PICTOGRAMME DE LA TOURELLE AUTOMATIQUE (lot 1.9.9, décision
 * utilisateur du 2026-09-14 : « ce sont des éléments de la map »).
 *
 * POURQUOI UN TRACÉ CANVAS ET PAS UN SVG. Le rejeu est un canvas : aucun SVG ne le traverse, et
 * tous ses glyphes sont des chemins (`traceDiamond`, `drawAimSector`, `placementShapes`). Un SVG
 * rasterisé pour l'occasion serait un second mécanisme d'icône dans un calque qui n'en a qu'un.
 *
 * CE QUE LA FORME DIT, et c'est le but : une EMBASE (disque) surmontée d'un CANON (barre) et
 * cerclée d'un anneau de portée. Elle ne ressemble à aucun autre glyphe du rejeu — ni au losange
 * neutre d'un châssis non résolu, ni au sprite d'un véhicule, ni au pion d'un joueur. Le canon
 * pointe NEZ EN HAUT par défaut (`VEHICLE_DEFAULT_HEADING_DEG`, qui donne un angle écran nul) :
 * ces objets sont immobiles et le film ne publie aucun cap pour eux.
 *
 * L'ENCRE VIENT DE L'APPELANT (token sémantique résolu par `ReplayCanvas`) : ce fichier ne
 * connaît aucune couleur, même règle que tout le calque.
 */
function drawMapElementTurret(
  ctx: CanvasRenderingContext2D, c: XY, color: string, k: number, angle: number, halfPx: number,
): void {
  const half = halfPx * k
  ctx.save()
  ctx.translate(c.x, c.y)
  ctx.rotate(angle)
  ctx.globalAlpha = 1
  ctx.strokeStyle = color
  ctx.fillStyle = color
  // L'ANNEAU : la zone que la tourelle tient. Tracé d'abord (donc sous le reste), en trait fin.
  ctx.lineWidth = Math.max(1, k)
  ctx.beginPath()
  ctx.arc(0, 0, half, 0, Math.PI * 2)
  ctx.stroke()
  // LE CANON, du centre vers le haut, débordant légèrement de l'anneau — c'est lui qui donne au
  // glyphe sa direction et le distingue d'un simple rond.
  ctx.lineWidth = Math.max(1.5, k * 1.5)
  ctx.beginPath()
  ctx.moveTo(0, 0)
  ctx.lineTo(0, -half * 1.35)
  ctx.stroke()
  // L'EMBASE : un disque plein au centre, la masse de l'objet.
  ctx.beginPath()
  ctx.arc(0, 0, half * 0.45, 0, Math.PI * 2)
  ctx.fill()
  ctx.restore()
}

/**
 * drawVehicleOccupantNames — LES NOMS EMPILÉS d'un véhicule (C7) : conducteur en premier, puis
 * passagers par siège croissant (`vehicleActiveRides` a déjà trié). CHAQUE NOM PORTE SA PROPRE
 * couleur d'occupant (comme un pion) — ce sont, en pratique, presque toujours la même équipe,
 * mais rien ici ne force une teinte unique. Un occupant dont l'identité n'est pas résolue
 * (`nameOfSlot` rend `null`) SAUTE SA LIGNE plutôt que de laisser un blanc.
 */
function drawVehicleOccupantNames(
  ctx: CanvasRenderingContext2D,
  rides: readonly ReplayVehicleRide[],
  frame: number,
  c: XY,
  baseEdgePx: number,
  style: Pick<VehicleStyle,
    'nameOfSlot' | 'nameOfXuid' | 'colorOfSlot' | 'colorOfXuid' | 'labelStroke' | 'neutralInk' | 'antagonists'>,
  k: number,
): void {
  let line = 0
  for (const ride of rides) {
    const name = occupantName(ride, frame, style)
    if (!name) continue
    // JAMAIS `labelStroke` EN REPLI (correction du 2026-09-02) : le nom est CERNÉ des
    // lettres avec cette même encre — un nom rempli à la couleur de son propre contour est un
    // pâté illisible, c'est-à-dire un nom perdu. L'encre du « aucun camp connu » est faite pour
    // ça, et c'est déjà celle du véhicule sans occupant résolu.
    const color = vehicleRideColor(ride, frame, style) ?? style.neutralInk
    queueOccupantName(ctx, c, baseEdgePx, { ...ride, name, line }, { color, k, labelStroke: style.labelStroke, frame, antagonists: style.antagonists })
    line++
  }
}

/**
 * occupantName — QUI EST À BORD, dans l'ordre des sources : le XUID que le DOCUMENT porte sur
 * l'épisode d'abord, le pont slot->joueur ensuite (cf. `VehicleStyle.nameOfXuid`).
 */
function occupantName(
  ride: ReplayVehicleRide,
  frame: number,
  style: Pick<VehicleStyle, 'nameOfSlot' | 'nameOfXuid'>,
): string | null {
  const byXuid = ride.xuid ? style.nameOfXuid(ride.xuid) : null
  return byXuid ?? style.nameOfSlot(ride.slot, frame)
}

/**
 * drawVehicleOffscreenSignal — LA FLÈCHE D'OCCUPANT HORS CADRE (plan escouade hors cadre, lot
 * 4.4, 2026-09-10).
 *
 * MÊME GABARIT, MÊME GÉOMÉTRIE que le joueur à pied hors cadre (`replayMarkers.
 * drawLivingTrack`) : `mark` est calculé UNE FOIS par l'appelant (`edgeMarkFor`, partagé avec
 * le repositionnement du glyphe du véhicule) et sert ici tel quel — jamais une seconde règle
 * de bornage.
 *
 * UNE SEULE FLÈCHE PAR VÉHICULE, PAS UNE PAR OCCUPANT (décision du lot) : tous les occupants
 * d'un même véhicule partagent EXACTEMENT le même point hors cadre — en tracer une par siège y
 * empilerait des flèches identiques, illisibles. `vehicleOffscreenText` compose l'unique
 * étiquette.
 *
 * L'ÉTIQUETTE REMPLACE LES NOMS EMPILÉS (`drawVehicleOccupantNames`), elle ne s'y AJOUTE PAS
 * (cf. l'appelant) : les deux répondent à « qui est à bord », et la version hors cadre porte en
 * plus la distance, que les noms empilés ne portent jamais.
 */
function drawVehicleOffscreenSignal(
  ctx: CanvasRenderingContext2D,
  rides: readonly ReplayVehicleRide[],
  time: VehicleTime,
  style: Pick<
    VehicleStyle,
    'nameOfSlot' | 'nameOfXuid' | 'labelStroke' | 'showNames' | 'offscreenLabelOf' | 'offscreenGroupLabelOf' | 'antagonists'
  >,
  mark: EdgeMark,
  color: string,
): void {
  drawOffscreenChevron(ctx, mark.at, mark.angle, time.k, color)
  if (!style.showNames) return
  const text = vehicleOffscreenText(rides, time.frame, style, mark.distanceM)
  if (text) {
    const owner = namedOccupant(rides, (r) => occupantName(r, time.frame, style))
    queueOccupantOffscreenLabel(ctx, mark, text, owner, { color, k: time.k, labelStroke: style.labelStroke, frame: time.frame, antagonists: style.antagonists })
  }
}

/**
 * vehicleOffscreenText — QUI EST À BORD, en UN SEUL texte (décision du lot : une flèche par
 * véhicule, jamais une par occupant, cf. `drawVehicleOffscreenSignal`).
 *
 * UN SEUL OCCUPANT : son nom, ou RIEN (même règle que la croix de mort hors cadre, D6 du plan
 * escouade — un occupant non nommé ne reçoit pas d'étiquette, seulement la flèche d'équipe).
 *
 * PLUSIEURS OCCUPANTS : le nom du CONDUCTEUR (siège 0) s'il est résolu ; À DÉFAUT, un COMPTE
 * (« N joueurs »), JAMAIS une recherche du premier passager nommé — la règle reste lisible d'un
 * coup d'œil, sur le même principe que `vehicleColorAt` (le conducteur d'abord, un repli
 * générique ensuite, jamais un balayage qui pourrait nommer un passager au hasard des données).
 */
function vehicleOffscreenText(
  rides: readonly ReplayVehicleRide[],
  frame: number,
  style: Pick<VehicleStyle, 'nameOfSlot' | 'nameOfXuid' | 'offscreenLabelOf' | 'offscreenGroupLabelOf'>,
  meters: number,
): string | null {
  if (rides.length === 1) {
    const name = occupantName(rides[0], frame, style)
    return name ? style.offscreenLabelOf(name, meters) : null
  }
  const driver = rides.find((r) => r.seat === 0) ?? null
  const driverName = driver ? occupantName(driver, frame, style) : null
  if (driverName) return style.offscreenLabelOf(driverName, meters)
  return style.offscreenGroupLabelOf(rides.length, meters)
}

/**
 * drawVehicleAimCones — UN CÔNE DE VISÉE PAR OCCUPANT, posé sur le véhicule.
 *
 * POURQUOI IL EXISTE (retour utilisateur du 2026-09-02, après visionnage réel). Un joueur
 * EMBARQUÉ ne réplique plus la position de son bipède : son pion — donc son cône — a disparu de
 * la carte (décision « PION EMBARQUÉ » du plan), et il ne restait AUCUN indice de direction sur
 * un véhicule pourtant conduit. La première version comblait ce trou avec le CAP DU VÉHICULE, et
 * pour le seul conducteur : « à l'arrêt on assume qu'il regarde devant lui ; en mouvement, la
 * direction du déplacement ».
 *
 * CE QUI A CHANGÉ AU SCHÉMA 31, ET C'EST TOUT L'OBJET DU LOT. Le film porte la visée RÉELLE de
 * CHAQUE occupant — conducteur, artilleur et passager, chacun sur son propre slot bipède — en
 * continu pendant tout l'épisode ; elle était invisible parce que le décodeur exigeait une
 * position dans le même record (lot V11). Le document la publie (`ReplayVehicleRide.aim`), et
 * `vehicleOccupantAimAt` la préfère au cap du châssis, dont elle s'écarte de 15,7 à 21,8 deg en
 * médiane (q3 39,6-52,9 deg). CHAQUE occupant actif obtient donc SON cône, à SA couleur.
 *
 * LE CAP DU CHÂSSIS RESTE LE REPLI, occupant par occupant, quand la série n'a pas de lecture en
 * vigueur à cette image — un artefact antérieur au schéma 39 rend donc exactement le rendu
 * d'avant pour son conducteur, et rien de plus pour les autres sièges (ils n'ont pas de série).
 *
 * MÊME GÉOMÉTRIE ET MÊMES OPACITÉS QUE LE CÔNE DES PIONS : c'est le module `replayAimCone` qui
 * trace (`drawAimSector`), pas une copie locale, et l'ÉLÉVATION passe par le même barème de
 * longueur (`aimLengthScale`). Une seule différence subsiste, voulue : pas de FRAÎCHEUR — la
 * série d'un occupant est dense (5 à 46 lectures/s pour 10 frames/s) et son maintien est court
 * (`VEHICLE_AIM_HOLD_MS`), il n'y a pas de visée « vieille » à faire pâlir.
 */
function drawVehicleAimCones(
  ctx: CanvasRenderingContext2D,
  track: ReplayVehicleTrackReady,
  rides: readonly ReplayVehicleRide[],
  time: VehicleTime,
  style: Pick<VehicleStyle, 'showAim' | 'colorOfSlot' | 'colorOfXuid'>,
  c: XY,
): void {
  if (!style.showAim) return
  for (const ride of rides) {
    // L'ENCRE EST CELLE DU PION DU MÊME JOUEUR, sans repli : un cône neutre dirait « quelqu'un
    // regarde par là » sans dire qui — le calque des pions applique la même règle (une vie sans
    // couleur ne se dessine pas). Un occupant non résolu ne reçoit donc aucun cône.
    const color = vehicleRideColor(ride, time.frame, style)
    if (!color) continue
    const aim = vehicleOccupantAimAt(track, ride, time.frame, time.durationFrameMs ?? time.frameMs, time.turns ?? 0)
    drawAimSector(ctx, c, aim.ang, time.k, color, { lengthScale: aimLengthScale(aim.pitchDeg) })
  }
}

/**
 * drawVehiclesLayer trace TOUS les véhicules VISIBLES à l'image courante, et LA DESTRUCTION de
 * ceux dont elle est établie (cf. `drawVehicleDestructionFx`) — CETTE DERNIÈRE INDÉPENDAMMENT DE
 * LA VISIBILITÉ COURANTE : elle continue de jouer après que le sprite a cessé (`tEnd` fait
 * autorité sur `vehicleVisibleAt`, cf. vehiclesLayer.ts), sur SA PROPRE fenêtre de temps.
 *
 * ORDRE PEINTRE : l'explosion se pose APRÈS le sprite (donc AU-DESSUS) — c'est sa fin. Elle est
 * dessinée en dernier dans la boucle plutôt qu'avant le corps de la vie pour cette seule raison :
 * à la frame exacte de la destruction, le sprite est encore dans sa fenêtre de visibilité
 * (`tEnd` inclus), et doit rester SOUS le tout premier instant de l'explosion.
 *
 * ORDRE DU DOCUMENT ENTRE VÉHICULES, comme les armes au sol : aucun arbitrage de recouvrement
 * n'est fait ici.
 */
export function drawVehiclesLayer(
  ctx: CanvasRenderingContext2D,
  tracks: readonly ReplayVehicleTrackReady[],
  view: PlacementView,
  frameTime: VehicleTime,
  style: VehicleStyle,
): void {
  if (tracks.length === 0 || view.width === 0) return
  // LA ROTATION DE LA CARTE SE LIT SUR LE CADRAGE, une fois, et voyage avec l'instant.
  const turns = turnsOfView(view)
  const time: VehicleTime = turns === 0 ? frameTime : { ...frameTime, turns }
  // L'ÉCHELLE DU CADRAGE, LUE UNE FOIS PAR IMAGE : c'est elle qui donne aux véhicules leur
  // taille RÉELLE quand elle le permet (cf. `lib/replay/screenSizes.ts`). Elle ne dépend que de la
  // vue, jamais du véhicule — la relire par véhicule serait un doublon de travail.
  const echelle = viewScale(view)
  // LE PLAFOND DE TAILLE SUIT LA TOILE (contrôles v8) : sur un petit écran, les plus longs
  // véhicules ne dépassent pas 12 % de son côté court ; sur grand écran, rien ne change.
  const ceilPx = vehicleCeilPx(Math.min(view.width, view.height))
  ctx.save()
  for (const track of tracks) {
    // LE DÉCOR NE SE DESSINE PAS (verdict utilisateur 2026-09-02) : ni sprite, ni losange de
    // repli, ni nom, ni explosion — le refus est en tête de boucle pour qu'aucune branche n'y
    // échappe. LE DÉCOR DE CARTE (véhicule posé, jamais simulé) est masqué de même
    // (décision utilisateur du 2026-09-23, Q13) : `vehicleIsHidden` réunit les deux refus.
    if (vehicleIsHidden(track)) continue
    if (vehicleVisibleAt(track, time.frame) && (!style.shown || style.shown.vehicleAt(track, time.frame))) {
      const world = vehiclePositionAt(track, time.frame)
      if (world) {
        // BORNAGE HORS CADRE (plan escouade hors cadre, lot 4.4, 2026-09-10 — découverte du
        // chantier B, §8 : « un pion embarqué n'est pas dessiné ; sans bornage du véhicule, il
        // disparaît sans repère »). LE GLYPHE SUIT LA MÊME RÈGLE QU'UN PORTEUR D'OBJECTIF
        // (`flagCarriesLayer.drawFlagCarries`) : seule sa POSITION est plaquée à la marge, sa
        // forme ne change pas — sprite ou losange, inchangés plus bas. `mark` sert aussi de
        // source à la flèche d'occupant (`drawVehicleOffscreenSignal`) : même géométrie,
        // jamais recalculée deux fois.
        const mark = edgeMarkFor(world, view, OFFSCREEN_MARGIN_PX, time.k)
        const c = mark ? mark.at : project(world, view)
        const nature = track.family ? style.kindOf(track.family) : undefined
        const color = vehiclePaintColor(track, time.frame, nature, style,
          { neutral: style.neutralInk, mapElement: style.mapElementInk })
        // LES OCCUPANTS SONT LUS UNE FOIS pour les deux calques qui les consomment (cônes puis
        // noms) : `vehicleActiveRides` trie, filtre et alloue — l'appeler deux fois par véhicule
        // et par image serait un doublon de travail autant qu'un doublon de source.
        const rides = vehicleActiveRides(track, time.frame).filter(
          (r) => !style.shown || style.shown.occupant(r, time.frame),
        )
        drawVehicleAimCones(ctx, track, rides, time, style, c)
        // ÉDGE PAR DÉFAUT (chassis non résolu, ou vignette pas encore chargée) : le plancher de
        // lisibilité, seule mesure disponible avant qu'une taille réelle ne soit connue. TOUJOURS
        // MULTIPLIÉ PAR `time.k`, comme la branche sprite juste en dessous — un pixel d'écran
        // déclaré ici n'a de sens qu'à la densité du périphérique (même règle que `replayMarkers`).
        let edgePx = vehicleEdgeFallbackPx(echelle) * time.k
        const glyph = track.family
          ? vehicleMapElementGlyph(track.family, style.kindOf(track.family))
          : null
        if (!track.family) {
          const demiLosange = vehicleUnknownHalfPx(echelle)
          drawUnknownVehicleMarker(ctx, c, color, time.k, demiLosange)
          edgePx = demiLosange * time.k
        } else {
          // LA VARIANTE NOMME LE SPRITE quand le document la dit (schéma 69 : Rockethog, Gungoose).
          const dessin = vehicleSpriteFamily(track) ?? track.family
          const size = style.sizeOf(dessin)
          const sprite = size ? style.spriteOf(dessin, color) : null
          if (size && sprite) {
            const angle = vehicleScreenAngle(vehicleChassisHeadingAt(track, time.frame, time.durationFrameMs ?? time.frameMs), time.turns ?? 0)
            const scaleRatio = vehicleSpriteScale(size.naturalHeightPx, size.mmPerPx, echelle, ceilPx)
            ctx.globalAlpha = 1
            drawRotatedSprite(ctx, sprite, c.x, c.y, angle, scaleRatio * time.k)
            edgePx = (vehicleScreenLengthPx(size.naturalHeightPx, size.mmPerPx, echelle, ceilPx) / 2) * time.k
          } else if (glyph === 'turret') {
            // ÉLÉMENT DE CARTE SANS ASSET (lot 1.9.9) : son pictogramme dédié, JAMAIS le losange
            // neutre — la décision utilisateur du 2026-09-14 veut ces objets visibles ET
            // reconnaissables. Le jour où un asset est servi, la branche du sprite ci-dessus
            // l'emporte d'elle-même : seule la table d'assets aura changé.
            const demi = vehicleTurretHalfPx(echelle)
            drawMapElementTurret(ctx, c, color, time.k,
              vehicleScreenAngle(vehicleChassisHeadingAt(track, time.frame, time.durationFrameMs ?? time.frameMs), time.turns ?? 0), demi)
            edgePx = demi * time.k
          }
          // Sinon : image ou manifeste pas encore chargés — rien ne remplace le sprite (même
          // contrat que les vignettes de socle), le nom garde le repli de plancher ci-dessus.
        }
        if (!mark) writingsOf(ctx).markPawn({ slot: null, x: c.x, y: c.y, edge: edgePx }) // zone interdite aux écrits, comme un pion
        // LE JOUEUR EMBARQUÉ HORS CADRE (lot 4.4) REMPLACE LES NOMS EMPILÉS PAR LA FLÈCHE,
        // JAMAIS LES DEUX : les noms empilés ne disent que « qui », la flèche dit « qui, dans
        // quelle direction, à quelle distance » — ajouter les deux au même point serait un
        // doublon d'information, pas un renfort. Un véhicule VIDE (aucun `ride`) hors cadre ne
        // reçoit ni l'un ni l'autre : ce n'est pas « un joueur hors cadre », seul son glyphe
        // (déjà repositionné ci-dessus) le signale.
        if (mark && rides.length > 0) {
          drawVehicleOffscreenSignal(ctx, rides, time, style, mark, color)
        } else if (style.showNames && rides.length > 0) {
          drawVehicleOccupantNames(ctx, rides, time.frame, c, edgePx, style, time.k)
        } else if (style.showNames && glyph !== null && track.family && !vehicleIsMapElement(nature)) {
          // UN POSTE DE TIR JOUABLE VIDE SE NOMME, sur la ligne qu'aucun occupant n'occupe : le
          // pictogramme dit qu'il y a quelque chose, le libellé dit QUOI. UN ÉLÉMENT DE CARTE NON
          // JOUABLE, lui, ne porte jamais de libellé. Le texte vient du DOCUMENT
          // (`vehicleLabels[famille].en`/`.fr`), jamais d'un littéral de ce calque.
          const nom = style.labelOfFamily(track.family)
          if (nom) {
            queueVehicleLabel(ctx, c, edgePx, { text: nom, key: `vl${track.slot}`, color: style.neutralInk, k: time.k, labelStroke: style.labelStroke })
          }
        }
      }
    }
    // LA DESTRUCTION (schéma 39, EN AVANCE DE PHASE) : `null` tant que le document ne publie que
    // `end: "unknown"` — aujourd'hui, systématiquement. Voir l'en-tête de fonction pour l'ordre
    // peintre et l'indépendance vis-à-vis de la visibilité ci-dessus.
    const destroyedFrame = vehicleDestructionFrame(track)
    if (destroyedFrame !== null && (!style.shown || style.shown.vehicleDestruction(track, destroyedFrame))) {
      drawVehicleDestructionFx(ctx, track, { frame: destroyedFrame, world: vehiclePositionAt(track, destroyedFrame) }, time, view, style)
    }
  }
  ctx.globalAlpha = 1
  ctx.restore()
}
