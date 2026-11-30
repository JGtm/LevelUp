/**
 * replayNormalize.ts — LA FRONTIÈRE du document de rejeu.
 *
 * POURQUOI CE FICHIER EXISTE. Depuis que `ReplayDocument` vient du contrat généré et non
 * plus d'une copie écrite à la main, ses tableaux sont nullables : un slice Go nil se
 * sérialise en `null`, et le schéma le dit. C'est la vérité du transport, pas celle du
 * rendu — pour tout ce qui dessine, « aucune trace » et « le champ vaut null » sont la
 * même chose. Sans point de passage, cette différence se paie en `?.` et `?? []` semés
 * dans chaque appelant, et il en manque toujours un.
 *
 * Le document est donc normalisé UNE FOIS, dans la queryFn (cf. queries.ts), et tout le
 * dossier `match-replay/` ne manipule que les types `*Ready` : aucun tableau n'y est null.
 *
 * CE QUE LA NORMALISATION RÉPARE AUSSI — les longueurs fixes. Le Go écrit
 * `Poly [][2]float32` et `P [][3]float32` : des sommets XY et des pas [dt, x, y]. JSON
 * Schema ne sait pas exprimer un tuple de longueur fixe, le contrat généré rend donc
 * `number[]`. La donnée, elle, EST une paire ou un triplet — c'est le type Go qui le
 * garantit, pas une supposition d'ici. Le rétablir tient en une assertion posée à cet
 * endroit unique, plutôt qu'en un cast par appelant.
 *
 * LES TYPES `*Ready` — la FORME du document normalisé, champ par champ — vivent dans
 * `replayReadyTypes.ts` depuis le 2026-09-05 : un DÉPLACEMENT, sans une ligne changée, pour
 * repasser sous le seuil de 500 lignes. Ce fichier-ci garde LA FONCTION, et les re-publie.
 */
import { normalizeScoreTimeline } from '@/lib/replay/scoreTimeline'
import { markTranslocationCuts } from '@/lib/replay/translocationCuts'
import type { ReplayDocument } from '@/lib/api/types'

import { placeOwnerResolver } from './placeOwner'
import { eliminationsWithKeys, scoreActionsWithKeys } from './placedRows'
import type { ReplayDocumentReady, ReplayStep, ReplayXY } from './replayReadyTypes'

/**
 * LES TYPES `*Ready` SE RE-PUBLIENT ICI, et ce n'est pas un baril de complaisance : ils vivent
 * dans `replayReadyTypes.ts` depuis le découpage du 2026-09-05 (seuil des 500 lignes), et la
 * frontière doit rester UN seul module pour ses ~140 appelants — un déplacement de fichier ne
 * se paie pas en réécriture d'imports partout.
 */
export type {
  ReplayBombCarry,
  ReplayBombStatsReady,
  ReplayDocumentReady,
  ReplayFireBurstReady,
  ReplayFlagCarryReady,
  ReplayGrenadeReadReady,
  ReplayInventoryReady,
  ReplayObjectiveObjectReady,
  ReplayProjectileReady,
  ReplayRosterEntryReady,
  ReplaySkullCarry,
  ReplaySurfaceReady,
  ReplayTrackReady,
  ReplayVehicleRideReady,
  ReplayVehicleTrackReady,
  ReplayVipPeriod,
  ReplayWeaponPadReady,
  ReplayZoneStateReady,
} from './replayReadyTypes'

/**
 * normalizeReplayDocument comble les tableaux absents et rétablit l'arité des coordonnées.
 *
 * Aucune valeur n'est inventée : un tableau null ou absent devient vide, ce qui est
 * exactement ce que le producteur voulait dire. Les objets ne sont recopiés qu'en surface
 * — les points de trajectoire, qui font le poids du document, ne sont jamais dupliqués.
 *
 * DEUX QUESTIONS, DEUX CHAMPS, DEPUIS LE SCHÉMA 62 — et c'est ce que les commentaires ci-dessous
 * nomment désormais tous les deux. « Ce calque A-T-IL ÉTÉ PRODUIT ? » se lit dans `layers[nom]` :
 * entrée présente = la passe a tourné (sous la révision nommée), entrée absente = elle n'a pas
 * tourné (une garde de mode fermée, un balayage qui n'a pas abouti). « QU'A COÛTÉ la lecture ? »
 * se lit dans `coverage.X` : ce qui a été vu, rattaché, perdu. Avant 62 la première question se
 * déduisait de la seconde — une jointure entre un tableau absent et un bloc de couverture, qui
 * demandait de connaître la carte des blocs (et `coverage.groundWeapons` mesure `padPickups`,
 * `coverage.zones` mesure `zoneStates` : les deux nomenclatures ne coïncident pas).
 *
 * L'OBJET `layers` LUI-MÊME PEUT ÊTRE ABSENT (artefact antérieur à 62) : c'est `schemaVersion`
 * qui tranche, et `calquePresent` (features/match-replay/model) porte cette lecture en un point.
 */
export function normalizeReplayDocument(raw: ReplayDocument): ReplayDocumentReady {
  // LA TABLE D'IDENTITÉ DES PLACES est le roster du document : un bot, sans identifiant, désigne ses éliminations et ses
  // actions de score par sa place (`placedRows.ts`).
  const roster = (raw.roster ?? []).map((e) => ({ ...e, presence: e.presence ?? [] }))
  const ownerOf = placeOwnerResolver(roster)
  const sceneryLives = new Set((raw.vehicleScenery?.hidden ?? []).map((h) => vehicleLifeKey(h.slot, h.gen)))
  return {
    ...raw,
    // Le calque des lectures de CAPACITÉ (schéma 6). Il remplace `Inventory.a`, retiré le
    // même jour : celui-ci portait `rang − 16` (le canal d'image-clé ne voit que 16..23),
    // ce calque porte le RANG complet, et chaque lecture dit par quel canal elle est venue.
    // Absent = aucune lecture, la fiche montre l'inventaire sans capacité nommée.
    abilities: raw.abilities ?? [],
    // L'ARMEMENT DE LA BOMBE d'Assaut (schéma 29) : hold, instant armé, mèche. Absent =
    // artefact antérieur, mode non couvert, ou calque retenu par la confrontation locale —
    // `layers[bombArmings]` / `coverage.bombArmings` distinguent les silences. Aucun tableau
    // imbriqué : l'entrée est plate.
    bombArmings: raw.bombArmings ?? [],
    // LES PÉRIODES DE PORTAGE DE LA BOMBE d'Assaut (schéma 30) : une entrée plate par période
    // (xuid, t0, t1, closed), le patron de `skullCarries` sur le canal des armes tenues.
    // Absent = artefact antérieur, ou film hors famille bomb — `layers[bombCarries]` /
    // `coverage.bombCarries` distinguent les deux.
    bombCarries: raw.bombCarries ?? [],
    // LES FAITS DATÉS DE LA BOMBE (schéma 39) : armements et explosions. Absent = artefact
    // antérieur, ou film hors famille bomb.
    bombEvents: raw.bombEvents ?? [],
    // LES CINQ STATISTIQUES D'ASSAUT (schéma 39). L'OBJET garde le droit d'être absent — un
    // bloc vide se lirait « lu, rien trouvé » —, mais son tableau est comblé.
    bombStats: raw.bombStats == null ? undefined : { ...raw.bombStats, players: raw.bombStats.players ?? [] },
    // LES RAMASSAGES ET LES CONSOMMATIONS d'équipement (schéma 26) : la source FINE de datation
    // de ce que porte un joueur. `abilities` reste la LECTURE (ce qu'il porte, échantillonné) ;
    // ceci est l'ÉVÉNEMENT (ce qui lui arrive, daté). Absent = artefact antérieur, ou film qui
    // n'en porte aucun — `layers[equipmentChanges]` / `coverage.equipmentChanges` distinguent les deux.
    equipmentChanges: raw.equipmentChanges ?? [],
    // LES PRISES ET LES LÂCHERS D'ARME (schéma 25) : même rapport à `loadouts` que ci-dessus —
    // la lecture d'image-clé dit l'ÉTAT, ces événements datent le CHANGEMENT. Absent = artefact
    // antérieur, ou film qui n'en porte aucun (`layers[weaponChanges]` / `coverage.weaponChanges`
    // distinguent les deux).
    weaponChanges: raw.weaponChanges ?? [],
    // LES RAMASSAGES NATIFS (schéma 30) : l'événement que la bobine écrit elle-même, là où
    // `weaponChanges` déduit d'un changement de composant. Absent = artefact antérieur, ou film
    // qui n'en porte aucun (`layers[pickups]` / `coverage.pickups` distinguent les deux).
    pickups: raw.pickups ?? [],
    // LES ARMES AU SOL individuelles (schéma 27) : une entrée par objet qui a bougé, bornée par
    // l'OBSERVATION. Absent = artefact antérieur, ou film dont aucune arme ne tombe —
    // `layers[groundWeapons]` / `coverage.groundWeaponItems` distinguent les deux. Aucun tableau
    // imbriqué : l'objet est plat.
    groundWeapons: raw.groundWeapons ?? [],
    // Les épisodes d'ÉTAT ACTIF d'équipement (schéma 7) : camouflage et surbouclier,
    // datés par vie — les deux seules familles dont l'état est MESURÉ. Absent = aucune
    // vie publiée n'en porte : les fiches restent sobres, jamais un effet deviné.
    equipmentEpisodes: raw.equipmentEpisodes ?? [],
    // Les POSES d'équipement (schéma 9) : mur, capteur, et les objets du monde qui
    // partagent l'archétype — ces derniers publiés en famille `other`, avec leur
    // identifiant de tag et sans nom. Absent = le film n'en porte aucune, OU sa largeur
    // de bloc de réplication n'a pas été tranchée : `layers[equipmentPlacements]` /
    // `coverage.placements.calibrated` distinguent les deux, et c'est pour cela qu'ils sont publiés.
    equipmentPlacements: raw.equipmentPlacements ?? [],
    // LES ÉTATS DE MOUVEMENT (schéma 66) : un intervalle par (vie, genre) — `crouch`, `slide`,
    // `clamber`, `sprint` (LUS) et `jumpDerived` (DÉRIVÉ de la vitesse verticale). Absent = artefact
    // antérieur au schéma 65, OU film dont aucune vie publiée ne porte de transition :
    // `coverage.stances.scanned` et `.absent` distinguent les deux, et c'est pour cela qu'ils
    // sont publiés. Un genre de PLUS qui apparaîtrait serait une donnée neuve, pas un libellé
    // à deviner.
    stances: raw.stances ?? [],
    // LA VIE DES DRAPEAUX de CTF (schéma 14) : une entrée par objet, une suite d'intervalles
    // d'état. Absent = le film n'est pas reconnu comme du CTF, ou personne ne l'a lu pour ce
    // calque — `layers[flagCarries]` / `coverage.flagCarries` distinguent les deux, et c'est pour
    // cela qu'ils sont publiés.
    //
    // LE TABLEAU IMBRIQUÉ SE COMBLE AUSSI (`spans`), comme pour `weaponPads` et `tracks` : le
    // contrat le déclare nullable, et un drapeau qui arriverait avec `spans: null` ferait
    // tomber le calque à l'exécution — pas à la compilation.
    flagCarries: (raw.flagCarries ?? []).map((f) => ({
      ...f,
      spans: (f.spans ?? []).map((sp) => ({ ...sp, returnProgress: sp.returnProgress ?? [] })),
    })),
    // LES PÉRIODES DE PORT DE LA COURONNE VIP (schéma 22) : une entrée plate par période
    // (xuid, t0, t1, closed), aucun tableau imbriqué. Absent = artefact antérieur, ou film
    // non reconnu VIP — `layers[vipCrown]` / `coverage.vipCrown` distinguent les deux, et c'est
    // pour cela qu'ils existent.
    vipCrown: raw.vipCrown ?? [],
    // LES PÉRIODES DE PORTAGE DU CRÂNE d'Oddball (schéma 23) : une entrée plate par période
    // (xuid, t0, t1, closed), aucun tableau imbriqué. Absent = artefact antérieur, ou film non
    // reconnu Oddball — `layers[skullCarries]` / `coverage.skullCarries` distinguent les deux.
    skullCarries: raw.skullCarries ?? [],
    // LES TÉLÉPORTATIONS DU TRANSLOCATEUR (schéma 38) : une entrée plate par saut — (t, slot)
    // et le va-et-vient, datés et situés par l'ÉVÉNEMENT du film. Absent = artefact antérieur
    // au schéma 38, ou film sans translocateur — `layers[translocations]` /
    // `coverage.translocations` distinguent les deux.
    translocations: raw.translocations ?? [],
    // LES POUSSÉES DU RÉPULSEUR (schéma 94) : absent = artefact antérieur, ou film sans poussée —
    // `layers[knockbacks]` / `coverage.knockbacks` distinguent les deux.
    knockbacks: raw.knockbacks ?? [],
    // L'ÉQUIPEMENT PORTÉ (schéma 95) : ses deux tableaux imbriqués se comblent aussi.
    carriedEquipment: (raw.carriedEquipment ?? []).map((c) => ({
      ...c,
      energy: c.energy ?? [],
      uses: c.uses ?? [],
      tracked: c.tracked ?? [],
    })),
    // LES POSES DE FAILLE (schéma 95) : absent = artefact antérieur, ou film sans translocateur posé.
    riftPoses: raw.riftPoses ?? [],
    // LES IMPULSIONS DE CAPACITÉ (schéma 38) : une entrée plate par geste (t, slot, family),
    // l'usage MESURÉ du propulseur. Absent = artefact antérieur au schéma 38, film sans
    // propulseur, ou palette non classée — `layers[abilityImpulses]` /
    // `coverage.abilityImpulses` distinguent les trois.
    abilityImpulses: raw.abilityImpulses ?? [],
    // LES CHARGES D'ÉQUIPEMENT RESTANTES (schéma 38 enrichi, lot P5) : une entrée plate par
    // lecture (t, slot, family, charges) — jamais un compte d'usages dérivé. Absent =
    // artefact antérieur, film sans lecture armée, ou palette non classée —
    // `layers[abilityCharges]` / `coverage.abilityCharges` distinguent les trois.
    abilityCharges: raw.abilityCharges ?? [],
    // LES OBJETS D'OBJECTIF LIBRES (schéma 21) : une entrée par VIE de l'objet hors portage.
    // Absent = artefact antérieur, mode sans objet porté, ou film qui n'en porte pas —
    // `layers[objectiveObjects]` / `coverage.objectiveObjects` distinguent les trois, et c'est
    // pour cela qu'ils sont publiés.
    // Le tableau IMBRIQUÉ (`pts`) se comble aussi, même raison que `spans` ci-dessus.
    objectiveObjects: (raw.objectiveObjects ?? []).map((o) => ({ ...o, pts: o.pts ?? [] })),
    geometry: raw.geometry ?? [],
    // Les TRACTIONS de grappin (schéma 8) : fenêtre mesurée [t0, t1] par vie + point
    // d'accroche en coordonnées monde. Absent = aucune traction lue sur ce film : rien
    // ne se trace, jamais une ligne devinée.
    grappleLines: raw.grappleLines ?? [],
    grenadeLabels: raw.grenadeLabels ?? [],
    // `g` est comblé comme partout ailleurs : le contrat le déclare nullable, et une lecture
    // qui arriverait avec `g: null` ferait tomber la boîte de grenades à l'exécution.
    grenadeReads: (raw.grenadeReads ?? []).map((gr) => ({ ...gr, g: gr.g ?? [] })),
    grenades: raw.grenades ?? [],
    // LE REGISTRE D'IDENTITÉ (schéma 50) : ses trois listes se comblent, l'OBJET garde le droit
    // d'être absent. Un artefact antérieur au schéma 50 n'en porte aucun, et un objet vide se
    // lirait « le registre a été calculé, il n'a rien trouvé » — le contraire de « personne n'a
    // regardé ». Même régime que `scoreTimeline`.
    // LA PART DE REPLI du document (schéma 58) : `coverage.fallbacks` liste les replis du
    // décodeur qui se sont déclenchés pendant la cuisson. Comblée comme les autres tableaux ;
    // l'OBJET `coverage`, lui, garde le droit d'être absent (même régime qu'`identity`).
    coverage: raw.coverage ? { ...raw.coverage, fallbacks: raw.coverage.fallbacks ?? [] } : undefined,
    identity: raw.identity
      ? {
          ...raw.identity,
          players: raw.identity.players ?? [],
          bipedSlots: raw.identity.bipedSlots ?? [],
          statborgSlots: raw.identity.statborgSlots ?? [],
        }
      : undefined,
    // LES RÉVISIONS PAR CALQUE (schéma 62) : `layers` porte, pour chaque calque produit, la
    // révision de la couche qui l'a décodé. MÊME RÉGIME que `coverage` et `identity` : l'OBJET
    // garde le droit d'être ABSENT (artefact antérieur au schéma 62), et il n'est JAMAIS comblé —
    // un objet vide se lirait « la table a été calculée, aucun calque produit », ce qui est faux.
    // Une ENTRÉE absente dans un objet présent est une réponse : ce calque n'a pas été produit.
    layers: raw.layers,
    inventory: (raw.inventory ?? []).map((inv) => ({ ...inv, am: inv.am ?? [], g: inv.g ?? [] })),
    // `k` (schéma 69) : l'emplacement de chaque arme d'une dotation de naissance. Comblé comme
    // `w` ; un relevé d'image-clé n'en porte aucun (`k` vide = relevé NON situé, cf. loadoutAt).
    loadouts: (raw.loadouts ?? []).map((lo) => ({ ...lo, w: lo.w ?? [], k: lo.k ?? [] })),
    // Le TYPE des morts que personne ne revendique (chute, hors-limites, sa propre arme) :
    // le fil déduit ces lignes de ses pistes, cette table dit seulement DE QUOI le joueur
    // est mort. Absente = aucune n'est établie, le fil garde son repère neutre.
    neutralDeaths: raw.neutralDeaths ?? [],
    // Les médailles (schéma 117), le score par action (schéma 121), l'horloge de manche et les comptes à
    // rebours de réapparition (schéma 120) : des tableaux plats, absents = rien de posé sur ce film.
    medals: raw.medals ?? [],
    scoreActions: scoreActionsWithKeys(raw.scoreActions ?? [], ownerOf),
    // Les touches, les dégâts et le bilan de tirs (schéma 125) : des estimations, qui ne se montrent que sous
    // `shotStats[].sufficient`. Absents = rien de posé sur ce film.
    hits: raw.hits ?? [],
    damage: raw.damage ?? [],
    deadReads: raw.deadReads ?? {},
    shotStats: raw.shotStats ?? [],
    // Les rechargements (schéma 126) et les éliminations avec leurs marques de tir à la tête et de frag parfait :
    // des tableaux plats ; absents = rien de posé sur ce film, `coverage.reloads` et `coverage.eliminations` disent si
    // le calque a été lu.
    reloads: raw.reloads ?? [],
    eliminations: eliminationsWithKeys(raw.eliminations ?? [], ownerOf),
    // Les gestes du joueur (coup de mêlée, lancer amorcé, schéma 127) : un tableau plat ; absent = rien de posé sur ce
    // film, `coverage.gestures` dit si le calque a été lu et si la porte de cadence l'a laissé passer.
    gestures: raw.gestures ?? [],
    // Les répliques des Spartans (schéma 127) : un tableau plat ; absent = film sans réplique lue.
    chatter: raw.chatter ?? [],
    // Les causes des frags (bureau seulement) : absentes = aucun fichier de causes pour ce rejeu.
    killCauses: raw.killCauses ?? [],
    roundClock: raw.roundClock ?? [],
    respawnCountdowns: raw.respawnCountdowns ?? [],
    // Le calque d'actions d'objectif traverse la frontière comme les autres tableaux ;
    // il nourrit les PULSES du canvas (objectivesLayer.buildObjectivePulses, lot 4.4).
    objectives: raw.objectives ?? [],
    // Les occupations de SOCLE achevées (schéma 11) : le socle s'est vidé quelque part dans
    // [tLow, tHigh]. Absent = aucun socle ne s'est vidé sur ce film — ou le film n'en porte
    // aucun (`layers[padPickups]` / `coverage.groundWeapons` distinguent les deux, et c'est pour
    // cela qu'ils sont publiés).
    padPickups: raw.padPickups ?? [],
    // `mapObjectives` (objectifs STATIQUES du mode, servis à la requête) passe par
    // `...raw` : c'est un objet optionnel, pas un tableau — sa normalisation vit à
    // l'entrée du calque (normalizeMapObjectives), comme celle des callouts.
    // `as` sur l'arité seule : le contenu est celui du contrat, seule la longueur fixe du
    // tuple que JSON Schema ne sait pas dire est réaffirmée (cf. en-tête).
    projectiles: (raw.projectiles ?? []).map((pr) => ({ ...pr, p: (pr.p ?? []) as ReplayStep[] })),
    // LA PRÉSENCE DE CHAQUE OCCUPANT (schéma 69) : les intervalles pendant lesquels il TIENT sa
    // place. Comblée à VIDE quand elle manque — un artefact antérieur au schéma 69 n'en publie
    // aucune, et `seatLogic.publieDesPresences` le lit au niveau du DOCUMENT pour retomber sur
    // l'enveloppe des vies (repli daté) ; jamais un intervalle inventé ici.
    roster,
    // Le SCORE DANS LE TEMPS (schéma 12) : quatre étages de tableaux nullables comblés d'un
    // coup (cf. normalizeScoreTimeline). L'OBJET, lui, garde le droit d'être absent.
    scoreTimeline: normalizeScoreTimeline(raw.scoreTimeline),
    shots: raw.shots ?? [],
    // LES RAFALES DE TIR CONTINU (schéma 71) : le tableau ET ses passages muets comblés.
    bursts: (raw.bursts ?? []).map((b) => ({ ...b, holes: b.holes ?? [] })),
    structure: (raw.structure ?? []).map((s) => ({ ...s, poly: (s.poly ?? []) as ReplayXY[] })),
    // LES TRANSLOCATIONS COUPENT LA PISTE (aj14-b) : l'échantillon d'arrivée porte `cut`, que
    // `positionAt` / `trailAt` lisent comme une rupture — ni glissade, ni trait de traînée.
    tracks: markTranslocationCuts(
      (raw.tracks ?? []).map((t) => ({ ...t, points: t.points ?? [] })),
      raw.translocations ?? [],
    ),
    // LA VIE DE CHAQUE VÉHICULE (schéma 29). Absent = artefact antérieur, ou film sans véhicule
    // (`layers[vehicles]` / `coverage.vehicles` distinguent les deux). LES DEUX TABLEAUX
    // IMBRIQUÉS SE COMBLENT AUSSI
    // (`samples`, `rides`), même patron que `tracks` et `weaponPads` : `spawn`, lui, N'EST PAS un
    // tableau et reste tel quel (absent = record de création non lu, jamais un objet inventé).
    // `vehicleCycles` (schéma 63) : une LISTE PLATE d'emplacements, aucun tableau imbriqué.
    vehicleCycles: raw.vehicleCycles ?? [],
    vehicles: (raw.vehicles ?? []).map(({ destruction, ...v }) => ({
      ...v,
      // LA DESTRUCTION (schéma 109) : facultative, et absente reste absente ; sa liste de tués, nullable
      // au contrat, se comble à vide.
      ...(destruction ? { destruction: { ...destruction, killed: destruction.killed ?? [] } } : {}),
      // LE DÉCOR DE CARTE : le serveur nomme les vies de décor (`vehicleScenery.hidden` — posées
      // hors de la zone jouable, ou tenues en l'air sans occupant) ; la vie le porte, pour que le
      // calque n'ait qu'un prédicat à lire (`vehicleIsScenery`). Absent = aucun verdict de décor.
      ...(sceneryLives.has(vehicleLifeKey(v.slot, v.gen)) ? { scenery: true } : {}),
      samples: v.samples ?? [],
      // LA SÉRIE DE VISÉE D'UN OCCUPANT (schéma 31) SE COMBLE AU TROISIÈME NIVEAU : c'est un
      // tableau nullable dans un tableau imbriqué, et la garde de contrat les exige tous comblés
      // ou justifiés. Vide = artefact antérieur au schéma 31, ou épisode sans lecture — le cône
      // retombe alors sur le cap du châssis (`vehiclesAim.vehicleOccupantAimAt`).
      rides: (v.rides ?? []).map((r) => ({ ...r, aim: r.aim ?? [] })),
    })),
    // Les SOCLES D'ARME du match (schéma 11). Absent = le film n'en porte aucun : rien ne se
    // dessine, jamais un socle deviné. Une donnée de MATCH, pas de carte — l'arme qui apparaît
    // sur un socle change d'un match à l'autre, la position non.
    //
    // LES DEUX TABLEAUX IMBRIQUÉS SE COMBLENT AUSSI (`spawns`, `presence`), comme pour `tracks`
    // et `structure` : le contrat les déclare nullables, et un socle qui arriverait avec
    // `spawns: null` ferait tomber le calque à l'exécution — pas à la compilation.
    weaponPads: (raw.weaponPads ?? []).map((pad) => ({
      ...pad,
      spawns: pad.spawns ?? [],
      presence: pad.presence ?? [],
    })),
    // L'ÉTAT DES ZONES (schéma 16) : une entrée par zone appariée, une suite d'intervalles de
    // propriété. Absent = le mode n'a pas de zone, ou l'appariement n'a rien rattaché —
    // `layers[zoneStates]` / `coverage.zones` distinguent les deux, et c'est pour cela qu'ils sont publiés.
    //
    // LES TABLEAUX IMBRIQUÉS SE COMBLENT AUSSI (`spans`, et `gauge` — la jauge en direct du
    // schéma 18), comme pour `flagCarries` et `weaponPads`. Une jauge absente (schéma <= 17, ou
    // zone sans rampe) devient VIDE : aucun arc, jamais le sommet statique à sa place.
    zoneStates: (raw.zoneStates ?? []).map((z) => ({
      ...z,
      spans: z.spans ?? [],
      gauge: z.gauge ?? [],
      gaugeRamps: z.gaugeRamps ?? [],
    })),
  }
}

/** La clé d'une VIE de véhicule : `(slot, gen)`, la seule clé d'une vie (cf. `VehicleTrack`). */
function vehicleLifeKey(slot: number, gen: number): string {
  return `${slot}/${gen}`
}
