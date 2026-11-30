/**
 * scene3dHostLogic.test.ts — « Seul », « Masquer » et le contour renforcé, tels que la 3D les reçoit : les MÊMES
 * ensembles que la 2D (L4.7), jamais une clé de bot, et aucune règle de présence (un joueur resté, même figé, n'est
 * dans aucune liste).
 */
import { describe, expect, it } from 'vitest'

import type { ReplayPlayer } from '@/lib/replay/rosterLogic'

import type { PlayerFocus } from '../model/playerPanelLogic'
import { followedXuidOf, NO_SCENE_LISTS, sceneListsOf } from './scene3dHostLogic'

const player = (xuid: string): ReplayPlayer => ({ xuid, lives: [] }) as unknown as ReplayPlayer
const A = player('x-a')
const B = player('x-b')
const C = player('x-c')
const BOT = player('bot:Spartan')
const ROSTER = [A, B, C, BOT]

const focusOf = (p: ReplayPlayer, hidden = false): PlayerFocus => ({ player: p, solo: false, hidden })

describe('sceneListsOf', () => {
  it('personne masqué, aucune fiche : aucune liste (rien n’est filtré)', () => {
    expect(sceneListsOf(ROSTER, null, null)).toBe(NO_SCENE_LISTS)
  })

  it('masquer : les joueurs masqués qui ont un xuid, et eux seuls', () => {
    expect(sceneListsOf(ROSTER, [B, C], null)).toEqual({ solo: [], hidden: ['x-b', 'x-c'], highlighted: [] })
  })

  it('une clé de bot n’est jamais passée à la scène, que le bot soit masqué ou non', () => {
    expect(sceneListsOf(ROSTER, [BOT, B], null).hidden).toEqual(['x-b'])
  })

  it('« Seul » (un seul joueur du roster reste affiché) : la liste « seul » de la scène, qui masque aussi les bots', () => {
    expect(sceneListsOf(ROSTER, [B, C, BOT], null)).toEqual({ solo: ['x-a'], hidden: [], highlighted: [] })
  })

  it('« Seul » sur un bot : liste « masquer » (la scène ne nomme pas un bot)', () => {
    expect(sceneListsOf(ROSTER, [A, B, C], null)).toEqual({ solo: [], hidden: ['x-a', 'x-b', 'x-c'], highlighted: [] })
  })

  it('la fiche ouverte porte le contour renforcé, sauf si le joueur est masqué ou est un bot', () => {
    expect(sceneListsOf(ROSTER, null, focusOf(A)).highlighted).toEqual(['x-a'])
    expect(sceneListsOf(ROSTER, [A], focusOf(A, true)).highlighted).toEqual([])
    expect(sceneListsOf(ROSTER, null, focusOf(BOT)).highlighted).toEqual([])
  })

  it('un joueur resté (non masqué) n’est dans aucune liste : il reste affiché, figé ou non', () => {
    const lists = sceneListsOf(ROSTER, [B], null)
    expect(lists.hidden).not.toContain('x-a')
    expect(lists.solo).toEqual([])
  })
})

describe('followedXuidOf', () => {
  it('le joueur que la caméra suit passe avant le point de vue', () => {
    expect(followedXuidOf({ player: B }, 'x-a', ROSTER)).toBe('x-b')
  })

  it('sans caméra qui suit : le joueur regardé, retrouvé au roster', () => {
    expect(followedXuidOf({ player: null }, 'x-a', ROSTER)).toBe('x-a')
  })

  it('personne, ou un bot : null (la scène ne nomme que des xuid)', () => {
    expect(followedXuidOf({ player: null }, null, ROSTER)).toBeNull()
    expect(followedXuidOf({ player: BOT }, null, ROSTER)).toBeNull()
  })
})
