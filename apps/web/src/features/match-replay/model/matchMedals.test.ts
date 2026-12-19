/**
 * matchMedals.test.ts — la lecture « médailles du match » depuis le document de rejeu, et le fil
 * qu'elle alimente.
 */
import { describe, expect, it } from 'vitest'

import type { ReplayDocument } from '@/lib/api/types'

import type { ReplayMatchContext } from '../../../lib/replay/replayMatchContext'
import { testReplayDoc } from '../test/testDoc'
import { readMatchMedals } from './matchMedals'
import { buildReplayModel } from './replayModel'

const MEDALS: NonNullable<ReplayDocument['medals']> = [
  { t: 20, ms: 3_000, xuid: 'b', id: 7, name: 'Killjoy' },
  { t: 10, ms: 1_000, xuid: 'a', id: 7, name: 'Killjoy' },
  { t: 12, ms: 1_500, xuid: 'a', id: 99, name: 'Medaille Inconnue' },
  { t: 14, ms: 2_000, xuid: 'a', id: 5 },
  { t: 16, ms: 2_500, xuid: '', id: 7, name: 'Killjoy' },
]

const LABELS: NonNullable<ReplayDocument['medalLabels']> = {
  Killjoy: {
    en: 'Killjoy',
    fr: 'Rabat-joie',
    description: { en: 'End an enemy spree', fr: 'Mettre fin à une série' },
    img: '/static/medals/halo_infinite/101.png',
    difficulty: 'Heroic',
  },
}

describe('readMatchMedals', () => {
  it('lit libellé, description et image dans la langue demandée, dans l’ordre du temps', () => {
    const doc = testReplayDoc({ medals: MEDALS, medalLabels: LABELS })
    const fr = readMatchMedals(doc, 'fr')
    expect(fr.map((m) => [m.tMs, m.xuid, m.name])).toEqual([
      [1_000, 'a', 'Killjoy'],
      [1_500, 'a', 'Medaille Inconnue'],
      [3_000, 'b', 'Killjoy'],
    ])
    expect(fr[0]).toMatchObject({
      label: 'Rabat-joie',
      description: 'Mettre fin à une série',
      imageUrl: '/static/medals/halo_infinite/101.png',
    })
    expect(readMatchMedals(doc, 'en')[0].label).toBe('Killjoy')
  })

  it('une médaille hors table garde son nom, sans libellé ni image inventés', () => {
    const [, inconnue] = readMatchMedals(testReplayDoc({ medals: MEDALS, medalLabels: LABELS }), 'fr')
    expect(inconnue).toMatchObject({ name: 'Medaille Inconnue', label: '', description: '', imageUrl: '' })
  })

  it('un document sans `medals` n’affiche aucune médaille', () => {
    expect(readMatchMedals(testReplayDoc({ medalLabels: LABELS }), 'fr')).toEqual([])
    expect(readMatchMedals(null, 'fr')).toEqual([])
    expect(readMatchMedals(undefined)).toEqual([])
  })

  it('date la médaille sur l’horloge des événements : le coup d’envoi du match est retranché', () => {
    // `ms` du document = instant du film + origine, soit `event_time_ms` + coup d'envoi : un coup d'envoi de 20 000 ms
    // ramène 33 000 ms à 13 000 ms, l'horloge des éliminations de la base.
    const doc = testReplayDoc({ medals: [{ t: 280, ms: 33_000, xuid: 'a', id: 7, name: 'Killjoy' }], medalLabels: LABELS })
    expect(readMatchMedals(doc, 'fr', 20_000)[0].tMs).toBe(13_000)
    expect(readMatchMedals(doc, 'fr')[0].tMs).toBe(33_000)
  })

  it('sans table de libellés, les médailles gardent leur nom', () => {
    const out = readMatchMedals(testReplayDoc({ medals: MEDALS }), 'fr')
    expect(out).toHaveLength(3)
    expect(out.every((m) => m.label === '' && m.imageUrl === '')).toBe(true)
  })
})

describe('le fil du rejeu lit les médailles du document', () => {
  // Un événement `medal` du contexte du match qui n'est PAS dans le document ne doit jamais apparaître.
  const contexte = {
    header: { t0_ms: 0, gameplay_duration_seconds: 200, start_time: '2026-09-01T12:00:00Z' },
    scoreboard: [{ xuid: 'a', gamertag: 'Aa', team_side: 't0', is_me: true }],
    highlight_events: [
      { event_type: 'medal', actor_xuid: 'a', event_time_ms: 40_000, medal_name: 'Ancienne Source' },
    ],
  } as unknown as ReplayMatchContext

  const medailles = (feed: ReturnType<typeof buildReplayModel>['feed']) =>
    feed.flatMap((e) => [e.medal, ...(e.kill?.medals ?? [])]).flatMap((m) => (m ? [m] : []))

  it('alimente le fil depuis `medals` et ignore les événements `medal` du contexte', () => {
    const doc = testReplayDoc({ medals: MEDALS, medalLabels: LABELS })
    const { feed } = buildReplayModel(doc, contexte, { locale: 'fr' })
    const toutes = medailles(feed)
    expect(toutes.map((m) => m.name).sort()).toEqual(['Killjoy', 'Killjoy', 'Medaille Inconnue'])
    expect(toutes.map((m) => m.label)).toContain('Rabat-joie')
  })

  it('un document sans `medals` : aucune médaille au fil, aucun repli sur le contexte', () => {
    const { feed } = buildReplayModel(testReplayDoc(), contexte, { locale: 'fr' })
    expect(medailles(feed)).toEqual([])
  })
})

describe('une médaille se pose sur l’élimination qui l’a gagnée', () => {
  // Film : origine 5 000 ms, pas de 100 ms, coup d'envoi 20 000 ms. Le frag de la base à 30 000 ms d'événement tombe
  // à 30 000 + 20 000 − 5 000 = 45 000 ms de film (image 450) ; la médaille du document porte la même image 450 et
  // l'instant 450 × 100 + 5 000 = 50 000 ms.
  const doc = testReplayDoc({
    frameCount: 3_000,
    frameIntervalMs: 100,
    originMs: 5_000,
    roster: [{ xuid: 'a', name: 'Aa', filmIndex: 0, team: 0 }],
    tracks: [
      { slot: 1, team: -1, xuid: 'a', startFrame: 0, endFrame: 2_000, endReason: 'deleted', points: [{ t: 0, x: 0, y: 0 }] },
    ],
    medals: [{ t: 450, ms: 50_000, xuid: 'a', id: 7, name: 'Killjoy' }],
    medalLabels: LABELS,
  } as never)
  const contexte = (kills: unknown[]) =>
    ({
      header: { t0_ms: 20_000, gameplay_duration_seconds: 200, start_time: '2026-09-01T12:00:00Z' },
      scoreboard: [{ xuid: 'a', gamertag: 'Aa', team_side: 't0', is_me: true }],
      highlight_events: kills,
    }) as unknown as ReplayMatchContext

  it('la médaille du frag est rattachée à sa ligne, sans ligne de médaille seule décalée', () => {
    const kills = [{ event_type: 'kill', actor_xuid: 'a', event_time_ms: 30_000 }]
    const { feed } = buildReplayModel(doc, contexte(kills), { locale: 'fr' })
    const frag = feed.find((e) => e.kill)
    expect(frag?.replayMs).toBe(45_000)
    expect(frag?.kill?.medals.map((m) => m.name)).toEqual(['Killjoy'])
    expect(feed.some((e) => e.medal)).toBe(false)
  })

  it('une médaille sans frag de la base est posée à son instant de film', () => {
    const { feed } = buildReplayModel(doc, contexte([]), { locale: 'fr' })
    expect(feed.filter((e) => e.medal).map((e) => e.replayMs)).toEqual([45_000])
  })
})
