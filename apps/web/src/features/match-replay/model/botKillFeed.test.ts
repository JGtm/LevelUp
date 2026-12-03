import { describe, expect, it } from 'vitest'

import { botKey, type ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { botKillsForFeed, type BotKillsDocument } from './botKillFeed'

type Board = ReplayPlayer['board']

const ME = 'xuid(me)'
const FOE = 'xuid(foe)'
const BOT = botKey('343 Mickey [bot]')
const BOT_VICTIM = botKey('343 Ellis [bot]')

const roster: ReplayPlayer[] = [
  { xuid: ME, team: 0, lives: [], board: { xuid: ME, gamertag: 'Madina97294' } as Board },
  { xuid: FOE, team: 1, lives: [], filmName: 'Draconewt' },
  { xuid: BOT, team: 1, bot: true, filmName: '343 Mickey [bot]', lives: [] },
  { xuid: BOT_VICTIM, team: 0, bot: true, filmName: '343 Ellis [bot]', lives: [], board: { xuid: 'bid(2.0)', gamertag: '343 Ellis' } as Board },
]

const doc = (rows: Array<Record<string, unknown>>): BotKillsDocument =>
  ({ frameIntervalMs: 100, eliminations: rows }) as unknown as BotKillsDocument

describe('botKillsForFeed : les éliminations d’un bot, écrites comme celles d’un humain', () => {
  it('ne garde que les éliminations dont le tueur est un bot, à leur instant sur l’axe du rejeu', () => {
    const out = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }, { t: 20, xuid: FOE, victim: ME }]), roster)
    expect(out).toHaveLength(1)
    expect(out[0]).toMatchObject({ xuid: BOT, replayMs: 1000, victimXuid: ME })
  })

  it('nomme le tueur et la victime par le roster, sans le suffixe de bot', () => {
    const [k] = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }]), roster)
    expect(k.killerGamertag).toBe('343 Mickey')
    expect(k.victimGamertag).toBe('Madina97294')
  })

  it('une victime bot garde sa clé du film et son nom de feuille', () => {
    const [k] = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: BOT_VICTIM }]), roster)
    expect(k.victimXuid).toBe(BOT_VICTIM)
    expect(k.victimGamertag).toBe('343 Ellis')
  })

  it('ne donne aucune arme : le film ne la dit pas, aucune icône n’est devinée', () => {
    const [k] = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }]), roster)
    expect([k.weaponKey, k.weaponLabel, k.weaponImageUrl, k.weaponTinted]).toEqual(['', '', '', false])
    expect(k.medals).toEqual([])
  })

  it('porte l’équipe du film du tueur', () => {
    const [k] = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }]), roster)
    expect(k.teamID).toBe(1)
  })

  it('en mêlée générale (équipe -1 du film), la ligne de frag n’a aucun camp : jamais un camp fictif', () => {
    const melee = roster.map((p) => (p.xuid === BOT ? { ...p, team: -1 } : p))
    const [k] = botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }]), melee)
    expect(k.teamID).toBeNull()
  })

  it('un bot dont le film tait l’équipe n’a pas de camp non plus', () => {
    const sansEquipe = roster.map((p) => (p.xuid === BOT ? { ...p, team: undefined } : p))
    expect(botKillsForFeed(doc([{ t: 10, xuid: BOT, victim: ME }]), sansEquipe)[0].teamID).toBeNull()
  })

  it('ignore une élimination de bot sans victime : aucune victime n’est devinée', () => {
    expect(botKillsForFeed(doc([{ t: 10, xuid: BOT }]), roster)).toEqual([])
  })

  it('reconnaît un bot par le roster même sans le préfixe de clé', () => {
    const r = [...roster, { xuid: 'autre', bot: true, filmName: 'Brute', lives: [] } as ReplayPlayer]
    expect(botKillsForFeed(doc([{ t: 10, xuid: 'autre', victim: ME }]), r)).toHaveLength(1)
  })
})
