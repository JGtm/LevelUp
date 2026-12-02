/**
 * scene3dHostLogic.test.ts — « Seul », « Masquer » et le contour renforcé, tels que la 3D les reçoit : les MÊMES
 * ensembles que la 2D (L4.7), un bot nommé par sa clé `bot:<nom>` comme un joueur par son xuid, et aucune règle de
 * présence (un joueur resté, même figé, n'est dans aucune liste).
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

  it('masquer un bot : sa clé `bot:<nom>` est passée à la scène, comme un xuid', () => {
    expect(sceneListsOf(ROSTER, [BOT, B], null).hidden).toEqual(['bot:Spartan', 'x-b'])
  })

  it('« Seul » (un seul joueur du roster reste affiché) : la liste « seul » de la scène, qui masque aussi les bots', () => {
    expect(sceneListsOf(ROSTER, [B, C, BOT], null)).toEqual({ solo: ['x-a'], hidden: [], highlighted: [] })
  })

  it('« Seul » sur un bot : la liste « seul » le nomme par sa clé, ce qui masque les autres bots', () => {
    expect(sceneListsOf(ROSTER, [A, B, C], null)).toEqual({ solo: ['bot:Spartan'], hidden: [], highlighted: [] })
    const AUTRE_BOT = player('bot:Autre')
    expect(sceneListsOf([A, BOT, AUTRE_BOT], [A, AUTRE_BOT], null)).toEqual({ solo: ['bot:Spartan'], hidden: [], highlighted: [] })
  })

  it('la fiche ouverte porte le contour renforcé, bot compris, sauf si le joueur est masqué', () => {
    expect(sceneListsOf(ROSTER, null, focusOf(A)).highlighted).toEqual(['x-a'])
    expect(sceneListsOf(ROSTER, [A], focusOf(A, true)).highlighted).toEqual([])
    expect(sceneListsOf(ROSTER, null, focusOf(BOT)).highlighted).toEqual(['bot:Spartan'])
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

  it('personne, ou un bot : null (le point de vue de la scène ne se donne que par un xuid)', () => {
    expect(followedXuidOf({ player: null }, null, ROSTER)).toBeNull()
    expect(followedXuidOf({ player: BOT }, null, ROSTER)).toBeNull()
  })
})
