/**
 * killFeedLogic.test.ts — le recalage des deux horloges, le fil PERMANENT, et le
 * rattachement des médailles.
 *
 * Les chiffres viennent du match 000d5950 : T0 = 18 465 ms (real_start_time −
 * start_time_utc), premier kill à 35 306 ms sur l'horloge BRUTE, donc 16 841 ms sur
 * l'horloge gameplay que sert la Match View. Rattachement médaille→kill mesuré sur ce
 * même match : 42/44 à ≤ 500 ms, 2 médailles seules.
 */
import { describe, expect, it } from 'vitest'

import type { KillEvent } from '@/features/match-view/_momentum'

import {
  alignFeed,
  alignFeedByOrigin,
  alignFeedToTracks,
  buildFeedEntries,
  feedAt,
  toReplayKills,
  type MedalEvent,
  type ReplayKill,
} from './killFeedLogic'
import { replayClock } from './replayClock'
import { testReplayDoc } from '../test/testDoc'

const T0 = 18_465

function kill(tMs: number, xuid = 'x1', victimXuid = ''): KillEvent {
  return {
    tMs,
    xuid,
    ally: true,
    teamID: 0,
    weaponKey: 'hinf_br75',
    weaponLabel: 'BR75',
    weaponImageUrl: '/static/weapons/br75.png',
    weaponTinted: true,
    assistState: '',
    assistGamertag: '',
    assistTeamID: null,
    killerDamagePct: null,
    assistDamagePct: null,
    victimXuid,
    victimGamertag: '',
  }
}

function medal(tMs: number, xuid = 'x1', name = 'No Scope'): MedalEvent {
  return {
    tMs,
    xuid,
    gamertag: 'GT',
    name,
    label: 'Sans lunette',
    description: 'Desc',
    imageUrl: '/static/medals/1.png',
  }
}

describe('toReplayKills', () => {
  it('remet le countdown que la Match View avait retranché', () => {
    // 16 841 ms sur l'horloge gameplay = 35 306 ms sur celle du film, la seule que le
    // rejeu connaisse.
    const [k] = toReplayKills([kill(16_841)], T0)
    expect(k.replayMs).toBe(35_306)
  })

  it("n'ajoute rien quand le countdown est inconnu", () => {
    // T0 nul veut dire que la correction n'a pas eu lieu côté events non plus : les deux
    // horloges coïncident déjà, et ajouter quoi que ce soit les décalerait.
    expect(toReplayKills([kill(16_841)], 0)[0].replayMs).toBe(16_841)
    expect(toReplayKills([kill(16_841)], Number.NaN)[0].replayMs).toBe(16_841)
  })

  it('trie chronologiquement — feedAt en dépend', () => {
    const out = toReplayKills([kill(30_000), kill(10_000), kill(20_000)], T0)
    expect(out.map((k) => k.tMs)).toEqual([10_000, 20_000, 30_000])
  })
})

/**
 * Un document 10 Hz, frameCount 200 (horizon 19 900 ms) :
 *  - la victime V meurt deux fois (frames 20 et 80, soit 2 000 et 8 000 ms) ;
 *  - W meurt une fois (frame 50, 5 000 ms) sans qu'aucun kill ne le revendique ;
 *  - S survit (sa vie couvre l'horizon).
 */
function docSpec() {
  const track = (xuid: string, startFrame: number, endFrame: number) => ({
    slot: 1,
    team: -1,
    xuid,
    points: [{ t: startFrame, x: 0, y: 0 }],
    startFrame,
    endFrame,
  })
  return {
    frameIntervalMs: 100,
    tracks: [track('V', 0, 20), track('V', 40, 80), track('W', 0, 50), track('S', 0, 199)],
  }
}

function docWithLives() {
  return testReplayDoc(docSpec())
}

describe('alignFeedToTracks — le fil sur le référentiel des pistes', () => {
  // Les kills arrivent avec le décalage d'origine de l'artefact : +500 ms ici, +3 678 ms
  // sur le témoin 000d5950 (mesure 2026-08-14, cf. en-tête du module).
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]

  it('mesure le décalage du document et pose chaque kill SUR la fin de vie de sa victime', () => {
    const out = alignFeedToTracks(kills, 0, docWithLives())
    expect(out.offsetMs).toBe(500)
    // L'instant de la ligne est EXACTEMENT celui du flash de fiche (fin de piste).
    expect(out.kills.map((k) => k.replayMs)).toEqual([2_000, 8_000])
  })

  it('corrige un kill inappariable du décalage MESURÉ — jamais d\'une constante', () => {
    const out = alignFeedToTracks([...kills, kill(12_500, 'k3')], 0, docWithLives())
    expect(out.kills.map((k) => k.replayMs)).toEqual([2_000, 8_000, 12_000])
  })

  it('sans aucune paire mesurable, l\'horloge brute reste — rien n\'est inventé', () => {
    const out = alignFeedToTracks([kill(2_500, 'k1')], 0, docWithLives())
    expect(out.offsetMs).toBeNull()
    expect(out.kills[0].replayMs).toBe(2_500)
  })

  it('la mort sans kill fait une MORT NEUTRE à l\'instant de la piste ; jamais de doublon', () => {
    const out = alignFeedToTracks(kills, 0, docWithLives())
    // W (5 000 ms) n'a pas de ligne de kill -> mort neutre. Les deux fins de vie de V
    // sont consommées par leurs kills : AUCUNE ligne neutre pour elles.
    expect(out.deaths).toEqual([{ replayMs: 5_000, xuid: 'W', kind: '', img: '', tinted: false, proven: false }])
  })

  it('un survivant de fin de partie ne meurt pas dans le fil', () => {
    const out = alignFeedToTracks(kills, 0, docWithLives())
    expect(out.deaths.some((d) => d.xuid === 'S')).toBe(false)
  })

  it('un kill SANS victime au voisinage met son VETO sur la mort neutre (anti-doublon)', () => {
    // Le kill non attribué à 5 400 ms peut être celui de W : pas de ligne neutre.
    const out = alignFeedToTracks([...kills, kill(5_900, 'k3')], 0, docWithLives())
    expect(out.deaths).toEqual([])
  })

  it('sans appariement mesuré, AUCUNE mort neutre — on ne sait pas dédoublonner', () => {
    const out = alignFeedToTracks([kill(5_500, 'k1')], 0, docWithLives())
    expect(out.deaths).toEqual([])
  })
})

describe("alignFeedByOrigin — le fil sur l'origine publiée par l'artefact", () => {
  // Même montage que le repli : l'artefact publie 500 ms d'origine au lieu de la faire
  // mesurer au navigateur.
  const DOC_ORIGINE = testReplayDoc({ ...docSpec(), originMs: 500 })
  // L'horloge de la page, établie sur ce document : c'est elle qui porte la soustraction.
  const HORLOGE = replayClock(DOC_ORIGINE)!
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]

  it("retranche l'origine à TOUS les kills — une soustraction, pas un appariement", () => {
    const out = alignFeedByOrigin(kills, 0, DOC_ORIGINE, HORLOGE)
    expect(out.kills.map((k) => k.replayMs)).toEqual([2_000, 8_000])
    expect(out.offsetMs).toBe(500)
  })

  it('recale AUSSI les kills sans victime nommée — ce que le repli ne savait pas faire', () => {
    // Le cas du témoin 606d9844 : 35 kills, 0 victime nommée. L'appariement laissait
    // l'horloge brute ; l'origine les corrige comme les autres.
    const out = alignFeedByOrigin([kill(2_500, 'k1'), kill(8_500, 'k2')], 0, DOC_ORIGINE, HORLOGE)
    expect(out.kills.map((k) => k.replayMs)).toEqual([2_000, 8_000])
  })

  it('remet le countdown retranché par la Match View avant de retrancher l\'origine', () => {
    const out = alignFeedByOrigin([kill(16_841)], T0, DOC_ORIGINE, HORLOGE)
    expect(out.kills[0].replayMs).toBe(34_806) // 16 841 + 18 465 − 500
  })

  it('la mort sans kill fait une MORT NEUTRE ; une fin de vie revendiquée n\'en fait pas', () => {
    const out = alignFeedByOrigin(kills, 0, DOC_ORIGINE, HORLOGE)
    expect(out.deaths).toEqual([{ replayMs: 5_000, xuid: 'W', kind: '', img: '', tinted: false, proven: false }])
  })

  it('un survivant de fin de partie ne meurt pas dans le fil', () => {
    const out = alignFeedByOrigin(kills, 0, DOC_ORIGINE, HORLOGE)
    expect(out.deaths.some((d) => d.xuid === 'S')).toBe(false)
  })

  it('un kill SANS victime au voisinage met son VETO sur la mort neutre (anti-doublon)', () => {
    const out = alignFeedByOrigin([...kills, kill(5_900, 'k3')], 0, DOC_ORIGINE, HORLOGE)
    expect(out.deaths).toEqual([])
  })
})

/**
 * LA VIE QUI FINIT À SA MORT ÉCRITE, sur le témoin réel `20c703a7` (slot 579) : le film cesse
 * d'écrire le bipède à la frame 3920, mais écrit sa mort à 400 537 ms du match, soit la frame
 * 3957 pour une origine de 4 735 ms et un pas de 100 ms. Une fin posée au dernier point
 * (3920) laissait une ligne sans icône à 392 000 ms, 3,8 s avant le vrai kill.
 */
describe('alignFeedByOrigin — une fin de vie prolongée à la mort écrite', () => {
  const ORIGINE = 4_735
  const MORT = 400_537
  const docDe = (endFrame: number) =>
    testReplayDoc({
      frameCount: 5_611,
      frameIntervalMs: 100,
      originMs: ORIGINE,
      tracks: [
        {
          slot: 579,
          team: -1,
          xuid: 'V',
          points: [
            { t: 3_717, x: 0, y: 0 },
            { t: 3_920, x: 1, y: 1 },
          ],
          startFrame: 3_717,
          endFrame,
        },
      ],
    })

  it('la fin prolongée porte le kill de sa victime : aucune mort neutre dans le fil', () => {
    const doc = docDe(3_957)
    const out = alignFeedByOrigin([kill(MORT, 'k1', 'V')], 0, doc, replayClock(doc)!)
    expect(out.kills.map((k) => k.replayMs)).toEqual([395_802])
    expect(out.deaths).toEqual([])
  })

  it('une fin au dernier point, hors de KILL_MATCH_TOL_MS, ne revendique pas le kill (tolérance non relâchée)', () => {
    const doc = docDe(3_920)
    const out = alignFeedByOrigin([kill(MORT, 'k1', 'V')], 0, doc, replayClock(doc)!)
    expect(out.deaths).toEqual([{ replayMs: 392_000, xuid: 'V', kind: '', img: '', tinted: false, proven: false }])
  })
})

/**
 * LE JOUEUR QUI N'A PAS QUITTÉ LA PARTIE RESTE AFFICHÉ JUSQU'AU BOUT, sur le témoin réel `008e1bba`
 * (Joueur90000008) : le film cesse d'écrire le bipède à la frame 636 sur 1 701, sans écrire sa mort, et
 * l'API le déclare présent à la fin — la piste publie `endFrame = frameCount − 1`. Une fin close avant
 * l'horizon passait pour une mort que le fil doit dire : la ligne fantôme sans icône.
 */
describe("alignFeedByOrigin — un joueur présent à la fin n'a pas de mort neutre", () => {
  const docDe = (endFrame: number | undefined) =>
    testReplayDoc({
      frameCount: 1_701,
      frameIntervalMs: 100,
      originMs: 0,
      tracks: [
        {
          slot: 12,
          team: -1,
          xuid: 'P',
          points: [
            { t: 500, x: 0, y: 0 },
            { t: 636, x: 1, y: 1 },
          ],
          startFrame: 500,
          endFrame,
        },
      ],
    })

  it("la vie tenue jusqu'au bout du film ne produit aucune mort neutre", () => {
    const doc = docDe(1_700)
    expect(alignFeedByOrigin([], 0, doc, replayClock(doc)!).deaths).toEqual([])
    expect(alignFeed([], 0, doc).deaths).toEqual([])
  })

  it('la même vie close au dernier point, bien avant le bout, reste une mort neutre (témoin de la ligne fantôme)', () => {
    const doc = docDe(636)
    const out = alignFeedByOrigin([], 0, doc, replayClock(doc)!)
    expect(out.deaths).toEqual([{ replayMs: 63_600, xuid: 'P', kind: '', img: '', tinted: false, proven: false }])
  })
})

describe('alignFeed — origine publiée, appariement en repli', () => {
  it("emploie l'origine dès que l'artefact la porte", () => {
    // Origine 500 ms ET aucune victime nommée : seul le chemin par origine sait recaler.
    const doc = testReplayDoc({ ...docSpec(), originMs: 500 })
    expect(alignFeed([kill(2_500, 'k1')], 0, doc).kills[0].replayMs).toBe(2_000)
  })

  it("retombe sur l'appariement quand l'artefact n'a pas d'origine (schéma antérieur)", () => {
    const out = alignFeed([kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')], 0, docWithLives())
    expect(out.offsetMs).toBe(500)
    expect(out.kills.map((k) => k.replayMs)).toEqual([2_000, 8_000])
  })

  it("une origine de ZÉRO est une mesure, pas une absence", () => {
    const doc = testReplayDoc({ ...docSpec(), originMs: 0 })
    expect(alignFeed([kill(2_500, 'k1')], 0, doc).kills[0].replayMs).toBe(2_500)
  })
})

/**
 * Le TYPE des morts neutres (lot 7.1). Rappel du montage : W meurt à 5 000 ms sur l'axe du
 * rejeu, et le document date ses morts sur l'horloge du FIL — donc à 5 500 ms quand l'origine
 * vaut 500 ms. C'est précisément ce décalage que la jointure doit absorber.
 */
describe('le type des morts sans revendication', () => {
  const chute = { xuid: 'W', feedMs: 5_500, kind: 'environment', img: '/s/env.png', tinted: true }
  const docTypé = (over: Record<string, unknown> = {}) =>
    testReplayDoc({ ...docSpec(), originMs: 500, neutralDeaths: [chute], ...over })
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]

  it("pose le type sur la ligne, en absorbant le décalage du fil", () => {
    const out = alignFeed(kills, 0, docTypé())
    expect(out.deaths).toEqual([
      { replayMs: 5_000, xuid: 'W', kind: 'environment', img: '/s/env.png', tinted: true, proven: false },
    ])
  })

  it('absorbe AUSSI le décalage MESURÉ quand l\'artefact ne publie pas d\'origine', () => {
    // Repli : l'offset est mesuré à 500 ms par appariement, la table du document est datée
    // sur la même horloge du fil. Le résultat doit être identique au chemin nominal.
    const doc = testReplayDoc({ ...docSpec(), neutralDeaths: [chute] })
    expect(alignFeed(kills, 0, doc).deaths[0].kind).toBe('environment')
  })

  it("ne pose RIEN quand le document ne parle pas de ce joueur — jamais le type d'une autre mort", () => {
    const doc = docTypé({ neutralDeaths: [{ ...chute, xuid: 'V' }] })
    expect(alignFeed(kills, 0, doc).deaths[0]).toMatchObject({ xuid: 'W', kind: '', img: '' })
  })

  it("ne pose RIEN quand l'entrée est trop loin dans le temps (autre vie du même joueur)", () => {
    // 5 500 + 3 000 = au-delà de la tolérance d'appariement : c'est une autre mort.
    const doc = docTypé({ neutralDeaths: [{ ...chute, feedMs: 5_500 + 3_000 }] })
    expect(alignFeed(kills, 0, doc).deaths[0].kind).toBe('')
  })

  it("ne sert JAMAIS deux fois la même entrée", () => {
    // Deux morts neutres du même joueur, une seule entrée typée : la seconde reste neutre.
    const spec = docSpec()
    const doc = testReplayDoc({
      ...spec,
      tracks: [...spec.tracks, { ...spec.tracks[2], startFrame: 60, endFrame: 100 }],
      originMs: 500,
      neutralDeaths: [chute],
    })
    const typés = alignFeed(kills, 0, doc).deaths.filter((d) => d.kind !== '')
    expect(typés).toHaveLength(1)
  })
})

describe('buildFeedEntries — rattachement des médailles', () => {
  it('rattache une médaille au kill du MÊME acteur à ≤ 500 ms', () => {
    const entries = buildFeedEntries([kill(10_000)], [medal(10_240)], 0)
    expect(entries).toHaveLength(1)
    expect(entries[0].kill?.medals.map((m) => m.name)).toEqual(['No Scope'])
  })

  it("une médaille d'un AUTRE acteur au même instant fait sa propre ligne", () => {
    const entries = buildFeedEntries([kill(10_000, 'x1')], [medal(10_000, 'x2')], 0)
    expect(entries).toHaveLength(2)
    expect(entries.find((e) => e.medal)?.medal?.xuid).toBe('x2')
  })

  it('au-delà de la tolérance, la médaille reste seule — jamais forcée', () => {
    const entries = buildFeedEntries([kill(10_000)], [medal(11_000)], 0)
    expect(entries).toHaveLength(2)
    expect(entries[0].kill?.medals).toEqual([])
    expect(entries[1].medal?.name).toBe('No Scope')
  })

  it('choisit le kill le PLUS PROCHE quand deux se disputent la médaille', () => {
    const entries = buildFeedEntries([kill(10_000), kill(10_400)], [medal(10_390)], 0)
    const porteur = entries.find((e) => (e.kill?.medals.length ?? 0) > 0)
    expect(porteur?.kill?.tMs).toBe(10_400)
  })

  it('la médaille seule est recalée sur la même horloge que les kills', () => {
    const entries = buildFeedEntries([], [medal(16_841)], T0)
    expect(entries[0].replayMs).toBe(35_306)
  })
})

describe('buildFeedEntries — avec document : pistes, morts neutres, une seule horloge', () => {
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]

  it('assemble kills alignés ET morts neutres PROUVÉES, triés chronologiquement', () => {
    // W finit à la frame 50 (5 000 ms) : un compte à rebours de réapparition qui commence à la frame 52 prouve la mort.
    const countdown = { filmIndex: 3, from: 52, to: 132, seconds: 8, startRead: true, endRead: true }
    const doc = testReplayDoc({ ...docSpec(), roster: [{ xuid: 'W', filmIndex: 3, name: 'Wiski' }], respawnCountdowns: [countdown] })
    const entries = buildFeedEntries(kills, [], 0, doc)
    expect(entries.map((e) => [e.replayMs, e.kill ? 'kill' : 'death'])).toEqual([
      [2_000, 'kill'],
      [5_000, 'death'],
      [8_000, 'kill'],
    ])
    expect(entries[1].death?.xuid).toBe('W')
  })

  it('la médaille seule suit la MÊME correction de décalage que les kills', () => {
    const entries = buildFeedEntries(kills, [medal(12_000, 'autre')], 0, docWithLives())
    const seule = entries.find((e) => e.medal)
    expect(seule?.replayMs).toBe(11_500)
  })

  it('pose les marques VRAIES du tableau des scores sur le frag recalé, et rien sur les autres', () => {
    const doc = testReplayDoc({
      ...docSpec(),
      eliminations: [
        { t: 20, xuid: 'k1', victim: 'V', headshot: true },
        { t: 80, xuid: 'k2', victim: 'V', headshot: false },
      ],
      coverage: { eliminations: { eliminations: 2 } },
    } as never)
    const entries = buildFeedEntries(kills, [], 0, doc)
    const frags = entries.filter((e) => e.kill)
    expect(frags[0].kill?.fragMarks).toEqual({ headshot: true })
    expect(frags[1].kill?.fragMarks).toBeUndefined()
  })

  it('sans couverture des éliminations, aucun frag n’est marqué', () => {
    const doc = testReplayDoc({
      ...docSpec(),
      eliminations: [{ t: 20, xuid: 'k1', victim: 'V', headshot: true }],
    } as never)
    expect(buildFeedEntries(kills, [], 0, doc).every((e) => e.kill?.fragMarks === undefined)).toBe(true)
  })
})

describe('buildFeedEntries — les éliminations d’un bot sont des lignes de frag', () => {
  // W finit à la frame 50 (5 000 ms) : un compte à rebours de réapparition qui commence à la frame 52 prouve la mort.
  const countdown = { filmIndex: 3, from: 52, to: 132, seconds: 8, startRead: true, endRead: true }
  const roster = [{ xuid: 'W', filmIndex: 3, name: 'Wiski' }]
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]
  const botKill: ReplayKill = {
    ...kill(5_000, 'bot:Mickey', 'W'),
    killerGamertag: 'Mickey',
    weaponKey: '',
    weaponLabel: '',
    weaponImageUrl: '',
    weaponTinted: false,
    replayMs: 5_000,
    medals: [],
  }

  it.each([
    ['origine publiée', { originMs: 500 }],
    ['appariement en repli', {}],
  ])('la mort que revendique un bot n’est plus une ligne « mort » (%s)', (_nom, origine) => {
    const doc = testReplayDoc({ ...docSpec(), ...origine, roster, respawnCountdowns: [countdown] })
    const sans = buildFeedEntries(kills, [], 0, doc)
    expect(sans.some((e) => e.death?.xuid === 'W')).toBe(true)
    const avec = buildFeedEntries(kills, [], 0, doc, [botKill])
    expect(avec.some((e) => e.death !== null)).toBe(false)
    const ligne = avec.find((e) => e.kill?.xuid === 'bot:Mickey')
    expect(ligne?.replayMs).toBe(5_000)
    expect(ligne?.kill?.victimXuid).toBe('W')
    expect(avec.map((e) => e.replayMs)).toEqual([2_000, 5_000, 8_000])
  })

  it('le frag du bot reçoit les marques vraies que le film date pour lui', () => {
    const doc = testReplayDoc({
      ...docSpec(),
      originMs: 500,
      eliminations: [{ t: 50, xuid: 'bot:Mickey', victim: 'W', headshot: true }],
      coverage: { eliminations: { eliminations: 1 } },
    } as never)
    const ligne = buildFeedEntries(kills, [], 0, doc, [botKill]).find((e) => e.kill?.xuid === 'bot:Mickey')
    expect(ligne?.kill?.fragMarks).toEqual({ headshot: true })
  })
})

describe('feedAt — le fil est PERMANENT', () => {
  const entries = buildFeedEntries(
    [kill(10_000), kill(12_000), kill(14_000), kill(60_000)],
    [],
    0,
  )

  it("n'affiche RIEN de ce qui n'est pas encore arrivé", () => {
    const vus = feedAt(entries, 11_000)
    expect(vus.map((e) => e.replayMs)).toEqual([10_000])
  })

  it('GARDE TOUT ce qui est survenu, le plus récent en tête — aucune fenêtre', () => {
    // Le point du verdict user 2026-08-13 : à 59 s de rejeu, les kills de 10/12/14 s
    // sont TOUJOURS là. L'ancien feed les faisait disparaître après 8 s.
    const vus = feedAt(entries, 59_000)
    expect(vus.map((e) => e.replayMs)).toEqual([14_000, 12_000, 10_000])
  })

  it('fil complet en fin de match', () => {
    expect(feedAt(entries, 120_000)).toHaveLength(4)
  })

  it('vide avant le premier événement', () => {
    expect(feedAt(entries, 0)).toEqual([])
  })
})

/**
 * La PREUVE de mort d’une mort neutre (`ReplayDeath.proven`) : le film la donne par le lâcher de commande du
 * corps ou le début du compte à rebours de réapparition ; une fin de manche (corps supprimé encore commandé,
 * sans compte) ne la donne pas. W finit à la frame 50 (5 000 ms), sans frag.
 */
describe('la preuve de mort d’une mort neutre', () => {
  const spec = (endReason?: string, releaseFrame?: number) => {
    const base = docSpec()
    return {
      ...base,
      originMs: 0,
      roster: [{ xuid: 'W', filmIndex: 3, name: 'Wiski' }],
      tracks: base.tracks.map((t) => (t.xuid === 'W' ? { ...t, endReason, releaseFrame } : t)),
    }
  }
  const proven = (over: Record<string, unknown>, path: 'origine' | 'pistes') => {
    const doc = testReplayDoc({ ...over })
    const kills = [kill(2_000, 'k1', 'V'), kill(8_000, 'k2', 'V')]
    const out = path === 'origine' ? alignFeedByOrigin(kills, 0, doc, replayClock(doc)!) : alignFeedToTracks(kills, 0, doc)
    return out.deaths.map((d) => [d.xuid, d.proven])
  }

  for (const path of ['origine', 'pistes'] as const) {
    it(`un lâcher de commande à la fin de la vie prouve la mort (${path})`, () => {
      expect(proven(spec('released', 51), path)).toEqual([['W', true]])
    })

    it(`un corps supprimé encore commandé, sans compte : fin de manche, aucune preuve (${path})`, () => {
      expect(proven(spec('deleted'), path)).toEqual([['W', false]])
    })

    it(`un compte à rebours qui commence à la fin de la vie prouve la mort (${path})`, () => {
      const countdown = { filmIndex: 3, from: 52, to: 132, seconds: 8, startRead: true, endRead: true }
      expect(proven({ ...spec('deleted'), respawnCountdowns: [countdown] }, path)).toEqual([['W', true]])
    })

    it(`un bot (piste sans xuid) n’a jamais de mort neutre, lâcher ou non (${path})`, () => {
      const base = spec('released', 51)
      const bot = { slot: 9, team: -1, points: [{ t: 0, x: 0, y: 0 }], startFrame: 0, endFrame: 50, endReason: 'released', releaseFrame: 50 }
      expect(proven({ ...base, tracks: [...base.tracks, bot] }, path)).toEqual([['W', true]])
    })

    it(`un ancien document (ni endReason ni compte) ne prouve rien (${path})`, () => {
      expect(proven(spec(), path)).toEqual([['W', false]])
    })
  }
})

/**
 * Le fil n'écrit une ligne « mort » que pour une fin de vie que le film PROUVE (lâcher de commande, compte à rebours) ou
 * dont il donne le type : une fin de manche (corps supprimé encore commandé) ou un départ suivi d'un retour n'est pas
 * une mort, et un document qui ne publie aucun signal ne prouve rien.
 */
describe('buildFeedEntries — aucune ligne « mort » non prouvée', () => {
  const kills = [kill(2_500, 'k1', 'V'), kill(8_500, 'k2', 'V')]
  const base = docSpec()
  const avecFinDeW = (endReason?: string, releaseFrame?: number, over: Record<string, unknown> = {}) =>
    testReplayDoc({
      ...base,
      originMs: 500,
      roster: [{ xuid: 'W', filmIndex: 3, name: 'Wiski' }],
      tracks: base.tracks.map((t) => (t.xuid === 'W' ? { ...t, endReason, releaseFrame } : t)),
      ...over,
    })
  const morts = (doc: ReturnType<typeof testReplayDoc>) => buildFeedEntries(kills, [], 0, doc).filter((e) => e.death)

  it('un corps supprimé encore commandé, sans compte à rebours (fin de manche) : aucune ligne', () => {
    expect(morts(avecFinDeW('deleted'))).toEqual([])
  })

  it('un document qui ne publie aucun signal ne prouve rien : aucune ligne', () => {
    expect(morts(avecFinDeW())).toEqual([])
  })

  it('un lâcher de commande à la fin de la vie : la ligne est écrite', () => {
    expect(morts(avecFinDeW('released', 51)).map((e) => e.death?.xuid)).toEqual(['W'])
  })

  it('un compte à rebours de réapparition au début de la vie suivante : la ligne est écrite', () => {
    const countdown = { filmIndex: 3, from: 52, to: 132, seconds: 8, startRead: true, endRead: true }
    expect(morts(avecFinDeW('deleted', undefined, { respawnCountdowns: [countdown] })).map((e) => e.death?.xuid)).toEqual(['W'])
  })

  it('une santé lue à zéro rattachée à la vie prouve la mort, même loin de la fin de piste : la ligne est écrite', () => {
    expect(morts(avecFinDeW('deleted', undefined, { deadReads: { W: [60] } })).map((e) => e.death?.xuid)).toEqual(['W'])
  })

  it('un dégât élevé répété n’est pas une preuve : aucune ligne', () => {
    const damage = Array.from({ length: 12 }, (_, i) => ({ t: 50 + i, attacker: 'k1', victim: 'W', effect: 'e', shield: 140, body: 90 }))
    expect(morts(avecFinDeW('deleted', undefined, { damage }))).toEqual([])
  })

  it('une fin sans preuve dont le document donne le type (chute, suicide) garde sa ligne', () => {
    const chute = { xuid: 'W', feedMs: 5_500, kind: 'environment', img: '/s/env.png', tinted: true }
    const lignes = morts(avecFinDeW('deleted', undefined, { neutralDeaths: [chute] }))
    expect(lignes.map((e) => [e.death?.xuid, e.death?.kind])).toEqual([['W', 'environment']])
  })

  it('les kills et leur ordre ne changent pas : seule la ligne non prouvée disparaît', () => {
    const entries = buildFeedEntries(kills, [], 0, avecFinDeW('deleted'))
    expect(entries.map((e) => e.kill?.xuid)).toEqual(['k1', 'k2'])
  })
})
