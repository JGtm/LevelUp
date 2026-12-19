/**
 * threatSensor.ts — LE CAPTEUR DE MENACES : sa portée, son PING, et ce que le ping révèle.
 *
 * LES CHIFFRES SONT OFFICIELS, ET ILS NE SONT PAS MESURÉS ICI. Le film ne porte AUCUNE portée
 * de détection, aucune cadence de balayage, aucune durée de révélation — ni dans le record de
 * création de l'objet, ni dans sa vie. Ce fichier les tient donc de la source publiée par
 * l'éditeur, citée verbatim (ajustements de la saison 4) :
 *
 *   « Ping Frequency: 2.8 -> 1.8 secondes » · « Sensor Radius: 3.1wu -> 4.25wu »
 *   « Sensor Duration: 6.5 -> 15 secondes » · « Reveal Duration: 2.5 -> 0.75 secondes »
 *   -- Halo Waypoint, « Sandbox Overview Season 4 », article `/fr-fr/news/sandbox-overview-season-4`
 *
 * (Le domaine n'est pas écrit ici, et ce n'est pas un oubli : le garde-rail I19
 * `waypointUrl.guard.test.ts` réserve ce littéral à `waypointUrl.ts`. Le chemin de l'article
 * suffit à retrouver la source — ne pas recoller l'URL entière, la suite tomberait.)
 *
 * L'INTENTION QUE LA SOURCE DONNE À CES VALEURS éclaire le rendu : « create more
 * location-based marking, giving more permanence and coverage ». C'est un marquage de LIEU,
 * pas de personne — d'où l'appartenance mesurée À L'INSTANT DU PING (plus bas).
 *
 * L'UNITÉ EST CELLE DU REJEU. « wu » est l'unité monde de Slipspace, celle des positions du
 * rejeu : le rayon de 4,25 wu se lit donc tel quel dans les coordonnées du plan, sans conversion.
 * Une unité vaut 10 pieds, soit 3,048 m (`lib/formatters/distance`) : le capteur couvre environ
 * 13 m de rayon, 26 m de diamètre. Le jour où une portée serait MESURÉE dans le film, elle
 * remplacerait la constante — et la remplacerait seule.
 *
 * IL PINGE, IL NE RESPIRE PAS (correction du 2026-08-17). Le premier rendu faisait osciller
 * le rayon du disque de ±6 % autour d'une portée déclarée à 8 m : une respiration lente, qui
 * ne disait rien du jeu et donnait au capteur une zone deux fois trop large. Le capteur du jeu
 * émet une onde toutes les 1,8 s ; c'est cette onde qui est dessinée, à la portée officielle.
 *
 * FONCTION DU TEMPS, PAS ANIMATION À ÉTAT (même règle que `explosionFx`) : la lecture avance,
 * recule, saute au curseur. Le même âge rend toujours la même image, donc un retour en arrière
 * rejoue exactement ce qu'on avait vu. Sous `prefers-reduced-motion`, l'onde ne part pas — le
 * disque et son anneau restent, et la marque de révélation cesse de s'estomper.
 *
 * CE QUE LE PING RÉVÈLE. À chaque ping, les vies ADVERSES du poseur qui se trouvent dans le
 * rayon À L'INSTANT DU PING portent une marque pendant 0,75 s. Trois choix, tous conséquences
 * de la source :
 *  - L'APPARTENANCE SE MESURE AU PING, jamais à l'image courante : la source parle de
 *    « location-based marking », et 0,75 s de course valent ~1,7 unité à la vitesse de course
 *    mesurée (2,2 à 2,4 unités par seconde), soit environ 40 % du rayon. Tester « maintenant » marquerait les entrants
 *    et démarquerait les sortants — exactement l'inverse de ce que le capteur affirme.
 *  - LA MARQUE SUIT LA VIE : elle est dessinée à la position COURANTE, comme le contour du
 *    jeu suit sa cible. Un halo laissé trois mètres derrière un point qui bouge se lirait
 *    comme un défaut d'affichage.
 *  - ELLE NE SURVIT PAS À SA CIBLE : une vie qui se termine pendant la fenêtre perd sa marque
 *    à l'image même. La mort a déjà son calque, la marque n'a rien à y ajouter.
 *
 * LE CAMP EST L'ÉQUIPE DU FILM (`campResolver`), PAS « allié / adverse ». Le drapeau d'alliance
 * est relatif au joueur regardé : il rangerait tout le monde en deux camps, ce qui est faux en
 * BTB à quatre camps. Ce qu'il faut savoir ici, c'est si DEUX vies s'opposent. Sans camp connu
 * — poseur non mesuré (`owner < 0`), vie dont le film tait l'équipe ou n'en donne aucune
 * (mêlée générale) — AUCUNE révélation : le ping se dessine quand même (il est mesuré, lui),
 * et rien n'affirme une inimitié dont on ne sait rien.
 *
 * COÛT PAR IMAGE, MESURÉ SUR LE CORPUS LOCAL (27 artefacts, 2026-08-17). Un seul en porte :
 * `000d5950`, 19 capteurs, tous avec poseur mesuré — au plus DEUX actifs en même temps, et au
 * plus deux dans une fenêtre de révélation (moyenne 0,055 par image, 0,103 actifs). Le
 * balayage coûte donc, au pire de ce corpus : 2 x 99 tests de fenêtre de vie (O(1)) puis
 * 2 x 8 interpolations de position (dichotomie) — négligeable devant les 228 primitives d'UNE
 * explosion. La borne large du corpus (BTB : 256 vies, 28 simultanées) tiendrait sous
 * 8 x 256 tests même avec huit capteurs actifs.
 *
 * Pas de React, pas de couleur écrite : géométrie et arithmétique pures (l'encre vient du
 * calque appelant, qui la tient des tokens du thème).
 */
import type { ReplayEquipmentPlacement } from '@/lib/api/types'
import type { FocusFilter } from './focusFilter'

import { isAliveAt, positionAt } from '../../../lib/replay/replayLogic'
import type { ReplayTrackReady } from '../../../lib/replay/replayNormalize'

/**
 * Rayon du capteur, en unités du jeu (coordonnées du rejeu). VALEUR OFFICIELLE (« Sensor Radius:
 * 4.25wu »), exprimée dans cette même unité : aucune conversion à l'usage.
 */
export const SENSOR_RADIUS_WU = 4.25

/** Période du ping, en millisecondes. VALEUR OFFICIELLE (« Ping Frequency: 1.8 secondes »). */
export const SENSOR_PING_MS = 1_800

/**
 * Durée de la marque « révélé », en millisecondes. VALEUR OFFICIELLE (« Reveal Duration:
 * 0.75 secondes ») : elle est BRÈVE, et c'est le sens de l'ajustement de la saison 4 — la
 * révélation ne suit plus longtemps sa cible, c'est le capteur qui dure et couvre un lieu.
 */
export const SENSOR_REVEAL_MS = 750

/**
 * Durée de vie officielle du capteur, en millisecondes (« Sensor Duration: 15 secondes »).
 *
 * C'EST LE REPLI DE LA FENÊTRE, PAS SON CONTRAT. Un capteur dont le film écrit la suppression
 * (objet engendré situé, `endRead`, cf. `spawnedObjects.ts`) se dessine jusqu'à cette fin lue,
 * qui peut dépasser 15 s (dans la limite de `SENSOR_READ_END_MAX_MS`) ; cette durée ne vaut que pour une pose
 * sans fin lue (`placementWindow.ts`).
 * Elle ne borne ni le nombre de pings ni la révélation : le ping est périodique à tout âge
 * (`sensorPing`).
 */
export const SENSOR_DURATION_MS = 15_000

/**
 * Plafond de la fin LUE d'un capteur, en millisecondes après son repos : 20,6 s.
 *
 * La clé (slot, génération) d'un objet du film se réutilise : une suppression lue bien après le repos
 * est alors celle d'un objet ultérieur, pas celle du capteur. Une fin lue qui dépasse ce plafond est
 * ramenée au repos + 20,6 s. C'est distinct de `SENSOR_DURATION_MS`, qui reste le repli d'un capteur
 * SANS fin lue.
 */
export const SENSOR_READ_END_MAX_MS = 20_600

/**
 * Course de l'onde d'un ping, en millisecondes : le temps qu'elle met à atteindre le rayon.
 *
 * CE N'EST PAS UNE MESURE et la source n'en dit rien : c'est un choix de RYTHME. 400 ms sur
 * une période de 1 800 laissent l'onde se lire comme un coup (elle occupe moins du quart du
 * cycle) puis rendent le disque au repos — une onde qui remplirait la période donnerait un
 * capteur qui gonfle en continu, soit la respiration qu'on vient de retirer.
 */
export const SENSOR_SWEEP_MS = 400

/** Remplissage du disque : très bas — c'est une zone, elle ne doit rien masquer. */
export const SENSOR_FILL_ALPHA = 0.1
/** Anneau fixe au rayon : la bordure de la zone, présente entre deux pings. */
export const SENSOR_RING_ALPHA = 0.55
export const SENSOR_RING_WIDTH = 1.25
/** Opacité de départ de l'onde du ping : elle claque, puis s'efface en s'ouvrant. */
export const SENSOR_PING_ALPHA = 0.9
/** Épaisseur de l'onde : plus franche que l'anneau fixe, c'est elle l'événement. */
export const SENSOR_PING_WIDTH = 2

/**
 * Rayon de la marque « révélé » autour de la vie, en pixels d'ÉCRAN.
 *
 * 12 px LA POSE HORS DE PORTÉE DES AUTRES ANNEAUX du marqueur de joueur : son noyau monte à
 * 4,8 px, son liseré à 5,8, l'anneau d'identité à ~7,4 et les anneaux d'étage à 6,5 et 9,3
 * (cf. replayMarkers.ts). Elle s'en distingue aussi par la COULEUR — les anneaux d'étage sont
 * à l'encre du thème, la marque porte la teinte de l'équipe du poseur.
 */
export const REVEAL_RADIUS_PX = 12
/** Remplissage du halo : bas, il éclaire le joueur sans effacer la carte sous lui. */
export const REVEAL_FILL_ALPHA = 0.18
/** Opacité du liseré au ping ; elle décroît jusqu'à l'extinction de la marque. */
export const REVEAL_ALPHA = 0.8
export const REVEAL_WIDTH = 1.5

/** Ce que le capteur a besoin de savoir de l'instant courant. */
export interface SensorTime {
  /** Image courante (fractionnaire pendant la lecture). */
  frame: number
  /** Durée RÉELLE d'une frame, en ms (`frameToMs(1, doc)`), jamais un compteur d'images. */
  frameMs: number
}

/** Les vies du film, et le camp de chacune — tout ce que la révélation a besoin de lire. */
export interface SensorScene {
  /** Toutes les vies : le balayage filtre lui-même sur la fenêtre de vie. */
  lives: readonly ReplayTrackReady[]
  /**
   * Camp de la vie qui occupe un slot À UNE IMAGE (son équipe du FILM) ; null = camp inconnu,
   * donc jamais un ennemi. La frame est nécessaire parce qu'un slot de biped est réattribué
   * entre manches : le poseur se lit à l'instant de sa POSE, la cible à l'instant du PING.
   */
  campOfSlot: (slot: number, frame: number) => number | null
  /**
   * SEUL ET MASQUER (panneau de joueur) : le filtre des marques, appliqué AVANT le choix de la marque la plus
   * fraîche par vie révélée — une marque écartée ne cache pas celle d'un autre capteur. Absent = toutes.
   */
  shown?: Pick<FocusFilter, 'reveal'>
}

/** L'onde du ping courant : où elle en est de sa course, et ce qu'il lui reste d'opacité. */
export interface SensorPingWave {
  /** Rayon atteint, en FRACTION du rayon du capteur — dans [0, 1[. */
  reach: number
  /** Opacité du trait, décroissante : l'onde s'efface en s'ouvrant. */
  alpha: number
}

/** Une vie RÉVÉLÉE par un ping, à l'image courante. */
export interface SensorReveal {
  /** Slot de la vie révélée. */
  slot: number
  /** Sa position MONDE à l'image COURANTE : la marque suit le joueur (cf. en-tête). */
  x: number
  y: number
  /** Slot du POSEUR : la marque porte SA couleur d'équipe — c'est son camp qui voit. */
  owner: number
  /**
   * Image de la POSE du capteur (`s.t0`) : c'est l'image à laquelle résoudre la couleur du
   * poseur — le slot `owner` peut appartenir à un autre joueur à l'image courante (manche
   * suivante), et le poseur, lui, était vivant quand il a posé.
   */
  ownerFrame: number
  /** Temps écoulé depuis le ping qui l'a révélée, en ms — dans [0, SENSOR_REVEAL_MS]. */
  sinceMs: number
}

/**
 * sensorPingAgeMs — temps écoulé depuis le DERNIER ping, à l'âge donné.
 *
 * Le premier ping part à l'âge zéro : le capteur balaie dès qu'il touche le sol. Un âge
 * négatif (la pose n'existe pas encore) rend zéro plutôt qu'une phase inversée — mais le
 * calque ne l'appelle jamais hors de la fenêtre [t0, t1].
 */
export function sensorPingAgeMs(ageMs: number): number {
  if (!(ageMs > 0)) return 0
  return ageMs % SENSOR_PING_MS
}

/**
 * sensorPing — l'onde du ping courant, ou null quand elle a fini sa course : entre deux
 * pings, le capteur ne montre plus que son disque et son anneau.
 *
 * L'ouverture suit un easeOutCubic — l'onde part vite du centre puis se calme au bord, le
 * patron de l'onde de choc de l'explosion (`explosionFx.drawWave`), pour la même raison :
 * c'est ainsi qu'une impulsion se lit. Sous mouvement réduit, aucune onde.
 */
export function sensorPing(ageMs: number, reducedMotion: boolean): SensorPingWave | null {
  if (reducedMotion) return null
  const since = sensorPingAgeMs(ageMs)
  if (since >= SENSOR_SWEEP_MS) return null
  const pr = since / SENSOR_SWEEP_MS
  return { reach: 1 - Math.pow(1 - pr, 3), alpha: (1 - pr) * SENSOR_PING_ALPHA }
}

/**
 * revealAlpha — l'opacité de la marque à son âge : franche au ping, éteinte à 0,75 s.
 *
 * Sous mouvement réduit elle NE S'ESTOMPE PAS : la marque reste une information (« cet
 * adversaire a été détecté »), et une opacité fixe la garde sans la faire palpiter.
 */
export function revealAlpha(sinceMs: number, reducedMotion: boolean): number {
  if (reducedMotion) return REVEAL_ALPHA
  const pr = Math.min(1, Math.max(0, sinceMs / SENSOR_REVEAL_MS))
  return REVEAL_ALPHA * (1 - pr)
}

/**
 * sensorReveals — les vies révélées par les capteurs ACTIFS à cette image.
 *
 * `sensors` est la liste des poses de famille `sensor` déjà retenues par la table de rendu et
 * actives à l'image (c'est le calque qui la constitue, il boucle déjà dessus) : cette fonction
 * ne décide ni du rendu d'une famille ni de la fenêtre d'une pose, elle décide de la
 * révélation. Tout le reste — camp, portée, instant de mesure — est écrit en tête du fichier.
 */
export function sensorReveals(
  sensors: readonly ReplayEquipmentPlacement[],
  scene: SensorScene,
  time: SensorTime,
): SensorReveal[] {
  const r2 = SENSOR_RADIUS_WU * SENSOR_RADIUS_WU
  const bySlot = new Map<number, SensorReveal>()
  for (const s of sensors) {
    // SANS POSEUR MESURÉ, AUCUNE RÉVÉLATION : on ignore le camp du capteur, donc personne
    // n'est « ennemi » de lui. Le ping, lui, continue de se dessiner.
    if (s.owner < 0) continue
    // LE POSEUR SE LIT À L'INSTANT DE LA POSE (`s.t0`) : il était alors vivant sur ce slot, et
    // c'est SON camp qui voit. À l'image courante, le slot pourrait déjà être libre ou à un autre.
    const side = scene.campOfSlot(s.owner, s.t0)
    if (side === null) continue
    const sinceMs = sensorPingAgeMs((time.frame - s.t0) * time.frameMs)
    if (sinceMs > SENSOR_REVEAL_MS) continue
    // L'image du PING, d'où l'appartenance est mesurée. Fractionnaire : `positionAt`
    // interpole, et un ping ne tombe pas sur une frame ronde.
    const pingFrame = time.frameMs > 0 ? time.frame - sinceMs / time.frameMs : time.frame
    for (const life of scene.lives) {
      // Les deux tests de fenêtre d'abord : O(1) chacun, et ils écartent 99 vies sur 8
      // avant toute dichotomie de position (cf. le coût en tête).
      if (!isAliveAt(life, pingFrame)) continue
      if (!isAliveAt(life, time.frame)) continue
      // La CIBLE se lit à l'instant du PING, où elle est vivante (contrôle ci-dessus) : c'est le
      // camp de la vie qui occupe alors ce slot, jamais celui d'une autre manche.
      const other = scene.campOfSlot(life.slot, pingFrame)
      if (other === null || other === side) continue
      const atPing = positionAt(life.points, pingFrame)
      if (!atPing) continue
      const dx = atPing.x - s.x
      const dy = atPing.y - s.y
      if (dx * dx + dy * dy > r2) continue
      const now = positionAt(life.points, time.frame)
      if (!now) continue
      const reveal: SensorReveal = { slot: life.slot, x: now.x, y: now.y, owner: s.owner, ownerFrame: s.t0, sinceMs }
      // LE FILTRE PASSE AVANT LE DÉDOUBLONNAGE : sinon la marque la plus fraîche, écartée ensuite, ferait
      // disparaître celle d'un autre capteur qui, elle, se dessine.
      if (scene.shown && !scene.shown.reveal(reveal, time.frame)) continue
      // DEUX CAPTEURS PEUVENT VOIR LA MÊME VIE : une seule marque, la PLUS FRAÎCHE. Deux
      // halos superposés doubleraient l'opacité sans rien dire de plus.
      const held = bySlot.get(life.slot)
      if (held && held.sinceMs <= sinceMs) continue
      bySlot.set(life.slot, reveal)
    }
  }
  return [...bySlot.values()]
}
