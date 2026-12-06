/**
 * Tests — matchPageAntagonists, lecture du film : quand le rejeu du match existe, la page lit les
 * antagonistes comme le rejeu (même modèle, même fil, même fonction), bots compris.
 *
 * Ce qui est protégé : un bot qui élimine le joueur est sa némésis (la base n'écrit aucune élimination dont un bot
 * est l'auteur) ; la page et le rejeu rendent le même titulaire ; un joueur absent du film retombe sur la lecture de
 * la base (repli nommé) ; le bot est nommé sans son suffixe de donnée.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayMatchContext } from '@/lib/replay/replayMatchContext'

import { readFilmAntagonists } from './matchPageAntagonists'
import { createReplayAntagonists, antagonistSubjectKey } from './model/replayAntagonists'
import { buildReplayModel } from './model/replayModel'
import { testReplayDoc } from './test/testDoc'

const BOT = 'bot:343 Mickey [bot]'

function film(eliminations: Array<{ t: number; xuid: string; victim: string }>) {
  return testReplayDoc({
    frameCount: 3_000,
    frameIntervalMs: 100,
    originMs: 5_000,
    roster: [
      { xuid: 'me', name: 'Moi', filmIndex: 0, team: 0 },
      { xuid: 'adv', name: 'Rival', filmIndex: 1, team: 1 },
      { xuid: '', bot: true, name: '343 Mickey [bot]', filmIndex: 2, team: 1 },
    ],
    tracks: [],
    eliminations,
  } as never)
}

function context(highlight_events: unknown[]): ReplayMatchContext {
  return {
    header: { t0_ms: 20_000, gameplay_duration_seconds: 200, start_time: '2026-09-01T12:00:00Z' },
    scoreboard: [
      { xuid: 'me', gamertag: 'Moi', team_side: 't0', is_me: true },
      { xuid: 'adv', gamertag: 'Rival', team_side: 't1', is_me: false },
    ],
    highlight_events,
    media: { media_items: [] },
    source_unavailable: false,
  } as unknown as ReplayMatchContext
}

const humanKill = (t: number) => ({ event_type: 'kill', actor_xuid: 'adv', victim_xuid: 'me', event_time_ms: t })

describe('readFilmAntagonists : les bots comptent comme sur le rejeu', () => {
  it('un bot qui élimine le joueur plus que les humains est sa némésis, nommé sans suffixe de bot', () => {
    const doc = film([
      { t: 100, xuid: BOT, victim: 'me' },
      { t: 200, xuid: BOT, victim: 'me' },
    ])
    const out = readFilmAntagonists(doc, context([humanKill(30_000)]), 'me', 'fr')
    expect(out?.nemesis).toMatchObject({ xuid: BOT, gamertag: '343 Mickey', count: 2 })
  })

  it('rend la même lecture que le rejeu (même fil, même fabrique)', () => {
    const doc = film([{ t: 100, xuid: BOT, victim: 'me' }, { t: 200, xuid: BOT, victim: 'me' }])
    const ctx = context([humanKill(30_000)])
    const model = buildReplayModel(doc, ctx, { locale: 'fr' }, 'me')
    const subject = antagonistSubjectKey('me', model.players)
    const rejeu = createReplayAntagonists(model.feed, model.players).forSubject(subject).at(Number.POSITIVE_INFINITY)
    const page = readFilmAntagonists(doc, ctx, 'me', 'fr')
    expect(page?.nemesis?.xuid).toBe(rejeu.nemesis?.holder)
    expect(page?.nemesis?.count).toBe(rejeu.nemesis?.count)
    expect(page?.bully?.xuid).toBe(rejeu.victim?.holder)
  })

  it('sans bot, les humains de la base donnent la même lecture que la page seule', () => {
    const out = readFilmAntagonists(film([]), context([humanKill(30_000), humanKill(31_000)]), 'me', 'fr')
    expect(out?.nemesis).toMatchObject({ xuid: 'adv', gamertag: 'Rival', count: 2 })
    expect(out?.bully).toBeNull()
  })

  it('un joueur absent du film n’a pas de lecture du film : repli sur la base', () => {
    expect(readFilmAntagonists(film([]), context([]), 'inconnu', 'fr')).toBeNull()
    expect(readFilmAntagonists(film([]), context([]), null, 'fr')).toBeNull()
  })
})
