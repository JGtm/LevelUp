/**
 * replayModel — LA JOINTURE DE L'ARTEFACT ET DE LA VUE MATCH, ÉCRITE UNE FOIS.
 *
 * DEUX SOURCES, DEUX RÔLES (le commentaire que la route portait, et qui reste vrai). Le FILM
 * porte ce qui s'est passé et l'identifie par XUID ; la BASE porte qui sont les gens.
 * L'artefact ne mélange pas les deux — la jointure se fait ici, sur le xuid, la seule clé qui
 * ne suppose rien (surtout pas un ordre).
 *
 * POURQUOI CE MODULE EXISTE (registre 2026-09-05, W1). La page de rejeu tenait cette jointure
 * dans une douzaine de `useMemo` empilés au sommet de sa route : chacun juste, aucun testable
 * sans monter React et un routeur, et l'ordre des dépendances entre eux (l'horloge avant la
 * fenêtre, la fenêtre avant la présence, la présence avant le fil) n'était lisible qu'en
 * suivant les tableaux de dépendances à l'oeil. La jointure est désormais une fonction PURE,
 * `buildReplayModel`, que `useReplayModel` se contente de mémoïser.
 *
 * L'ORDRE DES ÉTAGES EST UNE CONTRAINTE, PAS UNE MISE EN PAGE :
 *
 *   0. le POINT DE VUE (`viewpoint`, 2026-09-06) : par les yeux de qui on regarde. Il précède
 *      tout le reste parce que l'identité et les marques en dépendent ;
 *   1. le SCOREBOARD, d'où sortent l'identité (`identity`) et les marques (`marks`) ;
 *   2. l'HORLOGE (`clock`), qui ne dépend que de l'artefact et du countdown ;
 *   3. la FENÊTRE de gameplay (`window`), qui exige l'horloge ET la durée jouable ;
 *   4. le ROSTER (`players`), jointure du film et du scoreboard, et l'ALLÉGEANCE (`allegiance`)
 *      qu'il donne avec le point de vue : l'équipe du film de chacun, comparée à la sienne ;
 *   5. le FIL (`feed`), qui exige les quatre précédents — c'est lui qui porte le recalage,
 *      ASSEMBLÉ ICI ET NULLE PART AILLEURS (cf. `killFeedLogic`, et le garde-rail de J2).
 *
 * CE QUI N'EST PAS DANS LE MODÈLE, ET POURQUOI. Le fond de carte et les zones nommées viennent
 * de trois AUTRES requêtes, pas de la vue match : ils ne relèvent pas de cette jointure-ci. Le
 * son de fin de partie et la cascade de couleur d'équipe dépendent de la LANGUE et de
 * l'affichage : ils restent à la page.
 *
 * Zéro dépendance React : testable en pur (`replayModel.test.ts`).
 */
import { collectKillEvents, type KillEvent } from '@/features/match-view/_momentum'
import { meXUIDOf, resolveXuidMeta } from '@/features/match-view/xuidMeta'
import type { MatchScoreboardRow } from '@/lib/api/types'
import { FALLBACK_LOCALE, type Locale } from '@/lib/i18n/locale'
import { matchKickoffMs } from '@/lib/replay/matchClock'

import { botKillsForFeed } from './botKillFeed'
import { docWeaponNamesByKey, localizeKillWeapons } from './docWeaponNames'
import { clampFragsToWindowEnd } from './feedWindowClamp'
import {
  buildFeedEntries,
  type MedalEvent,
  type ReplayFeedEntry,
} from './killFeedLogic'
import { buildFilmAllegiance, NO_ALLEGIANCE, type FilmAllegiance } from '../../../lib/replay/filmAllegiance'
import { buildPlayerMarks, type PlayerMarkKind } from '../../../lib/replay/playerMarks'
import { mergeFeedWithPresence, presenceEntries } from './presenceFeed'
import { readMatchMedals } from './matchMedals'
import { buildReplayMedia } from './replayMediaLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayMatchContext } from '../../../lib/replay/replayMatchContext'
import type { ReplayMediaItem } from './replayTimelineTracksLogic'
import { replayWindow, type ReplayWindowBounds } from './replayWindow'
import { frameToMs } from '../../../lib/replay/replayLogic'
import { buildPlayers, type ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { finalScoreFromHeader, type FinalScoreReading } from './victoryLogic'
import { replayClock, type ReplayClock } from './replayClock'

/**
 * Ce que le modèle lit du contexte joueur : la liste d'amis DU JOUEUR consulté,
 * et rien d'autre. Décrit structurellement, pour que ce module ne dépende pas de
 * la feature des amis.
 */
export interface ReplayModelSettings {
  friendGamertags?: readonly string[] | null
  /** Langue des libellés de médaille lus dans le document ; la langue par défaut quand elle manque. */
  locale?: Locale
}

/** La page de rejeu, jointe. Tous les champs sont dérivés — rien n'est mutable ici. */
export interface ReplayModel {
  /** Le tableau de score du match, jamais nul : `[]` quand la vue match n'est pas là. */
  scoreboard: MatchScoreboardRow[]
  /**
   * PAR LES YEUX DE QUI cette page se regarde (2026-09-06) : le joueur choisi, à défaut celui
   * de la page, `null` si le tableau de score ne nomme personne. C'est la valeur que les
   * surfaces hors modèle — écran de fin, calques d'objectif, export — reçoivent en paramètre,
   * pour qu'aucune d'elles ne la redécouvre de son côté.
   */
  viewpoint: string | null
  /**
   * Gamertag de chaque xuid de la feuille : les NOMS du fil, et le filtre des kills de la base
   * (`collectKillEvents` écarte un acteur absent de la feuille). JAMAIS L'ALLÉGEANCE : son
   * drapeau `ally` vient de la feuille, et la page Rejeu ne le lit pas — la sienne vient du film
   * (`allegiance`). Le TYPE ne porte que le gamertag : relire le drapeau ne compile pas.
   */
  identity: ReadonlyMap<string, { gamertag: string }>
  /**
   * ALLIÉ OU ADVERSE, LU DANS LE FILM (2026-10-06) : l'équipe du film de chaque joueur comparée à
   * celle du point de vue (`filmAllegiance.ts`). Construite UNE fois ici ; toutes les surfaces
   * d'encre de la page la reçoivent — aucune ne la recalcule.
   */
  allegiance: FilmAllegiance
  /** Marques d'identité (moi, ami) par xuid : forme du point sur la carte, glyphe au fil. */
  marks: ReadonlyMap<string, PlayerMarkKind>
  /**
   * Le roster du film joint au scoreboard. Consommé ici par les lignes d'entrée/sortie ;
   * la colonne et la rangée des équipes le reçoivent tout fait (`ReplayRosterColumn`,
   * `ReplayTeamsRow`) : la jointure se construit une fois par page.
   */
  players: ReplayPlayer[]
  /** L'horloge de la page, ou `null` : un seul verdict pour toutes les surfaces (P0-5). */
  clock: ReplayClock | null
  /** La fenêtre de gameplay sur l'axe du film, ou `null` (film entier, horloge du film). */
  window: ReplayWindowBounds | null
  /** Le fil recalé, lignes de présence fusionnées, trié sur l'axe du rejeu. */
  feed: ReplayFeedEntry[]
  /** Les captures du match posées sur l'axe du rejeu ; vide sans horloge établie. */
  media: ReplayMediaItem[]
  /** Le score FINAL tel que la vue match l'affiche, ou `null` — jamais déduit du film. */
  score: FinalScoreReading | null
  /** Le countdown d'avant-match, en ms (0 = inconnu) : l'ancre de `event_time_ms`. */
  t0Ms: number
}

/** Le modèle d'une page sans donnée : toutes les portes fermées, aucune valeur inventée. */
const VIDE: ReplayModel = {
  scoreboard: [],
  viewpoint: null,
  identity: new Map(),
  allegiance: NO_ALLEGIANCE,
  marks: new Map(),
  players: [],
  clock: null,
  window: null,
  feed: [],
  media: [],
  score: null,
  t0Ms: 0,
}

/**
 * buildReplayModel joint l'artefact et le contexte du match (`ReplayMatchContext`).
 *
 * SANS ARTEFACT, LE MODÈLE EST VIDE et non partiel : la page ne monte alors ni carte, ni fil,
 * ni fiches — elle dit « pas de rejeu » — et servir un demi-modèle inviterait un futur
 * consommateur à le lire quand même. Le contexte du match, lui, peut manquer SEUL : le film reste
 * lisible sans lui, simplement sans noms, sans camps et sans fil.
 */
export function buildReplayModel(
  doc: ReplayDocumentReady | null | undefined,
  context: ReplayMatchContext | null | undefined,
  settings?: ReplayModelSettings | null,
  viewpoint?: string | null,
): ReplayModel {
  if (!doc) return VIDE
  const header = context?.header
  const scoreboard = context?.scoreboard ?? []
  // LE SUJET DE LA PAGE, RÉSOLU ICI ET NULLE PART AILLEURS (2026-09-06, L2b) : le joueur choisi
  // s'il y en a un, sinon celui de la page. Tout ce qui dépend d'un « moi » en dessous le
  // reçoit en paramètre — plus aucune surface ne relit `is_me` pour le redécouvrir.
  const subject = viewpoint ?? meXUIDOf(scoreboard)
  // LA TABLE D'IDENTITÉ NE SERT QU'AUX NOMS (et au filtre des kills de la base) : celle de la page
  // Match, à deux arguments. L'allégeance de la page Rejeu vient du film (`allegiance`, plus bas).
  const identity = resolveXuidMeta(scoreboard, meXUIDOf(scoreboard))
  const marks = buildPlayerMarks(scoreboard, settings?.friendGamertags ?? [], subject)

  // LES DEUX HORLOGES NE COÏNCIDENT PAS : cf. `killFeedLogic` et `header.t0_ms`.
  const t0Ms = matchKickoffMs(header?.t0_ms)
  const clock = replayClock(doc, header)
  // LE CADRAGE SUR LE MATCH RÉEL : le film déborde le match du countdown et d'une queue de
  // 5-6 s, et les deux bornes demandent l'artefact ET l'en-tête.
  const window = replayWindow(doc, header)
  const players = buildPlayers(doc, scoreboard)
  const allegiance = buildFilmAllegiance(players, subject)

  // LE KILL FEED VIENT DE LA BASE : la vue match sert les kills résolus (auteur, équipe, ARME du kill avec son
  // icône). La base ne porte aucune élimination dont un bot est l'auteur ; le film les date (`botKillFeed`), sans
  // arme, et le fil les écrit comme celles d'un humain. LE NOM DE L'ARME est celui de la langue du lecteur, lu dans
  // le document (`docWeaponNames`), pas le nom propre du serveur.
  const kills: KillEvent[] = localizeKillWeapons(
    collectKillEvents(context?.highlight_events, identity),
    docWeaponNamesByKey(doc, settings?.locale ?? FALLBACK_LOCALE),
  )
  // LES MÉDAILLES VIENNENT DU DOCUMENT, pas de la base : une seule lecture (`readMatchMedals`), sans repli.
  const medals: MedalEvent[] = readMatchMedals(doc, settings?.locale, t0Ms)

  return {
    scoreboard,
    viewpoint: subject,
    identity,
    allegiance,
    marks,
    players,
    clock,
    window,
    // LES LIGNES D'ENTRÉE/SORTIE se fusionnent au fil, sur le même axe que le reste.
    // UNE ÉLIMINATION DATÉE APRÈS LA FIN DE LA LECTURE entre au fil à son dernier instant (`feedWindowClamp`).
    feed: mergeFeedWithPresence(
      clampFragsToWindowEnd(
        buildFeedEntries(kills, medals, t0Ms, doc, botKillsForFeed(doc, players)),
        window ? frameToMs(window.endFrame, doc) : null,
      ),
      presenceEntries(players, window, doc, header),
    ),
    // Les médias portent des instants ABSOLUS : la soustraction se fait une fois, sur la
    // même horloge que le fil, la frise et les sièges.
    media: buildReplayMedia(context?.media, header, clock),
    // LE SCORE FINAL QUAND IL NE SE DÉDUIT PAS DU FILM : sur un mode à manches, le calque
    // rendrait les points de la dernière manche au lieu du résultat. IL SUIT LE POINT DE VUE
    // depuis le 2026-09-07 : l'API l'ancre sur le joueur de la page, et l'écran de fin le
    // préfère à la lecture du calque — vu depuis un adversaire, les deux nombres seraient dans
    // l'ordre de quelqu'un d'autre que l'issue affichée juste au-dessus.
    score: finalScoreFromHeader(header, allegiance, meXUIDOf(scoreboard), subject),
    t0Ms,
  }
}
