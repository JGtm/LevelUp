/**
 * killFeedLogic.ts — LE FIL DES ÉLIMINATIONS SUR L'HORLOGE DU REJEU.
 *
 * DEUX HORLOGES, ET C'EST TOUT LE SUJET. Les events servis par la Match View sont recalés
 * sur le début du GAMEPLAY (`correctMatchViewEventsT0`) : leur ajouter `t0Ms` — le T0 RÉEL
 * du match, tiré de `match_registry.real_start_time` — reconstruit exactement l'horloge du
 * film. L'artefact de rejeu, lui, cale sa frame 0 sur le PREMIER PAQUET DE POSITION du
 * film, un instant qui varie de 3,6 s à 39,8 s selon le match (chargement et mise en
 * place). Il reste donc UN décalage entre les deux, et un seul.
 *
 * CE DÉCALAGE EST DÉSORMAIS PUBLIÉ PAR L'ARTEFACT (`originMs`, schéma v4, lu par la seule
 * horloge de la page — `model/replayClock`) : c'est
 * l'instant de la frame 0 sur l'horloge du fil, mesuré hors ligne comme la différence de
 * deux en-têtes de paquet du même film (cf. Go `internal/games/halo_infinite/film/replay/origin.go`). Le
 * recalage nominal est donc une SOUSTRACTION, `alignFeedByOrigin` :
 *
 *     replayMs = event_time_ms + t0Ms − originMs
 *
 * CE QUE ÇA REMPLACE, ET POURQUOI. Le chemin précédent (`alignFeedToTracks`, 2026-08-14)
 * MESURAIT ce décalage dans le navigateur, en appariant les kills aux fins de vie de leurs
 * victimes : médiane +3 678 ms sur 000d5950, +10 589 ms sur 64e8adfa, +39 856 ms sur
 * e94163af. Les mêmes valeurs sortent de l'artefact à 20-70 ms près — mais l'appariement
 * EXIGE des victimes nommées, et il n'y en a aucune sur les matchs que `killer_victim_pairs`
 * ne couvre pas (témoin 606d9844 : 35 kills, 0 victime nommée, aucun recalage possible).
 * L'origine publiée, elle, ne dépend d'aucune couverture.
 *
 * IL RESTE COMME REPLI, et seulement là : artefact antérieur au schéma v4, ou origine que
 * le producteur a refusé d'établir (chunk illisible, témoin contradictoire — il ne publie
 * alors rien plutôt qu'une origine douteuse).
 *
 * LE FIL EST PERMANENT (verdict utilisateur 2026-08-13, aligné POC) : il garde TOUT
 * depuis le début du match, le plus récent en tête, et défile pour remonter aux frags
 * anciens. Aucune fenêtre, aucune rémanence — l'éphémère précédent faisait perdre le fil.
 *
 * LES MORTS SANS TUEUR (suicides, chutes, sorties) font leur propre ligne NEUTRE, à UNE condition : le film
 * établit la mort. Une fin de vie close qu'aucun kill ne revendique n'a une ligne que si elle est prouvée
 * (`ReplayDeath.proven` : lâcher de commande, compte à rebours de réapparition, cf. `model/lifeEndProof`)
 * ou typée (`kind`, `doc.neutralDeaths`) : c'est `isDeathLine`, appliqué par `buildFeedEntries`. Une fin de
 * manche (corps supprimé encore commandé), un départ suivi d'un retour ou un document sans aucun signal ne
 * donnent AUCUNE ligne : le fil n'affirme pas une mort que le film n'établit pas. L'appariement par victime
 * garantit qu'une mort déjà servie par une ligne de kill n'est JAMAIS doublée. Le DÉPART d'un joueur
 * (`model/departureLogic`) n'en fait aucune non plus : son corps supprimé n'est pas une fin de vie à dire.
 *
 * CE QUE LE CLIENT NE PEUT PAS DÉDUIRE DE CES MORTS, c'est DE QUOI le joueur est mort :
 * cela se lit dans le film, hors ligne. Le document le publie (`doc.neutralDeaths`, schéma
 * v5) et `attachDeathKinds` le pose sur la ligne, sur la MÊME horloge que le reste du fil.
 * Une mort dont le type n'est pas établi garde son repère neutre — jamais l'icône d'une
 * autre mort.
 *
 * LES MÉDAILLES viennent des mêmes highlight events (event_type `medal`), identité
 * résolue côté backend (label/description locale-aware + visuel). Une médaille se
 * rattache au kill du MÊME acteur à moins de 500 ms — mesure sur le témoin : 42 des 44
 * médailles s'y rattachent, les 2 restantes s'affichent seules plutôt que d'être forcées
 * (même règle que le POC).
 *
 * Pas de React : logique pure, testée (killFeedLogic.test.ts).
 */
import type { KillEvent } from '@/features/match-view/_momentum'

import { attachEliminationMarks, type FragMarks } from './eliminationMarks'
import { attachMedals } from './feedMedals'
import type { MedalEvent } from './medalEvent'
import type { ObjectiveFeedStat } from './objectiveFeedLogic'
import { departuresOf, documentHorizonFrame, SURVIVOR_GRACE_MS } from './departureLogic'
import { matchKickoffMs } from '@/lib/replay/matchClock'

import { countdownStartsByXuid, deadLivesOf, lifeEndProof } from './lifeEndProof'
import { replayClock, type ReplayClock } from './replayClock'
import { frameToMs, msToFrames, trackWindow } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'

export type { MedalEvent, MedalSpriteCut } from './medalEvent'

/**
 * Un kill placé sur l'axe de temps du rejeu.
 *
 * SANS `ally`, ET C'EST UN VERROU (2026-10-06) : le drapeau que la vue match cuit dans
 * `KillEvent` vient de la feuille ; sur la page Rejeu, l'allégeance d'un acteur se lit dans le
 * FILM (`FilmAllegiance.ofXuid`). Le retirer du type rend une relecture du drapeau impossible à
 * compiler, au lieu de la laisser à la vigilance d'une relecture.
 */
export interface ReplayKill extends Omit<KillEvent, 'ally'> {
  /** Instant du kill sur l'AXE DU REJEU, en millisecondes depuis la frame 0 du document. */
  replayMs: number
  /** Les médailles décrochées par le tueur sur ce kill (±500 ms), dans l'ordre du fil. */
  medals: MedalEvent[]
  /**
   * Les marques VRAIES de l'élimination du tableau des scores que cette ligne désigne (tir à la tête, frag parfait),
   * posées par `attachEliminationMarks` depuis le document. Absent = aucune marque vraie : la ligne n'a pas d'icône,
   * qu'elle soit fausse ou inconnue.
   */
  fragMarks?: FragMarks
  /**
   * Le nom du TUEUR quand la feuille de match ne le connaît pas : une élimination d'un bot, lue dans le film
   * (`botKillFeed`), porte le nom que le roster lui donne. Absent pour un humain, dont le nom vient de la feuille.
   */
  killerGamertag?: string
}

/**
 * Une ligne du fil : un kill (avec ses médailles rattachées), OU une médaille seule, OU
 * une mort neutre — jamais deux à la fois. La médaille seule existe parce que forcer un
 * rattachement lointain accrocherait la médaille au mauvais kill ; la mort neutre parce
 * qu'une mort sans tueur crédité reste une mort que le fil doit dire.
 */
export interface ReplayFeedEntry {
  /** Clé stable de rendu. */
  key: string
  /** Instant de la ligne sur l'axe du rejeu. */
  replayMs: number
  kill: ReplayKill | null
  medal: MedalEvent | null
  death: ReplayDeath | null
  /**
   * Ligne d'ENTRÉE/SORTIE de partie, dérivée des bornes de vie (cf. presenceFeed.ts,
   * 2026-09-02). Optionnel : seules les lignes fusionnées par `mergeFeedWithPresence`
   * le portent — ce fichier n'en produit jamais.
   */
  presence?: import('./presenceFeed').PresenceEvent | null
  /**
   * Ligne d'ÉVÉNEMENT (objectif, prise d'arme ou de bonus, montée en véhicule), assemblée par
   * `withEventLines` pour la seule liste AFFICHÉE. Ce fichier n'en produit jamais : `model.feed`
   * n'en porte aucune, la frise et les effets de mort ne les voient donc pas.
   */
  event?: import('./feedEventLines').FeedEventLine | null
  /**
   * Posé par `withEventLines` sur la copie d'une ligne de FRAG dont le film dit que la victime
   * portait le drapeau : la ligne d'objectif « éliminé un porteur » s'y replie en badge. Ce fichier
   * ne le pose jamais, et `model.feed` n'en porte aucun.
   */
  flagCarrierKill?: true
  /**
   * Posé par `withEventLines` sur la copie d'une ligne de FRAG : les éliminations liées à l'objectif que le film date
   * sur ce frag (`OBJECTIVE_KILL_STATS`, hors « porteur éliminé » qui a son drapeau), repliées en infobulle de la
   * ligne. Ce fichier ne le pose jamais, et `model.feed` n'en porte aucun.
   */
  objectiveKills?: readonly ObjectiveFeedStat[]
}

/**
 * toReplayKills recale les kills sur l'horloge BRUTE du film et les trie
 * chronologiquement. C'est le dernier repli, quand aucun document n'est disponible — le
 * chemin nominal est `alignFeedByOrigin` (cf. en-tête).
 *
 * `t0Ms` vaut 0 quand le countdown est inconnu : la correction T0 n'a alors pas eu lieu
 * non plus côté events, et ne rien ajouter est exactement juste.
 */
export function toReplayKills(kills: KillEvent[], t0Ms: number): ReplayKill[] {
  const offset = matchKickoffMs(t0Ms)
  return kills
    .map((k) => ({ ...k, replayMs: k.tMs + offset, medals: [] as MedalEvent[] }))
    .sort((a, b) => a.replayMs - b.replayMs)
}

/**
 * Tolérance d'appariement d'un kill à une fin de vie de sa victime, en ms, APRÈS
 * correction du décalage médian mesuré. Les paires justes se groupent à ±150 ms de la
 * médiane (87/91 sur 000d5950) et deux vies d'un même joueur sont séparées d'au moins un
 * délai de réapparition (~8 s mesurés) : 2 s ne peut ni rater une vraie paire ni en
 * confondre deux.
 */
export const KILL_MATCH_TOL_MS = 2_000

/**
 * Fenêtre de veto d'une ligne de mort neutre autour d'un kill SANS victime nommée : tant
 * que la couverture killer_victim_pairs est partielle, un kill non attribué peut être
 * celui de cette mort — on ne double jamais une mort qui a peut-être déjà sa ligne.
 */
export const NEUTRAL_DEATH_VETO_MS = 4_000

/** Une mort SANS ligne de kill (suicide, chute, sortie), lue dans les pistes du film. */
export interface ReplayDeath {
  /** Instant de la fin de vie sur l'horloge du rejeu — le même que le flash de fiche. */
  replayMs: number
  xuid: string
  /**
   * Le TYPE de mort, quand le document l'établit : `environment` (chute, hors-limites) ou
   * `suicide` (le joueur s'est tué avec sa propre source de dégât). Vide = NON ÉTABLI, et la
   * ligne garde alors son repère neutre — jamais l'icône d'une autre mort.
   */
  kind: string
  /** Pictogramme du type et masque à teindre. Vides en même temps que `kind`. */
  img: string
  tinted: boolean
  /**
   * Le film PROUVE que cette fin de vie est une mort (lâcher de commande du corps, ou début du compte à
   * rebours de réapparition du joueur : `model/lifeEndProof`). Faux sur une fin de manche, qui supprime le
   * corps encore commandé sans l'un ni l'autre, et sur un document qui ne publie aucun des deux signaux.
   */
  proven: boolean
}

/**
 * Une ligne « mort » sans tueur ne s'écrit que si le film la PROUVE (`proven`) ou en donne le type (`kind`). Une fin de vie
 * que rien ne prouve (corps supprimé en fin de manche, départ suivi d'un retour) n'est pas dite : le fil n'affirme pas une
 * mort que le film n'établit pas.
 */
function isDeathLine(d: ReplayDeath): boolean {
  return d.proven || d.kind !== ''
}

/** Le fil recalé : kills alignés, morts neutres, décalage appliqué. */
export interface AlignedFeed {
  kills: ReplayKill[]
  deaths: ReplayDeath[]
  /**
   * Décalage retranché à l'horloge du fil pour l'amener sur l'axe du rejeu, en ms :
   * l'ORIGINE publiée par l'artefact sur le chemin nominal, le décalage médian MESURÉ
   * (`event_time_ms + t0Ms − fin de vie`) sur le repli. Null quand rien n'est corrigible —
   * ni origine publiée, ni aucune paire (victime, fin de vie) à mesurer.
   *
   * Les lignes qui ne sont pas des kills (médailles seules) s'en servent pour rester sur la
   * même horloge que leurs voisines.
   */
  offsetMs: number | null
}

/** Une fin de vie candidate à l'appariement — interne à l'alignement. */
interface LifeEnd {
  xuid: string
  endMs: number
  /** Close AVANT l'horizon du document : une vraie mort, pas un survivant. */
  closed: boolean
  /** Le film prouve que cette fin de vie est une mort (`lifeEndProof` non nul). */
  proven: boolean
  /** Dernière vie d'un joueur parti (`model/departureLogic`) : une fin de vie qui n'est pas une mort, jamais « close ». */
  departure: boolean
  used: boolean
}

/**
 * alignFeed pose le fil sur l'axe du rejeu. C'est le POINT D'ENTRÉE unique du recalage :
 * l'horloge de la page quand elle est établie, l'appariement statistique sinon.
 *
 * LE FIL EST LA SEULE SURFACE QUI MESURE, et c'est une exception NOMMÉE dans la politique
 * d'horloge de la page (`model/replayClock`) : lui seul dispose d'une seconde source pour
 * l'origine — l'appariement des kills aux fins de vie de leurs victimes — et cette mesure
 * est étayée (cf. l'en-tête de ce fichier). Le repli n'est donc pas un ancien chemin qu'on
 * aurait oublié de retirer : un artefact antérieur au schéma v4 n'a pas d'origine, et le
 * producteur REFUSE d'en publier une lorsqu'il ne peut pas l'établir (cf. origin.go). Dans
 * ces deux cas, la mesure par appariement reste la moins fausse — quand le match a des
 * victimes nommées.
 */
export function alignFeed(
  kills: KillEvent[],
  t0Ms: number,
  doc: ReplayDocumentReady,
  botKills: readonly ReplayKill[] = [],
): AlignedFeed {
  const clock = replayClock(doc)
  const feed = clock
    ? alignFeedByOrigin(kills, t0Ms, doc, clock, botKills)
    : alignFeedToTracks(kills, t0Ms, doc, botKills)
  // LE TYPE DE MORT SE POSE ICI, une seule fois pour les deux recalages : il dépend du
  // décalage, et le décalage n'est connu qu'une fois le recalage choisi. Le poser dans
  // chacune des deux branches en ferait deux copies qui divergeraient.
  attachDeathKinds(feed.deaths, doc, feed.offsetMs)
  return feed
}

/**
 * alignFeedByOrigin — LE CHEMIN NOMINAL : une soustraction, pas un appariement.
 *
 * `replayMs = event_time_ms + t0Ms − originMs`, appliqué à TOUS les kills, qu'ils portent
 * une victime nommée ou non. Aucune couverture n'est requise, aucun kill n'est laissé sur
 * une autre horloge que ses voisins.
 *
 * LES MORTS NEUTRES restent déduites des pistes, parce que rien d'autre ne les porte : une
 * fin de vie close qu'aucun kill ne revendique est une mort que le fil doit dire. Deux
 * gardes, identiques à celles du repli : un kill de la MÊME victime à moins de
 * `KILL_MATCH_TOL_MS` consomme la fin de vie ; un kill SANS victime nommée à moins de
 * `NEUTRAL_DEATH_VETO_MS` lui met un veto — tant que `killer_victim_pairs` est partielle,
 * ce kill peut être celui de cette mort, et on ne double jamais une mort déjà servie.
 *
 * `botKills` : les éliminations d'un bot (`botKillFeed`), déjà sur l'axe du rejeu. Elles entrent avec les autres
 * dans l'appariement aux fins de vie : la mort que revendique un bot n'est pas écrite une seconde fois « X mort ».
 */
export function alignFeedByOrigin(
  kills: KillEvent[],
  t0Ms: number,
  doc: ReplayDocumentReady,
  clock: ReplayClock,
  botKills: readonly ReplayKill[] = [],
): AlignedFeed {
  const offset = matchKickoffMs(t0Ms)
  const aligned: ReplayKill[] = [
    ...kills.map((k) => ({
      ...k,
      replayMs: clock.filmMsOfMatchMs(k.tMs + offset),
      medals: [] as MedalEvent[],
    })),
    ...botKills.map((k) => ({ ...k, medals: [] as MedalEvent[] })),
  ].sort((a, b) => a.replayMs - b.replayMs)

  const ends = lifeEndsOf(doc)
  claimLifeEnds(aligned, ends)
  const unattributed = aligned.filter((k) => !k.victimXuid)
  const deaths: ReplayDeath[] = []
  for (const e of ends) {
    if (!e.closed || e.used) continue
    if (unattributed.some((k) => Math.abs(k.replayMs - e.endMs) <= NEUTRAL_DEATH_VETO_MS)) continue
    deaths.push(neutralDeath(e))
  }
  deaths.sort((a, b) => a.replayMs - b.replayMs)
  return { kills: aligned, deaths, offsetMs: clock.originMs }
}

/**
 * claimLifeEnds consomme, pour chaque kill à victime nommée, la fin de vie de cette victime la plus proche de lui
 * (à `KILL_MATCH_TOL_MS` près) : une mort déjà servie par une ligne de kill n'en refait jamais une seconde.
 */
function claimLifeEnds(kills: readonly ReplayKill[], ends: readonly LifeEnd[]): void {
  for (const k of kills) {
    if (!k.victimXuid) continue
    let best: LifeEnd | null = null
    let bestScore = Number.POSITIVE_INFINITY
    for (const e of ends) {
      if (e.used || e.xuid !== k.victimXuid) continue
      const score = Math.abs(k.replayMs - e.endMs)
      if (score < bestScore) {
        bestScore = score
        best = e
      }
    }
    if (best && bestScore <= KILL_MATCH_TOL_MS) best.used = true
  }
}

/**
 * neutralDeath fabrique une ligne de mort neutre SANS type, qui porte la preuve de mort de sa fin de vie. Le type est posé après coup par
 * `attachDeathKinds`, une fois le décalage du fil connu — lui seul permet de rapprocher
 * l'horloge du document (où le type est daté) de l'axe du rejeu (où la ligne vit).
 */
function neutralDeath(e: LifeEnd): ReplayDeath {
  return { replayMs: e.endMs, xuid: e.xuid, kind: '', img: '', tinted: false, proven: e.proven }
}

/**
 * attachDeathKinds pose sur chaque mort neutre le TYPE que le document lui donne — chute /
 * hors-limites, ou sa propre source de dégât.
 *
 * CE QUE LE CLIENT NE PEUT PAS DÉDUIRE, ET POURQUOI CETTE JOINTURE EXISTE. Le fil sait déjà
 * QUI est mort et QUAND (une fin de vie qu'aucun kill ne revendique). Ce qu'il ne peut pas
 * savoir, c'est DE QUOI : cela se lit dans le composant dead-state du film, hors ligne. Le
 * document publie donc ces morts avec leur type — et sur SON horloge, celle du fil.
 *
 * LE RECALAGE EST LE MÊME QUE POUR LE RESTE DU FIL, et il doit l'être : `feedMs − offsetMs`,
 * exactement ce que subissent les kills et les médailles seules. Une entrée posée sur une
 * autre horloge que la ligne qu'elle décore ne la rencontrerait jamais.
 *
 * L'APPARIEMENT EST CONTRAINT DES DEUX CÔTÉS : même xuid, et moins de `KILL_MATCH_TOL_MS`
 * d'écart — la même tolérance que l'appariement d'un kill à la fin de vie de sa victime, et
 * pour la même raison (deux vies d'un même joueur sont séparées d'au moins un délai de
 * réapparition). Chaque entrée ne sert qu'UNE fois. Rien ne se pose sans appariement : une
 * ligne sans type garde son repère neutre, JAMAIS l'icône d'une autre mort.
 */
export function attachDeathKinds(
  deaths: ReplayDeath[],
  doc: ReplayDocumentReady,
  offsetMs: number | null,
): void {
  if (deaths.length === 0 || doc.neutralDeaths.length === 0) return
  const shift = offsetMs ?? 0
  const used = new Set<number>()
  for (const d of deaths) {
    let bestIdx = -1
    let bestScore = KILL_MATCH_TOL_MS + 1
    doc.neutralDeaths.forEach((n, i) => {
      if (used.has(i) || n.xuid !== d.xuid) return
      const score = Math.abs(d.replayMs - (n.feedMs - shift))
      if (score < bestScore) {
        bestScore = score
        bestIdx = i
      }
    })
    if (bestIdx < 0) continue
    used.add(bestIdx)
    const n = doc.neutralDeaths[bestIdx]
    d.kind = n.kind
    d.img = n.img ?? ''
    d.tinted = n.tinted ?? false
  }
}

/**
 * lifeEndsOf relit les fins de vie des pistes et dit lesquelles sont CLOSES avant
 * l'horizon du document (une vie qui se ferme dans les dernières secondes est un survivant
 * de fin de partie, pas une mort), lesquelles le film PROUVE comme des morts (`lifeEndProof`) et
 * lesquelles sont le DÉPART d'un joueur (`model/departureLogic` : jamais closes, donc jamais une
 * ligne de mort). Partagé par les deux recalages : la définition d'une
 * fin de vie ne doit pas dépendre du chemin qui la lit.
 */
function lifeEndsOf(doc: ReplayDocumentReady): LifeEnd[] {
  const ends: LifeEnd[] = []
  const { starts } = countdownStartsByXuid(doc)
  const dead = deadLivesOf(doc)
  const departures = departuresOf(doc)
  for (const tr of doc.tracks) {
    if (!tr.xuid || tr.points.length === 0) continue
    const proven = lifeEndProof(tr, doc, starts, dead) !== null
    const left = departures.get(tr.xuid)
    const departure = left?.deletedBody === true && left.life === tr
    const endMs = frameToMs(trackWindow(tr).end, doc)
    ends.push({ xuid: tr.xuid, endMs, closed: false, proven, departure, used: false })
  }
  const graceFrame = Math.max(0, documentHorizonFrame(doc) - msToFrames(SURVIVOR_GRACE_MS, doc))
  const graceMs = frameToMs(graceFrame, doc)
  for (const e of ends) e.closed = e.endMs < graceMs && !e.departure
  return ends
}

/**
 * alignFeedToTracks recale les kills sur le référentiel des PISTES — celui qui date le
 * flash des fiches — et en déduit les morts neutres. C'est le REPLI (cf. `alignFeed`) :
 * il n'est employé que lorsque l'artefact ne publie pas son origine.
 *
 * DEUX PASSES, TOUTES DEUX MESURÉES :
 *  1. le décalage médian par match (appariement ordonné kill↔fin de vie par victime —
 *     la médiane résiste aux vies non publiées par le film) ;
 *  2. l'appariement au plus proche une fois le décalage retranché, chaque fin de vie
 *     consommée UNE fois. Un kill apparié est posé SUR la fin de vie de sa victime
 *     (même instant que le flash) ; un kill inappariable est corrigé du décalage médian ;
 *     sans aucune mesure (aucune victime nommée), l'horloge brute reste la moins fausse.
 *
 * Les MORTS NEUTRES ne sortent que d'un document où l'appariement a eu lieu : sans
 * victimes nommées, impossible de garantir qu'une fin de vie n'a pas déjà sa ligne.
 */
export function alignFeedToTracks(
  kills: KillEvent[],
  t0Ms: number,
  doc: ReplayDocumentReady,
  botKills: readonly ReplayKill[] = [],
): AlignedFeed {
  const offset = matchKickoffMs(t0Ms)
  const ends = lifeEndsOf(doc)

  // PASSE 1 — la mesure : fins de vie et kills d'une même victime, triés, appariés par
  // rang. La médiane des écarts est le décalage du document (robuste aux vies que le
  // film n'a pas publiées : elles décalent des rangs, pas la moitié des paires).
  const rawKills = kills.map((k) => ({ k, raw: k.tMs + offset }))
  const endsByXuid = new Map<string, number[]>()
  for (const e of ends) {
    const list = endsByXuid.get(e.xuid)
    if (list) list.push(e.endMs)
    else endsByXuid.set(e.xuid, [e.endMs])
  }
  const killsByVictim = new Map<string, number[]>()
  for (const { k, raw } of rawKills) {
    if (!k.victimXuid) continue
    const list = killsByVictim.get(k.victimXuid)
    if (list) list.push(raw)
    else killsByVictim.set(k.victimXuid, [raw])
  }
  const dts: number[] = []
  for (const [xuid, kts] of killsByVictim) {
    const es = (endsByXuid.get(xuid) ?? []).slice().sort((a, b) => a - b)
    kts.sort((a, b) => a - b)
    for (let i = 0; i < Math.min(kts.length, es.length); i++) dts.push(kts[i] - es[i])
  }
  dts.sort((a, b) => a - b)
  const offsetMs = dts.length > 0 ? dts[Math.floor(dts.length / 2)] : null

  // PASSE 2 — l'appariement : au plus proche une fois le décalage retranché, dans
  // l'ordre chronologique, chaque fin de vie servie une seule fois.
  const aligned: ReplayKill[] = []
  for (const { k, raw } of [...rawKills].sort((a, b) => a.raw - b.raw)) {
    let best: LifeEnd | null = null
    let bestScore = Number.POSITIVE_INFINITY
    if (k.victimXuid && offsetMs !== null) {
      for (const e of ends) {
        if (e.used || e.xuid !== k.victimXuid) continue
        const score = Math.abs(raw - e.endMs - offsetMs)
        if (score < bestScore) {
          bestScore = score
          best = e
        }
      }
    }
    if (best && bestScore <= KILL_MATCH_TOL_MS) {
      best.used = true
      aligned.push({ ...k, replayMs: best.endMs, medals: [] })
    } else {
      aligned.push({ ...k, replayMs: raw - (offsetMs ?? 0), medals: [] })
    }
  }
  // LES ÉLIMINATIONS D'UN BOT sont déjà sur l'axe du rejeu : elles ne servent pas la mesure du décalage, et
  // revendiquent leurs fins de vie après les kills de la base.
  const fromBots = botKills.map((k) => ({ ...k, medals: [] as MedalEvent[] }))
  claimLifeEnds(fromBots, ends)
  aligned.push(...fromBots)
  aligned.sort((a, b) => a.replayMs - b.replayMs)

  // MORTS NEUTRES : les fins de vie closes qu'aucun kill n'a consommées — sous garde
  // d'appariement effectif, et sous veto d'un kill sans victime au voisinage.
  const deaths: ReplayDeath[] = []
  if (offsetMs !== null) {
    const unattributed = aligned.filter((k) => !k.victimXuid)
    for (const e of ends) {
      if (!e.closed || e.used) continue
      const vetoed = unattributed.some((k) => Math.abs(k.replayMs - e.endMs) <= NEUTRAL_DEATH_VETO_MS)
      if (!vetoed) deaths.push(neutralDeath(e))
    }
    deaths.sort((a, b) => a.replayMs - b.replayMs)
  }
  return { kills: aligned, deaths, offsetMs }
}

/**
 * buildFeedEntries assemble le fil : kills recalés par `alignFeed` quand le document est
 * fourni (origine publiée, appariement en repli), morts neutres en
 * lignes propres, médailles rattachées au kill du même acteur le plus proche
 * (±`MEDAL_ATTACH_MS` de `feedMedals`, sur l'horloge gameplay commune aux deux sources), médailles
 * orphelines en lignes seules. Trié chronologiquement.
 *
 * `botKills` : les éliminations d'un bot (`botKillFeed`), que la base ne porte pas et que le fil écrit comme celles
 * d'un humain.
 *
 * Sans document (tests, appels historiques) : recalage brut `+t0Ms`, aucune mort neutre.
 */
export function buildFeedEntries(
  kills: KillEvent[],
  medals: MedalEvent[],
  t0Ms: number,
  doc?: ReplayDocumentReady | null,
  botKills: readonly ReplayKill[] = [],
): ReplayFeedEntry[] {
  const alignedFeed: AlignedFeed =
    doc && doc.tracks.length > 0
      ? alignFeed(kills, t0Ms, doc, botKills)
      : {
          kills: [...toReplayKills(kills, t0Ms), ...botKills.map((k) => ({ ...k, medals: [] as MedalEvent[] }))].sort(
            (a, b) => a.replayMs - b.replayMs,
          ),
          deaths: [],
          offsetMs: null,
        }
  const rk = alignedFeed.kills
  const offset = matchKickoffMs(t0Ms)
  const alone = attachMedals(rk, medals)
  attachEliminationMarks(rk, doc)
  const entries: ReplayFeedEntry[] = rk.map((k, i) => ({
    key: `k-${k.xuid}-${k.replayMs}-${i}`,
    replayMs: k.replayMs,
    kill: k,
    medal: null,
    death: null,
  }))
  alone.forEach((m, i) => {
    entries.push({
      key: `m-${m.xuid}-${m.tMs}-${i}`,
      // La médaille seule suit la même correction de décalage que les kills : une ligne
      // du fil ne vit pas sur une autre horloge que ses voisines.
      replayMs: m.tMs + offset - (alignedFeed.offsetMs ?? 0),
      kill: null,
      medal: m,
      death: null,
    })
  })
  alignedFeed.deaths.filter(isDeathLine).forEach((d, i) => {
    entries.push({
      key: `d-${d.xuid}-${d.replayMs}-${i}`,
      replayMs: d.replayMs,
      kill: null,
      medal: null,
      death: d,
    })
  })
  return entries.sort((a, b) => a.replayMs - b.replayMs)
}

/**
 * killsOfFeed — LES KILLS DU FIL, DÉJÀ RECALÉS.
 *
 * POURQUOI CETTE EXTRACTION EXISTE (registre 2026-09-05, J2). Le recalage est assemblé une
 * seule fois, dans la page (`buildFeedEntries`), et le commentaire de la route l'écrit :
 * « LE FIL ALIGNÉ, ASSEMBLÉ ICI ET NULLE PART AILLEURS ». Deux consommateurs en aval — les
 * effets de mort de la carte et la piste sonore — le refaisaient pourtant en repartant des
 * kills BRUTS : quatre exécutions du même recalage par chargement, et surtout deux chemins
 * qui divergeraient le jour où le canvas ne recevrait plus exactement les mêmes kills. Ils
 * prennent désormais leurs instants ICI, sur le fil lui-même.
 *
 * L'ordre est celui du fil, donc chronologique : `buildFeedEntries` trie sur `replayMs`.
 */
export function killsOfFeed(entries: readonly ReplayFeedEntry[]): ReplayKill[] {
  const out: ReplayKill[] = []
  for (const e of entries) if (e.kill) out.push(e.kill)
  return out
}

/**
 * feedAt rend les lignes déjà survenues à l'instant `nowMs` du rejeu, de la plus récente
 * à la plus ancienne — le fil COMPLET, sans fenêtre : les lignes passées restent, le
 * défilement fait le reste.
 *
 * `entries` DOIT être trié (sortie de `buildFeedEntries`) : la coupe s'arrête au premier
 * élément postérieur à l'instant courant.
 */
export function feedAt(entries: ReplayFeedEntry[], nowMs: number): ReplayFeedEntry[] {
  const out: ReplayFeedEntry[] = []
  for (let i = entries.length - 1; i >= 0; i--) {
    const e = entries[i]
    if (e.replayMs > nowMs) continue
    out.push(e)
  }
  return out
}
