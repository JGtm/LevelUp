/**
 * zoneSound.ts — LES SONS QUI VIENNENT DE L'ÉTAT DES ZONES, et non d'une action de joueur.
 *
 * POURQUOI UN FICHIER À PART. `objectiveSound.ts` joint sur `doc.objectives`, c'est-à-dire sur
 * les ÉVÉNEMENTS DE STATISTIQUE d'un joueur nommé (« untel a capturé »). Les trois sons d'ici
 * ne viennent d'aucun joueur : ils viennent de l'ÉTAT DE LA ZONE, publié par `doc.zoneStates`
 * — la jauge de capture, le propriétaire, et la bascule de colline. Source différente, clé de
 * jointure différente, doctrine différente : fichier différent.
 *
 * ET C'ÉTAIT LA SEULE RAISON POUR LAQUELLE CES SONS NE SONNAIENT PAS. Ils sont extraits du jeu
 * et nommés depuis le 2026-08-27 ; le moteur, lui, ne lisait que `doc.objectives`. Rien ne
 * manquait côté Go — le calque des zones est publié depuis le schéma 18.
 *
 * ## Les trois règles, et d'où chacune tient
 *
 * **CAPTURE EN COURS.** La jauge ne publie que les RAMPES (montées monotones), fermées par un
 * retour à zéro quand le film le porte — c'est écrit dans `ZoneState.Gauge` côté Go. Une rampe
 * dit qu'une capture est en cours ; elle ne dit pas QUI capture. Le camp se lit à l'arrivée :
 * si la rampe se termine sur un CHANGEMENT DE PROPRIÉTAIRE, le capteur est le nouveau
 * propriétaire. Une rampe qui retombe sans changer le propriétaire reste MUETTE — c'est
 * exactement le cas « contestée », et nous ne savons pas encore nommer celui qui a échoué.
 *
 * **TIC DE SCORE.** Règle produit de l'utilisateur (2026-08-27) : « on pourrait les jouer chaque
 * seconde selon l'équipe, quand l'équipe alliée ou adverse a toutes les zones ». Le déclencheur
 * est donc la DOMINATION — un camp tient TOUTES les zones —, RESTREINTE AUX MODES À ZONES
 * SIMULTANÉES : le son s'appelle `..._strongholds_scoring_tick_*` et l'utilisateur a précisé
 * qu'il parlait de Bastion. Une colline unique (KOTH) tenue en permanence ferait sonner tout le
 * match — la garde est donc double : au moins deux zones, et aucun intervalle marqué `active`
 * (le marqueur de colline).
 *
 * L'INSTANT DU TIC, LUI, VIENT DE L'HORLOGE DE SCORE DU JEU DEPUIS LE LOT 5.8.6, et ce n'est plus
 * une cadence synthétique : `scoreTimeline.teams[].total` est l'ESCALIER du score d'un camp
 * (`{t: frame, v: cumul}`), et un tic sonne à chaque MARCHE de ce camp pendant qu'il domine. Un
 * tic de score qui ne tombe pas sur un point est un tic qui mentait — le jeu ne marque pas toutes
 * les secondes, et la cadence dépend de la variante. Le repli synthétique reste là pour les
 * documents que le calque de score ne couvre pas (cf. `cadenceDerivee`).
 *
 * **NOUVELLE COLLINE.** Chaque début d'intervalle `active` SAUF LE PREMIER : le son est
 * « avant l'apparition d'une NOUVELLE zone », pas l'ouverture du match. Il n'a pas de camp —
 * la colline n'appartient à personne quand elle se déplace.
 *
 * **SÉCURISATION DE LA COLLINE** (2026-08-30). En Roi de la colline c'est la GARDE qui marque,
 * une fois la colline prise (capture d'environ une seconde). Le déclencheur est donc l'intervalle
 * `active` POSSÉDÉ, pas une rampe de jauge : les rampes d'une colline ne sonnent pas.
 * Détail et plancher : `ZONE_SECURING_MIN_MS`.
 *
 * ## Sans camp allié, trois des quatre se taisent
 *
 * Même règle que partout dans la chaîne sonore : sans camp allié (le film ne situe pas le
 * joueur regardé), le rejeu ne devine pas un camp. La capture en cours et les tics se taisent ; la nouvelle
 * colline sonne quand même, elle n'affirme rien.
 */
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { durationToFrames, frameToMs, msToFrames } from '../../../lib/replay/replayLogic'
import { soundEvent, type ReplaySoundEvent } from './replaySoundVariants'
import { NO_OWNER } from './soundOwners'
import { covers } from '../model/replaySpans'

/** Le camp d'un état de zone, vu de la page — la même notion que dans `objectiveSound.ts`. */
type ZoneSide = 'ally' | 'enemy'

/**
 * ZONE_SOUND_STEMS — les fichiers, par geste et par camp.
 *
 * PROVENANCE. Banque `1c609526` (les modes à zones ; son nom de fichier n'est pas cassé). Deux
 * gestes portent un nom Wwise cassé par hachage (`..._strongholds_scoring_tick_team` et
 * `_enemy`), les quatre autres sont DÉSIGNÉS À L'OREILLE par l'utilisateur — une désignation
 * vaut une mesure pour l'usage produit (`RECETTE_SONS_ARMES` §5).
 *
 * LES DEUX PAIRES SONT COMPLÈTES, et c'est neuf : jusqu'au 2026-08-27 le côté adverse de la
 * capture était MUET faute de son désigné.
 */
export const ZONE_SOUND_STEMS = {
  /** La jauge monte : quelqu'un est en train de prendre la zone. Rendu en boucle, 3 s. */
  capturing: {
    ally: 'objective_zone_capturing_team',
    enemy: 'objective_zone_capturing_enemy',
  },
  /** Un camp tient toutes les zones : un tic par seconde. Rendu court (1,2 s) et à -12 dBTP. */
  tick: {
    ally: 'objective_zone_tick_team',
    enemy: 'objective_zone_tick_enemy',
  },
  /**
   * La zone est CONTESTÉE. Définition donnée par l'utilisateur le 2026-08-27, mot pour mot :
   * « c'est quand on va prendre une zone adverse et qu'un adversaire entre dans la zone pour la
   * contester ». Ce que le film en montre : une RAMPE de jauge qui retombe SANS que le
   * propriétaire change — la capture était en cours, elle a été interrompue.
   *
   * AUCUN CAMP, et ce n'est pas une lacune : le jeu n'a qu'UN son de contestation
   * (`play_004_mod_mp_strongholds_contested`, sans jumeau `_team` / `_enemy`), exactement comme
   * le retour de drapeau. Il sonne pareil pour tout le monde.
   */
  contested: 'objective_zone_contested',
  /** La colline se déplace (Roi de la colline). Aucun camp. */
  newZone: 'objective_zone_new',
  /**
   * LA SÉCURISATION DE LA COLLINE, en Roi de la colline. Désigné à l'oreille par l'utilisateur
   * le 2026-08-30 (`93f632c0` allié, `dcf980a5` adverse — deux gestes de forme identique et de
   * médias disjoints, la signature d'un couple `_team`/`_enemy`).
   *
   * POURQUOI CE N'EST PAS `capturing`, ET POURQUOI LES DEUX NE SE MARCHENT PAS DESSUS. En Roi
   * de la colline, la prise est une capture d'environ une seconde et c'est la GARDE qui marque. La jauge d'une colline est publiée
   * depuis le schéma 92, mais `zoneSoundEvents` ne lit PAS les rampes d'une colline (zone dont
   * les intervalles sont `active`) : `capturing` reste la capture de Bastion, et la sécurisation
   * naît d'un intervalle `active` possédé, qui n'existe QUE sur une colline.
   *
   * LE SON EST SERVI LONG (5,5 s) ET JOUÉ UNE SEULE FOIS. C'est une règle de l'utilisateur, et
   * elle vient de ce qu'il entend : « le son est à prolonger le temps que la sécurisation est
   * en cours ; une boucle relancerait le début du son, qui met du temps à se lancer — c'est
   * comme une sirène ». Le fichier porte donc la boucle DU JEU (une lecture de 1,3 s toutes les
   * 1,8 s, `sLoopCount` = 0, `eTransitionMode` = 3) servie sur 5,5 s ; le lecteur, lui, ne le
   * redéclenche jamais.
   *
   * DEUX ÉCARTS ASSUMÉS, écrits plutôt que masqués. (1) Le délai d'action de 1,5 s est RETIRÉ :
   * il est l'entrée en boucle du jeu, et servi en tête d'un one-shot il n'ajouterait que du
   * silence. (2) 5,5 s ne couvre pas une garde de 40 s ; c'est le plafond des sons d'ÉVÉNEMENT
   * (`LONG_MAX_S` = 6 s dans le garde-rail d'assets), et le tenir vaut mieux que de laisser un
   * son de match grimper vers le plafond des fanfares. Prolonger davantage demanderait de
   * relever ce plafond — décision produit, pas décision de livraison.
   */
  securing: {
    ally: 'objective_zone_securing_team',
    enemy: 'objective_zone_securing_enemy',
  },
} as const

/** Période des tics de score, en millisecondes — la seconde demandée par l'utilisateur. */
export const ZONE_TICK_PERIOD_MS = 1000

/**
 * BUDGET D'ÉVÉNEMENTS PAR INTERVALLE, pour le seul repli synthétique.
 *
 * C'ÉTAIT UN PLAFOND DUR QUI TRONQUAIT, ET C'EST LE DÉFAUT QUE LE LOT 5.8.6 CORRIGE : la boucle
 * s'arrêtait au 180e tic, donc au-delà de trois minutes de domination continue le son se TAISAIT
 * jusqu'à la fin de l'intervalle — précisément quand la domination devient l'information la plus
 * utile. Le chiffre reste, mais il n'est plus une troncature : c'est le nombre d'événements que
 * l'intervalle a le droit de porter, et la CADENCE s'en déduit (`cadenceDerivee`). Une domination
 * de trois minutes ou moins garde donc exactement son tic par seconde ; une plus longue voit ses
 * tics s'espacer au lieu de s'arrêter.
 *
 * LA RAISON DU BUDGET N'A PAS CHANGÉ : le plafond de voix du lecteur (8) avalerait les surnombres,
 * mais la piste porterait quand même leur poids.
 */
export const ZONE_TICK_BUDGET_PAR_INTERVALLE = 180

/**
 * Les trois formes lues, réduites à ce dont ce fichier a besoin (typage STRUCTUREL : il n'a pas
 * à connaître le DTO complet, et le test peut donc construire un état de zone en trois lignes).
 */
interface SpanLike {
  t0: number
  t1: number
  owner?: number | null
  active?: boolean
}

interface GaugeLike {
  t: number
  v: number
}

interface RampLike {
  t0: number
  t1: number
  capturingTeam?: number | null
}

interface ZoneStateLike {
  spans: readonly SpanLike[]
  gauge?: readonly GaugeLike[] | null
  gaugeRamps?: readonly RampLike[] | null
}

/**
 * L'ESCALIER DE SCORE D'UN CAMP, réduit à ce dont ce fichier a besoin (même typage STRUCTUREL que
 * les trois formes ci-dessus) : l'identifiant du camp et sa série cumulative `{t: frame, v}`.
 */
interface ScoreStairsLike {
  teams?: readonly { teamId?: number; total?: readonly GaugeLike[] | null }[] | null
}

/**
 * zoneSoundEvents — les sons d'état de zone, posés sur l'horloge du rejeu.
 *
 * `allyTeam` est l'identifiant d'équipe alliée (l'équipe du film du joueur regardé,
 * `FilmAllegiance.allyTeam`), ou `null` quand il n'est pas résolu.
 */
export function zoneSoundEvents(
  doc: ReplayDocumentReady,
  allyTeam: number | null,
): ReplaySoundEvent[] {
  const zones: readonly ZoneStateLike[] = doc.zoneStates ?? []
  if (zones.length === 0) return []
  const out: ReplaySoundEvent[] = []
  const toleranceFrames = durationToFrames(TOLERANCE_MS, doc)
  const cote = (owner: number | null | undefined): ZoneSide | undefined => {
    if (allyTeam === null || owner === null || owner === undefined) return undefined
    return owner === allyTeam ? 'ally' : 'enemy'
  }

  for (const z of zones) {
    // UNE COLLINE NE SONNE PAS SA JAUGE : sa grammaire est la sécurisation (ci-dessous).
    if (z.spans.some((s) => s.active)) continue
    for (const r of rampesDeJauge(z.gauge ?? [])) {
      const arrivee = proprietaireApres(z.spans, r.fin, toleranceFrames)
      if (arrivee === undefined) {
        // LA RAMPE N'A RIEN CHANGÉ : la capture était en cours et a été interrompue. C'est la
        // CONTESTATION, et elle sonne à l'instant où la jauge cesse de monter — pas au début de
        // la rampe, où rien n'était encore contesté. Aucun camp : le jeu n'en a qu'un son.
        out.push(soundEvent(frameToMs(r.fin, doc), ZONE_SOUND_STEMS.contested, NO_OWNER))
        continue
      }
      // LE CAMP VIENT DU DOCUMENT QUAND IL LE MESURE (schéma 64), et du propriétaire d'arrivée
      // sinon. La différence n'est pas cosmétique : `proprietaireApres` rend `null` quand
      // l'intervalle qui s'ouvre est NEUTRE, et le son se taisait alors complètement — une base
      // neutralisée ne sonnait ni la capture ni la contestation.
      const c = cote(campDeLaRampe(z.gaugeRamps, r.fin) ?? arrivee)
      if (!c) continue
      out.push(soundEvent(frameToMs(r.debut, doc), ZONE_SOUND_STEMS.capturing[c], NO_OWNER))
    }
  }
  out.push(...ticsDeDomination(zones, allyTeam, doc))
  out.push(...collinesSuivantes(zones, doc))
  out.push(...securisationsDeColline(zones, allyTeam, doc))
  return out.sort((a, b) => a.ms - b.ms)
}

/**
 * ZONE_SECURING_MIN_MS — en dessous, l'intervalle n'est pas une sécurisation mais un TRANSFERT.
 *
 * Le canal publie le neutre autant que le tenu (50 intervalles neutres pour 50 tenus sur
 * `01e1f945`), et une colline change de mains plusieurs fois par période. Sans plancher, chaque
 * passage d'un pied dans la colline déclencherait une sirène de 11,5 s. Le plancher est calé sur
 * le son lui-même : sa première lecture dure 1,3 s après un délai d'action de 1,5 s, donc en
 * dessous de trois secondes on lancerait un geste que l'intervalle ne laisse pas s'installer.
 *
 * Les gardes qui marquent, elles, durent 36,8 à 50,3 s (mesure sur 11 périodes de 3 films,
 * `PLAN_KOTH_GARDE_VIVANTE_2026-08-30.md` § 1.1) : le plancher ne les touche pas.
 */
const ZONE_SECURING_MIN_MS = 3000

/**
 * securisationsDeColline — la sirène de garde, une fois par intervalle de possession de la
 * colline ACTIVE.
 *
 * Le déclencheur est `ZoneSpan.active` + `owner` : c'est le seul canal qui parle en Roi de la
 * colline (sa jauge, publiée depuis le schéma 92, ne sonne pas). Un intervalle neutre (`owner`
 * nul) ne sonne pas —
 * personne ne sécurise. Sans camp allié résolu, tout se tait : même règle que partout ailleurs
 * dans cette chaîne, le rejeu ne devine pas un camp.
 */
function securisationsDeColline(
  zones: readonly ZoneStateLike[],
  allyTeam: number | null,
  doc: ReplayDocumentReady,
): ReplaySoundEvent[] {
  if (allyTeam === null) return []
  const minFrames = msToFrames(ZONE_SECURING_MIN_MS, doc)
  const out: ReplaySoundEvent[] = []
  for (const z of zones) {
    for (const s of z.spans) {
      if (!s.active) continue
      if (s.owner === null || s.owner === undefined) continue
      if (s.t1 - s.t0 < minFrames) continue
      const c: ZoneSide = s.owner === allyTeam ? 'ally' : 'enemy'
      out.push(soundEvent(frameToMs(s.t0, doc), ZONE_SOUND_STEMS.securing[c], NO_OWNER))
    }
  }
  return out
}

/**
 * rampesDeJauge découpe la série en montées monotones. Une valeur qui n'augmente pas ferme la
 * rampe en cours — c'est le retour à zéro que le Go publie en fin de rampe, ou simplement le
 * point suivant d'une autre rampe.
 *
 * Une rampe d'un seul point n'en est pas une : le geste cherché est une capture qui DURE.
 *
 * LA RAMPE COMMENCE AU PREMIER POINT NON NUL, ET C'EST LA CORRECTION DU 2026-09-20. Le Go ferme
 * chaque rampe par un point à ZÉRO (`appendGaugeReset`, `zone_states_gauge.go`), et ce zéro est
 * aussi le premier point de la suite croissante SUIVANTE. Comme la jauge est publiée allégée (un
 * point par variation >= 0,02 ou par seconde de rampe, RIEN hors rampe), il n'y a ensuite plus
 * aucun point jusqu'à la vraie poussée : prendre ce zéro pour début, c'est annoncer « une capture
 * démarre » à l'instant où la PRÉCÉDENTE vient d'aboutir.
 *
 * MESURE, 2026-09-20, sur les 8 documents à zones du cache (241 rampes) : médiane d'avance du son
 * 17,6 s, maximum 173,1 s, 207 rampes sur 241 sonnaient plus de 2 s trop tôt. Témoin `396cfc92`,
 * zone A : la rampe publiée court de 73 600 à 103 900 ms, le premier point non nul est à
 * 97 000 ms — 23,4 s d'avance, et 73 600 ms est exactement l'instant où le camp adverse venait de
 * finir SA capture.
 *
 * LA SUITE ÉTANT STRICTEMENT CROISSANTE, au plus UN point peut valoir zéro : le premier. La
 * correction est donc locale et ne déplace jamais le sommet — `contested`, qui sonne à la FIN de
 * la rampe, garde son instant et voit seulement le geste correctement borné.
 */
function rampesDeJauge(g: readonly GaugeLike[]): { debut: number; fin: number }[] {
  const out: { debut: number; fin: number }[] = []
  let i = 0
  while (i < g.length) {
    let j = i
    while (j + 1 < g.length && g[j + 1].v > g[j].v) j++
    if (j > i) out.push({ debut: g[g[i].v === 0 ? i + 1 : i].t, fin: g[j].t })
    i = j + 1
  }
  return out
}

/**
 * campDeLaRampe rend le camp que le DOCUMENT mesure pour la rampe dont le sommet tombe à `fin`
 * (schéma 64), ou `undefined` quand il n'en mesure aucun : rampe avortée, canal muet, ou
 * artefact antérieur au schéma.
 *
 * LA JOINTURE SE FAIT PAR LE SOMMET, pas par le début : les bornes publiées sont celles de
 * `findZoneRamps` côté Go, dont le `t0` est le retour à zéro qui ferme la rampe PRÉCÉDENTE
 * (c'est exactement le défaut que `rampesDeJauge` corrige ici). Le sommet, lui, est le même des
 * deux côtés — c'est le dernier point publié de la rampe.
 */
function campDeLaRampe(
  ramps: readonly RampLike[] | null | undefined,
  fin: number,
): number | undefined {
  for (const r of ramps ?? []) {
    if (r.t1 === fin) return r.capturingTeam ?? undefined
  }
  return undefined
}

/**
 * proprietaireApres rend le propriétaire de l'intervalle qui COMMENCE au plus près après la fin
 * d'une rampe — c'est-à-dire celui que la capture a installé. Rend `undefined` quand aucun
 * intervalle ne s'ouvre là : la rampe n'a rien changé, et le rejeu se tait.
 */
function proprietaireApres(
  spans: readonly SpanLike[],
  fin: number,
  toleranceFrames: number,
): number | null | undefined {
  for (const s of spans) {
    if (s.t0 >= fin && s.t0 <= fin + toleranceFrames) return s.owner ?? null
  }
  return undefined
}

/**
 * TOLERANCE_MS — l'écart admis, en millisecondes, entre la fin d'une rampe et l'ouverture de
 * l'intervalle qu'elle produit. La jauge est ALLÉGÉE à la publication (un point par variation
 * >= 0,02 ou par seconde), donc son dernier point précède la bascule de quelques instants.
 */
const TOLERANCE_MS = 2000

/**
 * ticsDeDomination rend un tic par seconde tant qu'un camp tient TOUTES les zones.
 *
 * LA GARDE EST DOUBLE, et chacune de ses deux moitiés a sa raison : au moins deux zones (une
 * zone unique n'est pas une domination), et aucun intervalle `active` (ce marqueur ne vit qu'en
 * Roi de la colline, où une colline tenue ferait sonner tout le match).
 */
function ticsDeDomination(
  zones: readonly ZoneStateLike[],
  allyTeam: number | null,
  doc: ReplayDocumentReady,
): ReplaySoundEvent[] {
  if (allyTeam === null || zones.length < 2) return []
  if (zones.some((z) => z.spans.some((s) => s.active))) return []
  const out: ReplaySoundEvent[] = []
  for (const iv of zoneDominationIntervals(zones)) {
    const stem = iv.owner === allyTeam ? ZONE_SOUND_STEMS.tick.ally : ZONE_SOUND_STEMS.tick.enemy
    const debut = frameToMs(iv.t0, doc)
    const fin = frameToMs(iv.t1, doc)
    // L'HORLOGE DU JEU D'ABORD, LA CADENCE SYNTHÉTIQUE EN REPLI : même doctrine que partout dans
    // cette chaîne (une mesure l'emporte sur une déduction). `null` = le calque de score ne
    // couvre pas ce camp ; un tableau VIDE, lui, est une réponse — ce camp n'a marqué aucun point
    // pendant qu'il dominait, et inventer des tics le contredirait.
    const mesures = instantsDePoint(doc.scoreTimeline, iv.owner, debut, fin, doc)
    for (const ms of mesures ?? cadenceDerivee(debut, fin)) out.push(soundEvent(ms, stem, NO_OWNER))
  }
  return out
}

/**
 * instantsDePoint — LES INSTANTS OÙ CE CAMP A MARQUÉ, dans la fenêtre donnée, ou `null` quand le
 * calque de score ne le couvre pas.
 *
 * `scoreTimeline.teams[].total` est un ESCALIER CUMULATIF : une MARCHE (`v` strictement supérieur
 * au précédent) est un point marqué, et son `t` est une FRAME — la même grille que le reste du
 * document (cf. `scoreAtFrame`). Le PREMIER point de la série n'est une marche que s'il est non
 * nul : une série qui commence à zéro décrit l'état initial, pas un point.
 *
 * LA FENÊTRE EST CELLE DE LA DOMINATION, bornes comprises : un point marqué pendant qu'un camp
 * tient toutes les zones EST le tic que l'utilisateur décrit. Un point marqué hors domination
 * (une capture de zone, un frag selon la variante) n'en est pas un.
 */
function instantsDePoint(
  timeline: ScoreStairsLike | undefined,
  owner: number,
  debutMs: number,
  finMs: number,
  doc: ReplayDocumentReady,
): number[] | null {
  const serie = (timeline?.teams ?? []).find((t) => t.teamId === owner)?.total
  if (!serie || serie.length === 0) return null
  const out: number[] = []
  let precedent = 0
  for (const marche of serie) {
    const monte = marche.v > precedent
    precedent = marche.v
    if (!monte) continue
    const ms = frameToMs(marche.t, doc)
    if (ms >= debutMs && ms <= finMs) out.push(ms)
  }
  return out
}

/**
 * cadenceDerivee — LE REPLI SYNTHÉTIQUE, quand aucune horloge de score ne couvre le camp.
 *
 * LA PÉRIODE SUIT LA DURÉE, ET C'EST TOUTE LA CORRECTION DU LOT 5.8.6 : le budget d'événements ne
 * TRONQUE plus la fin de l'intervalle, il en étire la cadence. Sous trois minutes, la période vaut
 * exactement la seconde demandée par l'utilisateur (le plancher) et le rendu est INCHANGÉ ;
 * au-delà, les tics s'espacent au lieu de s'arrêter.
 */
function cadenceDerivee(debutMs: number, finMs: number): number[] {
  const duree = Math.max(0, finMs - debutMs)
  const periode = Math.max(ZONE_TICK_PERIOD_MS, duree / ZONE_TICK_BUDGET_PAR_INTERVALLE)
  const out: number[] = []
  for (let ms = debutMs; ms <= finMs; ms += periode) out.push(ms)
  return out
}

/**
 * zoneDominationIntervals rend les tranches de temps où TOUTES les zones ont le même
 * propriétaire non nul. Le balayage se fait sur les BORNES des intervalles de toutes les zones
 * — la seule grille où l'état peut changer.
 *
 * EXPORTÉE POUR L'INSTRUMENT DE MESURE du lot 5.8.6 (`zoneTics.mesure.test.ts`), et c'est
 * délibéré : la seule autre façon de mesurer la portée du plafond de tics aurait été de recopier
 * ce balayage dans l'instrument, donc d'en avoir une seconde version qui dérive sans que rien ne
 * le voie (leçon « DDL de test recopiées »). Aucun autre appelant de production.
 */
export function zoneDominationIntervals(
  zones: readonly ZoneStateLike[],
): { t0: number; t1: number; owner: number }[] {
  const bornes = new Set<number>()
  for (const z of zones) for (const s of z.spans) bornes.add(s.t0)
  const grille = [...bornes].sort((a, b) => a - b)
  const out: { t0: number; t1: number; owner: number }[] = []
  for (const t of grille) {
    const owner = proprietaireCommun(zones, t)
    if (owner === null) continue
    const dernier = out[out.length - 1]
    const fin = finDeDomination(zones, t, owner)
    if (dernier && dernier.owner === owner && t <= dernier.t1) {
      dernier.t1 = Math.max(dernier.t1, fin)
      continue
    }
    out.push({ t0: t, t1: fin, owner })
  }
  return out
}

/** proprietaireCommun rend le camp qui tient TOUTES les zones à cette frame, ou `null`. */
function proprietaireCommun(zones: readonly ZoneStateLike[], t: number): number | null {
  let owner: number | null = null
  for (const z of zones) {
    const s = z.spans.find((x) => covers(x, t))
    if (!s || s.owner === null || s.owner === undefined) return null
    if (owner === null) owner = s.owner
    else if (owner !== s.owner) return null
  }
  return owner
}

/** finDeDomination rend la dernière frame où le camp tient encore toutes les zones. */
function finDeDomination(zones: readonly ZoneStateLike[], t: number, owner: number): number {
  let fin = Number.MAX_SAFE_INTEGER
  for (const z of zones) {
    const s = z.spans.find((x) => covers(x, t))
    if (!s || s.owner !== owner) return t
    fin = Math.min(fin, s.t1)
  }
  return fin
}

/**
 * collinesSuivantes rend un son par DÉPLACEMENT de la colline : chaque début de PÉRIODE de
 * colline sauf la première de la partie.
 *
 * UNE PÉRIODE N'EST PAS UN INTERVALLE, ET C'EST LA CORRECTION DU 2026-09-20. Le Go découpe une
 * période de colline en PLUSIEURS intervalles `active` contigus, un par changement de
 * propriétaire — et il comble même les trous du canal par un intervalle `active` sans camp
 * (`hillSpansOf`, `zone_states_hill_owners.go`). Sonner chaque intervalle faisait donc entendre
 * « nouvelle colline » à chaque CHANGEMENT DE MAINS de la même colline, plusieurs fois par
 * période, alors que le son annonce un DÉPLACEMENT.
 *
 * LA PÉRIODE SE RECONSTRUIT PAR CONTIGUÏTÉ, ZONE PAR ZONE : `hillSpansOf` pose `curseur = t1 + 1`
 * entre deux sous-intervalles d'une même période, donc deux intervalles `active` de la MÊME zone
 * qui se touchent (`t0 === précédent.t1 + 1`) appartiennent à la même colline. Un saut, ou un
 * intervalle d'une AUTRE zone, ouvre une période — donc un déplacement.
 */
function collinesSuivantes(
  zones: readonly ZoneStateLike[],
  doc: ReplayDocumentReady,
): ReplaySoundEvent[] {
  const debuts: number[] = []
  for (const z of zones) debuts.push(...debutsDePeriode(z.spans))
  debuts.sort((a, b) => a - b)
  return debuts
    .slice(1)
    .map((t) => soundEvent(frameToMs(t, doc), ZONE_SOUND_STEMS.newZone, NO_OWNER))
}

/**
 * debutsDePeriode rend le début de chaque PÉRIODE de colline d'UNE zone : les intervalles
 * `active` fondus par contiguïté (cf. `collinesSuivantes`).
 */
function debutsDePeriode(spans: readonly SpanLike[]): number[] {
  const actifs = spans.filter((s) => s.active).sort((a, b) => a.t0 - b.t0)
  const out: number[] = []
  let finPrecedente: number | null = null
  for (const s of actifs) {
    if (finPrecedente === null || s.t0 !== finPrecedente + 1) out.push(s.t0)
    finPrecedente = s.t1
  }
  return out
}
