/**
 * replayReadyTypes.ts — LES TYPES `*Ready` : la FORME du document de rejeu une fois passé la
 * frontière, champ par champ, avec la raison de chaque comblement.
 *
 * POURQUOI CE FICHIER EXISTE : DÉPLACEMENT, PAS RÉÉCRITURE. `replayNormalize.ts` franchissait
 * le seuil de 500 lignes (511) après l'arrivée des calques d'Assaut. Les types en sortent tels
 * quels, sans une ligne changée ; `replayNormalize.ts` garde LA FONCTION — c'est-à-dire la
 * frontière elle-même — et re-publie ces types pour que ses appelants n'aient rien à changer.
 *
 * LA FRONTIÈRE EST ICI POUR LE TYPE, LÀ-BAS POUR LA VALEUR : ce fichier dit ce que le rendu a
 * le DROIT de lire (aucun tableau nullable), `replayNormalize.ts` dit comment on l'obtient.
 * Les deux se lisent ensemble ; la doctrine complète est en tête de `replayNormalize.ts`.
 */
import type { ReplayContractIssue } from '@/lib/replay/replayDocumentSchema'
import { type ReplayScoreTimelineReady } from '@/lib/replay/scoreTimeline'
import type {
  ReplayDocument,
  ReplayFlagCarry,
  ReplayGrenadeRead,
  ReplayObjectiveObjectLife,
  ReplayInventory,
  ReplayLoadout,
  ReplayPoint,
  ReplayProjectile,
  ReplayRosterEntry,
  ReplaySurface,
  ReplayTrack,
  ReplayVehicleLabel,
  ReplayVehicleRide,
  ReplayVehicleTrack,
  ReplayWeaponPad,
  ReplayZoneState,
  ReplayIdentitySection,
} from '@/lib/api/types'

/** Un sommet d'emprise orientée : le `[2]float32` du Go. */
export type ReplayXY = [number, number]

/** Un pas de trajectoire de projectile : le `[3]float32` du Go, soit [dt, x, y]. */
export type ReplayStep = [number, number, number]

/** Rend NON NULLABLES (et présents) les champs `K` de `T` — les tableaux du contrat. */
type Filled<T, K extends keyof T> = Omit<T, K> & { [P in K]-?: NonNullable<T[P]> }

/**
 * Un échantillon de piste tel que le RENDU le lit : le point du contrat, plus la COUPURE
 * (`cut`) que la frontière pose sur le premier échantillon d'ARRIVÉE d'une translocation
 * (`translocationCuts.ts`). Une coupure dit « rien entre le point précédent et celui-ci » : ni
 * glissade du pion, ni segment de traînée. Elle diffère de la lacune (`g`) en ce que le joueur
 * y est PRÉSENT et vu — le pion n'est donc pas pâli.
 */
export type ReplayCutPoint = ReplayPoint & { cut?: true }

export type ReplayTrackReady = Omit<Filled<ReplayTrack, 'points'>, 'points'> & {
  points: ReplayCutPoint[]
}
/** La couverture dont la liste des replis déclenchés (schéma 58) est comblée. */
export type ReplayCoverageReady = Filled<NonNullable<ReplayDocument['coverage']>, 'fallbacks'>
type ReplayLoadoutReady = Filled<ReplayLoadout, 'w' | 'k'>
export type ReplayInventoryReady = Filled<ReplayInventory, 'am' | 'g'>
export type ReplayGrenadeReadReady = Filled<ReplayGrenadeRead, 'g'>
export type ReplaySurfaceReady = Omit<ReplaySurface, 'poly'> & { poly: ReplayXY[] }
export type ReplayProjectileReady = Omit<ReplayProjectile, 'p'> & { p: ReplayStep[] }
/**
 * ReplayRosterEntryReady — une entrée de roster dont la PRÉSENCE est comblée (schéma 69, lot
 * M2.4). Vide = l'entrée ne tient sa place à aucune image, OU l'artefact est antérieur au schéma
 * 69 et n'en publie aucune — `seatLogic` distingue les deux au niveau du document
 * (`publieDesPresences`), jamais entrée par entrée.
 */
export type ReplayRosterEntryReady = Filled<ReplayRosterEntry, 'presence'>
/**
 * ReplayWeaponPadReady — un socle dont les DEUX tableaux imbriqués sont comblés.
 *
 * POURQUOI IL FALLAIT UN TYPE DE PLUS. `_ListeExhaustive` ne voit que les tableaux nullables de
 * la RACINE du document : elle avait donc bien exigé `weaponPads`, et la frontière comblait le
 * tableau de tête — mais `spawns` et `presence`, nullables eux aussi, traversaient tels quels.
 * Un socle sans apparition répliquée arrivait au rendu avec `spawns: null`, et `pad.spawns.map`
 * tombait à l'exécution. Même patron que `tracks` et `structure` (correctif de revue du
 * 2026-08-17).
 *
 * `cycle` N'EST PAS COMBLÉ, et ce n'est pas un oubli : ce n'est pas un tableau mais une mesure
 * qui peut ne pas exister (24 socles sur 57 seulement en portent une). Le combler par un objet
 * vide inventerait un cycle de zéro seconde — l'absence est la donnée.
 */
export type ReplayWeaponPadReady = Filled<ReplayWeaponPad, 'spawns' | 'presence'>
/**
 * ReplayFlagCarryReady — la vie d'un drapeau dont les intervalles sont comblés.
 *
 * MÊME PATRON QUE `weaponPads` : le tableau de tête et le tableau IMBRIQUÉ sont tous deux
 * nullables au contrat, et un drapeau qui arriverait avec `spans: null` ferait tomber le calque
 * à l'exécution, pas à la compilation.
 */
export type ReplayFlagCarryReady = Omit<ReplayFlagCarry, 'spans'> & {
  spans: ReplayFlagSpanReady[]
}
/**
 * ReplayFlagSpanReady — un intervalle d'état dont LA JAUGE DE RETOUR est comblée (schéma 63).
 *
 * TROISIÈME NIVEAU, même patron que `vehicles[].rides[].aim` : `returnProgress` est un tableau
 * nullable DANS un tableau imbriqué. Il est comblé à VIDE — un artefact antérieur à 63, un état
 * qui n'est pas `dropped`, ou un intervalle que le film n'a pas couvert arrivent sans jauge, et
 * l'infobulle n'affiche alors aucune ligne de retour au lieu de tomber à l'exécution.
 */
export type ReplayFlagSpanReady = Filled<
  NonNullable<ReplayFlagCarry['spans']>[number],
  'returnProgress'
>
/**
 * ReplayObjectiveObjectReady — une vie libre d'objet d'objectif, trajectoire comblée.
 *
 * MÊME PATRON QUE `flagCarries` : le tableau de tête et le tableau IMBRIQUÉ (`pts`) sont tous
 * deux nullables au contrat, et une vie qui arriverait avec `pts: null` ferait tomber le calque
 * à l'exécution, pas à la compilation.
 */
export type ReplayObjectiveObjectReady = Filled<ReplayObjectiveObjectLife, 'pts'>
/**
 * ReplayZoneStateReady — l'état d'une zone dont les intervalles ET la jauge en direct sont comblés.
 *
 * MÊME PATRON QUE `flagCarries` et `weaponPads` : le tableau de tête et les tableaux IMBRIQUÉS
 * (`spans`, et `gauge` depuis le schéma 18) sont tous nullables au contrat, et une zone qui
 * arriverait avec `spans: null` ferait tomber le calque à l'exécution, pas à la compilation.
 *
 * `gauge` SE COMBLE À VIDE, et ce n'est pas inventer une valeur : pour le rendu, « artefact de
 * schéma <= 17 » (le champ n'existe pas), « série absente » (aucune rampe sur cette zone) et
 * « série vide » disent la même chose — AUCUN ARC. Le sommet statique n'y supplée pas : il se
 * lisait comme une jauge, et c'est ce que le schéma 18 corrige (décision du plan, lot C-ter).
 *
 * `gaugeRamps` (schéma 64) SE COMBLE À VIDE POUR LA MÊME RAISON, et la lecture est la même à un
 * cran de plus : une rampe sans `capturingTeam` est une rampe dont le pousseur n'est PAS nommé
 * par le film — le neutre, ou aucun canal pousseur élu sur cette zone —, et le rendu y repeint au
 * neutre, exactement ce qu'il fait quand le tableau est vide.
 */
export type ReplayZoneStateReady = Filled<ReplayZoneState, 'spans' | 'gauge' | 'gaugeRamps'>
/**
 * ReplayIdentityReady — LE REGISTRE D'IDENTITÉ dont les trois listes sont comblées (schéma 50).
 *
 * L'OBJET, lui, garde le droit d'être ABSENT : un artefact antérieur au schéma 50 n'en porte
 * aucun, et un objet vide se lirait « le registre a été calculé, il n'a rien trouvé » — le
 * contraire de « personne n'a regardé ». Même régime que `scoreTimeline`.
 */
export type ReplayIdentityReady = Filled<
  ReplayIdentitySection,
  'players' | 'bipedSlots' | 'statborgSlots'
>
/**
 * ReplayVehicleTrackReady — la vie d'un véhicule dont les DEUX tableaux imbriqués sont comblés.
 *
 * MÊME PATRON QUE `weaponPads` : `samples` (la trajectoire) et `rides` (les épisodes
 * d'occupation) sont nullables au contrat, et un véhicule qui arriverait avec `samples: null`
 * ferait tomber le calque à l'exécution — pas à la compilation. `spawn` N'EST PAS comblé : ce
 * n'est pas un tableau mais un objet optionnel (absent quand le record de création n'a pas été
 * lu), et un objet vide inventerait une naissance que le film ne montre pas.
 */
export type ReplayVehicleTrackReady = Omit<Filled<ReplayVehicleTrack, 'samples'>, 'rides' | 'destruction'> & {
  rides: ReplayVehicleRideReady[]
  /** La destruction (schéma 109), liste des tués comblée ; absente : non écrite, ou pièce montée. */
  destruction?: ReplayVehicleDestructionReady
  /** Vie déclarée DÉCOR DE CARTE par le serveur (`doc.vehicleScenery.hidden`) : jamais
   *  dessinée. Absent = pas de verdict de décor pour cette vie. */
  scenery?: boolean
}
/** Le bloc de destruction d'un véhicule, sa liste de tués comblée. */
type ReplayVehicleDestructionReady = Filled<NonNullable<ReplayVehicleTrack['destruction']>, 'killed'>
/**
 * ReplayVehicleRideReady — un épisode d'occupation dont la SÉRIE DE VISÉE est comblée (schéma 39).
 *
 * TROISIÈME NIVEAU DE COMBLEMENT, et le premier du document : `aim` est un tableau nullable
 * imbriqué DANS un tableau imbriqué. Le combler ici garde la garde de contrat
 * (`replayContract.test.ts`) au même régime pour tout l'artefact : un tableau nullable de plus, à
 * n'importe quelle profondeur, est comblé ou justifié, jamais oublié. Coût nul : une poignée
 * d'épisodes par match.
 */
export type ReplayVehicleRideReady = Filled<ReplayVehicleRide, 'aim'>

/**
 * ReplayBombStatsReady — le bloc des statistiques d'Assaut, son tableau comblé. L'OBJET reste
 * optionnel au document (cf. `ReplayDocumentReady.bombStats`) ; ce type-ci ne dit que ceci :
 * s'il est là, `players` l'est aussi, fût-il vide. `coverage`, lui, n'est pas un tableau et ne
 * se comble pas — il est toujours écrit par le producteur.
 */
export type ReplayBombStatsReady = Filled<NonNullable<ReplayDocument['bombStats']>, 'players'>

/** Une rafale de tir continu, ses passages muets comblés (schéma 71). */
export type ReplayFireBurstReady = Omit<NonNullable<ReplayDocument['bursts']>[number], 'holes'> & {
  holes: NonNullable<NonNullable<ReplayDocument['bursts']>[number]['holes']>
}

/**
 * ReplayEliminationReady — une élimination dont le tueur et la victime sont des CLÉS DU FILM : le xuid d'un humain, ou
 * `bot:<nom>` pour un bot, que le décodeur désigne par sa place sans identifiant (`placedRows.ts`). Le tueur est
 * toujours résolu ; la victime est absente quand le film ne la donne pas ou que sa place ne se résout pas.
 */
export type ReplayEliminationReady = Omit<
  NonNullable<ReplayDocument['eliminations']>[number],
  'xuid' | 'place' | 'victim' | 'victimPlace'
> & { xuid: string; victim?: string }

/** ReplayScoreActionReady — une action de score dont le destinataire et la cible sont des clés du film (même règle). */
export type ReplayScoreActionReady = Omit<
  NonNullable<ReplayDocument['scoreActions']>[number],
  'xuid' | 'place'
> & { xuid: string }

/**
 * ReplayDocumentReady — le document tel que le rendu a le droit de le lire : chaque
 * tableau est présent, jamais null, et les coordonnées ont retrouvé leur arité.
 */
export type ReplayDocumentReady = Omit<
  ReplayDocument,
  | 'abilities'
  | 'eliminations'
  | 'scoreActions'
  | 'coverage'
  | 'abilityCharges'
  | 'abilityImpulses'
  | 'bombArmings'
  | 'bombCarries'
  | 'bombEvents'
  | 'bombStats'
  | 'bursts'
  | 'equipmentChanges'
  | 'equipmentEpisodes'
  | 'equipmentPlacements'
  | 'stances'
  | 'flagCarries'
  | 'geometry'
  | 'grappleLines'
  | 'groundWeapons'
  | 'grenadeLabels'
  | 'grenadeReads'
  | 'damage'
  | 'deadReads'
  | 'eliminations'
  | 'gestures'
  | 'chatter'
  | 'killCauses'
  | 'grenades'
  | 'hits'
  | 'identity'
  | 'inventory'
  | 'knockbacks'
  | 'carriedEquipment'
  | 'riftPoses'
  | 'loadouts'
  | 'medals'
  | 'neutralDeaths'
  | 'objectiveObjects'
  | 'objectives'
  | 'padPickups'
  | 'projectiles'
  | 'reloads'
  | 'respawnCountdowns'
  | 'roster'
  | 'roundClock'
  | 'scoreActions'
  | 'scoreTimeline'
  | 'shotStats'
  | 'shots'
  | 'skullCarries'
  | 'structure'
  | 'tracks'
  | 'translocations'
  | 'vehicles'
  | 'vehicleCycles'
  | 'vehicleLabels'
  | 'vipCrown'
  | 'pickups'
  | 'weaponChanges'
  | 'weaponPads'
  | 'zoneStates'
> & {
  abilities: NonNullable<ReplayDocument['abilities']>
  /**
   * LA COUVERTURE, dont la liste des REPLIS est comblée (schéma 58).
   *
   * L'OBJET GARDE LE DROIT D'ÊTRE ABSENT (même régime que `identity` et `scoreTimeline`) : un
   * artefact sans couverture n'est pas un artefact dont la couverture serait vide. Son tableau
   * `fallbacks`, lui, est comblé — un document qui ne doit RIEN à un repli et un document dont
   * personne n'a compté les replis se lisent alors pareil côté rendu, ce qui est exact : la
   * distinction vit dans la version de schéma, pas dans le calque.
   */
  coverage?: ReplayCoverageReady
  /**
   * LES IMPULSIONS DE CAPACITÉ (schéma 38) : une entrée PLATE par geste — (t, slot, family) —
   * l'usage MESURÉ du propulseur, daté par le corps `tag == 1` des composants i57/i59 du film
   * (le même dont le tag 3 porte le grappin) et ATTRIBUÉ par le rang de capacité lu dans la
   * MÊME VIE et antérieurement. Aucun seuil de vitesse, aucune heuristique.
   *
   * CE CALQUE NE COUVRE PAS TOUS LES ÉQUIPEMENTS : seules les familles que le titre déclare
   * MESURÉES y entrent (aujourd'hui le propulseur, et lui seul — le répulseur n'est PAS dans
   * ce canal, négatif mesuré). `coverage.abilityImpulses.otherFamily` compte ce qui est
   * écarté. Vide = artefact antérieur au schéma 38, film sans propulseur, ou palette non
   * classée — `coverage.abilityImpulses` distingue les trois.
   */
  abilityImpulses: NonNullable<ReplayDocument['abilityImpulses']>
  /**
   * LES CHARGES D'ÉQUIPEMENT RESTANTES (schéma 38 enrichi, lot P5) : une entrée PLATE par
   * lecture — (t, slot, family, charges) — le compteur de charges entières transmis AU
   * CHANGEMENT par le composant i56 du film (quartet haut de la valeur 7 bits, rapport R11)
   * et ATTRIBUÉ par le rang de capacité de la MÊME VIE. Ce sont les LECTURES, jamais un
   * compte d'usages dérivé (une baisse peut valoir plusieurs usages), et rien n'est transmis
   * au ramassage : la première lecture est ce qui reste APRÈS le premier usage.
   *
   * CE CALQUE NE COUVRE PAS TOUS LES ÉQUIPEMENTS : seules les familles que le titre déclare
   * MESURÉES y entrent (le grappin et le propulseur — le répulseur n'arme jamais i56,
   * négatif mesuré). `coverage.abilityCharges` porte l'entonnoir complet. Vide = artefact
   * antérieur à ce lot, film sans lecture armée, ou palette non classée —
   * `coverage.abilityCharges` distingue les trois.
   */
  abilityCharges: NonNullable<ReplayDocument['abilityCharges']>
  /**
   * L'ARMEMENT DE LA BOMBE d'Assaut (schéma 29) : le début du hold, l'instant armé et la
   * mèche (fuseMs) — le compte à rebours se dessine sur [t, t + fuseMs] sans autre donnée.
   * Vide = artefact antérieur au schéma 29, mode non couvert (jamais One Bomb), ou film
   * retenu par la confrontation locale — `coverage.bombArmings` distingue les silences.
   */
  bombArmings: NonNullable<ReplayDocument['bombArmings']>
  /**
   * LES PÉRIODES DE PORTAGE DE LA BOMBE d'Assaut (schéma 30) : une entrée plate par période
   * (xuid, t0, t1, closed), le patron de `skullCarries` sur le canal des armes tenues. Vide =
   * artefact antérieur au schéma 30, ou film hors de la famille bomb — `coverage.bombCarries`
   * distingue les deux. La bombe portée est à la position de son porteur ; AU SOL, le rendu la
   * dérive des périodes + pistes (dernier point du lâcheur — aucun canal mesuré côté Go).
   */
  bombCarries: NonNullable<ReplayDocument['bombCarries']>
  /**
   * LES FAITS DATÉS DE LA BOMBE (schéma 39) : armements et explosions sur l'horloge du film,
   * chacun avec la RÈGLE qui a nommé son acteur (`actorSource`) quand la jointure y est
   * parvenue — `carry_drop` (un geste observé) ou `carry_active` (une présence constatée), deux
   * forces de preuve qu'un lecteur ne doit pas confondre. Un fait SANS acteur est publié quand
   * même. Vide = artefact antérieur au schéma 39, ou film hors de la famille bomb.
   */
  bombEvents: NonNullable<ReplayDocument['bombEvents']>
  /**
   * LES CINQ STATISTIQUES D'OBJECTIF DE L'ASSAUT (schéma 39) — le seul bloc du document qui
   * ne soit PAS un calque de rendu : la fiche de match les sert depuis la base, pas depuis
   * l'artefact. Il voyage ici parce que c'est à la CUISSON qu'elles se calculent (leurs quatre
   * sources n'y vivent en pleine fidélité qu'à cet instant), et le crochet de sync les
   * persiste depuis l'artefact rangé.
   * L'OBJET GARDE LE DROIT D'ÊTRE ABSENT (comme `scoreTimeline`) : absent = film hors de la
   * famille bomb, et un bloc vide se lirait « lu, rien trouvé » — ce n'est pas la même chose.
   * Son tableau, lui, est comblé.
   */
  bombStats?: ReplayBombStatsReady
  /**
   * LES RAMASSAGES ET LES CONSOMMATIONS D'ÉQUIPEMENT (schéma 26) : ce qui ARRIVE à un joueur,
   * là où `abilities` dit ce qu'il PORTE. Datés à la milliseconde puis projetés sur l'axe de
   * frames — c'est la source FINE qui affine `abilityAt` entre deux images-clés. Vide =
   * artefact antérieur au schéma 26, ou film qui n'en porte aucun.
   */
  equipmentChanges: NonNullable<ReplayDocument['equipmentChanges']>
  equipmentEpisodes: NonNullable<ReplayDocument['equipmentEpisodes']>
  equipmentPlacements: NonNullable<ReplayDocument['equipmentPlacements']>
  /**
   * LES ÉTATS DE MOUVEMENT DU SPARTAN (schéma 66) : un intervalle par (vie, genre) sur l'axe de
   * frames — `crouch` (accroupi), `slide` (glissade), `clamber` (escalade),
   * `sprint` (la fente de capacité active d'`i57`), tous quatre LUS dans un composant, et
   * `jumpDerived` (saut), DÉRIVÉ de l'intégrale de la vitesse
   * verticale d'`i1` et reconnu à sa hauteur (0,85 m ± 10 %). Vide = artefact antérieur au
   * schéma 65, ou film dont aucune vie publiée ne porte de transition ; `coverage.stances`
   * distingue les deux, et `coverage.stances.jumpsDerived` compte les sauts à part.
   */
  stances: NonNullable<ReplayDocument['stances']>
  flagCarries: ReplayFlagCarryReady[]
  /**
   * LES ARMES AU SOL individuelles (schéma 27) : une entrée par objet qui a BOUGÉ, avec sa
   * position de repos et ses bornes d'affichage OBSERVÉES. Vide = artefact antérieur au schéma
   * 26, ou film dont aucune arme ne tombe — `coverage.groundWeaponItems` distingue les deux.
   * Les armes de SOCLE restent au calque `weaponPads` : les publier ici en double ferait deux
   * vérités pour un même objet.
   */
  groundWeapons: NonNullable<ReplayDocument['groundWeapons']>
  /**
   * LES PRISES ET LES LÂCHERS D'ARME (schéma 25) : qui, quand, quelle arme. Datés à la
   * milliseconde — c'est la source FINE qui affine `loadoutAt` entre deux images-clés. Vide =
   * artefact antérieur au schéma 25, ou film qui n'en porte aucun.
   */
  weaponChanges: NonNullable<ReplayDocument['weaponChanges']>
  /**
   * LES RAMASSAGES NATIFS (schéma 30) : l'événement `biped_pickup` de la bobine, daté à la
   * milliseconde, ATTRIBUÉ à son ramasseur et portant l'identifiant de catalogue de l'objet.
   * Il ne remplace pas `weaponChanges` — celui-ci qualifie (prise, lâcher, échange) et connaît
   * l'emplacement d'arme ; celui-là voit des prises que l'autre rate et nomme le ramasseur.
   * Vide = artefact antérieur au schéma 30, ou film qui n'en porte aucun
   * (`coverage.pickups` distingue les deux).
   */
  pickups: NonNullable<ReplayDocument['pickups']>
  /**
   * LES OBJETS D'OBJECTIF LIBRES (schéma 21) : où se trouve le crâne d'Oddball quand PERSONNE
   * ne le porte. Vide = artefact antérieur au schéma 21, mode sans objet porté, ou film qui n'en
   * porte pas — `coverage.objectiveObjects` distingue les trois.
   */
  objectiveObjects: ReplayObjectiveObjectReady[]
  geometry: NonNullable<ReplayDocument['geometry']>
  grappleLines: NonNullable<ReplayDocument['grappleLines']>
  grenadeLabels: NonNullable<ReplayDocument['grenadeLabels']>
  /**
   * L'AXE DES GRENADES PORTÉES (schéma 20), alimenté par DEUX canaux : les images-clés
   * (~20 s) et les paquets delta (transmis AU CHANGEMENT). Chaque lecture porte sa `src`.
   * Vide = artefact antérieur au schéma 20, ou film qui n'en transmet pas : la fiche
   * retombe alors sur `inventory`, exactement comme avant.
   */
  grenadeReads: ReplayGrenadeReadReady[]
  damage: NonNullable<ReplayDocument['damage']>
  /** Les images où le film lit la mort de chaque joueur (xuid -> images triées) ; vide = aucune santé lue (`lifeEndProof`, S3). */
  deadReads: NonNullable<ReplayDocument['deadReads']>
  eliminations: ReplayEliminationReady[]
  gestures: NonNullable<ReplayDocument['gestures']>
  /**
   * Les répliques des Spartans, une par ligne, dans l'ordre du film : l'instant, le joueur qui parle (absent pour un bot),
   * l'identifiant du son et le nom court que le décodeur donne à la réplique (absent sur les builds dont il ne connaît pas la
   * disposition). Vide = film sans réplique lue.
   */
  chatter: NonNullable<ReplayDocument['chatter']>
  /** Les causes des frags rangées à part par la cuisson (bureau seulement) ; vide = rejeu sans fichier de causes ou serveur hébergé. */
  killCauses: NonNullable<ReplayDocument['killCauses']>
  grenades: NonNullable<ReplayDocument['grenades']>
  hits: NonNullable<ReplayDocument['hits']>
  inventory: ReplayInventoryReady[]
  loadouts: ReplayLoadoutReady[]
  medals: NonNullable<ReplayDocument['medals']>
  neutralDeaths: NonNullable<ReplayDocument['neutralDeaths']>
  objectives: NonNullable<ReplayDocument['objectives']>
  padPickups: NonNullable<ReplayDocument['padPickups']>
  projectiles: ReplayProjectileReady[]
  reloads: NonNullable<ReplayDocument['reloads']>
  respawnCountdowns: NonNullable<ReplayDocument['respawnCountdowns']>
  roundClock: NonNullable<ReplayDocument['roundClock']>
  scoreActions: ReplayScoreActionReady[]
  shotStats: NonNullable<ReplayDocument['shotStats']>
  roster: ReplayRosterEntryReady[]
  /**
   * LE CALQUE DE SCORE RESTE OPTIONNEL, et c'est la seule façon honnête de l'écrire : un
   * artefact de schéma antérieur à 12 n'en porte AUCUN, et un objet vide se lirait comme
   * « le film a été lu, il n'y avait pas de score ». Absent veut dire « personne n'a
   * regardé » ; les tableaux qu'il contient, eux, sont comblés — « aucun point » est une
   * mesure, et se lit sur la même grille que les pistes.
   */
  scoreTimeline?: ReplayScoreTimelineReady
  /**
   * LE REGISTRE D'IDENTITE (schema 50) : sur quoi repose chaque nom que le document sert.
   * Absent = artefact anterieur au schema 50 — le client ne peut alors rien dire de la
   * provenance, ce qui n'est pas la meme chose qu'un registre vide.
   */
  identity?: ReplayIdentityReady
  shots: NonNullable<ReplayDocument['shots']>
  /**
   * LES RAFALES DE TIR CONTINU (schéma 71, lot M4b) : la gâchette tenue lue dans la vue de
   * contrôle, posée sur l'arme qui tire (`w`, `v` pour un véhicule) avec la cadence de son tag
   * (`rate`, et `rate0`/`ramp` pour une arme qui monte en cadence). Le client y pose les
   * coups (`model/fireBursts.ts`) ; les `holes` — comblés à vide — sont des passages que la
   * lecture n'a pas atteints : muets. Vide = artefact antérieur au schéma 71, ou film sans tir
   * continu lu — `coverage.continuousFire` distingue les deux.
   */
  bursts: ReplayFireBurstReady[]
  structure: ReplaySurfaceReady[]
  tracks: ReplayTrackReady[]
  /**
   * LES TÉLÉPORTATIONS DU TRANSLOCATEUR (schéma 38) : une entrée PLATE par saut — (t, slot)
   * et le VA-ET-VIENT (`fx/fy/fz` -> `tx/ty/tz`), tous deux lus dans l'ÉVÉNEMENT type 117 du
   * film — jamais un seuil spatial, jamais le `spent` (jusqu'à 16,5 s de retard mesuré),
   * jamais une discontinuité de piste. Les six coordonnées sont SOLIDAIRES : présentes
   * ensemble, ou absentes en bloc (charge non lue) — `coverage.translocations.positioned`
   * dit combien de sauts les portent. Vide = artefact antérieur au schéma 38, ou film sans
   * translocateur — `coverage.translocations` distingue les deux.
   */
  translocations: NonNullable<ReplayDocument['translocations']>
  /**
   * LES POUSSÉES DU RÉPULSEUR (schéma 94) : une entrée plate par joueur poussé — (t, slot), l'auteur
   * `by` et la vitesse imposée (`vx/vy/vz`, solidaires), lus dans la paire de messages du film.
   * Vide = artefact antérieur au schéma 94, ou film sans poussée — `coverage.knockbacks` distingue
   * les deux.
   */
  knockbacks: NonNullable<ReplayDocument['knockbacks']>
  /**
   * L'ÉQUIPEMENT PORTÉ (schéma 95) : par objet porté (porteur, rang, prise, fin), l'énergie lue et les
   * usages restants (règle du jeu, quand le coût de la famille est établi), les activations, et les
   * objets engendrés qu'il suit (`tracked` : apparition, suppression lue — le champ de réparation). Vide =
   * artefact antérieur au schéma 95 — `coverage.carriedEquipment` distingue.
   */
  carriedEquipment: Array<
    Omit<NonNullable<ReplayDocument['carriedEquipment']>[number], 'energy' | 'uses' | 'tracked'> & {
      energy: NonNullable<NonNullable<ReplayDocument['carriedEquipment']>[number]['energy']>
      uses: NonNullable<NonNullable<ReplayDocument['carriedEquipment']>[number]['uses']>
      tracked: NonNullable<NonNullable<ReplayDocument['carriedEquipment']>[number]['tracked']>
    }
  >
  /**
   * LES POSES DE FAILLE (schéma 95) : l'instant où l'énergie du translocateur porté tombe à zéro, son
   * activation, et la position (arrivée du premier échange qui suit) quand elle est lue.
   */
  riftPoses: NonNullable<ReplayDocument['riftPoses']>
  /**
   * LA VIE DE CHAQUE VÉHICULE du match (schéma 39) : où il naît, sa trajectoire, ses épisodes
   * d'occupation, jusqu'à quelle frame l'afficher. `end` vaut toujours `unknown` — jamais une
   * destruction (cf. `ReplayVehicleTrack`). Vide = artefact antérieur au schéma 39, ou film sans
   * véhicule — `coverage.vehicles` distingue les deux. `vehicleLabels` (non comblé : c'est une
   * table, pas un tableau) nomme les familles employées et pointe leur sprite.
   */
  vehicles: ReplayVehicleTrackReady[]
  /**
   * LE CYCLE DE RÉAPPARITION par EMPLACEMENT de naissance de véhicule (schéma 63) : médiane,
   * déciles, écarts mesurés, manques comptés — la même forme et le même juge que `PadCycle`.
   * Seuls les emplacements ÉTABLIS y figurent, donc un tableau VIDE ne dit pas « pas de
   * véhicule » : `coverage.vehicles.cycleLocations` / `cycleGaps` / `cycleMissing` disent lequel
   * des silences. Liste PLATE, aucun tableau imbriqué à combler.
   */
  vehicleCycles: NonNullable<ReplayDocument['vehicleCycles']>
  /**
   * LA TABLE DES FAMILLES DE CHÂSSIS employées par le document : sprite, teinte, et — depuis le
   * lot 1.9.9 — la NATURE d'une famille qui n'est PAS un véhicule (`kind`) avec son libellé
   * bilingue. Non comblée (c'est une table, pas un tableau) : absente quand aucune vie ne résout
   * de famille.
   *
   * ELLE EST RÉ-DÉCLARÉE ICI, et c'est le même procédé que `ReplayVehicleTrack.tEnd` : le type
   * généré (`generated.ts`) ne porte pas encore `kind`/`en`/`fr`, le numéro de schéma ne montant
   * qu'une fois, à la fusion de la vague de lots qui touchent le document. `ReplayVehicleLabel`
   * les ajoute à la main, en tolérant ; sans cette ligne, le calque lirait la forme générée et
   * ne verrait jamais la nature.
   */
  vehicleLabels?: Record<string, ReplayVehicleLabel>
  weaponPads: ReplayWeaponPadReady[]
  zoneStates: ReplayZoneStateReady[]
  /**
   * LES PÉRIODES DE PORT DE LA COURONNE VIP (schéma 22) : une entrée par période, nommée par le
   * xuid du VIP. Vide = artefact antérieur au schéma 22, ou film que l'appelant n'a pas reconnu
   * VIP — `coverage.vipCrown` distingue les deux. Aucun tableau imbriqué : la période est plate.
   */
  vipCrown: NonNullable<ReplayDocument['vipCrown']>
  /**
   * LES PÉRIODES DE PORTAGE DU CRÂNE d'Oddball (schéma 23) : une entrée par période, nommée par le
   * xuid du porteur. Vide = artefact antérieur au schéma 23, ou film que l'appelant n'a pas reconnu
   * Oddball — `coverage.skullCarries` distingue les deux. Aucun tableau imbriqué : la période est
   * plate. Le crâne LIBRE (`objectiveObjects`) reste la couche POSITION ; celle-ci est le PORTEUR.
   */
  skullCarries: NonNullable<ReplayDocument['skullCarries']>
  /**
   * LA VERSION COURANTE DU PRODUCTEUR (lot A, 2026-09-11) : distincte de `schemaVersion`
   * (celle de l'ARTEFACT LU, cf. `ReplayDocument.schemaVersion`). Elle ne vient PAS du corps —
   * `domain/replaydoc` côté Go ne porte aucun numéro de version (cf. son `doc.go`) — mais de
   * l'en-tête de réponse `X-Replay-Latest-Schema-Version`, posé ici à la frontière transport
   * (`lib/replay/queries.ts`). Absente sur une réponse dont l'en-tête manquerait (ancien
   * cache, proxy qui le filtre) : le badge admin retombe alors sur la seule version lue.
   */
  latestSchemaVersion?: number
  /**
   * Le SERVEUR dit que le pas du document n'est plus le pas de cuisson courant (même schéma, autre
   * grille) : en-tête `X-Replay-Cadence-Stale`, posé à la frontière transport. Absent = rien à dire.
   * Le web ne compare aucun pas lui-même : le badge admin affiche ce verdict.
   */
  cadenceStale?: boolean
  /**
   * LE PREMIER MANQUEMENT AU CONTRAT, s'il y en a un (lot 0.B, 2026-09-13) : posé par
   * `validateReplayDocument` à la frontière de transport (`lib/replay/queries.ts`), sur le
   * document AVANT normalisation. Absent = le document respecte le contrat.
   *
   * IL NE CHANGE AUCUN RENDU, et c'est délibéré : le rejeu se dégrade déjà champ par champ, et
   * une page blanche apprendrait moins qu'un rejeu incomplet. Son seul lecteur est le badge
   * admin de version de schéma, qui le nomme.
   */
  contractIssue?: ReplayContractIssue
}

/** ReplayVipPeriod — UNE période de port de la couronne, telle que le rendu la lit (plate). */
export type ReplayVipPeriod = NonNullable<ReplayDocument['vipCrown']>[number]

/** ReplaySkullCarry — UNE période de portage du crâne, telle que le rendu la lit (plate). */
export type ReplaySkullCarry = NonNullable<ReplayDocument['skullCarries']>[number]

/** ReplayBombCarry — UNE période de portage de la bombe, telle que le rendu la lit (plate). */
export type ReplayBombCarry = NonNullable<ReplayDocument['bombCarries']>[number]
