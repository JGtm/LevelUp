/* eslint-disable max-lines -- 2026-09-06 (lot v2 D.11, decision utilisateur 4) : suite de cas d'un meme module, qui partagent leur montage : la decouper separerait des cas que le lecteur lit ensemble. */
/**
 * replaySound.test.ts — les règles de la piste sonore qui ne s'entendent pas à l'oreille :
 * l'horloge des kills est celle du fil (jamais l'horloge brute), une clé sans fichier est
 * un silence (jamais le son d'une voisine), et le curseur ne rejoue rien deux fois — ni
 * après un scrub, ni au rebouclage.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayKill } from '../model/killFeedLogic'
import type { ReplayDocument, ReplayGrenade } from '@/lib/api/types'

import { SOUND_CUT_MAX_S, SOUND_FADE_S, soundEnvelope } from './replayAudio'
import {
  buildSoundTimeline as pisteAvecProprietaires,
  killSound,
  killSourceSpriteStem,
  shotSoundStem,
  SOUND_VARIANTS,
  type ReplaySoundEvent,
  type SoundCategoryFilter,
} from './replaySound'
import {
  advanceSoundCursor,
  resyncSoundCursor,
  SOUND_RESYNC_JUMP_MS,
} from './replaySoundCursor'
import { testReplayDoc } from '../test/testDoc'
import { sansProprietaires } from '../test/soundFixtures'

const buildSoundTimeline = (...args: Parameters<typeof pisteAvecProprietaires>) => sansProprietaires(pisteAvecProprietaires(...args))

/** URL de vignette telle que le backend la compose (adapter_asset_urls.go + static.URL). */
function vignette(sprite: string): string {
  return `/static/weapons-assets/halo_infinite/jeu/${sprite}.png`
}

/**
 * Un kill DU FIL (même patron que killFx.test.ts), donc DÉJÀ RECALÉ : `replayMs` est
 * l'instant sur l'axe du rejeu, le seul que la piste sonore lise. `tMs` reste porté pour
 * mémoire — c'est l'instant servi par la Match View, sur l'horloge gameplay.
 */
function kill(over: Partial<ReplayKill> = {}): ReplayKill {
  return {
    replayMs: 2_000,
    medals: [],
    tMs: 2_000,
    xuid: 'K',
    teamID: 0,
    weaponKey: 'hinf_br75',
    weaponLabel: 'BR75',
    weaponImageUrl: '',
    weaponTinted: false,
    assistState: '',
    assistGamertag: '',
    assistTeamID: null,
    killerDamagePct: null,
    assistDamagePct: null,
    victimXuid: 'V',
    victimGamertag: 'Victime',
    ...over,
  }
}

function grenade(over: Partial<ReplayGrenade> = {}): ReplayGrenade {
  return { i: 0, rank: 0, s: '', slot: 0, t: 10, x: 0, y: 0, ...over }
}

/** Document 10 Hz : vie du tueur (0-100) et de la victime (0-20) — fin de vie à 2 000 ms. */
function docWithCouple(over: Partial<ReplayDocument> = {}) {
  return testReplayDoc({
    frameIntervalMs: 100,
    tracks: [
      {
        slot: 1,
        team: -1,
        xuid: 'K',
        points: [
          { t: 0, x: 0, y: 0 },
          { t: 100, x: 10, y: 0 },
        ],
        startFrame: 0,
        endFrame: 100,
      },
      {
        slot: 2,
        team: -1,
        xuid: 'V',
        points: [
          { t: 0, x: 5, y: 5 },
          { t: 20, x: 5, y: 4 },
        ],
        startFrame: 0,
        endFrame: 20,
      },
    ],
    ...over,
  })
}

/** Document 10 Hz portant `n` tirs consécutifs d'une arme du pack sonore (BR75). */
function docAvecTirs(n: number) {
  return testReplayDoc({
    frameIntervalMs: 100,
    shots: Array.from({ length: n }, (_, i) => ({ slot: 1, t: i, x: 0, y: 0, w: '0x2B1824D5' })),
    weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', fx: 'ballistic', key: 'hinf_br75' } },
  })
}

/** Document 10 Hz portant des lancers LIÉS à leur projectile : `flight` frames de vol, donc
 *  une fin de vol à la frame `t + flight` — l'instant que `buildGrenadeRestFx` rend et que
 *  l'explosion prend pour horloge (une seule règle de datation, écran et son). */
function docAvecVols(vols: { t: number; rank: number; flight: number }[]) {
  return docWithCouple({
    grenades: vols.map((v, i) => grenade({ t: v.t, rank: v.rank, s: 'projectile', proj: i })),
    projectiles: vols.map((v) => ({
      t0: v.t,
      p: [[0, 0, 0], [v.flight, 1, 1]],
      detoT: v.t + v.flight,
      detoX: 1,
      detoY: 1,
    })),
  })
}

describe('buildSoundTimeline', () => {
  it("pose le kill sur l'horloge DU FIL telle qu'elle arrive, sans la rejouer", () => {
    // Le kill est servi 5 000 ms sur l'horloge gameplay ; le fil l'a déjà recalé à 2 000 ms
    // (fin de vie de sa victime). La piste sonne à 2 000 — elle lit `replayMs`, pas `tMs`,
    // et ne refait aucun recalage (2026-09-05, J2 : un seul, celui de la page).
    const tl = buildSoundTimeline(docWithCouple(), [kill({ tMs: 5_000, replayMs: 2_000 })])
    expect(tl).toEqual([{ ms: 2_000, stem: 'hinf_br75' }])
  })

  it('sans weapon_key ou clé hors manifeste : silence — jamais le son d une voisine', () => {
    const tl = buildSoundTimeline(
      docWithCouple(),
      [kill({ weaponKey: '' }), kill({ weaponKey: 'hinf_mutilator' })],
    )
    expect(tl).toEqual([])
  })

  it("un kill À LA grenade sonne l'explosion DE SON TYPE (pas le geste du lancer)", () => {
    // La grenade à pointes n'a PAS de weapon_key (killicon GGGL 3) : sa vignette est la
    // seule donnée qui la nomme, et elle suffit — c'est tout l'objet de la jointure.
    const tl = buildSoundTimeline(
      docWithCouple(),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })],
    )
    expect(tl.map((e) => e.stem)).toEqual(['explosion_spike'])
  })

  it('un kill À LA MÊLÉE sonne le coup qui a tué (classe MELEE, sans arme nommée)', () => {
    const tl = buildSoundTimeline(
      docWithCouple(),
      [kill({ weaponKey: '', weaponLabel: '', weaponImageUrl: vignette('killfeed-65') })],
    )
    expect(tl.map((e) => e.stem)).toEqual(['melee_kill'])
  })

  it('les lancers sonnent par TYPE (rang -> stem), un rang hors table reste muet', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        grenades: [
          grenade({ t: 10, rank: 0 }),
          grenade({ t: 20, rank: 1 }),
          grenade({ t: 30, rank: 2 }),
          grenade({ t: 40, rank: 3 }),
          grenade({ t: 50, rank: 4 }),
        ],
      }),
      [],
    )
    expect(tl).toEqual([
      { ms: 1_000, stem: 'throw_frag' },
      { ms: 2_000, stem: 'throw_plasma' },
      { ms: 3_000, stem: 'throw_dynamo' },
      { ms: 4_000, stem: 'throw_spike' },
    ])
  })

  it('kills et lancers fusionnent en une piste TRIÉE', () => {
    const tl = buildSoundTimeline(
      docWithCouple({ grenades: [grenade({ t: 50, rank: 0 })] }),
      [kill()],
    )
    expect(tl.map((e) => e.ms)).toEqual([2_000, 5_000])
  })

  it('un lancer suivi de SON explosion garde les DEUX sons (mesure du 2026-08-18)', () => {
    // DÉCISION 4 DU PLAN R2, TRANCHÉE PAR LA MESURE ET ÉPINGLÉE ICI. La règle candidate
    // était : « si le lancer et l'explosion se chevauchent (< 0,3 s entre la fin du fichier
    // de lancer, 1,2 s, et le début de l'explosion) dans plus de la MOITIÉ des cas, ne
    // garder que l'explosion ». Mesure sur la piste RÉELLE des trois témoins (000d5950,
    // 01e1f945, 00162144) : 343 lancers, 16 explosions seulement, dont 5 chevauchent —
    // 31,3 %, sous le seuil. Les deux restent donc, et ce test interdit qu'un lancer
    // disparaisse en silence d'une future passe. Mesure de contrôle sur la fin de vol de
    // TOUS les projectiles appariés (296 lancers), qui ne dépend d'aucun kill : 48,6 %,
    // sous le seuil elle aussi — les deux mesures concordent.
    //
    // CE QUE LA MESURE AVAIT TROUVÉ À LA PLACE, et qui expliquait la remarque « j'ai pas les
    // explosions » : l'explosion ne sonnait QUE sur un kill à la grenade — 16 lancers sur
    // 343 en produisaient une (4,7 %), ZÉRO sur 00162144 (143 lancers). C'est ce point-là
    // que la décision du 18/08 a tranché (lot R2-G) : la fin de vol sonne désormais AUSSI,
    // ce qui ne change RIEN à la règle épinglée ici — le lancer et l'explosion coexistent.
    // Ce document-ci ne lie aucun projectile : sa seule explosion est donc celle du kill.
    const doc = docWithCouple({ grenades: [grenade({ t: 8, rank: 3 })] })
    // Lancer à 800 ms (fichier tenu jusqu'à 2 000 ms) et explosion posée par le fil à
    // 2 000 ms : 0 ms d'écart, le pire cas mesuré. Les deux événements sont là.
    const tl = buildSoundTimeline(doc, [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })])
    expect(tl).toEqual([
      { ms: 800, stem: 'throw_spike' },
      { ms: 2_000, stem: 'explosion_spike' },
    ])
  })

  it('CHAQUE tir sonne son arme — aucun filtrage de densité (décision du 2026-08-15)', () => {
    // Six tirs de la même arme en 600 ms : les six sonnent. Le seul plafond est technique
    // (voix simultanées, replayAudio.ts), et il ne vit pas dans cette table.
    const tl = buildSoundTimeline(docAvecTirs(6), [])
    expect(tl.map((e) => e.stem)).toEqual(Array(6).fill('hinf_br75'))
    expect(tl.map((e) => e.ms)).toEqual([0, 100, 200, 300, 400, 500])
  })

  it('un tir dont l arme n a ni clé ni fichier reste MUET, jamais le son d une voisine', () => {
    // Trois cas de silence : arme sans identifiant, identifiant hors table de libellés,
    // et arme du registre absente du pack sonore (Bandit — mesure du lot 5).
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      shots: [
        { slot: 1, t: 0, x: 0, y: 0 },
        { slot: 1, t: 10, x: 0, y: 0, w: '0xINCONNU' },
        { slot: 1, t: 20, x: 0, y: 0, w: '0xMUT1L4' },
      ],
      weaponLabels: { '0xMUT1L4': { en: 'Mutilator', fr: 'Mutilator', key: 'hinf_mutilator' } },
    })
    expect(buildSoundTimeline(doc, [])).toEqual([])
  })

  it('un libellé SANS clé ne sonne pas : la clé est posée à la requête, jamais devinée', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      shots: [{ slot: 1, t: 0, x: 0, y: 0, w: '0x2B1824D5' }],
      weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', fx: 'ballistic' } },
    })
    expect(buildSoundTimeline(doc, [])).toEqual([])
  })

  it('tirs, kills et lancers cohabitent sur UNE piste triée', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        shots: [{ slot: 1, t: 5, x: 0, y: 0, w: '0x2B1824D5' }],
        weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', key: 'hinf_br75' } },
        grenades: [grenade({ t: 50, rank: 0 })],
      }),
      [kill()],
    )
    expect(tl.map((e) => e.ms)).toEqual([500, 2_000, 5_000])
  })

  it("un épisode d'équipement sonne l'activation au début et la désactivation à sa fin MESURÉE", () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentEpisodes: [
          { slot: 1, fam: 'camo', t0: 10, t1: 30, endRead: true },
          { slot: 1, fam: 'overshield', t0: 40, t1: 60, endRead: true },
        ],
      }),
      [],
    )
    expect(tl).toEqual([
      { ms: 1_000, stem: 'camo_activate' },
      { ms: 3_000, stem: 'camo_deactivate' },
      { ms: 4_000, stem: 'overshield_activate' },
      { ms: 6_000, stem: 'overshield_deactivate' },
    ])
  })

  it('un épisode fermé par la MORT ne sonne PAS de désactivation : rien ne l’a mesurée', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentEpisodes: [{ slot: 2, fam: 'camo', t0: 5, t1: 20 }], // endRead absent = mort
      }),
      [],
    )
    expect(tl).toEqual([{ ms: 500, stem: 'camo_activate' }])
  })

  it("une famille d'équipement hors table reste muette — jamais le son d'une voisine", () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentEpisodes: [{ slot: 1, fam: 'grapple', t0: 10, t1: 30, endRead: true }],
      }),
      [],
    )
    expect(tl).toEqual([])
  })

  it('une POSE du mur sonne au geste (t0), et rien à la disparition de l objet', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentPlacements: [
          { t0: 10, t1: 90, x: 0, y: 0, family: 'wall', id: '0x528fce46', owner: 1, origin: 'deployed' },
        ],
      }),
      [],
    )
    expect(tl).toEqual([{ ms: 1_000, stem: 'wall_activate' }])
  })

  /**
   * LA FAILLE SONNE AILLEURS.
   * LA BALISE RESTE MUETTE.
   *
   * L'emprunt du traqueur est adossé à une PARENTÉ (même appareil, un mode près : le capteur
   * balaie en boucle, le traqueur émet une impulsion unique — le geste de pose est le même),
   * pas au fait qu'il reste un son disponible. LA STRUCTURE DU JEU L'A CONFIRMÉ DEPUIS, sans
   * qu'on le lui demande : les deux `eqip` atteignent la MÊME banque sonore (`7acb11cc`).
   *
   * LE CHAMP DE RÉPARATION SONNE DEPUIS LE 2026-08-19 (`PLAN_EQUIPEMENTS_MANQUANTS_SONS`,
   * phase 3) : son son est EXTRAIT DU JEU par la chaîne `eqip -> effe -> snd! -> sbnk`, depuis
   * une banque que le jeu nomme lui-même (`sb_007_abl_repairfield.pck`). Ce n'est pas un
   * emprunt, c'est sa source.
   *
   * LA FAILLE DU TRANSLOCATEUR N EST PLUS DANS CETTE TABLE (schéma 95). Ce test lui faisait sonner une
   * pose `deployed` de la balise que le film ne produit pas (0 sur le parc depuis la règle du 15/09),
   * et masquait ainsi un son mort depuis début septembre. Sa pose est désormais lue dans le film
   * (`riftPoses`) : le test sur données réelles est `riftPoseSound.test.ts`.
   */
  it('le TRAQUEUR et le CHAMP sonnent par leur UTILISATION, jamais en plus par une pose', () => {
    // Le capteur, le traqueur, le champ et l'écran sonnent à leur utilisation datée
    // (`carriedUseSound.ts`, données réelles : `carriedUseSound.test.ts`). Une pose `deployed` de
    // ces familles, si le film en produisait encore, ne sonnerait pas son geste une seconde fois.
    const tl = buildSoundTimeline(
      docWithCouple({
        abilityLabels: {
          '12': { en: 'Threat Seeker', fr: 'traqueur de menaces', family: 'threat_seeker' },
          '23': { en: 'Repair Field', fr: 'champ de reparation', family: 'repair_field' },
        },
        carriedEquipment: [
          { slot: 1, r: 12, t0: 5, t1: 30, energy: [], uses: [10] },
          { slot: 1, r: 23, t0: 60, t1: 100, energy: [], uses: [70], tracked: [{ t0: 70, t1: 95 }] },
        ],
        equipmentPlacements: [
          { t0: 10, t1: 90, x: 0, y: 0, family: 'threat_seeker', id: '0x0001', owner: 1, origin: 'deployed' },
          { t0: 70, t1: 95, x: 2, y: 2, family: 'repair_field', id: '0x0003', owner: 1, origin: 'deployed' },
        ],
      }),
      [],
    )
    expect(tl).toEqual([
      { ms: 1_000, stem: 'sensor_activate' },
      // Le champ de réparation TIRE une variante (lot du 2026-08-26) : l'événement porte les
      // trois fichiers, le choix se fait à la lecture.
      { ms: 7_000, stem: 'repair_field_activate', variants: SOUND_VARIANTS.repair_field_activate },
      // SA FIN (décision produit du 2026-08-26) : la suppression, écrite par le film, de l'objet que
      // le champ engendre (`tracked[].t1`), jamais la pose. SEULE famille dans ce cas.
      { ms: 9_500, stem: 'repair_field_end', variants: SOUND_VARIANTS.repair_field_end },
    ])
  })

  it('une pose de famille sans fichier (objet non identifié) reste MUETTE', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentPlacements: [
          { t0: 10, t1: 90, x: 0, y: 0, family: 'other', id: '0x4396db42', owner: -1, origin: 'deployed' },
          { t0: 20, t1: 90, x: 0, y: 0, family: 'famille_future', id: '0x00528fce', owner: 2, origin: 'deployed' },
        ],
      }),
      [],
    )
    expect(tl).toEqual([])
  })

  it('un objet LÂCHÉ À LA MORT ne sonne pas : ce n est pas un geste de pose', () => {
    // 88,6 % des poses du corpus sont des lâchers. Les sonner ferait partir un « mur déployé »
    // à chaque mort tenant un mur — la même règle que le calque, et elle est PARTAGÉE.
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentPlacements: [
          { t0: 10, t1: 90, x: 0, y: 0, family: 'wall', id: '0x528fce46', owner: 1, origin: 'dropped' },
          { t0: 20, t1: 90, x: 0, y: 0, family: 'sensor', id: '0x72199cba', owner: 1, origin: 'unknown' },
        ],
      }),
      [],
    )
    expect(tl).toEqual([])
  })

  it("une pose SANS origine (artefact antérieur au schéma 10) ne sonne pas non plus", () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentPlacements: [
          { t0: 10, t1: 90, x: 0, y: 0, family: 'wall', id: '0x528fce46', owner: 1 },
        ],
      }),
      [],
    )
    expect(tl).toEqual([])
  })

  it('un mur déployé sonne UNE fois : l appareil se tait, les panneaux sonnent', () => {
    // L'appareil qui vole et ses panneaux sont DEUX poses `deployed` du même mur.
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentPlacements: [
          { t0: 10, t1: 40, x: 0, y: 0, family: 'wall', id: '0x8e2dc574', owner: 1, origin: 'deployed' },
          { t0: 14, t1: 60, x: 2, y: 0, family: 'wall', id: '0x686b40c9', owner: 1, origin: 'deployed' },
        ],
      }),
      [],
    )
    expect(tl).toEqual([{ ms: 1_400, stem: 'wall_activate' }])
  })

  it('deux tractions de grappin sonnent deux fois, chacune SON tir à SON t0', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        grappleLines: [
          { slot: 2, t0: 12, t1: 18, ax: 6, ay: 1 },
          { slot: 1, t0: 5, t1: 20, ax: 3, ay: 3 },
        ],
      }),
      [],
    )
    expect(tl).toEqual([
      { ms: 500, stem: 'grapple_fire', variants: SOUND_VARIANTS.grapple_fire },
      { ms: 1_200, stem: 'grapple_fire', variants: SOUND_VARIANTS.grapple_fire },
    ])
  })

  it('un document sans grappleLines ne sonne aucun grappin', () => {
    const tl = buildSoundTimeline(docWithCouple(), [])
    expect(tl).toEqual([])
  })
})

/**
 * L'EXPLOSION DE FIN DE VOL (lot R2-G, décision utilisateur du 2026-08-18 : « que ça kill ou
 * pas, elles explosent donc faut jouer le son »).
 *
 * CE QUE CES CAS TIENNENT, et qu'aucune écoute ne dirait à coup sûr : l'instant est celui de
 * `buildGrenadeRestFx` — la FRAME DE FIN DE VOL, pas la frame du lancer ; un type non établi
 * ne sonne rien plutôt que l'explosion d'à côté ; et un kill à la grenade ne fait pas sonner
 * deux fois la même détonation.
 */
describe('buildSoundTimeline — explosions de fin de vol', () => {
  it('chaque grenade dont le type est établi sonne SON explosion, à sa fin de vol', () => {
    // Quatre vols de longueurs différentes : l'explosion suit le projectile, pas le geste.
    const tl = buildSoundTimeline(
      docAvecVols([
        { t: 10, rank: 0, flight: 14 },
        { t: 20, rank: 1, flight: 5 },
        { t: 30, rank: 2, flight: 8 },
        { t: 40, rank: 3, flight: 20 },
      ]),
      [],
    )
    expect(tl.filter((e) => e.stem.startsWith('explosion_'))).toEqual([
      { ms: 2_400, stem: 'explosion_frag' }, // 10 + 14
      { ms: 2_500, stem: 'explosion_plasma' }, // 20 + 5
      { ms: 3_800, stem: 'explosion_dynamo' }, // 30 + 8
      { ms: 6_000, stem: 'explosion_spike' }, // 40 + 20
    ])
    // Les lancers restent : décision 4 du plan R2, mesurée sous le seuil (cf. test S2).
    expect(tl.filter((e) => e.stem.startsWith('throw_'))).toHaveLength(4)
  })

  it('la DYNAMO sonne aussi, alors que l écran ne la fait pas détoner (nappe)', () => {
    // `restKindOf(2)` rend une nappe électrique et non une explosion : c'est un choix de
    // RENDU. La décharge s'entend quand même, et le pack porte son fichier.
    const tl = buildSoundTimeline(docAvecVols([{ t: 10, rank: 2, flight: 6 }]), [])
    expect(tl.map((e) => e.stem)).toEqual(['throw_dynamo', 'explosion_dynamo'])
  })

  it('un type NON ÉTABLI reste muet des deux côtés — jamais l explosion d une voisine', () => {
    const tl = buildSoundTimeline(docAvecVols([{ t: 10, rank: 7, flight: 6 }]), [])
    expect(tl).toEqual([])
  })

  it('une grenade sans projectile lié ne sonne que son lancer : rien ne date sa fin', () => {
    const tl = buildSoundTimeline(docWithCouple({ grenades: [grenade({ t: 10, rank: 0 })] }), [])
    expect(tl).toEqual([{ ms: 1_000, stem: 'throw_frag' }])
  })

  it('un kill à la grenade et LA fin de vol du même type : UNE seule explosion', () => {
    // Le kill du fil tombe à 2 000 ms (fin de vie de la victime) ; la fin de vol du vol lié
    // aussi (frame 6 + 14 = 20). Même type : c'est la même détonation, entendue deux fois.
    const tl = buildSoundTimeline(
      docAvecVols([{ t: 6, rank: 3, flight: 14 }]),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })],
    )
    expect(tl).toEqual([
      { ms: 600, stem: 'throw_spike' },
      { ms: 2_000, stem: 'explosion_spike' },
    ])
  })

  it('c est la FIN DE VOL qui cède, pas le kill : l explosion reste sur l horloge du fil', () => {
    // Fin de vol à 2 100 ms, kill à 2 000 ms : 100 ms d écart, sous le seuil. L instant
    // retenu est celui du KILL — celui qui date déjà le flash de la fiche et l effet de mort.
    const tl = buildSoundTimeline(
      docAvecVols([{ t: 7, rank: 3, flight: 14 }]),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })],
    )
    expect(tl.filter((e) => e.stem === 'explosion_spike')).toEqual([{ ms: 2_000, stem: 'explosion_spike' }])
  })

  it('au-delà de 0,3 s, les deux sonnent : ce sont deux détonations distinctes', () => {
    // Fin de vol à 2 400 ms contre un kill à 2 000 ms : 400 ms, au-dessus du seuil.
    const tl = buildSoundTimeline(
      docAvecVols([{ t: 10, rank: 3, flight: 14 }]),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })],
    )
    expect(tl.filter((e) => e.stem === 'explosion_spike').map((e) => e.ms)).toEqual([2_000, 2_400])
  })

  it('un kill d un AUTRE type ne masque pas l explosion : le dédoublonnage est par TYPE', () => {
    const tl = buildSoundTimeline(
      docAvecVols([{ t: 6, rank: 0, flight: 14 }]),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })], // Spike
    )
    // À instant égal, le tri conserve l'ordre de construction : le kill d'abord.
    expect(tl.filter((e) => e.stem.startsWith('explosion_'))).toEqual([
      { ms: 2_000, stem: 'explosion_spike' },
      { ms: 2_000, stem: 'explosion_frag' },
    ])
  })

  it('un kill n annule qu UNE fin de vol : la jumelle du même type garde la sienne', () => {
    // Deux grenades à pointes finissent leur vol au même instant, un seul kill : l une est
    // la détonation que le fil raconte, l autre a bel et bien explosé sans tuer personne.
    const tl = buildSoundTimeline(
      docAvecVols([
        { t: 6, rank: 3, flight: 14 },
        { t: 6, rank: 3, flight: 14 },
      ]),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })],
    )
    expect(tl.filter((e) => e.stem === 'explosion_spike').map((e) => e.ms)).toEqual([2_000, 2_000])
  })
})

describe('buildSoundTimeline — filtre par catégorie (tiroir de réglages, phase 2)', () => {
  const ALL_ON: SoundCategoryFilter = { weapon: true, grenade: true, melee: true, equipment: true, objective: true, voice: true }

  it('sans 4e paramètre, comportement INCHANGÉ : les cinq catégories sonnent', () => {
    const tl = buildSoundTimeline(docAvecTirs(2), [])
    expect(tl.map((e) => e.stem)).toEqual(['hinf_br75', 'hinf_br75'])
  })

  it('catégorie ARMES coupée : ni le tir ni le kill d arme ne sonnent, la grenade reste', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        shots: [{ slot: 1, t: 5, x: 0, y: 0, w: '0x2B1824D5' }],
        weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', key: 'hinf_br75' } },
        grenades: [grenade({ t: 50, rank: 0 })],
      }),
      [kill()], // kill à l'arme (hinf_br75)
      { ...ALL_ON, weapon: false },
    )
    expect(tl.map((e) => e.stem)).toEqual(['throw_frag'])
  })

  it('catégorie GRENADES coupée : ni lancer, ni fin de vol, ni kill à la grenade — l arme reste', () => {
    // Les TROIS sources de son de grenade sont ici : le geste, la fin de vol du projectile
    // lié (lot R2-G) et la vignette du kill. Le filtre les coupe toutes les trois.
    const tl = buildSoundTimeline(
      docWithCouple({
        shots: [{ slot: 1, t: 5, x: 0, y: 0, w: '0x2B1824D5' }],
        weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', key: 'hinf_br75' } },
        grenades: [grenade({ t: 6, rank: 3, s: 'projectile', proj: 0 })],
        projectiles: [{ t0: 6, p: [[0, 0, 0], [14, 1, 1]], detoT: 20, detoX: 1, detoY: 1 }],
      }),
      [kill({ weaponKey: '', weaponImageUrl: vignette('killfeed-49') })], // kill à la grenade à pointes
      { ...ALL_ON, grenade: false },
    )
    expect(tl.map((e) => e.stem)).toEqual(['hinf_br75'])
  })

  it('catégorie MÊLÉE coupée : le coup fatal ne sonne plus', () => {
    const tl = buildSoundTimeline(
      docWithCouple(),
      [kill({ weaponKey: '', weaponLabel: '', weaponImageUrl: vignette('killfeed-65') })],
      { ...ALL_ON, melee: false },
    )
    expect(tl).toEqual([])
  })

  it('catégorie ÉQUIPEMENTS coupée : ni activation, ni désactivation, ni POSE, ni TIR DE GRAPPIN ne sonnent', () => {
    const tl = buildSoundTimeline(
      docWithCouple({
        equipmentEpisodes: [{ slot: 1, fam: 'camo', t0: 10, t1: 30, endRead: true }],
        equipmentPlacements: [
          { t0: 12, t1: 90, x: 0, y: 0, family: 'wall', id: '0x528fce46', owner: 1, origin: 'deployed' },
        ],
        grappleLines: [{ slot: 1, t0: 15, t1: 25, ax: 3, ay: 3 }],
      }),
      [],
      { ...ALL_ON, equipment: false },
    )
    expect(tl).toEqual([])
  })

  it('toutes catégories coupées : silence total, jamais une erreur', () => {
    const tl = buildSoundTimeline(
      docWithCouple({ grenades: [grenade({ t: 50, rank: 0 })] }),
      [kill()],
      { weapon: false, grenade: false, melee: false, equipment: false, objective: false, voice: false },
    )
    expect(tl).toEqual([])
  })
})

/**
 * LE TAG SEUL DÉCIDE DU SON D'UNE ARME DE VÉHICULE (retours du rejeu 2026-09-23, lot L1.5).
 *
 * Le lot 5.8.4 départageait `c7d50912` par la famille du châssis tireur, en le croyant partagé par
 * LAAG, Gauss et roquettes. C'est le LANCE-ROQUETTES du Rockethog (`WARTHOG_FINAL_2026-09-02.md`
 * §1) ; aucun châssis ne porte la famille `rockethog`, et ses 127 tirs du parc (tourelle enfant
 * `bcfb852f` de famille vide, ou châssis `warthog`) étaient muets depuis le 21/09.
 */
describe('shotSoundStem — l arme seule décide (plus de départage par châssis)', () => {
  const HOG = '0xC7D5091200000000'
  // Le registre des armes de véhicule du document (schéma 69) : c'est lui qui nomme le son.
  const REGISTRE: NonNullable<ReplayDocument['vehicleWeapons']> = {
    [HOG]: {
      vehicle: 'rockethog', en: 'Rocket Launcher', fr: 'Lance-roquettes', fire: 'single',
      fx: 'explosive', tint: 'blast', sound: 'vehicle_shot_warthog_rocket_1',
    },
    '0x0001543500000000': {
      vehicle: 'ghost', en: 'Plasma Cannons', fr: 'Canons à plasma', fire: 'continuous',
      fx: 'plasma', tint: 'plasma_hot', sound: 'vehicle_shot_ghost_1',
    },
  }

  /** Un document portant UN véhicule de la famille donnée au slot 700. */
  function docAvecHog(family: string | undefined) {
    return testReplayDoc({
      frameIntervalMs: 100,
      vehicleWeapons: REGISTRE,
      vehicles: [
        { slot: 700, gen: 1, t0: 0, t1: 50, t1max: 50, end: 'unknown', family, samples: [], rides: [] },
      ],
      shots: [{ slot: 1, t: 0, x: 0, y: 0, w: HOG, v: 700 }],
    })
  }

  it('le Rockethog sonne ses roquettes, quelle que soit la famille publiée du porteur', () => {
    for (const family of [undefined, 'warthog', 'rockethog']) {
      const doc = docAvecHog(family)
      expect(shotSoundStem(doc, doc.shots[0]), String(family)).toBe('vehicle_shot_warthog_rocket_1')
    }
  })

  it('un tag SANS ambiguïté ne dépend d aucune famille : le Ghost sonne même sans porteur lu', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      vehicleWeapons: REGISTRE,
      vehicles: [],
      shots: [{ slot: 1, t: 0, x: 0, y: 0, w: '0x0001543500000000', v: 700 }],
    })
    expect(shotSoundStem(doc, doc.shots[0])).toBe('vehicle_shot_ghost_1')
  })

  it('le REGISTRE garde la main : une arme de joueur tirée d un siège sonne son arme', () => {
    const doc = testReplayDoc({
      frameIntervalMs: 100,
      vehicles: [
        { slot: 700, gen: 1, t0: 0, t1: 50, t1max: 50, end: 'unknown', family: 'warthog', samples: [], rides: [] },
      ],
      shots: [{ slot: 1, t: 0, x: 0, y: 0, w: '0x2B1824D5', v: 700 }],
      weaponLabels: { '0x2B1824D5': { en: 'BR75', fr: 'BR75', fx: 'ballistic', key: 'hinf_br75' } },
    })
    expect(shotSoundStem(doc, doc.shots[0])).toBe('hinf_br75')
  })
})

describe('killSourceSpriteStem', () => {
  it("rend le stem de la vignette, et rien quand il n'y a rien à lire", () => {
    expect(killSourceSpriteStem(vignette('killfeed-46'))).toBe('killfeed-46')
    expect(killSourceSpriteStem('killfeed-65.png')).toBe('killfeed-65')
    expect(killSourceSpriteStem(vignette('killfeed-46') + '?v=2')).toBe('killfeed-46')
    expect(killSourceSpriteStem('')).toBe('')
    expect(killSourceSpriteStem(undefined)).toBe('')
    expect(killSourceSpriteStem('/static/sounds/halo_infinite/melee_kill.ogg')).toBe('')
  })
})

// killSound remplace la façade `killSoundStem` (supprimée le 2026-08-16, elle n'avait plus
// d'appelant de production) : MÊMES quatre cas, plus la CATÉGORIE, qui est ce que le filtre
// du tiroir coupe. Sans elle, une grenade rangée en « weapon » se tairait avec les armes.
describe('killSound', () => {
  it('les QUATRE grenades sonnent chacune la sienne (ordre du dépôt : frag/plasma/dynamo/spike)', () => {
    const sounds = ['killfeed-46', 'killfeed-47', 'killfeed-48', 'killfeed-49'].map((s) =>
      killSound({ weaponKey: '', weaponImageUrl: vignette(s) }),
    )
    expect(sounds).toEqual([
      { stem: 'explosion_frag', category: 'grenade' },
      { stem: 'explosion_plasma', category: 'grenade' },
      { stem: 'explosion_dynamo', category: 'grenade' },
      { stem: 'explosion_spike', category: 'grenade' },
    ])
  })

  it('la VIGNETTE prime sur la clé : une grenade qui a les deux ne sonne pas deux vérités', () => {
    expect(
      killSound({
        weaponKey: 'hinf_frag_grenade',
        weaponImageUrl: vignette('killfeed-46'),
      }),
    ).toEqual({ stem: 'explosion_frag', category: 'grenade' })
    // Et la clé de grenade, seule, ne sonne plus rien : le pack n'a pas d'explosion partagée.
    expect(killSound({ weaponKey: 'hinf_frag_grenade', weaponImageUrl: '' })).toBeUndefined()
  })

  it("une ARME garde son son : sa vignette n'est pas dans la table, la clé répond", () => {
    expect(killSound({ weaponKey: 'hinf_br75', weaponImageUrl: vignette('killfeed-00') })).toEqual({
      stem: 'hinf_br75',
      category: 'weapon',
    })
  })

  it('source sans vignette ET sans clé (étiquette AMBIGU) : silence, jamais une voisine', () => {
    expect(killSound({ weaponKey: '', weaponImageUrl: '' })).toBeUndefined()
  })

  it('le répulseur sonne par sa vignette, catégorie ARME (lot R6, jpt! identifié le 2026-08-25)', () => {
    // Jusqu'au lot R6, ce cas était un SILENCE mesuré (lot R2.4, 2026-08-16) : la vignette
    // existait sans source de dégât mesurée pour y mener. Le `jpt!` (07104b31) a depuis été
    // identifié par RE hors ligne (`himap`, cf. replaySoundAssets.guard.test.ts) et nommé
    // "Repulsor" côté Go, sans weapon_key (arme hors registre, comme Mutilator/Sandwich) —
    // d'où une catégorie `weapon` qui arrive PAR LA VIGNETTE, pas par la clé canonique.
    expect(killSound({ weaponKey: '', weaponImageUrl: vignette('killfeed-56') })).toEqual({
      stem: 'repulsor_kill',
      category: 'weapon',
    })
  })

  it('une vignette hors table sonore et sans clé reste un SILENCE, jamais une voisine', () => {
    expect(killSound({ weaponKey: '', weaponImageUrl: vignette('killfeed-57') })).toBeUndefined()
  })
})

const TL: ReplaySoundEvent[] = [
  { ms: 1_000, stem: 'a' },
  { ms: 1_200, stem: 'b' },
  { ms: 5_000, stem: 'c' },
]

describe('curseur sonore', () => {
  it('resync pose le curseur APRÈS les événements déjà passés', () => {
    expect(resyncSoundCursor(TL, 0)).toEqual({ ms: 0, idx: 0 })
    expect(resyncSoundCursor(TL, 1_000)).toEqual({ ms: 1_000, idx: 1 })
    expect(resyncSoundCursor(TL, 9_000)).toEqual({ ms: 9_000, idx: 3 })
  })

  it('lecture continue : chaque événement part UNE fois, à son passage', () => {
    let cur = resyncSoundCursor(TL, 900)
    const step1 = advanceSoundCursor(TL, cur, 1_100)
    expect(step1.fire.map((e) => e.stem)).toEqual(['a'])
    cur = step1.cursor
    const step2 = advanceSoundCursor(TL, cur, 1_200) // borne incluse
    expect(step2.fire.map((e) => e.stem)).toEqual(['b'])
    const step3 = advanceSoundCursor(TL, step2.cursor, 1_900)
    expect(step3.fire).toEqual([])
  })

  it('saut long en avant (scrub) : recalage SILENCIEUX, rien ne part', () => {
    const cur = resyncSoundCursor(TL, 0)
    const jumped = advanceSoundCursor(TL, cur, 1_500) // saut > SOUND_RESYNC_JUMP_MS
    expect(jumped.fire).toEqual([])
    expect(jumped.cursor.idx).toBe(2) // a (1 000) et b (1 200) enjambés, jamais rejoués
  })

  it('un saut JUSTE sous le seuil reste une lecture continue : ce qui est passé sonne', () => {
    const cur = resyncSoundCursor(TL, 0)
    const step = advanceSoundCursor(TL, cur, SOUND_RESYNC_JUMP_MS)
    expect(step.fire.map((e) => e.stem)).toEqual(['a'])
  })

  it('recul (rebouclage, scrub arrière) : recalage silencieux, puis la suite rejoue', () => {
    const back = advanceSoundCursor(TL, resyncSoundCursor(TL, 6_000), 100)
    expect(back.fire).toEqual([])
    const next = advanceSoundCursor(TL, back.cursor, 1_050)
    expect(next.fire.map((e) => e.stem)).toEqual(['a'])
  })
})

describe('soundEnvelope', () => {
  it('un son joue jusqu au bout de son fichier, fondu sur le dernier quart de seconde', () => {
    // 3,33 s : la durée de l explosion de fragmentation livrée (lot R2.3).
    expect(soundEnvelope(3.33)).toEqual({ fadeStartS: 3.33 - SOUND_FADE_S, stopS: 3.33 })
  })

  it('au-delà du plafond de sûreté, la coupe reprend la main', () => {
    expect(soundEnvelope(30)).toEqual({
      fadeStartS: SOUND_CUT_MAX_S - SOUND_FADE_S,
      stopS: SOUND_CUT_MAX_S,
    })
  })

  it('un son court joue entier, le fondu est borné à sa moitié (pas de claquement)', () => {
    expect(soundEnvelope(0.3)).toEqual({ fadeStartS: 0.15, stopS: 0.3 })
  })
})
