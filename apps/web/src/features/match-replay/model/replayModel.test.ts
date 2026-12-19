/**
 * replayModel.test.ts — la jointure de l'artefact et du contexte du match, sur oracles écrits à
 * la main.
 *
 * CE QUE CES CAS PROTÈGENT, ET QUE RIEN NE PROTÉGEAIT (registre 2026-09-05, W1) : la jointure
 * vivait dans une douzaine de `useMemo` d'une route, donc n'était atteignable qu'en montant
 * React et un routeur — aucun test ne la touchait. Elle est ici exercée sur un artefact
 * MINIMAL et un contexte de match MINIMAL, champ par champ.
 *
 * LE TÉMOIN, ET SES CHIFFRES. Film de 3 000 images à 100 ms (299,9 s), image zéro à 5 s du
 * début du match, countdown de 20 s, 200 s de jeu déclarées. Il s'ensuit, calculé à part :
 *
 *   coup d'envoi sur l'axe du film = 20 000 − 5 000 = 15 000 ms, soit l'image 150 ;
 *   fin de gameplay                = 20 000 + 200 000 − 5 000 = 215 000 ms, soit l'image 2 150 ;
 *   un kill servi à `event_time_ms` E se pose à E + 20 000 − 5 000 = E + 15 000 ;
 *   une capture prise à T ms après le début du match se pose à T − 5 000.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayMatchContext } from '@/lib/replay/replayMatchContext'

import { meXUIDOf, resolveXuidMeta } from '@/features/match-view/xuidMeta'

import { testReplayDoc } from '../test/testDoc'
import { feedAt } from './killFeedLogic'
import { buildReplayModel } from './replayModel'
import { finalScoreFromHeader } from './victoryLogic'

const ORIGIN_MS = 5_000
const T0_MS = 20_000
const MATCH_START = '2026-09-01T12:00:00Z'

/**
 * Deux joueurs du film : `me` (allié, 3 vies fictives réduites à une) et `adv` (adverse), chacun
 * dans l'équipe que le FILM lui donne (0 et 1) — la source de l'allégeance de la page.
 */
function doc() {
  return testReplayDoc({
    frameCount: 3_000,
    frameIntervalMs: 100,
    originMs: ORIGIN_MS,
    roster: [
      { xuid: 'me', name: 'Moi', filmIndex: 0, team: 0 },
      { xuid: 'adv', name: 'Autre', filmIndex: 1, team: 1 },
    ],
    tracks: [
      {
        slot: 1, team: -1, xuid: 'me', startFrame: 0, endFrame: 2_000, endReason: 'deleted',
        points: [{ t: 0, x: 0, y: 0 }, { t: 2_000, x: 5, y: 5 }],
      },
      {
        slot: 2, team: -1, xuid: 'adv', startFrame: 0, endFrame: 900, endReason: 'released', releaseFrame: 901,
        points: [{ t: 0, x: 1, y: 1 }, { t: 900, x: 2, y: 2 }],
      },
    ],
  } as never)
}

/** Le contexte de match minimal : en-tête, scoreboard, un frag, une capture. */
function context(over: Record<string, unknown> = {}): ReplayMatchContext {
  return {
    header: {
      t0_ms: T0_MS,
      gameplay_duration_seconds: 200,
      start_time: MATCH_START,
      score_mine: 3,
      score_theirs: 1,
    },
    scoreboard: [
      { xuid: 'me', gamertag: 'Moi', team_side: 't0', is_me: true },
      { xuid: 'adv', gamertag: 'Autre', team_side: 't1', is_me: false },
    ],
    highlight_events: [
      { event_type: 'kill', actor_xuid: 'me', event_time_ms: 30_000, victim_xuid: 'adv' },
    ],
    media: {
      media_items: [
        {
          file_id: '7',
          file_name: 'capture.png',
          file_path: '/media/capture.png',
          kind: 'image',
          liked: false,
          capture_start_time: '2026-09-01T12:01:00Z', // 60 s après le début du match
        },
      ],
    },
    ...over,
  } as unknown as ReplayMatchContext
}

describe('buildReplayModel — sans donnée, rien n’est inventé', () => {
  it('rend un modèle VIDE sans artefact, même avec un contexte de match complet', () => {
    const { allegiance, ...m } = buildReplayModel(null, context())
    // L'allégeance porte des fonctions : on compare ce qu'elle DIT, pas ses fermetures.
    expect(allegiance.allyTeam).toBeNull()
    expect(allegiance.camps).toEqual([])
    expect(allegiance.ofXuid('me')).toBeNull()
    expect(m).toEqual({
      scoreboard: [],
      viewpoint: null,
      identity: new Map(),
      marks: new Map(),
      players: [],
      clock: null,
      window: null,
      feed: [],
      media: [],
      score: null,
      t0Ms: 0,
    })
  })

  it('accepte un contexte de match ABSENT : le film reste lisible, sans noms ni fil', () => {
    const m = buildReplayModel(doc(), undefined)
    expect(m.scoreboard).toEqual([])
    expect(m.score).toBeNull()
    // LE FIL N'EST PAS VIDE POUR AUTANT, et c'est une mesure : sans kill de la base, il ne
    // reste que les morts que le FILM prouve lui-même. Les deux vies se ferment bien avant l'horizon du document
    // (images 900 et 2 000 sur 2 999), mais seule celle de « adv » finit par un lâcher de commande : le corps de « me »
    // est supprimé encore commandé (fin de manche ou départ), ce que le film n'établit pas comme une mort.
    expect(m.feed.filter((e) => e.kill)).toEqual([])
    expect(m.feed.map((e) => [e.death?.xuid, e.replayMs])).toEqual([['adv', 90_000]])
    expect(m.t0Ms).toBe(0)
    // Le roster du film, lui, existe : il ne demande rien à la base.
    expect(m.players.map((p) => p.xuid)).toEqual(['me', 'adv'])
    // Sans countdown, l'horloge s'établit quand même — les deux axes retombent sur le match.
    expect(m.clock?.originMs).toBe(ORIGIN_MS)
    expect(m.clock?.t0Ms).toBe(0)
    // La fenêtre, elle, exige la durée jouable de l'en-tête : pas d'en-tête, pas de cadrage.
    expect(m.window).toBeNull()
  })
})

describe('buildReplayModel — l’identité et les marques', () => {
  it('la table d’identité est celle de la page Match (ligne « moi », deux arguments) : les noms', () => {
    const { identity } = buildReplayModel(doc(), context())
    expect(identity.get('me')).toEqual({ gamertag: 'Moi', ally: true })
    expect(identity.get('adv')).toEqual({ gamertag: 'Autre', ally: false })
  })

  it('marque « moi » depuis le scoreboard et « ami » depuis les réglages', () => {
    const { marks } = buildReplayModel(doc(), context(), { friendGamertags: ['Autre'] })
    expect(marks.get('me')).toBe('me')
    expect(marks.get('adv')).toBe('friend')
  })

  it('sans réglages, personne n’est ami — jamais une liste devinée', () => {
    const { marks } = buildReplayModel(doc(), context())
    expect(marks.get('me')).toBe('me')
    expect(marks.get('adv')).toBeUndefined()
  })
})

describe('buildReplayModel — l’horloge et la fenêtre de gameplay', () => {
  it('porte l’origine du film et le countdown de l’API', () => {
    const m = buildReplayModel(doc(), context())
    expect(m.t0Ms).toBe(T0_MS)
    expect(m.clock?.originMs).toBe(ORIGIN_MS)
    expect(m.clock?.t0Ms).toBe(T0_MS)
  })

  it('cadre le gameplay entre le coup d’envoi et la fin déclarée', () => {
    const { window } = buildReplayModel(doc(), context())
    // 20 000 − 5 000 = 15 000 ms de film, soit l'image 150 ; le préambule se pose 1 s avant.
    expect(window?.startMs).toBe(15_000)
    expect(window?.startFrame).toBe(150)
    expect(window?.leadInFrame).toBe(140)
    // 20 000 + 200 × 1 000 − 5 000 = 215 000 ms, soit l'image 2 150.
    expect(window?.endMs).toBe(215_000)
    expect(window?.endFrame).toBe(2_150)
  })

  it('rend une fenêtre NULLE sans durée jouable — un cadrage inventé amputerait le rejeu', () => {
    const sansDuree = context({ header: { t0_ms: T0_MS, start_time: MATCH_START } })
    expect(buildReplayModel(doc(), sansDuree).window).toBeNull()
  })

  it('rend une horloge NULLE sans origine publiée, et la fenêtre suit', () => {
    const sansOrigine = testReplayDoc({
      frameCount: 3_000, frameIntervalMs: 100,
      tracks: [{ slot: 1, team: -1, xuid: 'me', startFrame: 0, endFrame: 10, points: [{ t: 0, x: 0, y: 0 }] }],
    } as never)
    const m = buildReplayModel(sansOrigine, context())
    expect(m.clock).toBeNull()
    expect(m.window).toBeNull()
    // Et la piste médias se tait : elle ne pose rien sur une origine qu'on n'a pas.
    expect(m.media).toEqual([])
  })
})

describe('buildReplayModel — le fil, recalé une seule fois', () => {
  it('pose le frag sur l’axe du rejeu : event_time_ms + t0_ms − origine', () => {
    const { feed } = buildReplayModel(doc(), context())
    const kill = feed.find((e) => e.kill)
    // 30 000 + 20 000 − 5 000 = 45 000.
    expect(kill?.replayMs).toBe(45_000)
    expect(kill?.kill?.xuid).toBe('me')
    expect(kill?.kill?.victimXuid).toBe('adv')
  })

  it('TRIE le fil sur l’axe du rejeu, lignes de présence comprises', () => {
    const { feed } = buildReplayModel(doc(), context())
    const instants = feed.map((e) => e.replayMs)
    expect([...instants].sort((a, b) => a - b)).toEqual(instants)
  })

  it('ne rend AUCUNE ligne quand le contexte du match n’a pas d’événement', () => {
    const sansEvents = context({ highlight_events: [] })
    expect(buildReplayModel(doc(), sansEvents).feed.filter((e) => e.kill)).toEqual([])
  })
})

describe('buildReplayModel — toute élimination du film entre au fil', () => {
  it('une élimination datée juste après la fin de la lecture s’affiche au dernier instant', () => {
    // 200 007 + 20 000 − 5 000 = 215 007 ms : 7 ms après la fin de gameplay (215 000 ms, image 2 150).
    const apres = context({
      highlight_events: [{ event_type: 'kill', actor_xuid: 'me', event_time_ms: 200_007, victim_xuid: 'adv' }],
    })
    const m = buildReplayModel(doc(), apres)
    expect(m.window?.endMs).toBe(215_000)
    const frags = m.feed.filter((e) => e.kill)
    expect(frags.map((e) => e.replayMs)).toEqual([215_000])
    expect(feedAt(m.feed, 215_000).filter((e) => e.kill)).toHaveLength(1)
  })

  it('l’élimination d’un bot, absente de la base, est une ligne de frag nommée par le roster', () => {
    const avecBot = testReplayDoc({
      frameCount: 3_000,
      frameIntervalMs: 100,
      originMs: ORIGIN_MS,
      roster: [
        { xuid: 'me', name: 'Moi', filmIndex: 0, team: 0 },
        { xuid: '', bot: true, name: '343 Mickey [bot]', filmIndex: 1, team: 1 },
      ],
      tracks: [
        { slot: 1, team: -1, xuid: 'me', startFrame: 0, endFrame: 2_000, endReason: 'deleted', points: [{ t: 0, x: 0, y: 0 }, { t: 2_000, x: 5, y: 5 }] },
      ],
      eliminations: [{ t: 500, xuid: 'bot:343 Mickey [bot]', victim: 'me' }],
    } as never)
    const { feed } = buildReplayModel(avecBot, context({ highlight_events: [] }))
    const ligne = feed.find((e) => e.kill)
    expect(ligne?.replayMs).toBe(50_000)
    expect(ligne?.kill).toMatchObject({ xuid: 'bot:343 Mickey [bot]', killerGamertag: '343 Mickey', victimXuid: 'me', victimGamertag: 'Moi', weaponImageUrl: '' })
  })
})

describe('buildReplayModel — le nom de l’arme d’un frag est celui de la langue du lecteur', () => {
  const docNomme = testReplayDoc({
    frameCount: 3_000, frameIntervalMs: 100, originMs: ORIGIN_MS,
    roster: [{ xuid: 'me', name: 'Moi', filmIndex: 0, team: 0 }, { xuid: 'adv', name: 'Autre', filmIndex: 1, team: 1 }],
    tracks: [],
    weaponLabels: { '0x0D20C469': { en: 'Skewer', fr: 'Empaleur', key: 'hinf_skewer' } },
  } as never)
  const frag = [{ event_type: 'kill', actor_xuid: 'me', event_time_ms: 30_000, victim_xuid: 'adv', weapon_key: 'hinf_skewer', weapon_label: 'Skewer' }]
  const nom = (locale: 'fr' | 'en') =>
    buildReplayModel(docNomme, context({ highlight_events: frag }), { locale }).feed.find((e) => e.kill)?.kill?.weaponLabel

  it('« Empaleur » en français, « Skewer » en anglais', () => {
    expect(nom('fr')).toBe('Empaleur')
    expect(nom('en')).toBe('Skewer')
  })
})

describe('buildReplayModel — les médias et le score', () => {
  it('pose la capture à son instant absolu, moins l’origine du film', () => {
    const { media } = buildReplayModel(doc(), context())
    // 60 s après le début du match, image zéro à 5 s : 60 000 − 5 000 = 55 000.
    expect(media).toHaveLength(1)
    expect(media[0]).toMatchObject({ id: '7', kind: 'image', replayMs: 55_000 })
  })

  it('reporte le score FINAL de l’en-tête, jamais celui déduit du film', () => {
    expect(buildReplayModel(doc(), context()).score).toEqual({ ally: 3, enemy: 1 })
  })

  it('rend un score NUL quand l’en-tête ne le publie pas', () => {
    const sansScore = context({
      header: { t0_ms: T0_MS, gameplay_duration_seconds: 200, start_time: MATCH_START },
    })
    expect(buildReplayModel(doc(), sansScore).score).toBeNull()
  })
})

describe('buildReplayModel — le roster', () => {
  it('joint le roster du film au scoreboard, dans l’ordre du film', () => {
    const { players } = buildReplayModel(doc(), context())
    expect(players.map((p) => p.xuid)).toEqual(['me', 'adv'])
    expect(players.map((p) => p.board?.gamertag)).toEqual(['Moi', 'Autre'])
    // Chaque joueur porte ses vies, triées : une seule ici, mais l'index est bien peuplé.
    expect(players.map((p) => p.lives.length)).toEqual([1, 1])
  })

  it('laisse SANS ligne de base un joueur que le scoreboard ne connaît pas', () => {
    const inconnu = context({
      scoreboard: [{ xuid: 'me', gamertag: 'Moi', team_side: 't0', is_me: true }],
    })
    const { players } = buildReplayModel(doc(), inconnu)
    expect(players.find((p) => p.xuid === 'adv')?.board).toBeUndefined()
  })
})

/**
 * AJOUT DU 2026-09-06 (lot L2b) — LE POINT DE VUE, et la preuve qu'il ne change rien par défaut.
 *
 * LE RISQUE DE CE LOT tient en une phrase : `buildReplayModel` appelle `buildPlayerMarks` à
 * trois arguments et construit l'allégeance du point de vue sur tous les chemins — y compris
 * quand personne n'a rien sélectionné. Si le défaut divergeait d'un cheveu de la lecture
 * d'origine, la page changerait de couleurs sans qu'aucun autre test ne rougisse. Le premier cas
 * ci-dessous compare donc les DEUX MODÈLES ENTIERS, par égalité profonde. (La table d'identité,
 * elle, est à deux arguments depuis le 2026-10-06 : elle ne dit plus que les noms.)
 */
describe('buildReplayModel — le point de vue', () => {
  it('sans point de vue : le modèle ENTIER est celui de la lecture d’origine', () => {
    // La lecture d'origine, c'est « le joueur de la page », ici `me`. Passer ce xuid
    // explicitement doit rendre exactement le même modèle que ne rien passer du tout.
    // MÊMES INSTANCES d'entrée pour les deux appels : la comparaison porte sur la SORTIE de la
    // jointure, pas sur l'égalité structurelle de deux artefacts fabriqués séparément.
    const d = doc()
    const mv = context()
    const reglages = { friendGamertags: ['Autre'] }
    const parDefaut = buildReplayModel(d, mv, reglages)
    const explicite = buildReplayModel(d, mv, reglages, 'me')
    // `clock` PORTE DES FONCTIONS (conversions d'axes) : deux fermetures distinctes ne sont
    // jamais égales, quelle que soit l'identité de leur résultat. On compare donc le reste du
    // modèle en bloc, et l'horloge par ses VALEURS — sinon l'assertion échouerait toujours,
    // pour une raison qui n'a rien à voir avec le point de vue.
    // `allegiance` AUSSI : ses fonctions sont des fermetures neuves à chaque modèle ; on compare
    // ce qu'elle rend pour chaque joueur.
    const { clock: horlogeA, allegiance: allegeanceA, ...resteA } = parDefaut
    const { clock: horlogeB, allegiance: allegeanceB, ...resteB } = explicite
    expect(resteA).toEqual(resteB)
    expect(['me', 'adv'].map(allegeanceA.ofXuid)).toEqual(['me', 'adv'].map(allegeanceB.ofXuid))
    expect(allegeanceA.allyTeam).toBe(allegeanceB.allyTeam)
    expect({ ...horlogeA, gameplayMsOfFilmMs: null, gameplayMsOfFrame: null, filmMsOfMatchMs: null, frameOfFilmMs: null })
      .toEqual({ ...horlogeB, gameplayMsOfFilmMs: null, gameplayMsOfFrame: null, filmMsOfMatchMs: null, frameOfFilmMs: null })
    expect(horlogeA?.gameplayMsOfFrame(150)).toBe(horlogeB?.gameplayMsOfFrame(150))
    expect(parDefaut.viewpoint).toBe('me')
  })

  it('l’identité par défaut est exactement celle de `resolveXuidMeta` à deux arguments', () => {
    // L'ancre : la table du rejeu EST celle de la page Match, à deux arguments.
    const sb = context().scoreboard
    const { identity } = buildReplayModel(doc(), context())
    expect(Object.fromEntries(identity)).toEqual(
      Object.fromEntries(resolveXuidMeta(sb, meXUIDOf(sb))),
    )
  })

  it('SANS CAMPS (mêlée générale) : l’identité par défaut est encore celle des deux arguments', () => {
    // LE CAS QUE LA FIXTURE DU DESSUS NE COUVRE PAS (revue F1, 2026-09-07) : sur un mode SANS
    // ÉQUIPES, `team_side` est nul partout, et seule la ligne « moi » reste alliée.
    const sansCamps = context({
      scoreboard: [
        { xuid: 'me', gamertag: 'Moi', team_side: null, is_me: true },
        { xuid: 'adv', gamertag: 'Autre', team_side: null, is_me: false },
      ],
    })
    const sb = sansCamps.scoreboard
    const { identity } = buildReplayModel(doc(), sansCamps)
    expect(Object.fromEntries(identity)).toEqual(
      Object.fromEntries(resolveXuidMeta(sb, meXUIDOf(sb))),
    )
    expect(identity.get('me')).toEqual({ gamertag: 'Moi', ally: true })
    expect(identity.get('adv')).toEqual({ gamertag: 'Autre', ally: false })
  })

  it('le SCORE FINAL suit le point de vue : permuté vu de l’autre camp, intact vu de la page', () => {
    // Le pendant chiffré de l'issue permutée : l'API ancre `score_mine` / `score_theirs` sur le
    // joueur de la page, l'écran de fin donne à cette lecture la priorité sur celle du calque.
    // Vu depuis un adversaire, sans permutation, le panneau annoncerait « Défaite, 3 - 1 ».
    expect(buildReplayModel(doc(), context(), null, 'adv').score).toEqual({ ally: 1, enemy: 3 })
    const parDefaut = buildReplayModel(doc(), context()).score
    expect(parDefaut).toEqual({ ally: 3, enemy: 1 })
    expect(parDefaut).toEqual(finalScoreFromHeader(context().header))
  })

  it('vu depuis l’adversaire : la table d’identité NE BOUGE PAS (des noms) — l’allégeance, elle, s’échange', () => {
    const vuDeLui = buildReplayModel(doc(), context(), null, 'adv')
    expect(vuDeLui.viewpoint).toBe('adv')
    expect(Object.fromEntries(vuDeLui.identity)).toEqual(Object.fromEntries(buildReplayModel(doc(), context()).identity))
    expect([vuDeLui.allegiance.ofXuid('adv'), vuDeLui.allegiance.ofXuid('me')]).toEqual([true, false])
  })

  it('vu depuis l’adversaire : le disque cerclé le suit (décision 13)', () => {
    const { marks } = buildReplayModel(doc(), context(), null, 'adv')
    expect(marks.get('adv')).toBe('me')
    expect(marks.get('me')).toBeUndefined()
  })

  it('vu depuis l’adversaire : les kills du fil changent de bord, par l’allégeance du film', () => {
    // Le fil ne porte plus d'allégeance (`ReplayKill` sans `ally`) : la frise et le fil lisent
    // celle du modèle. Le frag est de `me` sur `adv`.
    const vuDeMoi = buildReplayModel(doc(), context())
    const vuDeLui = buildReplayModel(doc(), context(), null, 'adv')
    const tueur = vuDeMoi.feed.find((e) => e.kill)?.kill?.xuid
    expect(tueur).toBe('me')
    expect(vuDeMoi.allegiance.ofXuid(tueur)).toBe(true)
    expect(vuDeLui.allegiance.ofXuid(tueur)).toBe(false)
  })

  it('point de vue absent du scoreboard (et du film) : aucune allégeance, et rien ne casse', () => {
    const { allegiance, marks, viewpoint } = buildReplayModel(doc(), context(), null, 'fantome')
    expect(viewpoint).toBe('fantome')
    expect([allegiance.ofXuid('me'), allegiance.ofXuid('adv')]).toEqual([null, null])
    expect(marks.size).toBe(0)
  })

  it('L’ALLÉGEANCE vient du FILM et suit le point de vue : chacun dans son équipe du film', () => {
    const vuDeMoi = buildReplayModel(doc(), context()).allegiance
    expect(vuDeMoi.allyTeam).toBe(0)
    expect([vuDeMoi.ofXuid('me'), vuDeMoi.ofXuid('adv')]).toEqual([true, false])
    const vuDeLui = buildReplayModel(doc(), context(), null, 'adv').allegiance
    expect(vuDeLui.allyTeam).toBe(1)
    expect([vuDeLui.ofXuid('me'), vuDeLui.ofXuid('adv')]).toEqual([false, true])
  })

  it('L’ALLÉGEANCE ne lit pas la feuille : une feuille qui met tout le monde du même côté n’y change rien', () => {
    const memeCote = context({
      scoreboard: [
        { xuid: 'me', gamertag: 'Moi', team_side: 't0', is_me: true },
        { xuid: 'adv', gamertag: 'Autre', team_side: 't0', is_me: false },
      ],
    })
    expect(buildReplayModel(doc(), memeCote).allegiance.ofXuid('adv')).toBe(false)
  })

  it('sans artefact, le modèle vide porte un point de vue nul', () => {
    expect(buildReplayModel(null, context(), null, 'adv').viewpoint).toBeNull()
  })
})
