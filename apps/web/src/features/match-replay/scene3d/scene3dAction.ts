/**
 * scene3dAction.ts — CE QUE LA PAGE A DÉJÀ CALCULÉ POUR LA 2D ET QUE LA 3D NE RECALCULE PAS : tirs, éliminations
 * alignées sur le fil, objectifs, encres du thème, bascules de calques, résolveurs d'identité (`PageAction3dInputs`).
 *
 * DEUX ÉTAPES, parce que l'action naît avant le document de la scène :
 *  - `pageAction3dOf`, appelée par le canevas avec ses propres valeurs : la scène lit exactement les listes que la
 *    2D peint, jamais une seconde dérivation. Les bascules de calques valent pour les deux vues (masquer les tirs
 *    les masque partout). Elle ajoute aux encres de la 2D celle que seule la 3D lit (`body.overshield`) ;
 *  - `sceneActionOf`, appelée avec le document brut de la scène : elle date chaque tir à l'image fractionnaire
 *    (`time`), que seul ce document sait (`shots[].o`, que le document de la 2D ne publie pas), et donne à la
 *    source d'un tir de véhicule les noms de la scène.
 * Le résultat ne change que si une entrée change (l'encre du surbouclier se lit sur la palette courante).
 */
import type { Action3dShow, PageAction3dInputs, ReplayInks as SceneInks, ServedReplayDocument } from '@jgtm/infinite-theater-3d-scene'

import { resolveToken } from '@/lib/accessibility/resolveToken'
import { hexToLinearRgb } from '@/lib/accessibility/colorDistance'
import { shiftLightness } from '@/lib/accessibility/scales'
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'

import type { ObjectiveElementReady } from '../layers/objectivesLayer'
import type { ReplayInks } from '../layers/useReplayInks'
import type { ShotFxEntry, VehicleShotSource } from '../model/shotFx'
import type { VehicleWeaponMountEntry } from '../model/vehicleWeaponMounts'

/**
 * L'encre du surbouclier porté par le corps du Spartan en 3D : la même que la couche de surbouclier des barres de
 * la fiche (`legendary`, ReplayCardBars) ; le bouclier ordinaire prend la couleur du camp.
 */
const OVERSHIELD_TOKEN: SemanticToken = 'legendary'

/**
 * La clarté de l'arête des alvéoles de la bulle de l'écran occultant, entre celle du cœur (`-0.6` sous le bord, cf.
 * `useReplayInks`) et celle du bord : une teinte, trois clartés. La 2D ne dessine pas d'alvéoles.
 */
const SHROUD_CELL_DARKEN = -0.3

/** L'action de la page avant son passage par le document de la scène : les tirs de la 2D, sans leur date fractionnaire. */
export type PageAction = Omit<PageAction3dInputs, 'shotFx'> & { shotFx: readonly ShotFxEntry[] }

type Inputs = Omit<PageAction, 'show' | 'framesPerSecond' | 'inks' | 'mapObjectives'> & {
  inks: ReplayInks
  /** Les objectifs de la carte tels que la 2D les peint ; la scène les reçoit par `sceneObjectiveOf`. */
  mapObjectives: readonly ObjectiveElementReady[]
  show: {
    shotFx: boolean
    killFx: boolean
    weaponPads: boolean
    groundWeapons: boolean
    groundWeaponsSpecialOnly: boolean
    groundWeaponsStarting: boolean
    placements: boolean
    vehicles: boolean
    modeObjectives: boolean
    flagCarries: boolean
    vipCrown: boolean
    bombCarrier: boolean
  }
  /** Cadence native du document (`useReplayTiming.baseFps`). */
  baseFps: number
}

/** Les bascules de la 2D, sous les noms que la scène attend. */
function action3dShowOf(show: Inputs['show']): Action3dShow {
  return {
    shots: show.shotFx,
    kills: show.killFx,
    weaponPads: show.weaponPads,
    groundWeapons: show.groundWeapons,
    groundWeaponsSpecialOnly: show.groundWeaponsSpecialOnly,
    groundWeaponsStarting: show.groundWeaponsStarting,
    placements: show.placements,
    vehicles: show.vehicles,
    objectives: show.modeObjectives,
    flags: show.flagCarries,
    vipCrown: show.vipCrown,
    bombCarrier: show.bombCarrier,
  }
}

type SceneDisposition = ReturnType<SceneInks['teamOf']>

/**
 * L'entrée de « disposition » d'un camp pour la scène, tirée de l'encre d'équipe de la page : la scène lit
 * `fx` (bouclier et effets), `outline` (contour du joueur) et `navpoint` (étiquette de nom) ; les couleurs de
 * l'interface de la scène prennent la même teinte. La page n'a pas de catalogue de dispositions : la couleur du camp
 * vient de la palette d'accessibilité du joueur, la même que celle de la 2D.
 */
function sceneDispositionOf(teamHex: string, isAlly: boolean): SceneDisposition {
  const linear = hexToLinearRgb(teamHex)
  return {
    name: isAlly ? 'ally' : 'enemy',
    inWorld: linear,
    outline: linear,
    fx: linear,
    bitmap: teamHex,
    killFeed: teamHex,
    motionTracker: teamHex,
    text: teamHex,
    navpoint: teamHex,
  }
}

/**
 * Les encres de la 2D, plus ce que seule la 3D lit : l'encre du surbouclier (résolue à chaque changement d'encres,
 * elles suivent la palette), l'arête des alvéoles de la bulle de l'écran occultant, et la teinte de décharge
 * `plasma_green`, que la scène connaît et que le serveur de LevelUp ne publie pas (liste fermée `SERVED_FX_TINTS`) :
 * aucun tir n'en porte, elle prend l'encre neutre.
 */
export function sceneInksOf(inks: ReplayInks): SceneInks {
  const { tint } = inks.fx
  return {
    ...inks,
    teamOf: (isAlly) => sceneDispositionOf(inks.teamColorOf(isAlly), isAlly),
    teamWorldOf: inks.teamColorOf,
    fx: { ...inks.fx, tint: { ...tint, plasma_green: tint.neutral } },
    shroud: { ...inks.shroud, cell: shiftLightness(inks.shroud.glow, SHROUD_CELL_DARKEN) },
    body: { overshield: resolveToken(OVERSHIELD_TOKEN) },
  }
}

/** Un montage d'arme sous les noms de la scène : `classe` y est `mountClass`, `fixe` `fixed`, `tourelle` `turret`. */
function sceneMountOf(mount: VehicleWeaponMountEntry | null) {
  if (!mount) return null
  const { classe, ...rest } = mount
  return { ...rest, mountClass: classe === 'fixe' ? ('fixed' as const) : ('turret' as const) }
}

/** La source d'un tir de véhicule sous les noms de la scène : `arme` y est `weaponSource`, `vehicule` `vehicle`, `joueur` `player`. */
function sceneVehicleShotOf(source: VehicleShotSource | null) {
  if (!source) return null
  const { arme, mount, ...rest } = source
  return { ...rest, mount: sceneMountOf(mount), weaponSource: arme === 'vehicule' ? ('vehicle' as const) : ('player' as const) }
}

/**
 * Un objectif de la 2D sous la forme de la scène : l'étendue verticale d'une zone (`upZ`, `downZ`) et le type d'objet du
 * fichier de carte (`typeId`) viennent du document, comme chez le contributeur ; 0 pour un repère, que la scène ne
 * dessine pas comme un mur.
 */
function sceneObjectiveOf(o: ObjectiveElementReady): PageAction['mapObjectives'][number] {
  return { ...o, upZ: o.upZ ?? 0, downZ: o.downZ ?? 0, typeId: o.typeId ?? 0 }
}

/** pageAction3dOf assemble l'entrée « action » de la scène, hors la date fractionnaire des tirs. */
export function pageAction3dOf(input: Inputs): PageAction {
  const { show, baseFps, inks, mapObjectives, ...rest } = input
  return { ...rest, mapObjectives: mapObjectives.map(sceneObjectiveOf), inks: sceneInksOf(inks), show: action3dShowOf(show), framesPerSecond: baseFps }
}

/**
 * sceneActionOf date chaque tir à l'image fractionnaire : l'image du tir, plus son décalage dans l'image (`o`, en
 * millisecondes) ramené au pas de la grille. Le tir se retrouve par son rang dans `shots` ; un rang absent, ou dont
 * l'image ou le tireur diffèrent (les deux documents ne se recouvrent pas), et un coup de rafale (sans rang), restent
 * à l'image entière. Sans document (la scène est montée avant son arrivée), aucun tir n'est daté : chacun reste à son image
 * entière, valeur de remplissage que la scène ne lit pas avant d'avoir le document.
 */
export function sceneActionOf(action: PageAction, document: ServedReplayDocument | undefined): PageAction3dInputs {
  const step = document?.frameIntervalMs ?? 0
  const shots = document?.shots ?? []
  const timed = action.shotFx.map((fx) => {
    const raw = fx.index === undefined ? undefined : shots[fx.index]
    const offset = raw && raw.t === fx.frame && raw.slot === fx.slot ? (raw.o ?? 0) : 0
    return { ...fx, vehicleShot: sceneVehicleShotOf(fx.vehicleShot), time: step > 0 ? fx.frame + offset / step : fx.frame }
  })
  return { ...action, shotFx: timed }
}
