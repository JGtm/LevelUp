/**
 * playerInstantView.ts — CE QUE LA FICHE D'UN JOUEUR ÉCRIT À L'IMAGE LUE, section par section. Sans React.
 *
 * Il ne calcule rien de nouveau : chaque lecture vient de son module (`playerInstantStats`, `killBreakdown`,
 * `playerInstantEstimates`, `playerThrowsPickups`, `playerEquipmentStats`, `playerMovementStats`, `playerReloadStats`,
 * `matchMedals`), lu UNE FOIS par document et par joueur (`playerInstantSources.ts`) puis interrogé par image. Ce
 * module les range en sections, et décide ce qui existe : une valeur que son module rend `null` n'a pas de
 * ligne ; une section dont aucune ligne n'existe est `null` (ou vide), et le rendu écrit alors son titre et un court
 * texte dans un cadre pointillé, jamais un zéro inventé. Un zéro mesuré s'écrit pour les compteurs et les tableaux ; pour les listes de gestes (lancers,
 * ramassages, sprint, déplacement, sauts, rechargements) un zéro n'a pas de ligne, il n'y a rien à lister.
 *
 * Les noms des armes et des grenades viennent des tables du document dans la langue demandée (`catalogText`) ;
 * une arme sans nom n'a pas de ligne, jamais une clé écrite à sa place.
 */
import type { FragClassKey } from '../../../lib/accessibility/scales/fragClass'
import type { MatchScoreboardRow } from '@/lib/api/types'

import { catalogText } from '../i18n/catalogLabel'
import type { ReplayLocale } from '../i18n/i18n'
import type { KillBreakdown } from './killBreakdown'
import { killBreakdownAt } from './killBreakdown'
import { playerGesturesAt } from './playerGestureStats'
import { medalGroupsOf, type MedalGroup } from './playerInstantMedals'
import type { PlayerShotEstimates, PlayerRank } from './playerInstantEstimates'
import { playerInstantEstimatesAt } from './playerInstantEstimates'
import type { PlayerInstantSources } from './playerInstantSources'
import { playerInstantStatsAt, type PlayerInstantStats } from './playerInstantStats'
import { playerEquipmentStatsAt, type EquipmentFamilyStats } from './playerEquipmentStats'
import { playerMovementStatsAt } from './playerMovementStats'
import { playerReloadsAt } from './playerReloadStats'
import { playerThrowsPickupsAt } from './playerThrowsPickups'
import type { ShieldReading } from './playerShield'

/** Frags, morts, assistances de l'identité : ceux du film à l'instant, sinon les totaux de la feuille (`fromFilm` faux). */
export interface IdentityCounters {
  kills: number
  deaths: number
  assists: number
  fromFilm: boolean
}

/** « Depuis le début du match » : une valeur par ligne, `null` = pas de ligne. */
export interface SinceView {
  fda: number | null
  currentStreak: number | null
  bestStreak: number | null
  /** Les tirs à la tête, le compteur du jeu à l'instant ; `null` quand le calque ne le donne pas pour ce joueur. */
  headshots: number | null
  perfects: number | null
  respawns: number | null
  currentLifeMs: number | null
  averageLifeMs: number | null
  /** Bris, recharges complètes et différentiel à l'instant, avec les totaux du match ; `null` = bouclier non mesuré. */
  shield: ShieldReading | null
  score: number | null
  rank: PlayerRank | null
}

/** Une ligne d'arme du tableau des éliminations ; `name: null` = arme sans nom connu. */
export interface KillsWeaponView {
  name: string | null
  atInstant: number
  share: number | null
  atMatch: number
}

/** Une classe d'arme du tableau des éliminations, et ses armes. */
export interface KillsClassView {
  classKey: FragClassKey
  atInstant: number
  share: number | null
  atMatch: number
  weapons: KillsWeaponView[]
}

/** Le tableau « Éliminations par arme » : ses classes, et les éliminations non classées. */
export interface KillsView {
  classes: KillsClassView[]
  unclassified: { atInstant: number; share: number | null; atMatch: number } | null
}

/** Une ligne d'arme des tirs : `key` est la clé de la première famille du groupe, stable et indépendante du libellé. */
export interface ShotsWeaponView {
  key: string
  name: string
  fired: number
  damage: number
}

/** Les tirs et les dégâts estimés : une ligne par nom d'arme que le document donne. */
export interface ShotsView {
  /** Précision (0 à 1), touches et tirs estimés ; `null` tant qu'aucun tir n'est estimé. */
  accuracy: { ratio: number; hit: number; fired: number } | null
  damageDealt: number
  damageTaken: number
  weapons: ShotsWeaponView[]
}

/**
 * Les ramassages d'armes et de grenades, et l'équipement pris : les zéros d'armes et de grenades n'ont pas de ligne ;
 * `equipment` est le total des objets pris (colonne « Pris » du tableau de l'équipement), zéro compris, et `null`
 * quand le film n'établit pas l'équipement du joueur.
 */
export interface PickupsView {
  weapons: number | null
  grenades: number | null
  equipment: number | null
}

/**
 * La section des gestes : une valeur par ligne, `null` = pas de ligne (zéro, ou grandeur que le document ne permet pas
 * d'établir). `moveEstimated` : la couverture dit qu'une part des commandes de déplacement n'a pas été publiée, le temps
 * est une estimation. `reloadsMinimum` et `gesturesMinimum` : le compte est un plancher (le film perd des messages sur
 * certaines trames, ou des gestes sans joueur), l'écran le dit. Les sauts se lisent au bouton quand le film le publie
 * (`jumpsEstimated` faux), sinon ils sont l'estimation dérivée de la vitesse verticale.
 */
export interface GesturesView {
  sprintMs: number | null
  moveMs: number | null
  moveEstimated: boolean
  jumps: number | null
  /** Vrai quand `jumps` est dérivé de la vitesse verticale ; faux quand il est lu au bouton de saut. */
  jumpsEstimated: boolean
  /** Appuis sur le bouton d'accroupi, lus dans les commandes du film (films à pleine cadence). */
  crouches: number | null
  /** Coups de mêlée et lancers amorcés, lus dans les messages du film (films à pleine cadence). */
  melee: number | null
  throwStarts: number | null
  /** Le compte de mêlée et de lancers est un plancher (trame arrêtée, geste sans joueur). */
  gesturesMinimum: boolean
  reloads: number | null
  reloadsMinimum: boolean
}

/** La fiche à une image : chaque section est `null` (ou vide) quand elle n'existe pas. */
export interface PlayerInstantView {
  identity: IdentityCounters | null
  since: SinceView | null
  kills: KillsView | null
  shots: ShotsView | null
  grenadesThrown: { name: string; count: number }[]
  pickups: PickupsView | null
  equipment: readonly EquipmentFamilyStats[]
  medals: MedalGroup[]
  gestures: GesturesView | null
}

const isNumber = (v: number | null | undefined): v is number => typeof v === 'number'

/** Les compteurs de l'identité : ceux du film à l'instant, à défaut les trois totaux de la feuille. */
function identityOf(stats: PlayerInstantStats, board: MatchScoreboardRow | undefined): IdentityCounters | null {
  if (stats.counters) return { ...stats.counters, fromFilm: true }
  if (!board) return null
  const { kills, deaths, assists } = board
  return isNumber(kills) && isNumber(deaths) && isNumber(assists) ? { kills, deaths, assists, fromFilm: false } : null
}

function sinceOf(
  stats: PlayerInstantStats,
  score: number | null,
  rank: PlayerRank | null,
): SinceView | null {
  const since: SinceView = {
    fda: stats.fda,
    currentStreak: stats.currentStreak,
    bestStreak: stats.bestStreak,
    headshots: stats.headshots,
    perfects: stats.perfects,
    respawns: stats.respawns,
    currentLifeMs: stats.currentLifeMs,
    averageLifeMs: stats.averageLifeMs,
    shield: stats.shield,
    score,
    rank: score === null ? null : rank,
  }
  return Object.values(since).some((v) => v !== null) ? since : null
}

/** La classe d'arme à l'instant, ses armes nommées ; la seule arme d'une classe sans nom n'a pas de ligne. */
function killsClassOf(
  cls: KillBreakdown['classes'][number],
  nameOf: (weaponKey: string) => string | null,
): KillsClassView {
  const weapons = cls.weapons.map((w) => ({
    name: nameOf(w.weaponKey),
    atInstant: w.atInstant,
    share: w.share,
    atMatch: w.atMatch,
  }))
  const lone = weapons.length === 1 && weapons[0].name === null
  return { classKey: cls.classKey, atInstant: cls.atInstant, share: cls.share, atMatch: cls.atMatch, weapons: lone ? [] : weapons }
}

function killsViewOf(b: KillBreakdown | null, nameOf: (weaponKey: string) => string | null): KillsView | null {
  if (b === null || b.totals.atMatch === 0) return null
  const classes = b.classes.map((c) => killsClassOf(c, nameOf))
  return { classes, unclassified: b.unclassified }
}

/** Le tri des lignes d'arme : tirs décroissants, dégâts décroissants, puis clé de la première famille. */
function shotsWeaponOrder(a: ShotsWeaponView, b: ShotsWeaponView): number {
  if (a.fired !== b.fired) return b.fired - a.fired
  if (a.damage !== b.damage) return b.damage - a.damage
  return a.key < b.key ? -1 : a.key > b.key ? 1 : 0
}

/**
 * Une ligne par NOM d'arme affiché : les familles du film qui portent le même nom (deux familles de Bandit, d'épée
 * à énergie...) s'additionnent, tirs et dégâts, et gardent la clé de la première. Les totaux de la section ne
 * changent pas. Une famille sans nom n'a pas de ligne.
 */
function shotsWeaponsOf(
  byWeapon: PlayerShotEstimates['byWeapon'],
  doc: PlayerInstantSources['doc'],
  locale: ReplayLocale,
): ShotsWeaponView[] {
  const byName = new Map<string, ShotsWeaponView>()
  for (const w of byWeapon) {
    const name = w.weapon === null ? undefined : catalogText(doc.weaponLabels?.[w.weapon], locale)
    if (!name || w.weapon === null) continue
    const row = byName.get(name)
    if (row) {
      row.fired += w.firedEstimated
      row.damage = Math.round((row.damage + w.damage) * 10) / 10
    } else {
      byName.set(name, { key: w.weapon, name, fired: w.firedEstimated, damage: w.damage })
    }
  }
  return [...byName.values()].sort(shotsWeaponOrder)
}

function shotsViewOf(shots: PlayerShotEstimates | null, doc: PlayerInstantSources['doc'], locale: ReplayLocale): ShotsView | null {
  if (shots === null) return null
  const weapons = shotsWeaponsOf(shots.byWeapon, doc, locale)
  return {
    accuracy:
      shots.accuracy === null ? null : { ratio: shots.accuracy, hit: shots.hit, fired: shots.firedEstimated },
    damageDealt: shots.damageDealt,
    damageTaken: shots.damageTaken,
    weapons,
  }
}

/** Un compte de ramassages, absent quand il est nul ou non publié. */
const countOrNull = (items: readonly { count: number }[] | null): number | null => {
  const total = items?.reduce((n, i) => n + i.count, 0) ?? 0
  return total > 0 ? total : null
}

/** Le temps ou le compte d'un geste, absent quand il est nul ou non établi. */
const positiveOrNull = (v: number | null): number | null => (v !== null && v > 0 ? v : null)

/**
 * playerInstantViewAt rend la fiche du joueur à `frame` : les lectures par image, rangées en sections, sans rien
 * relire du document. Les séries viennent de `readPlayerInstantSources`, lues une fois.
 */
export function playerInstantViewAt(s: PlayerInstantSources, frame: number): PlayerInstantView {
  const stats = playerInstantStatsAt(s.stats, frame)
  const estimates = playerInstantEstimatesAt(s.estimates, s.player, frame)
  const throwsPickups = playerThrowsPickupsAt(s.throws, frame)
  const movement = playerMovementStatsAt(s.movement, frame)
  const weaponsPicked = countOrNull(throwsPickups.weaponPickups)
  const equipment = playerEquipmentStatsAt(s.equipment, frame)
  const equipmentTaken = equipment === null ? null : equipment.families.reduce((n, f) => n + f.taken, 0)
  const grenadesPicked = countOrNull(throwsPickups.grenadePickups)
  const gestured = playerGesturesAt(s.gestures, frame)
  const sprintMs = positiveOrNull(movement.sprintMs)
  // Le bouton de saut, quand le film le publie, remplace l'estimation dérivée : une lecture vaut mieux qu'un calcul.
  const jumpsRead = gestured.jumpPresses !== null
  const jumps = positiveOrNull(jumpsRead ? gestured.jumpPresses : movement.jumps)
  const crouches = positiveOrNull(gestured.crouches)
  const melee = positiveOrNull(gestured.melee)
  const throwStarts = positiveOrNull(gestured.throwStarts)
  const moveMs = positiveOrNull(movement.moveMs)
  const reloaded = playerReloadsAt(s.reloads, frame)
  const reloads = positiveOrNull(reloaded.count)
  return {
    identity: identityOf(stats, s.player.board),
    since: sinceOf(stats, estimates.score, estimates.rank),
    kills: killsViewOf(killBreakdownAt(s.kills, frame), s.weaponName),
    shots: shotsViewOf(estimates.shots, s.doc, s.locale),
    grenadesThrown: throwsPickups.grenadesThrown.flatMap((g) => {
      const name = catalogText(s.doc.grenadeLabels?.[g.rank], s.locale)
      return name ? [{ name, count: g.count }] : []
    }),
    pickups:
      weaponsPicked === null && grenadesPicked === null && equipmentTaken === null
        ? null
        : { weapons: weaponsPicked, grenades: grenadesPicked, equipment: equipmentTaken },
    equipment: equipment?.families ?? [],
    medals: medalGroupsOf(stats.medals, s.doc),
    gestures: [sprintMs, moveMs, jumps, crouches, melee, throwStarts, reloads].every((v) => v === null)
      ? null
      : {
          sprintMs,
          moveMs,
          moveEstimated: moveMs !== null && movement.moveEstimated,
          jumps,
          jumpsEstimated: !jumpsRead,
          crouches,
          melee,
          throwStarts,
          gesturesMinimum: (melee !== null || throwStarts !== null) && gestured.minimum,
          reloads,
          reloadsMinimum: reloads !== null && reloaded.minimum,
        },
  }
}
