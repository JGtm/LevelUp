/**
 * feedGridShape.ts — LA FORME DE LA GRILLE DES LIGNES D'ÉLIMINATION d'un fil, lue dans le fil entier du match
 * (jamais dans les seules lignes visibles : les colonnes ne bougent pas pendant la lecture).
 *
 * LES COLONNES SONT COMMUNES À TOUTES LES LIGNES (chaque ligne est sa propre grille, au même gabarit) : le
 * gabarit ne peut donc dépendre que du fil, pas d'une ligne. Instant, lieu, arme (avec ses marques) et
 * médailles ont une largeur fixe, réservée seulement si le fil en a l'usage ; le tueur et la victime se
 * partagent le reste en fractions égales au nombre de caractères du plus long nom de chacun (bornes de
 * `COTES_LIGNE_FIL.noms`). Quand la place suffit, aucun nom n'est tronqué ; quand elle manque, chacun cède
 * au prorata de ce qu'il demande.
 *
 * Module pur : ni DOM, ni texte d'interface, ni couleur.
 */
import { displayPlayerName } from '@/lib/players/displayName'

import { armeColumnPx, COTES_LIGNE_FIL, medailleColumnPx } from './cotesFeedLine'
import { shownFragMarks } from './eliminationMarks'
import type { ReplayFeedEntry, ReplayKill } from './killFeedLogic'

export interface FeedGridShape {
  /** La carte a des zones nommées : la colonne du lieu est réservée sur chaque ligne. */
  lieu: boolean
  /** Le plus grand nombre de marques (tir à la tête, frag parfait) d'une ligne : 0, 1 ou 2. */
  marques: number
  /** Le plus grand nombre de médailles d'une ligne ; `null` : cette forme de fil n'a pas de colonne de médailles. */
  medailles: number | null
  /** Une médaille du fil n'a ni image ni découpe de planche : sa colonne loge la pastille de texte. Absent = faux. */
  medaillesSansVisuel?: boolean
  /** Le poids des colonnes du tueur et de la victime : le plus long nom, en caractères, borné. */
  tueurCar: number
  victimeCar: number
}

/** Les options de lecture du fil : ce que la forme de fil porte, et la table des noms de la feuille. */
export interface FeedGridOptions {
  lieu: boolean
  /** Les marques de l'arme sont-elles dessinées par cette forme de fil ? */
  avecMarques: boolean
  /** Les médailles sont-elles dessinées par cette forme de fil ? */
  avecMedailles: boolean
  gamertagOf: (xuid: string) => string | undefined
}

/** Le nom du tueur d'une ligne, tel que le fil l'écrit : celui de la feuille, sinon celui que la ligne porte (un bot). */
export function killerName(kill: ReplayKill, gamertagOf: (xuid: string) => string | undefined): string {
  return displayPlayerName(gamertagOf(kill.xuid) ?? kill.killerGamertag, kill.xuid)
}

/** Le nom de la victime d'une ligne, tel que le fil l'écrit ; vide quand le fil ne la nomme pas. */
export function victimName(kill: ReplayKill): string {
  return kill.victimGamertag ? displayPlayerName(kill.victimGamertag, kill.victimXuid) : ''
}

const clampNames = (chars: number): number => {
  const { caracteresMin, caracteresMax } = COTES_LIGNE_FIL.noms
  return Math.min(Math.max(chars, caracteresMin), caracteresMax)
}

/** La forme de grille d'un fil : lue une fois par fil, jamais par ligne. */
export function feedGridShapeOf(entries: readonly ReplayFeedEntry[], options: FeedGridOptions): FeedGridShape {
  let marques = 0
  let medailles = 0
  let sansVisuel = false
  let tueur = 0
  let victime = 0
  for (const e of entries) {
    const k = e.kill
    if (!k) continue
    tueur = Math.max(tueur, [...killerName(k, options.gamertagOf)].length)
    victime = Math.max(victime, [...victimName(k)].length)
    marques = Math.max(marques, shownFragMarks(k.fragMarks, k.medals).length)
    medailles = Math.max(medailles, k.medals.length)
    if (k.medals.some((m) => !m.imageUrl && !m.sprite)) sansVisuel = true
  }
  return {
    lieu: options.lieu,
    marques: options.avecMarques ? marques : 0,
    medailles: options.avecMedailles ? medailles : null,
    medaillesSansVisuel: options.avecMedailles && sansVisuel,
    tueurCar: clampNames(tueur),
    victimeCar: clampNames(victime),
  }
}

/**
 * Le gabarit de colonnes (`grid-template-columns`) d'une ligne d'élimination : instant, lieu (si la carte
 * en a), tueur, arme et ses marques, victime, médailles (si le fil en porte). Les noms sont `minmax(0, Nfr)` :
 * rien ne force la largeur de la ligne.
 */
export function feedLineColumns(shape: FeedGridShape): string {
  const c = COTES_LIGNE_FIL.colonnes
  const tracks = [
    `${c.instantPx}px`,
    ...(shape.lieu ? [`${c.lieuPx}px`] : []),
    `minmax(0, ${shape.tueurCar}fr)`,
    `${armeColumnPx(shape.marques)}px`,
    `minmax(0, ${shape.victimeCar}fr)`,
    ...(shape.medailles ? [`${medailleColumnPx(shape.medailles, shape.medaillesSansVisuel)}px`] : []),
  ]
  return tracks.join(' ')
}
