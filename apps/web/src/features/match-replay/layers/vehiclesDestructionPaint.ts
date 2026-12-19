/**
 * vehiclesDestructionPaint.ts — LA DESTRUCTION D'UN VÉHICULE : l'explosion posée sur la position du véhicule à
 * `destroyedFrame`. Extraite de `vehiclesPaint.ts` (seuil de taille, CLAUDE.md n°5) ; `drawVehiclesLayer` l'appelle.
 */
import type { ReplayVehicleTrackReady } from '../../../lib/replay/replayNormalize'
import { vehicleCeilPx, vehicleUnknownHalfPx } from '@/lib/replay/screenSizes'

import type { XY } from '../../../lib/replay/replayLogic'
import { drawExplosion, EXPLOSION_MS } from './explosionFx'
import { project, viewScale, type PlacementView } from './placementShapes'
import {
  vehicleExplosionKindOf,
  vehicleScreenLengthPx,
  vehicleSpriteFamily,
} from '../model/vehiclesLayer'
import type { VehicleStyle, VehicleTime } from './vehiclesPaintTypes'

/**
 * vehicleExplosionSeed — germe stable, dérivé du SLOT et de la frame de destruction : deux
 * véhicules détruits à la même image tirent des particules différentes, et un retour en arrière
 * rejoue TOUJOURS la même explosion (même contrat que `explosionFx`/`GrenadeRestFx.seed`).
 */
function vehicleExplosionSeed(track: ReplayVehicleTrackReady, destroyedFrame: number): number {
  return (track.slot * 2654435761 + destroyedFrame * 97) % 100003
}

/**
 * vehicleExplosionEdgePx — LA MÊME primitive de taille que le sprite (`sizeOf` +
 * `vehicleScreenLengthPx`), pour l'explosion : jamais un second calcul de gabarit. Le repli
 * (chassis non résolu, ou vignette/manifeste pas encore chargés) vaut
 * `vehicleUnknownHalfPx` — le glyphe d'ignorance lui-même — pour que l'explosion d'un châssis
 * inconnu ait la même ampleur que son losange, pas une taille inventée.
 */
function vehicleExplosionEdgePx(
  track: ReplayVehicleTrackReady,
  style: Pick<VehicleStyle, 'sizeOf'>,
  k: number,
  scalePxPerM: number,
  ceilPx: number,
): number {
  const dessin = vehicleSpriteFamily(track)
  const size = dessin ? style.sizeOf(dessin) : null
  if (!size) return vehicleUnknownHalfPx(scalePxPerM) * k
  return (vehicleScreenLengthPx(size.naturalHeightPx, size.mmPerPx, scalePxPerM, ceilPx) / 2) * k
}

/**
 * drawVehicleDestructionFx — LA DESTRUCTION D'UN VÉHICULE, demande utilisateur mot pour mot :
 * « il faut aussi la destruction et un effet UI », « explosion plasma et explosion "normale"
 * pour les véhicules humains ».
 *
 * ZÉRO SECOND MOTEUR : c'est `explosionFx.drawExplosion` (déjà éprouvé sur les grenades)
 * RÉUTILISÉ TEL QUEL. Deux réglages seulement sont posés ici : L'ENCRE — plasma ROUGE des Bannis
 * (tous les châssis de `VEHICLE_PLASMA_FAMILIES`, Ghost compris : décision de l'utilisateur,
 * contrôles v8, 2026-10-21, « en rouge, pas en bleu ») vs feu UNSC, `vehicleExplosionKindOf`
 * (vehiclesLayer.ts), sur les MÊMES tokens de thème que les armes Bannis à énergie
 * (`--replay-fx-plasma-hot`, teinte de leurs tirs) et que le feu UNSC (`--replay-fx-blast`,
 * cf. fxInk.ts) puisque c'est la même NATURE de déflagration — et L'ÉCHELLE (`vehicleExplosionEdgePx`, la primitive de taille du
 * sprite, jamais un second calcul).
 *
 * ANCRÉE SUR LA POSITION DU VÉHICULE À `destroyedFrame`, JAMAIS SUR SA POSITION COURANTE : le
 * véhicule a cessé d'exister à cet instant précis, l'effet ne doit pas dériver si le document
 * portait encore des échantillons après coup (la position courante tiendrait sinon la dernière
 * position connue, potentiellement plus tardive ; l'appelant la lit à `destroyed.frame`).
 *
 * SILENCIEUSE TANT QUE LE CONTRAT N'EXISTE PAS : `drawVehiclesLayer` ne l'appelle QUE quand
 * `vehicleDestructionFrame` a répondu un entier — aujourd'hui (tout artefact publie encore
 * `end: "unknown"`), cette fonction n'est JAMAIS invoquée : zéro dessin, zéro changement visible.
 */
export function drawVehicleDestructionFx(
  ctx: CanvasRenderingContext2D,
  track: ReplayVehicleTrackReady,
  destroyed: { frame: number; world: XY | null },
  time: VehicleTime,
  view: PlacementView,
  style: Pick<VehicleStyle, 'sizeOf' | 'explosionInk' | 'reducedMotion'>,
): void {
  const ageMs = (time.frame - destroyed.frame) * time.frameMs
  if (ageMs < 0 || ageMs > EXPLOSION_MS) return
  if (!destroyed.world) return
  const c = project(destroyed.world, view)
  // RATIO SANS DENSITÉ : `vehicleExplosionEdgePx` porte déjà `time.k` (comme la variable
  // homonyme de `drawVehiclesLayer`) ; le diviser par SA propre valeur de repli (constante, sans
  // `k`) l'ANNULE et ne laisse que le facteur de taille relative — que `drawExplosion` reçoit
  // ensuite comme SON `k`, il multiplie déjà tout par ce facteur (cf. explosionFx.ts).
  const echelle = viewScale(view)
  const ceilPx = vehicleCeilPx(Math.min(view.width, view.height))
  const k = vehicleExplosionEdgePx(track, style, time.k, echelle, ceilPx) / vehicleUnknownHalfPx(echelle)
  const kind = vehicleExplosionKindOf(track.family)
  const fire =
    (kind === 'plasma' ? style.explosionInk.tint.plasma_hot : style.explosionInk.tint.blast) ||
    style.explosionInk.tint.neutral
  drawExplosion(
    ctx,
    { x: c.x, y: c.y, ageMs, seed: vehicleExplosionSeed(track, destroyed.frame), k, reduced: style.reducedMotion },
    { fire, core: style.explosionInk.core, smoke: '' },
  )
}
