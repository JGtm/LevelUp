/**
 * playerCardFx.ts — TOUS LES EFFETS VISUELS D'UNE FICHE JOUEUR, composés en un seul endroit.
 *
 * Les effets sont ceux de la mort, des deux éclats d'événement (coup fatal, réapparition), du coup reçu, du bris
 * et de la recharge du bouclier, du verre du camouflage, du cadre du surbouclier, des ZONES (champ de réparation,
 * écran occultant, capteur adverse) et de l'éclat de TRANSLOCATION. Leur composition est PURE — des noms de
 * classe, des délais CSS et une phrase — donc testée directement (`playerCardFx.test.ts`) ; la fiche ne garde que le
 * rendu, la feuille `styles/replay-card.css` que le dessin.
 *
 * AUCUN EFFET NE RECOUVRE UN TEXTE NI UNE ICÔNE. Un effet se pose sur le BORD de la fiche (couleur de bordure,
 * halo, anneaux hors du bord), dans l'OURLET (les 5 px autour d'elle) ou SOUS le contenu (le fond, la barre) ; la
 * fiche garde une marge intérieure réelle. Un état se lit à l'effet et à l'icône, jamais à un mot écrit sur elle :
 * son nom n'existe qu'en infobulle (`title`).
 *
 * LA GRAMMAIRE DES EFFETS :
 *  - un ÉTAT continu se porte par une classe d'état (`rc--os`, `rc--camo`...) : il dure ce que dure la mesure ;
 *  - un ÉVÉNEMENT se porte par un éclat bref à délai négatif (coup fatal, réapparition, coup reçu, bris,
 *    translocation) : l'animation reprend à son avancement réel, donc reste juste après un saut dans le temps de
 *    lecture ;
 *  - aucun littéral de couleur : tokens sémantiques et variables du thème, dans la feuille.
 */
import type { ActiveEquipment } from './equipmentFx'
import type { ObjectiveMarkKind } from './objectiveMark'
import type { ZonePresence } from './equipmentZones'
import { NO_VITALITY_EVENTS, type VitalityEvents } from './vitalityEvents'
import type { ReplayText } from '../i18n/i18nContract'

/**
 * Durées CSS des animations d'éclat (cf. `styles/replay-card.css`) — le délai négatif s'y rapporte.
 * CES NOMBRES SONT LE MIROIR DE LA FEUILLE DE STYLE : les changer ici sans les changer là-bas désaligne le délai
 * négatif, et l'éclat reprend au mauvais endroit.
 */
const DEATH_FLASH_TOTAL_S = 1.86
const RESPAWN_FLASH_S = 1.2
/**
 * Durée de l'éclat d'une translocation, en secondes : la fiche (anneau) et la carte (deux failles,
 * `placementRift.ts`) la partagent, pour que les deux signes d'un même saut s'éteignent ensemble.
 */
export const TRANSLOCATION_FLASH_S = 1.2

/** Ce que la composition a besoin de savoir d'une fiche à cette image. */
export interface CardFxInput {
  alive: boolean
  /** Images écoulées depuis la mort (-1 en vie) — cf. PlayerState.sinceDeath. */
  deathAge: number
  /** Images écoulées depuis le départ de la vie courante (-1 : vie initiale ou mort). */
  lifeAge: number
  /** Images écoulées depuis le dernier passage par faille de cette vie (-1 : aucun). */
  teleportAge: number
  /** Ce moment est la POSE de la faille (et non un passage) : l'infobulle le dit. */
  teleportPose?: boolean
  /** Fenêtre des éclats, en frames (FLASH_MS convertie par l'appelant). */
  flashFrames: number
  /** Durée d'une image, en millisecondes : elle convertit l'âge d'un événement de vitalité en secondes. */
  frameMs: number
  /** Coup reçu, bris et recharge du bouclier (`vitalityEventsAt`). */
  vitality?: VitalityEvents
  /** État actif d'équipement de la vie courante (null : mort, ou pas de vie). */
  equipment: ActiveEquipment | null
  /** Zones d'équipement sous le joueur (NO_ZONES pour une fiche morte). */
  zones: ZonePresence
  /**
   * L'OBJECTIF PORTÉ à cette image (null : aucun, ou fiche morte). Il se rend dans sa cellule (`ReplayCardKit`) ;
   * ce champ n'entre ici que pour l'INFOBULLE : une seule fonction compose la phrase de la fiche, sinon deux ordres
   * d'énumération divergent au premier ajout.
   */
  objective: ObjectiveMarkKind | null
  /** Table i18n de la locale courante : l'infobulle se compose ici. */
  text: ReplayText
}

/** Ce que la fiche rend tel quel. */
export interface CardFx {
  /** Classe d'éclat du FOND de la fiche (coup fatal, réapparition) ; '' sinon. */
  flashClass: string
  /** Classe de l'anneau hors du bord qui accompagne l'éclat ; '' sinon. */
  ringClass: string
  /** Délai négatif de l'éclat et de son anneau (le même : ils partagent leur cycle) ; null hors éclat. */
  flashDelay: string | null
  /** Délai négatif de l'anneau du coup reçu ; null hors fenêtre. */
  hitDelay: string | null
  /** Délai négatif du flash de la barre de bouclier au bris ; null hors fenêtre. */
  breakDelay: string | null
  /** Délai négatif de l'anneau de translocation (la lumière qui court dans l'ourlet) ; null hors fenêtre. */
  translocationDelay: string | null
  /** Les états continus de la fiche : chacun est une classe d'état (`stateClasses`), et trois d'entre eux ont un anneau. */
  states: CardStates
  /** Les classes d'état à poser sur la fiche (`rc--os`, `rc--camo`...), séparées par des espaces. */
  stateClasses: string
  title: string | undefined
}

/** Les états continus d'une fiche vivante. */
export interface CardStates {
  overshield: boolean
  camo: boolean
  /** Le capteur adverse la révèle : il ne s'ajoute pas au camouflage, que les deux contours se disputeraient. */
  sensor: boolean
  shroud: boolean
  repair: boolean
  recharging: boolean
}

/** Aucun état : la valeur partagée d'une fiche morte. */
const NO_STATES: CardStates = Object.freeze({
  overshield: false, camo: false, sensor: false, shroud: false, repair: false, recharging: false,
})

/** Le délai négatif d'un éclat : l'animation reprend à son avancement réel. */
function negativeDelay(age: number, flashFrames: number, totalS: number): string {
  return `${(-(age / flashFrames) * totalS).toFixed(3)}s`
}

/** Le délai négatif d'un événement daté en images, rapporté à sa durée réelle. */
function realDelay(ageFrames: number, frameMs: number): string {
  return `${(-(ageFrames * frameMs) / 1000).toFixed(3)}s`
}

/** La classe de l'éclat de fond, celle de son anneau et leur délai commun, s'il y en a un. */
function flashOf(i: CardFxInput): Pick<CardFx, 'flashClass' | 'ringClass' | 'flashDelay'> {
  const none = { flashClass: '', ringClass: '', flashDelay: null }
  if (!i.alive) {
    if (i.deathAge < 0 || i.deathAge > i.flashFrames) return none
    return {
      flashClass: 'replay-flash-death',
      ringClass: 'rc-fx-death',
      flashDelay: negativeDelay(i.deathAge, i.flashFrames, DEATH_FLASH_TOTAL_S),
    }
  }
  if (i.lifeAge < 0 || i.lifeAge > i.flashFrames) return none
  return {
    flashClass: 'replay-flash-respawn',
    ringClass: 'rc-fx-resp',
    flashDelay: negativeDelay(i.lifeAge, i.flashFrames, RESPAWN_FLASH_S),
  }
}

/** L'infobulle : chaque état actif dit sa phrase, dans un ordre stable. */
function titleOf(i: CardFxInput): string | undefined {
  const parts = [
    // L'OBJECTIF EN TÊTE : c'est l'état qui décide de la manche, il se lit avant l'équipement.
    i.objective ? i.text.objectiveCarry[i.objective] : null,
    i.equipment?.camo ? i.text.equipmentActive.camo : null,
    i.equipment?.overshield ? i.text.equipmentActive.overshield : null,
    i.teleportAge >= 0 && i.teleportAge <= i.flashFrames
      ? (i.teleportPose ? i.text.translocationPose : i.text.translocationFlash)
      : null,
    i.zones.repair ? i.text.zonePresence.field : null,
    i.zones.shroudSinceMs !== null ? i.text.zonePresence.shroud : null,
    i.zones.sensorSincePingMs !== null ? i.text.zonePresence.sensor : null,
  ].filter(Boolean)
  return parts.length > 0 ? parts.join(' · ') : undefined
}

/** Les états continus d'une fiche VIVANTE. */
function statesOf(i: CardFxInput, vitality: VitalityEvents): CardStates {
  const camo = i.equipment?.camo === true
  return {
    overshield: i.equipment?.overshield === true,
    camo,
    sensor: i.zones.sensorSincePingMs !== null && !camo,
    shroud: i.zones.shroudSinceMs !== null,
    repair: i.zones.repair,
    recharging: vitality.recharging,
  }
}

/** Les classes d'état qui les portent, dans un ordre stable. */
function classesOf(s: CardStates): string {
  return [
    s.overshield ? 'rc--os' : '',
    s.camo ? 'rc--camo' : '',
    s.sensor ? 'rc--sens' : '',
    s.shroud ? 'rc--shroud' : '',
    s.repair ? 'rc--rep' : '',
    s.recharging ? 'rc--rech' : '',
  ]
    .filter(Boolean)
    .join(' ')
}

/**
 * playerCardFx — la composition complète des effets d'une fiche à une image.
 *
 * UNE FICHE MORTE NE PORTE AUCUN EFFET, hors l'éclat du coup fatal dans sa fenêtre : la mort continue est dite par
 * la classe `rc--dead` de la fiche (fond, bordure, texte à la place des barres), pas par cette composition. Les
 * effets d'équipement, de zone et de vitalité n'existent que sur une fiche vivante (les épisodes se ferment à la
 * mort au plus tard, et les zones et la vitalité sont lues sur la vie courante).
 */
export function playerCardFx(i: CardFxInput): CardFx {
  const flash = flashOf(i)
  if (!i.alive) {
    return {
      ...flash, hitDelay: null, breakDelay: null, translocationDelay: null, states: NO_STATES, stateClasses: '', title: undefined,
    }
  }
  const vitality = i.vitality ?? NO_VITALITY_EVENTS
  const teleported = i.teleportAge >= 0 && i.teleportAge <= i.flashFrames
  const states = statesOf(i, vitality)
  return {
    ...flash,
    hitDelay: vitality.hitAge >= 0 ? realDelay(vitality.hitAge, i.frameMs) : null,
    breakDelay: vitality.breakAge >= 0 ? realDelay(vitality.breakAge, i.frameMs) : null,
    translocationDelay: teleported ? negativeDelay(i.teleportAge, i.flashFrames, TRANSLOCATION_FLASH_S) : null,
    states,
    stateClasses: classesOf(states),
    title: titleOf(i),
  }
}
