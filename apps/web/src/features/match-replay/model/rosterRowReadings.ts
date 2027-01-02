/**
 * rosterRowReadings.ts — CE QUE LA FICHE D'UN JOUEUR LIT EN PLUS DE SES ARMES ET DE SON ÉTAT, sans React.
 *
 * Aucune lecture n'est écrite ici : la fiche relit, par les fonctions du bloc « À l'instant », les grenades et
 * l'équipement. Ce module ne fait que les mettre en forme pour des cellules de largeur fixe (une grenade, un
 * compte à rebours).
 *
 * LA RÈGLE DES FICHES VAUT ICI : une valeur non lue est ABSENTE (`null`, cellule vide), jamais un zéro
 * ni un mot qui dirait l'absence. Chaque cellule garde l'âge de SA lecture, pour que le rendu
 * l'estompe.
 */
import type { ReplayText } from '../i18n/i18nContract'
import type { ReplayLocale } from '../i18n/i18n'
import { grenadeBoxAt, inventoryAt, type GrenadeBox } from './inventoryReading'
import { nowGrenades, type NowGrenade } from './playerNowReadings'
import { frameToMs } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { PlayerState } from '../../../lib/replay/playerState'

/**
 * respawnText — CE QUE LA FICHE D'UN JOUEUR MORT ÉCRIT À LA PLACE DES JAUGES : « Réapparition dans
 * 5,8 s », le retour étant l'image de départ de la vie suivante du même joueur (lu, jamais déduit
 * d'une constante). Sans vie suivante le joueur ne revient plus dans le film : la ligne dit
 * « Hors film », « ne revient plus » — jamais un délai deviné. Un joueur PARTI (`PlayerState.departed`) n'est
 * pas mort : la fiche dit qu'il a quitté la partie, sans compte à rebours.
 */
export function respawnText(
  state: Pick<PlayerState, 'respawnFrame' | 'departed'>,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  frame: number,
  t: Pick<ReplayText, 'secondsFmt' | 'respawnIn' | 'goneLabel' | 'goneValue' | 'presenceLeft'>,
): string {
  if (state.departed) return t.presenceLeft
  if (state.respawnFrame < 0) return `${t.goneLabel} · ${t.goneValue}`
  return `${t.respawnIn} ${t.secondsFmt(frameToMs(state.respawnFrame - frame, doc))}`
}

/**
 * respawnShort — la forme ABRÉGÉE du compte à rebours, pour la tuile et la mini : « Réapp. 4.2 s ». Même
 * lecture que `respawnText` (le retour est l'image de départ de la vie suivante) ; le texte long
 * reste celui de l'infobulle. Sans vie suivante, le mot court existant « Hors film », jamais un délai deviné ;
 * un joueur parti dit qu'il a quitté la partie.
 */
export function respawnShort(
  state: Pick<PlayerState, 'respawnFrame' | 'departed'>,
  doc: Pick<ReplayDocumentReady, 'frameIntervalMs'>,
  frame: number,
  t: Pick<ReplayText, 'secondsFmt' | 'goneLabel' | 'presenceLeft'> & { roster: Pick<ReplayText['roster'], 'respawnShort'> },
): string {
  if (state.departed) return t.presenceLeft
  if (state.respawnFrame < 0) return t.goneLabel
  return `${t.roster.respawnShort} ${t.secondsFmt(frameToMs(state.respawnFrame - frame, doc))}`
}

/** La cellule de grenades : le type qui partira (icône, nom, stock) ou, à défaut, le total porté. */
export interface RowGrenade {
  /** Le nombre affiché : le stock du type désigné, ou le total des types portés. */
  count: number
  /** Le type désigné (lu ou déduit d'un seul type porté) ; `null` = plusieurs types sans sélecteur lu. */
  selected: NowGrenade | null
}

/**
 * rowGrenade — la cellule FIXE de grenades d'une fiche. Un type désigné (`stowed` faux pour lui, vrai
 * pour les autres) s'affiche avec sa vignette et son stock ; un seul type porté est désigné par
 * déduction (`selectedGrenadeFrom`). Plusieurs types sans sélecteur lu : on ne devine pas lequel partira,
 * la cellule montre le TOTAL porté sans vignette, et l'infobulle de la cellule donne le stock par type.
 * Aucune grenade portée : cellule vide.
 */
export function rowGrenade(grenades: readonly NowGrenade[]): RowGrenade | null {
  if (grenades.length === 0) return null
  const open = grenades.filter((g) => !g.stowed)
  if (open.length === 1) return { count: open[0].count, selected: open[0] }
  return { count: grenades.reduce((n, g) => n + g.count, 0), selected: null }
}

/** Tout ce que la cellule de grenades d'une fiche lit d'un joueur vivant à une image. */
export interface RowInventory {
  grenade: RowGrenade | null
  grenades: NowGrenade[]
  /** La lecture de grenades (âge, stock par type), pour l'infobulle et l'estompage ; `null` sans lecture. */
  box: GrenadeBox | null
}

/**
 * rowInventory — les grenades d'un joueur vivant, par la lecture du bloc « À l'instant » (`nowGrenades`) et la boîte de
 * grenades de la fiche (`grenadeBoxAt`, qui départage l'axe des grenades et l'inventaire aux images-clés).
 */
export function rowInventory(
  doc: ReplayDocumentReady,
  locale: ReplayLocale,
  slot: number,
  frame: number,
): RowInventory {
  const box = grenadeBoxAt(doc, slot, frame, inventoryAt(doc, slot, frame))
  const grenades = nowGrenades(doc, locale, box)
  return { grenade: rowGrenade(grenades), grenades, box }
}
